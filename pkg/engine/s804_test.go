package engine_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-04, RK5.1: holdings read from the credit chain follow the selected
// history. Two rival credit entries spend one portion; the node holds
// both, its holdings show the one selected, and a switch to the rival's
// heavier history undoes the first spend cleanly: the first receiver's
// portion is gone and the second's is there, with nothing else changed.
func TestS804HoldingsFollowASwitchBetweenRivalSpends(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	a, b := builderEngine(t, s), builderEngine(t, s)
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	claim := k.Claim(1, testutil.P("alice", 60), testutil.P("dave", 40))
	for _, e := range []*engine.Engine{a, b} {
		if _, err := e.TakeTx(claim, engine.Local); err != nil {
			t.Fatal(err)
		}
	}
	ce, pe := buildBoth(t, a, s, m)
	give(t, b, s, ce, pe)
	holds := func(e *engine.Engine) map[hash.Hash]uint64 {
		t.Helper()
		hs, err := e.CreditHoldings(s.ID(), m)
		if err != nil {
			t.Fatal(err)
		}
		out := map[hash.Hash]uint64{}
		for _, x := range hs {
			out[x.Portion.Address] += x.Portion.Amount
		}
		return out
	}
	addr := k.Addr
	if got := holds(b); got[addr("alice")] != 60 || got[addr("dave")] != 40 {
		t.Fatalf("after the claim: %v", got)
	}
	if _, err := b.CreditHoldings(s.ID(), s.Credit(s.Credits()-1)); err == nil {
		t.Fatal("holdings of an unfollowed credit")
	}

	toBob := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 60))
	toEve := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("eve", 60))
	if _, err := a.HoldCreditTx(s.ID(), toBob, false); err != nil {
		t.Fatal(err)
	}
	if _, err := b.HoldCreditTx(s.ID(), toEve, true); err != nil {
		t.Fatal(err)
	}
	_, own := buildBoth(t, b, s, m)
	if got := holds(b); got[addr("eve")] != 60 || got[addr("alice")] != 0 || got[addr("dave")] != 40 {
		t.Fatalf("after b's own spend: %v", got)
	}
	peerCE, peerPE := buildBoth(t, a, s, m)
	give(t, b, s, peerCE, peerPE)
	for i, start := 0, uint64(0); i < 64 && selected(t, b, s) != peerPE.Hash(h); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, peerPE.Hash(h), start, s.MinLayerStrength(), 1<<20)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if _, _, err := b.AddLayer(s.ID(), s.PoolID(0), l); err != nil {
			t.Fatal(err)
		}
	}
	if selected(t, b, s) == own.Hash(h) {
		t.Fatal("no switch")
	}
	got := holds(b)
	if got[addr("bob")] != 60 || got[addr("eve")] != 0 || got[addr("alice")] != 0 || got[addr("dave")] != 40 || len(got) != 2 {
		t.Fatalf("after the switch: %v, want bob 60 and dave 40 only", got)
	}
	bal := b.CreditBalance(s.ID(), []series.CreditID{m}, func(x hash.Hash) bool { return x == addr("dave") })
	if bal[m] != 40 {
		t.Fatalf("dave's balance %v", bal)
	}
}
