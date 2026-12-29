package rpc_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// S8-10's margin per payment (PP 7.3, D394): GET /v1/settlement adds
// margin once the node holds a lighter history claiming the same credit
// for someone else, naming its tip, the fork, the conflicting tid and the
// weights after the fork; with no rival held the field is absent; the old
// fields and settled read the same with or without it (B3.28).
func TestS810SettlementGivesTheMarginAgainstAKnownRival(t *testing.T) {
	f := newFixture(t)
	id, h := f.s.ID(), f.s.Hash()
	e := f.n.Engine()
	claim := f.k.Claim(4, P("alice", 100))
	tid := claim.TID(h)
	if _, err := f.c.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildCredit(id, 4, 0); err != nil {
		t.Fatal(err)
	}
	pe, err := f.c.BuildPool(id, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash, 0, f.s.MinLayerStrength()+10, 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	if _, _, err := e.AddLayer(id, f.s.PoolID(1), l); err != nil {
		t.Fatal(err)
	}
	before, err := f.c.Settlement(id, 4, tid, engine.LevelPoolEntry, weight.Zero)
	if err != nil || !before.Selected || before.Margin != nil {
		t.Fatalf("no rival held: %+v %v", before, err)
	}

	// A peer's history on the pool root claims credit 4 for mallory.
	r := engine.New(engine.DefaultConfig())
	r.AddSeries(f.s)
	if err := r.FollowPool(id, 1); err != nil {
		t.Fatal(err)
	}
	mallory := f.k.Claim(4, P("mallory", 100))
	if _, err := r.HoldCreditTx(id, mallory, true); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	rce, _, err := r.BuildCreditEntry(ctx, id, f.s.Credit(4), 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddCreditEntry(id, rce, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	rpe, _, err := r.BuildPoolEntry(ctx, id, f.s.PoolID(1), 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	spend := creditpool.Sender{Spend: func(uint64) bool { return true }}
	if _, err := e.AddCreditEntry(id, rce, spend); err != nil {
		t.Fatal(err)
	}
	if rs, err := e.AddPoolPage(id, []*poolentry.Entry{rpe}, spend); err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		t.Fatalf("peer's pool entry: %+v %v", rs, err)
	}

	st, err := f.c.Settlement(id, 4, tid, engine.LevelPoolEntry, *before.Bar)
	if err != nil || !st.Selected {
		t.Fatalf("with a rival: %+v %v", st, err)
	}
	mg := st.Margin
	if mg == nil || mg.RivalTip != rpe.Hash(h) || mg.Fork != poolentry.Root(h, f.s.PoolID(1)) || mg.Spend != mallory.TID(h) || mg.Rivals != 1 || mg.Behind {
		t.Fatalf("margin %+v", mg)
	}
	if mg.Payment.Cmp(*st.From) != 0 || mg.Margin.Cmp(mg.Payment.Sub(mg.RivalWeight)) != 0 || mg.Margin.IsZero() {
		t.Fatalf("weights: payment %v rival %v margin %v from %v", mg.Payment, mg.RivalWeight, mg.Margin, *st.From)
	}
	if st.Level != before.Level || *st.PoolEntry != *before.PoolEntry || st.Own.Cmp(*before.Own) != 0 ||
		st.From.Cmp(*before.From) != 0 || st.Bar.Cmp(*before.Bar) != 0 || !*st.Settled {
		t.Fatalf("the margin changed the old fields or the verdict: %+v", st)
	}
	// Another credit's payment in the same pool has no rival: no margin.
	other := f.k.Claim(5, P("bob", 100))
	if f.s.PoolOf(5) != 1 {
		t.Fatal("credit 5 is not in pool 1")
	}
	if _, err := f.c.SubmitTx(other); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildCredit(id, 5, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildPool(id, 1, 0); err != nil {
		t.Fatal(err)
	}
	if o, err := f.c.Settlement(id, 5, other.TID(h), "", weight.Zero); err != nil || !o.Selected || o.Margin != nil {
		t.Fatalf("a payment with no rival: %+v %v", o, err)
	}
}
