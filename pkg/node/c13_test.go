package node_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Black's C13 test (D272): the running chain has pool weight W and no
// batch layers; a rival forking at batch 0 gets batch layers one at a
// time. The node does not switch while the rival's weight after the fork
// is at most W, and switches on the layer that takes it past W. The pool
// items go in through the node's one home of the series' pools, so the
// selection weighs them.
func TestC13PoolWeightIsWeighedBeforeASwitch(t *testing.T) {
	sf := newSwitchFixture(t)
	n := sf.open()
	defer n.Close()
	s, _ := n.Engine().Series(sf.id)
	h := s.Hash()
	min := s.MinLayerStrength()

	// A claim in the first pool of the running batch 1, its pool entry
	// and a layer on that pool entry.
	k := sf.x[1].Batch.StartPool
	serial, _ := s.PoolRange(k)
	pid := s.PoolID(k)
	claim := testutil.NewKeys(s).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	var local creditpool.Sender
	if res, err := n.AddCreditEntry(sf.id, ce, local); err != nil || res.Switched || res.Results[0].Unknown {
		t.Fatalf("credit entry: %+v %v", res, err)
	}
	if res, err := n.AddPoolPage(sf.id, []*poolentry.Entry{pe}, local); err != nil || res.Switched || res.Results[0].Unknown || res.Results[0].Pool.Missing {
		t.Fatalf("pool entry: %+v %v", res, err)
	}
	pl, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, min+4, 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	if res, err := n.AddLayer(sf.id, pid, pl); err != nil || !res.Counted || res.Switched {
		t.Fatalf("pool entry layer: %+v %v", res, err)
	}
	// W: what the running chain's versions weigh, all of it pools.
	hd, _ := n.Engine().Versions(sf.id)
	var w weight.Weight
	for _, r := range sf.x {
		cp, ok := hd.Pools(sf.bid(r))
		if !ok {
			t.Fatalf("running batch %d not held in the versions", r.Batch.Serial)
		}
		w = w.Add(cp.Weight())
	}
	if !w.Greater(pl.Weight(h).Sub(weight.FromUint64(1))) {
		t.Fatalf("the running chain weighs %s, less than its pool layer", w)
	}
	if _, ok := n.Engine().CreditPools(sf.id); ok {
		t.Fatal("a series with batch versions has a second copy of its pools")
	}

	for _, r := range sf.y {
		if res, err := n.AddRelease(r); err != nil || !res.Rival || res.Switched {
			t.Fatalf("rival batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	var rival weight.Weight
	start := uint64(0)
	for i := 0; ; i++ {
		if i == 200 {
			t.Fatal("two hundred batch layers did not take the rival past the running chain")
		}
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, sf.bid(sf.y[1]), start, min, 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		res, err := n.AddBatchLayer(sf.id, l)
		if err != nil || !res.Counted {
			t.Fatalf("batch layer %d: %+v %v", i, res, err)
		}
		rival = rival.Add(l.Weight(h))
		if past := rival.Greater(w); res.Switched != past {
			t.Fatalf("batch layer %d: rival %s, running %s, switched %v", i, rival, w, res.Switched)
		}
		if res.Switched {
			if i == 0 {
				t.Fatal("one batch layer outweighed the running chain's pools; the test proves nothing")
			}
			return
		}
	}
}

// ORANGE-069 P3 (D272): batch layers are appended to batchlayers.log, not
// written into versions.json; layers an older versions.json kept move to
// the log; and the log is written again once most of it is dead, keeping
// the layers the versions hold.
func TestBatchLayersAreKeptInTheirLog(t *testing.T) {
	sf := newSwitchFixture(t)
	n := sf.open()
	for _, r := range sf.y {
		if _, err := n.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	s, _ := n.Engine().Series(sf.id)
	h := s.Hash()
	l, ok := layer.GrindLeveled(h, layer.LevelBatch, sf.bid(sf.y[1]), 0, s.MinLayerStrength(), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	if res, err := n.AddBatchLayer(sf.id, l); err != nil || !res.Counted {
		t.Fatalf("layer: %+v %v", res, err)
	}
	n.Close()
	vb, err := os.ReadFile(filepath.Join(sf.dir, node.VersionsFileName))
	if err != nil {
		t.Fatal(err)
	}
	var es []map[string]json.RawMessage
	if err := json.Unmarshal(vb, &es); err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		if _, ok := e["layers"]; ok {
			t.Fatal("versions.json still keeps batch layers")
		}
	}
	logPath := filepath.Join(sf.dir, node.BatchLayersFileName)
	records := func() int {
		t.Helper()
		lg, op, err := store.Open(logPath, store.Options{})
		if err != nil {
			t.Fatal(err)
		}
		lg.Close()
		return len(op.Records)
	}
	if got := records(); got != 1 {
		t.Fatalf("the log has %d records", got)
	}

	// An older versions.json with the layer in it: it is counted once,
	// not appended again, and the file no longer keeps it.
	var e0 map[string]any
	var raw []map[string]any
	_ = json.Unmarshal(vb, &raw)
	e0 = raw[0]
	e0["layers"] = []layer.Leveled{l}
	ob, _ := json.Marshal(raw)
	if err := os.WriteFile(filepath.Join(sf.dir, node.VersionsFileName), ob, 0o600); err != nil {
		t.Fatal(err)
	}
	// Dead records: layers of a series the node does not run.
	lg, _, err := store.Open(logPath, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		var other hash.Hash
		other[0] = byte(i + 1)
		data := append(other[:], l.Encode()...)
		if err := lg.Append(store.Record{Kind: store.KindLayer, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	lg.Close()
	old := node.CompactBatchLayersMin
	node.CompactBatchLayersMin = 2
	defer func() { node.CompactBatchLayersMin = old }()
	n = sf.open()
	hd, _ := n.Engine().Versions(sf.id)
	if got := hd.BatchLayers(); len(got) != 1 || got[0] != l {
		t.Fatalf("batch layers after the start: %v", got)
	}
	n.Close()
	if got := records(); got != 1 {
		t.Fatalf("the log was not written again: %d records", got)
	}
}
