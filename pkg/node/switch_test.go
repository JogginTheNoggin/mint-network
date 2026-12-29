package node_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// switchFixture is a node running batches 0 and 1 (x) of an open
// explicit chain, and a rival chain y forking at batch 0.
type switchFixture struct {
	*fixture
	s    *series.Series
	id   hash.Hash
	x, y []series.Release
}

func newSwitchFixture(t *testing.T) *switchFixture {
	t.Helper()
	p := testutil.OpenChainParams()
	sf := &switchFixture{
		x: testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 }),
		y: testutil.ChainReleases(p, 2, func(uint64) uint64 { return 2 }),
	}
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	sf.s, sf.id = s, s.ID()
	sf.fixture = newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: sf.x})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &sf.id})
	})
	return sf
}

func (sf *switchFixture) bid(r series.Release) hash.Hash { return r.Batch.ID(sf.s.Hash()) }

func (sf *switchFixture) poolFile(k uint64) string {
	return filepath.Join(sf.dir, "pools", sf.id.String(), strconv.FormatUint(k, 10)+".log")
}

func (sf *switchFixture) running(t *testing.T, n *node.Node) hash.Hash {
	t.Helper()
	s, _ := n.Engine().Series(sf.id)
	tip, ok := s.NewestID()
	if !ok {
		t.Fatal("no batch")
	}
	return tip
}

// Step 4d-3b-2 (D270), the selection half of Black's C1: a rival chain
// made heavier by a layer on its batch is selected and the node runs it.
// node.json gets the rival chain, the chain left becomes the rivals in
// versions.json, and an older build's pool stores under pools/ are left
// as they are, neither read nor moved (RED-235, D622). The batch
// layer is kept, so later starts select the same chain.
func TestHeavierVersionIsRun(t *testing.T) {
	sf := newSwitchFixture(t)
	n := sf.open()
	for _, r := range sf.y {
		res, err := n.AddRelease(r)
		if err != nil || !res.Rival || !res.Added || res.Switched {
			t.Fatalf("rival batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	if sf.running(t, n) != sf.bid(sf.x[1]) {
		t.Fatal("a rival with no weight was run")
	}
	// A layer on a batch of the running chain counts, and switches
	// nothing.
	h := sf.s.Hash()
	grind := func(target hash.Hash, start uint64) layer.Leveled {
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, target, start, sf.s.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		return l
	}
	if res, err := n.AddBatchLayer(sf.id, grind(sf.bid(sf.x[1]), 0)); err != nil || !res.Counted || res.Switched {
		t.Fatalf("layer on the running chain: %+v %v", res, err)
	}
	// Layers on the rival's batch 1 make it heavier after the fork: the
	// one that does switches the node.
	var res node.BatchLayerAdded
	var err error
	for i, start := 0, uint64(0); !res.Switched; i++ {
		if i == 20 {
			t.Fatal("twenty layers on the rival did not switch the node")
		}
		l := grind(sf.bid(sf.y[1]), start)
		start = l.Nonce + 1
		if res, err = n.AddBatchLayer(sf.id, l); err != nil || !res.Counted {
			t.Fatalf("layer %d on the rival: %+v %v", i, res, err)
		}
	}
	pol, err := nodepolicy.Load(filepath.Join(sf.dir, nodepolicy.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := pol.Series[1].Releases; len(got) != 2 || got[1].Batch.ID(h) != sf.bid(sf.y[1]) {
		t.Fatal("node.json does not run the rival chain")
	}
	// Until the reload, the chain left behind takes nothing.
	if _, err := n.AddRelease(sf.x[1]); err == nil {
		t.Fatal("a release of the chain left was taken before the reload")
	}
	// Stores of the old chain's pools, as the pools would have written.
	var old []uint64
	for _, r := range sf.x {
		for k := r.Batch.StartPool; k <= r.Batch.EndPool; k++ {
			old = append(old, k)
		}
	}
	for _, k := range old {
		if err := os.MkdirAll(filepath.Dir(sf.poolFile(k)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(sf.poolFile(k), []byte("old chain"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	n.Close()

	for i := 0; i < 2; i++ {
		n = sf.open()
		if sf.running(t, n) != sf.bid(sf.y[1]) {
			t.Fatalf("start %d does not run the rival chain", i)
		}
		hd, _ := n.Engine().Versions(sf.id)
		if !hd.Has(sf.bid(sf.x[1])) || hd.Tip() != sf.bid(sf.y[1]) {
			t.Fatalf("start %d: the chain left is not held as a rival, or the selection changed", i)
		}
		n.Close()
	}
	for _, k := range old {
		if b, err := os.ReadFile(sf.poolFile(k)); err != nil || string(b) != "old chain" {
			t.Fatalf("store of void pool %d not left as it was: %q %v", k, b, err)
		}
	}
	if _, err := os.Stat(filepath.Join(sf.dir, "pools", sf.id.String(), "void")); !os.IsNotExist(err) {
		t.Fatalf("something was set aside: %v", err)
	}
}

// RED-235 (BLUE-113, D622): a versions.json an older build wrote, with a
// "void" list naming a batch off the running chain, still loads: the node
// holds the same versions and runs the same chain. The list is not read,
// so the void pool's old store under pools/ is left byte for byte, and the
// next write of the series' entry drops the list.
func TestBlue113AnOlderVoidListIsNotRead(t *testing.T) {
	sf := newSwitchFixture(t)
	k := sf.y[1].Batch.StartPool
	if err := os.MkdirAll(filepath.Dir(sf.poolFile(k)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sf.poolFile(k), []byte("old build"), 0o600); err != nil {
		t.Fatal(err)
	}
	type void struct {
		Tip   hash.Hash `json:"tip"`
		Batch hash.Hash `json:"batch"`
		Start uint64    `json:"start_pool"`
		End   uint64    `json:"end_pool"`
	}
	es := []struct {
		Series   hash.Hash        `json:"series"`
		Releases []series.Release `json:"releases"`
		Void     []void           `json:"void"`
	}{{Series: sf.id, Releases: sf.y, Void: []void{{Tip: sf.bid(sf.x[1]), Batch: sf.bid(sf.y[1]), Start: k, End: k}}}}
	b, _ := json.Marshal(es)
	path := filepath.Join(sf.dir, node.VersionsFileName)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	n := sf.open()
	defer n.Close()
	if sf.running(t, n) != sf.bid(sf.x[1]) {
		t.Fatal("the chain node.json runs changed")
	}
	hd, _ := n.Engine().Versions(sf.id)
	if !hd.Has(sf.bid(sf.y[0])) || !hd.Has(sf.bid(sf.y[1])) {
		t.Fatal("the rival releases in versions.json were not taken in")
	}
	if got, err := os.ReadFile(sf.poolFile(k)); err != nil || string(got) != "old build" {
		t.Fatalf("the void pool's old store was not left as it was: %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(sf.dir, "pools", sf.id.String(), "void")); !os.IsNotExist(err) {
		t.Fatalf("something was set aside: %v", err)
	}
	if err := n.SaveVersions(sf.id); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if containsVoid(b) {
		t.Fatalf("the void list was written again: %s", b)
	}
}

func containsVoid(b []byte) bool {
	var es []map[string]json.RawMessage
	if json.Unmarshal(b, &es) != nil {
		return false
	}
	for _, e := range es {
		if _, ok := e["void"]; ok {
			return true
		}
	}
	return false
}
