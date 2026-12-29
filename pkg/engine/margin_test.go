package engine_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-06 and S8-10's margin (PP 7.3, G10.8, D393) through the engine: a
// peer's lighter history claiming the same credit for someone else is a
// known rival, named with its fork, its conflicting tid and the weights
// after the fork; a rival with no conflicting spend (another credit's
// claim) does not enter it; the margin changes no verdict and no number
// the read had (B3.28, RK5.6, BC3.26); once the rival is selected the
// payment is not, and the rival's claim has the old history as its rival.
func TestS806MarginThroughTheEngine(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	id, m := s.ID(), s.Credit(1)
	e := builderEngine(t, s)
	read := func(tid hash.Hash) engine.Settlement {
		t.Helper()
		st, err := e.Settlement(id, m, tid)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	claim := k.Claim(1, testutil.P("alice", 100))
	if _, err := e.HoldCreditTx(id, claim, true); err != nil {
		t.Fatal(err)
	}
	_, pe := buildBoth(t, e, s, m)
	// Well ahead, so the rivals below stay inactive.
	l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, s.MinLayerStrength()+10, 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	if _, _, err := e.AddLayer(id, s.PoolID(0), l); err != nil {
		t.Fatal(err)
	}
	before := read(claim.TID(h))
	if before.Rival != nil || before.Rivals != 0 {
		t.Fatalf("no rival held: %+v", before.Rival)
	}

	// A peer's history claiming credit 1 for mallory, and another claiming
	// credit 3 only.
	r := builderEngine(t, s)
	mallory := k.Claim(1, testutil.P("mallory", 100))
	if _, err := r.HoldCreditTx(id, mallory, true); err != nil {
		t.Fatal(err)
	}
	rce, rpe := buildBoth(t, r, s, m)
	give(t, e, s, rce, rpe)
	q := builderEngine(t, s)
	if _, err := q.HoldCreditTx(id, k.Claim(3, testutil.P("carol", 100)), true); err != nil {
		t.Fatal(err)
	}
	qce, qpe := buildBoth(t, q, s, s.Credit(3))
	give(t, e, s, qce, qpe)
	if selected(t, e, s) != pe.Hash(h) {
		t.Fatal("a lighter rival was selected")
	}

	st := read(claim.TID(h))
	root := poolentry.Root(h, s.PoolID(0))
	if st.Rival == nil || st.Rivals != 1 || st.Rival.Tip != rpe.Hash(h) || st.Rival.Fork != root || st.Rival.Spend != mallory.TID(h) {
		t.Fatalf("rival %+v, %d rivals", st.Rival, st.Rivals)
	}
	margin, behind := st.Rival.Margin()
	if behind || margin.IsZero() || st.Rival.Payment.Cmp(st.From) != 0 {
		t.Fatalf("margin %v behind %v, payment %v from %v", margin, behind, st.Rival.Payment, st.From)
	}
	if st.Pool != before.Pool || st.Own.Cmp(before.Own) != 0 || st.From.Cmp(before.From) != 0 || st.Bar.Cmp(before.Bar) != 0 || st.Level() != before.Level() {
		t.Fatal("the margin changed the read's other numbers")
	}
	for _, lv := range engine.SettleLevels {
		var w = st.TxLayers
		switch lv {
		case engine.LevelCreditEntry:
			w = st.Own
		case engine.LevelPoolEntry:
			w = st.Bar
		case engine.LevelBatch:
			w = st.BatchFrom
		}
		if st.Settled(lv, w) != before.Settled(lv, w) {
			t.Fatalf("the margin changed the verdict at %s", lv)
		}
	}

	// The rival gets heavier and is selected: the payment is not, and
	// mallory's claim has alice's history as its rival.
	for i, start := 0, uint64(0); i < 512 && selected(t, e, s) != rpe.Hash(h); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, rpe.Hash(h), start, s.MinLayerStrength()+6, 1<<24)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if _, _, err := e.AddLayer(id, s.PoolID(0), l); err != nil {
			t.Fatal(err)
		}
	}
	if selected(t, e, s) != rpe.Hash(h) {
		t.Fatal("the rival was not selected")
	}
	if st := read(claim.TID(h)); st.Selected || st.Rival != nil {
		t.Fatalf("after the switch: selected %v rival %+v", st.Selected, st.Rival)
	}
	st = read(mallory.TID(h))
	if !st.Selected || st.Rival == nil || st.Rival.Tip != pe.Hash(h) || st.Rival.Spend != claim.TID(h) {
		t.Fatalf("turned round: %+v", st.Rival)
	}
}
