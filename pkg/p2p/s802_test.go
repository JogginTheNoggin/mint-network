package p2p_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S8-08: a layer the node grinds at each level below the batch (a pool
// entry, a credit entry, a transaction) is taken in, reaches a peer as a
// leveled layer (type 17) and counts there; a target the node does not
// hold is not ground and nothing is sent.
func TestS808LeveledLayersAPeerTakes(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	b, _ := chainNode(t, "b", p, x, nil)
	b.connect(a)
	eventually(t, "a and b connected", func() bool { return len(a.h.Peers()) > 0 && len(b.h.Peers()) > 0 })
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	serial, _ := run.PoolRange(k)
	claim := testutil.NewKeys(run).Claim(serial, testutil.P("alice", 100))
	if _, err := a.n.HandleTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ce, _, err := a.n.BuildCreditEntry(ctx, id, claim.Credit, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := a.n.BuildPoolEntry(ctx, id, pid, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	eventuallyFor(t, 10*time.Second, "b to hold the pool entry", func() bool {
		held, _ := b.n.Engine().Leveled(id, pid, layer.Leveled{Level: layer.LevelPoolEntry, Target: pe.Hash(h)})
		return held
	})
	var ghost hash.Hash
	ghost[0] = 0x77
	if _, _, err := a.n.WorkLeveled(ctx, id, pid, layer.LevelPoolEntry, ghost, 0, 1<<12, engine.Grind{}); !errors.Is(err, node.ErrNotTaken) {
		t.Fatalf("a target not held: %v", err)
	}
	for _, c := range []struct {
		v      layer.Level
		target hash.Hash
	}{
		{layer.LevelPoolEntry, pe.Hash(h)},
		{layer.LevelCreditEntry, ce.Hash(run)},
		{layer.LevelTx, claim.TID(h)},
	} {
		l, res, err := a.n.WorkLeveled(ctx, id, pid, c.v, c.target, 0, 1<<14, engine.Grind{Workers: 2})
		if err != nil || !res.Counted || l.Level != c.v || l.Target != c.target {
			t.Fatalf("%v: %+v, %+v, %v", c.v, l, res, err)
		}
		eventuallyFor(t, 10*time.Second, "b to count the "+c.v.String()+" layer", func() bool {
			_, counted := b.n.Engine().Leveled(id, pid, l)
			return counted
		})
	}
}

// S8-02 end to end: a claim made on one node is built there into a credit
// entry and a pool entry, which reach a raw peer as credit-path items
// (types 15 and 16), never as type 11, and a second node includes and
// selects them; and B3.21 on the push path: the node that refused the
// second seen of two payments takes and selects a peer's build of it.
func TestS802PaymentBuiltOnOneNodeSelectedOnAnother(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	b, _ := chainNode(t, "b", p, x, nil)
	b.connect(a)
	eventually(t, "a and b connected", func() bool { return len(a.h.Peers()) > 0 && len(b.h.Peers()) > 0 })
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
	verifiedN(t, a, 2, r) // b and the raw peer

	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	serial, _ := run.PoolRange(k)
	claim := testutil.NewKeys(run).Claim(serial, testutil.P("alice", 100))
	if _, err := a.n.HandleTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ce, _, err := a.n.BuildCreditEntry(ctx, id, claim.Credit, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if ce.Previous != credit.Root(h, pid, serial) {
		t.Fatal("credit entry not on the credit_root")
	}
	pe, _, err := a.n.BuildPoolEntry(ctx, id, pid, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if pe.Previous != poolentry.Root(h, pid) || len(pe.Credits) != 1 || pe.Credits[0] != ce.Hash(run) {
		t.Fatalf("pool entry %+v", pe)
	}

	// The raw peer gets both as credit-path items, and no type 11.
	gotCE, gotPE := false, false
	deadline := time.Now().Add(10 * time.Second)
	for !(gotCE && gotPE) {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the built items: %v (credit entry %v, pool entry %v)", err, gotCE, gotPE)
		}
		switch m.Type {
		case 11: // the pool-wide entry, removed (CO-02)
			t.Fatal("a built item went out as type 11")
		case wire.TypeCreditEntry:
			if e, err := credit.Decode(m.Body); err == nil && e.Hash(run) == ce.Hash(run) {
				gotCE = true
			}
		case wire.TypePoolEntry:
			if e, err := poolentry.Decode(m.Body); err == nil && e.Hash(h) == pe.Hash(h) {
				gotPE = true
			}
		}
	}

	selects := func(tn *tnode) bool {
		hd, ok := tn.n.Engine().Versions(id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(x[1].Batch.ID(h))
		if !ok {
			return false
		}
		tip, _, err := cp.Selected(k)
		return err == nil && tip == pe.Hash(h)
	}
	if !selects(a) {
		t.Fatal("the builder does not select its pool entry")
	}
	eventuallyFor(t, 10*time.Second, "b to select the pool entry a built", func() bool { return selects(b) })
	if n := b.n.Engine().CreditPendingLen(id); n != 0 {
		t.Fatalf("b still holds %d pending per credit", n)
	}

	// B3.21 on the push path: b holds toEve, the first it saw, and so
	// refuses toBob; a builds toBob's entries, and b takes and selects
	// them all the same.
	keys := testutil.NewKeys(run)
	toBob := keys.Spend(serial, []testutil.In{keys.Out(claim, 0, "alice")}, testutil.P("bob", 100))
	toEve := keys.Spend(serial, []testutil.In{keys.Out(claim, 0, "alice")}, testutil.P("eve", 100))
	if _, err := b.n.Engine().HoldCreditTx(id, toEve, true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.n.Engine().HoldCreditTx(id, toBob, false); err == nil {
		t.Fatal("b's set took the second seen")
	}
	if _, err := a.n.Engine().HoldCreditTx(id, toBob, false); err != nil {
		t.Fatal(err)
	}
	ce2, _, err := a.n.BuildCreditEntry(ctx, id, claim.Credit, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	pe2, _, err := a.n.BuildPoolEntry(ctx, id, pid, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if ce2.Txs[0].TID(h) != toBob.TID(h) || pe2.Previous != pe.Hash(h) {
		t.Fatal("a's second build is not toBob's on the selected tip")
	}
	pe = pe2
	eventuallyFor(t, 10*time.Second, "b to select toBob's pool entry", func() bool { return selects(b) })
	if n := b.n.Engine().CreditPendingLen(id); n != 0 {
		t.Fatalf("b still holds %d pending; toEve is spent at the new head", n)
	}
}
