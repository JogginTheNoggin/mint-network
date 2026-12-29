package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// impliedTip returns the tip and weight tn selects in pool k of implied
// series id, read from the engine's credit pools (D254), or the zero hash.
func impliedTip(tn *tnode, id hash.Hash, k uint64) (hash.Hash, weight.Weight) {
	cp, ok := tn.n.Engine().CreditPools(id)
	if !ok {
		return hash.Hash{}, weight.Zero
	}
	x, err := cp.History(k, hash.Hash{}, 0, 0, 0, 0)
	if err != nil {
		return hash.Hash{}, weight.Zero
	}
	return x.Tip, x.Weight
}

// S9-25 (C46.3, D448): a fresh node joining an implied series (the
// example series: no batch versions, its credit pools in the engine) with
// the pool-wide path off takes every pool's credit-path history from a
// peer with no new push. a holds, in two pools, a claim's credit entry, a
// chain of pool entries on it and a layer on the tip, all taken before b
// exists; b starts empty, connects, and ends on a's tip and weight in
// each pool, holding the credit entry and the layer. Needs C46.1 (the
// credit-path pulls and answers over implied series).
func TestS925AFreshNodeTakesAnImpliedSeriesCreditPath(t *testing.T) {
	t.Parallel()
	const chainN = 3
	s := exSeries
	id, h := s.ID(), s.Hash()
	whole := nodepolicy.Follow{Series: &id}
	a := startNodeWith(t, "a", s, whole, nil)
	if _, ok := a.n.Engine().Versions(id); ok {
		t.Fatal("the example series has batch versions: the test proves nothing")
	}
	keys := testutil.NewKeys(s)
	ctx := context.Background()
	var local creditpool.Sender
	pools := []uint64{0, 1}
	ces := map[uint64]hash.Hash{}
	lvs := map[uint64]hash.Hash{}
	for _, k := range pools {
		pid := s.PoolID(k)
		serial, _ := s.PoolRange(k)
		heads, err := poolentry.HeadsOf(s, k)
		if err != nil {
			t.Fatal(err)
		}
		ce, ch, err := credit.Build(ctx, s, serial, credit.Root(h, pid, serial), []*tx.Tx{keys.Claim(serial, P("alice", s.Supply()))}, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.n.AddCreditEntry(id, ce, local); err != nil {
			t.Fatal(err)
		}
		ces[k] = ce.Hash(s)
		heads.Set(serial, ch)
		prev := poolentry.Root(h, pid)
		for i := range chainN {
			var in []*credit.Entry
			if i == 0 {
				in = []*credit.Entry{ce}
			}
			pe, ph, err := poolentry.Build(ctx, s, heads, prev, in, uint64(i)<<32, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			if res, err := a.n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil || res.Results[0].Unknown || res.Results[0].Pool.Missing {
				t.Fatalf("pool %d entry %d: %+v %v", k, i, res, err)
			}
			prev = ph
		}
		l, err := a.n.Engine().GrindLeveled(ctx, id, layer.LevelPoolEntry, prev, 0, 64, engine.Grind{})
		if err != nil {
			t.Fatal(err)
		}
		if res, err := a.n.AddLayer(id, pid, l); err != nil || !res.Counted {
			t.Fatalf("pool %d layer: %+v %v", k, res, err)
		}
		lvs[k] = prev
		if tip, _ := impliedTip(a, id, k); tip != prev {
			t.Fatalf("a selects %v in pool %d, not its chain's tip", tip.Short(), k)
		}
	}

	b := startNodeWith(t, "b", s, whole, nil)
	b.connect(a)
	eventuallyFor(t, 2*time.Minute, "b to take every pool's credit-path history", func() bool {
		for _, k := range pools {
			at, aw := impliedTip(a, id, k)
			bt, bw := impliedTip(b, id, k)
			if bt != at || bw.Cmp(aw) != 0 {
				return false
			}
		}
		return true
	}, a, b)
	cp, _ := b.n.Engine().CreditPools(id)
	for _, k := range pools {
		if !cp.HoldsCredit(k, ces[k]) {
			t.Errorf("b does not hold pool %d's credit entry", k)
		}
		if cp.Tally().Holders(layer.LevelPoolEntry, lvs[k]) == 0 {
			t.Errorf("b does not hold pool %d's layer", k)
		}
	}
}
