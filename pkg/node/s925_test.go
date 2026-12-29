package node_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// S9-25 (C46.4, D448): an implied series, with its credit pools in the
// engine and no batch versions, keeps its pool items over a restart. A
// credit entry, a pool entry on it and a layer on the pool entry are
// taken, the node closed and opened again, and the pool selects the same
// tip with the same weight. Each kept record is taken in again through
// the engine's full checks: a record that cannot be read, or a credit
// entry of a pool not followed, is left out, and the log is written again
// without them.
func TestS925ImpliedPoolItemsKeptOverARestart(t *testing.T) {
	f := newFixture(t) // the example series, implied; follows pool 1
	s, id, h := f.s, f.s.ID(), f.s.Hash()
	const k = 1
	pid := s.PoolID(k)
	first, _ := s.PoolRange(k)
	ctx := context.Background()

	n := f.open()
	if _, ok := n.Engine().Versions(id); ok {
		t.Fatal("the example series has batch versions: the test proves nothing")
	}
	var local creditpool.Sender
	ce, _, err := credit.Build(ctx, s, first, credit.Root(h, pid, first), []*tx.Tx{f.k.Claim(first, P("alice", 100))}, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if res, err := n.AddCreditEntry(id, ce, local); err != nil || !res.Results[0].Pool.Pending {
		t.Fatalf("credit entry: %+v %v", res, err)
	}
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(ctx, s, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if res, err := n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil || res.Results[0].Unknown || res.Results[0].Pool.Missing {
		t.Fatalf("pool entry: %+v %v", res, err)
	}
	l, err := n.Engine().GrindLeveled(ctx, id, layer.LevelPoolEntry, pe.Hash(h), 0, 64, engine.Grind{})
	if err != nil {
		t.Fatal(err)
	}
	if res, err := n.AddLayer(id, pid, l); err != nil || !res.Counted {
		t.Fatalf("layer: %+v %v", res, err)
	}
	tip := func(n *node.Node) (hash.Hash, weight.Weight) {
		t.Helper()
		cp, ok := n.Engine().CreditPools(id)
		if !ok {
			t.Fatal("no credit pools")
		}
		x, err := cp.History(k, hash.Hash{}, 0, 0, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		return x.Tip, x.Weight
	}
	wantTip, wantW := tip(n)
	if wantTip != pe.Hash(h) {
		t.Fatalf("the pool selects %v, not the pool entry", wantTip.Short())
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(f.dir, node.PoolItemsDirName, id.String(), node.ImpliedPoolItemsName)
	records := func() []store.Record {
		t.Helper()
		lg, op, err := store.Open(path, store.Options{})
		if err != nil {
			t.Fatal(err)
		}
		lg.Close()
		return op.Records
	}
	if got := len(records()); got != 3 {
		t.Fatalf("the log holds %d records, want the credit entry, the pool entry and the layer", got)
	}

	// Two records the full checks turn away: one that cannot be read, and
	// a credit entry of pool 0, which the node does not follow.
	other, _, err := credit.Build(ctx, s, 0, credit.Root(h, s.PoolID(0), 0), []*tx.Tx{f.k.Claim(0, P("bob", 100))}, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	lg, _, err := store.Open(path, store.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range []store.Record{
		{Kind: store.KindPoolEntry, Data: []byte{1, 2, 3}},
		{Kind: store.KindCreditEntry, Data: other.Encode()},
	} {
		if err := lg.Append(rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := lg.Close(); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		n = f.open()
		if got, w := tip(n); got != wantTip || w.Cmp(wantW) != 0 {
			t.Fatalf("start %d: the pool selects %v/%v, before the restart %v/%v", i, got.Short(), w, wantTip.Short(), wantW)
		}
		cp, _ := n.Engine().CreditPools(id)
		if !cp.HoldsCredit(k, ce.Hash(s)) || !cp.HoldsPool(k, pe.Hash(h)) || cp.Tally().Holders(layer.LevelPoolEntry, pe.Hash(h)) == 0 {
			t.Fatalf("start %d: an item was lost", i)
		}
		if k0, ok := cp.PoolIndex(s.PoolID(0)); ok && cp.HoldsCredit(k0, other.Hash(s)) {
			t.Fatalf("start %d: the credit entry of a pool not followed was taken", i)
		}
		if err := n.Close(); err != nil {
			t.Fatal(err)
		}
		if got := len(records()); got != 3 {
			t.Fatalf("start %d: the log holds %d records, want the 3 held", i, got)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
