package node_test

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
)

// RED-174 (D277): with a settle time, a selection that leaves the running
// chain and comes back inside it switches nothing and calls no reload; one
// that stays switches once, when the settle time ends, and calls the hook
// once.
func TestBlue067SwitchWaitsForTheSelectionToSettle(t *testing.T) {
	sf := newSwitchFixture(t)
	const settle = 300 * time.Millisecond
	n, err := node.Open(sf.dir, node.Options{SwitchSettle: settle})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { n.Close() }()
	var hooks atomic.Int32
	n.SetSwitchHook(func() { hooks.Add(1) })
	for _, r := range sf.y {
		if _, err := n.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	h := sf.s.Hash()
	min := sf.s.MinLayerStrength()
	hd, _ := n.Engine().Versions(sf.id)
	nonce := map[hash.Hash]uint64{}
	// layersUntil adds batch layers on target until the versions select
	// want; none of them switches at once.
	layersUntil := func(target, want hash.Hash) {
		t.Helper()
		for i := 0; hd.Tip() != want; i++ {
			if i == 40 {
				t.Fatal("forty batch layers did not move the selection")
			}
			l, ok := layer.GrindLeveled(h, layer.LevelBatch, target, nonce[target], min, 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			nonce[target] = l.Nonce + 1
			res, err := n.AddBatchLayer(sf.id, l)
			if err != nil || !res.Counted || res.Switched {
				t.Fatalf("batch layer: %+v %v", res, err)
			}
		}
	}
	runs := func() hash.Hash {
		t.Helper()
		pol, err := nodepolicy.Load(filepath.Join(sf.dir, nodepolicy.FileName))
		if err != nil {
			t.Fatal(err)
		}
		rs := pol.Series[1].Releases
		return rs[len(rs)-1].Batch.ID(h)
	}
	x1, y1 := sf.bid(sf.x[1]), sf.bid(sf.y[1])

	// Away and back inside one settle time: nothing switches.
	layersUntil(y1, y1)
	layersUntil(x1, x1)
	time.Sleep(2 * settle)
	if runs() != x1 || hooks.Load() != 0 {
		t.Fatalf("a flip back inside the settle time switched: runs %s, hooks %d", runs().Short(), hooks.Load())
	}

	// Away to stay: one switch when the settle time ends, one reload.
	layersUntil(y1, y1)
	if runs() != x1 {
		t.Fatal("the node switched before the settle time ended")
	}
	deadline := time.Now().Add(10 * settle)
	for runs() != y1 {
		if time.Now().After(deadline) {
			t.Fatal("the node did not switch when the settle time ended")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for hooks.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(2 * settle)
	if got := hooks.Load(); got != 1 {
		t.Fatalf("the switch hook was called %d times", got)
	}
	n.Close()
	n = sf.open()
	if sf.running(t, n) != y1 {
		t.Fatal("the reload does not run the chain switched to")
	}
}

// RED-175 (D277): a switch whose write fails is the node's own failure:
// the item that led to it is taken with no error, the failure is in
// SwitchErr, and the series is not left switching, so the next heavier
// item switches once the file can be written.
func TestBlue067FailedSwitchWriteIsNotTheItems(t *testing.T) {
	sf := newSwitchFixture(t)
	n := sf.open()
	defer func() { n.Close() }()
	for _, r := range sf.y {
		if _, err := n.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	vpath := filepath.Join(sf.dir, node.VersionsFileName)
	os.Remove(vpath)
	if err := os.MkdirAll(filepath.Join(vpath, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	sy, err := sf.s.Version(sf.y)
	if err != nil {
		t.Fatal(err)
	}
	ce, pe := poolItems(t, sy, sf.y[1].Batch.StartPool)
	var local creditpool.Sender
	if res, err := n.AddCreditEntry(sf.id, ce, local); err != nil || res.Switched {
		t.Fatalf("credit entry: %+v %v", res, err)
	}
	res, err := n.AddPoolPage(sf.id, []*poolentry.Entry{pe}, local)
	if err != nil {
		t.Fatalf("the failed switch write came back as the pool entry's error: %v", err)
	}
	if res.Switched || res.SwitchErr == nil || res.Results[0].Pool.Known {
		t.Fatalf("pool entry with the switch write failing: %+v", res)
	}
	if err := os.RemoveAll(vpath); err != nil {
		t.Fatal(err)
	}
	h := sf.s.Hash()
	l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, sf.s.MinLayerStrength(), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	lr, err := n.AddLayer(sf.id, sy.PoolID(sf.y[1].Batch.StartPool), l)
	if err != nil || !lr.Counted || !lr.Switched || lr.SwitchErr != nil {
		t.Fatalf("the next item, once versions.json can be written: %+v %v", lr, err)
	}
}
