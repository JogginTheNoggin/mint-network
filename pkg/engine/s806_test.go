package engine_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// S8-06 (G19.4, PP 7.2 and 7.4, D371): settlement reads per level. Each
// level names the item it rests on; a payment held only in the pending
// set or in a pending credit entry is never settled, whatever the
// threshold (RK5.6, BC3.26); once a selected pool entry includes it, the
// pool entry and credit entry are named with own(m), from(p) and
// bar_X(p), both going up as pool entries are built on it, the bar
// leaving out other credits' entries; thresholds are local reads and
// change nothing (B3.28); and a heavier rival without it unsettles it.
func TestS806SettlementReadsPerLevel(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	id := s.ID()
	m := s.Credit(1)
	e := builderEngine(t, s)
	ctx := context.Background()
	read := func() engine.Settlement {
		t.Helper()
		st, err := e.Settlement(id, m, k.Claim(1, testutil.P("alice", 100)).TID(h))
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	never := func(what string, st engine.Settlement) {
		t.Helper()
		for _, lv := range engine.SettleLevels {
			if st.Settled(lv, weight.Zero) {
				t.Fatalf("%s: settled at %s", what, lv)
			}
		}
	}
	claim := k.Claim(1, testutil.P("alice", 100))
	tid := claim.TID(h)

	if st := read(); st.Level() != engine.LevelNone {
		t.Fatalf("unheld: level %s", st.Level())
	}
	if _, err := e.HoldCreditTx(id, claim, true); err != nil {
		t.Fatal(err)
	}
	st := read()
	if st.Level() != engine.LevelTransaction || !st.TxPending {
		t.Fatalf("pending: %+v", st)
	}
	never("pending", st)

	ce, _, err := e.BuildCreditEntry(ctx, id, m, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddCreditEntry(id, ce, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	// A layer on the tid counts once a credit entry holds it.
	l, ok := layer.GrindLeveled(h, layer.LevelTx, tid, 0, s.MinLayerStrength(), 1<<20)
	if !ok {
		t.Fatal("no layer")
	}
	if _, counted, err := e.AddLayer(id, s.PoolID(0), l); err != nil || !counted {
		t.Fatalf("tx layer: %v %v", counted, err)
	}
	st = read()
	if st.TxLayers.IsZero() {
		t.Fatal("the tx layer is not read")
	}
	if st.Level() != engine.LevelCreditEntry || st.Pending == nil || *st.Pending != ce.Hash(s) || st.PendingOwn.IsZero() {
		t.Fatalf("pending credit entry: %+v", st)
	}
	never("in a pending credit entry", st)

	pe := buildPool(t, e, s)
	st = read()
	if st.Level() != engine.LevelPoolEntry || st.Pool != pe.Hash(h) || st.Credit != ce.Hash(s) || !st.BatchSelected {
		t.Fatalf("selected: %+v", st)
	}
	if st.Own.IsZero() || st.Bar.IsZero() || st.Bar.Greater(st.From) {
		t.Fatalf("numbers: own %v bar %v from %v", st.Own, st.Bar, st.From)
	}
	for _, lv := range []string{engine.LevelTransaction, engine.LevelCreditEntry, engine.LevelPoolEntry} {
		if !st.Settled(lv, weight.Zero) {
			t.Fatalf("selected: not settled at %s with no threshold", lv)
		}
	}
	huge := weight.OfStrength(200)
	if st.Settled(engine.LevelPoolEntry, huge) || st.Settled("depth", weight.Zero) {
		t.Fatal("a threshold over the bar, or an unknown level, settled")
	}
	if again := read(); again.Bar.Cmp(st.Bar) != 0 || again.From.Cmp(st.From) != 0 || selected(t, e, s) != pe.Hash(h) {
		t.Fatal("reading against thresholds changed something")
	}

	// Another credit's payment on top: from and the bar go up, and the
	// bar leaves out credit 2's own entry.
	c2 := k.Claim(2, testutil.P("bob", 100))
	if _, err := e.HoldCreditTx(id, c2, true); err != nil {
		t.Fatal(err)
	}
	buildBoth(t, e, s, s.Credit(2))
	up := read()
	if up.Pool != pe.Hash(h) || !up.From.Greater(st.From) || !up.Bar.Greater(st.Bar) {
		t.Fatalf("built on: from %v -> %v, bar %v -> %v", st.From, up.From, st.Bar, up.Bar)
	}
	if !up.From.Greater(up.Bar) {
		t.Fatal("the bar counted credit 2's own entry")
	}

	// A heavier rival without the claim (credit 3's claim alone on the
	// pool root) unsettles it.
	r := builderEngine(t, s)
	c3 := k.Claim(3, testutil.P("carol", 100))
	if _, err := r.HoldCreditTx(id, c3, true); err != nil {
		t.Fatal(err)
	}
	rce, rpe := buildBoth(t, r, s, s.Credit(3))
	give(t, e, s, rce, rpe)
	for i, start := 0, uint64(0); i < 256 && selected(t, e, s) != rpe.Hash(h); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, rpe.Hash(h), start, s.MinLayerStrength(), 1<<20)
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
	if st := read(); st.Selected {
		t.Fatalf("after the switch: %+v", st)
	} else {
		never("after a switch to a rival without it", st)
	}
}

// S8-06 at the batch level: on a series whose batches are released, the
// read names the batch version holding the credit's pool, on the selected
// chain, with from(batch); the payment settles at the batch level only
// with a selected pool entry.
func TestS806TheBatchLevelNamesTheBatchVersion(t *testing.T) {
	p := testutil.ExplicitParams(1, 2, 4)
	s := testutil.MustSeries(p)
	b0, err := s.NextBatch(1, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddRelease(testutil.SignBatch(s, b0, "issuer")); err != nil {
		t.Fatal(err)
	}
	h := s.Hash()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowSeries(s.ID()); err != nil {
		t.Fatal(err)
	}
	k := testutil.NewKeys(s)
	claim := k.Claim(1, testutil.P("alice", s.Supply()))
	if _, err := e.HoldCreditTx(s.ID(), claim, true); err != nil {
		t.Fatal(err)
	}
	st, err := e.Settlement(s.ID(), s.Credit(1), claim.TID(h))
	if err != nil {
		t.Fatal(err)
	}
	if st.Batch != b0.ID(h) || !st.BatchSelected || st.Settled(engine.LevelBatch, weight.Zero) {
		t.Fatalf("pending: %+v", st)
	}
	ctx := context.Background()
	ce, _, err := e.BuildCreditEntry(ctx, s.ID(), s.Credit(1), 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddCreditEntry(s.ID(), ce, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	pe, _, err := e.BuildPoolEntry(ctx, s.ID(), s.PoolID(0), 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	if st, err = e.Settlement(s.ID(), s.Credit(1), claim.TID(h)); err != nil {
		t.Fatal(err)
	}
	if !st.Selected || st.Batch != b0.ID(h) || !st.BatchSelected || !st.Settled(engine.LevelBatch, weight.Zero) {
		t.Fatalf("selected: %+v", st)
	}
}
