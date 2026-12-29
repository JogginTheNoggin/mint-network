package poolhist_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// empty3 is an empty credit entry of credit 3 after prev.
func empty3(t *testing.T, f *fixture, prev hash.Hash) *credit.Entry {
	t.Helper()
	ce, _, err := credit.Build(context.Background(), f.s, 3, prev, nil, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	return ce
}

// wantRival checks st's margin: the rival's tip, fork and conflicting
// tid, the weights after the fork, and the count.
func wantRival(t *testing.T, what string, st poolhist.Settle, ok bool, tip, fork, spend hash.Hash, pay, riv weight.Weight, count int) {
	t.Helper()
	if !ok || st.Rival == nil {
		t.Fatalf("%s: no rival (selected %v)", what, ok)
	}
	r := *st.Rival
	if r.Tip != tip || r.Fork != fork || r.Spend != spend || st.Rivals != count {
		t.Fatalf("%s: rival %+v, %d rivals", what, r, st.Rivals)
	}
	if r.Payment.Cmp(pay) != 0 || r.Weight.Cmp(riv) != 0 {
		t.Fatalf("%s: after the fork %v and %v, want %v and %v", what, r.Payment, r.Weight, pay, riv)
	}
	m, behind := r.Margin()
	switch {
	case pay.Cmp(riv) >= 0 && (behind || m.Cmp(pay.Sub(riv)) != 0):
		t.Fatalf("%s: margin %v behind %v, want %v ahead", what, m, behind, pay.Sub(riv))
	case riv.Greater(pay) && (!behind || m.Cmp(riv.Sub(pay)) != 0):
		t.Fatalf("%s: margin %v behind %v, want %v behind", what, m, behind, riv.Sub(pay))
	}
}

func noRival(t *testing.T, what string, st poolhist.Settle, ok bool) {
	t.Helper()
	if !ok || st.Rival != nil || st.Rivals != 0 {
		t.Fatalf("%s: selected %v, rival %+v, %d rivals", what, ok, st.Rival, st.Rivals)
	}
}

// S8-06, D393 (PP 7.3, G10.8): the margin is the payment's weight after
// the fork point minus the weight a known inactive history holding a
// conflicting spend has after it. A rival with no conflicting spend does
// not enter it; of several, the heaviest (least margin) is named and all
// are counted; a claim conflicts with another claim of its credit and a
// spend with another spend of one of its portions; between a layer and
// the reselect the margin reads behind; a switch turns it round; a pruned
// rival leaves it; reading changes nothing.
func TestS806MarginAgainstAKnownRival(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	root := poolentry.Root(f.h, f.pool)
	claim, pay, carol := f.claim.TID(f.h), f.c2.Txs[0].TID(f.h), f.d1.Txs[0].TID(f.h)
	for _, c := range []struct {
		serial uint64
		tid    hash.Hash
	}{{1, claim}, {1, pay}, {2, carol}} {
		st, ok := f.ph.Settle(c.serial, c.tid)
		noRival(t, "no rival held", st, ok)
	}

	// A rival at the root claims credit 2 for dave: it conflicts with
	// carol's claim only. It is lighter, so it stays inactive.
	f.layerOn(t, layer.LevelPoolEntry, p2.Hash(f.h), 12)
	r1 := f.build(t, f.fresh(t), root, 0, f.e1)
	f.add(t, r1, []*credit.Entry{f.e1}, poolhist.Inactive)
	dave := f.e1.Txs[0].TID(f.h)
	tipW := f.ph.Weight()
	r1W, _ := f.ph.WeightOf(r1.Hash(f.h))
	st, ok := f.ph.Settle(2, carol)
	wantRival(t, "claim against claim", st, ok, r1.Hash(f.h), root, dave, tipW, r1W, 1)
	st, ok = f.ph.Settle(1, pay)
	noRival(t, "a rival without a conflicting spend only delays", st, ok)

	// A rival after p1 spends alice's claim output to eve: it conflicts
	// with the payment to bob, not with the claim it builds on.
	heads := f.fresh(t)
	if _, _, err := poolentry.Check(f.s, heads, root, p1, []*credit.Entry{f.c1}); err != nil {
		t.Fatal(err)
	}
	eve := f.k.Spend(1, []testutil.In{f.k.Out(f.claim, 0, "alice")}, testutil.P("eve", 100))
	c2x, _, err := credit.Build(context.Background(), f.s, 1, f.c1.Hash(f.s), []*tx.Tx{eve}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	rb := f.build(t, heads, p1.Hash(f.h), 0, c2x)
	f.add(t, rb, []*credit.Entry{c2x}, poolhist.Inactive)
	eveTID := eve.TID(f.h)
	p1W, _ := f.ph.WeightOf(p1.Hash(f.h))
	rbW, _ := f.ph.WeightOf(rb.Hash(f.h))
	st, ok = f.ph.Settle(1, pay)
	wantRival(t, "spend against spend", st, ok, rb.Hash(f.h), p1.Hash(f.h), eveTID, tipW.Sub(p1W), rbW.Sub(p1W), 1)
	st, ok = f.ph.Settle(1, claim)
	noRival(t, "the claim both build on", st, ok)
	st, ok = f.ph.Settle(2, carol)
	wantRival(t, "carol still has one rival", st, ok, r1.Hash(f.h), root, dave, tipW, r1W, 1)

	// rb grows two children: two histories now hold eve's spend; the
	// heavier is named and both are counted.
	headsB := f.fresh(t)
	if _, _, err := poolentry.Check(f.s, headsB, root, p1, []*credit.Entry{f.c1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := poolentry.Check(f.s, headsB, p1.Hash(f.h), rb, []*credit.Entry{c2x}); err != nil {
		t.Fatal(err)
	}
	x3 := empty3(t, f, credit.Root(f.h, f.pool, 3))
	ra := f.build(t, headsB, rb.Hash(f.h), 0, x3)
	rc := f.build(t, headsB, rb.Hash(f.h), 1+ra.Nonce, x3)
	f.add(t, ra, []*credit.Entry{x3}, poolhist.Inactive)
	f.add(t, rc, []*credit.Entry{x3}, poolhist.Inactive)
	f.layerOn(t, layer.LevelPoolEntry, rc.Hash(f.h), 4)
	if f.ph.Reselect() != nil {
		t.Fatal("a lighter rival was selected")
	}
	heavy := ra
	wa, _ := f.ph.WeightOf(ra.Hash(f.h))
	if wc, _ := f.ph.WeightOf(rc.Hash(f.h)); wc.Greater(wa) {
		heavy = rc
	}
	hw, _ := f.ph.WeightOf(heavy.Hash(f.h))
	tipW = f.ph.Weight()
	atTip, n := f.ph.AtTip(), f.ph.Len()
	st, ok = f.ph.Settle(1, pay)
	wantRival(t, "two rivals, the heavier named", st, ok, heavy.Hash(f.h), p1.Hash(f.h), eveTID, tipW.Sub(p1W), hw.Sub(p1W), 2)

	// Reading changed nothing.
	if f.ph.Tip() != p2.Hash(f.h) || f.ph.Weight().Cmp(tipW) != 0 || f.ph.AtTip() != atTip || f.ph.Len() != n {
		t.Fatal("reading the margin changed the pool")
	}

	// A layer makes the rival heavier: until the reselect the margin reads
	// behind; after it, the rival is selected, the payment is not, and
	// eve's spend has the old history as its rival.
	f.layerOn(t, layer.LevelPoolEntry, heavy.Hash(f.h), 20)
	hw, _ = f.ph.WeightOf(heavy.Hash(f.h))
	st, ok = f.ph.Settle(1, pay)
	wantRival(t, "behind before the reselect", st, ok, heavy.Hash(f.h), p1.Hash(f.h), eveTID, tipW.Sub(p1W), hw.Sub(p1W), 2)
	if _, behind := st.Rival.Margin(); !behind {
		t.Fatal("a heavier rival read ahead")
	}
	if f.ph.Reselect() == nil || f.ph.Tip() != heavy.Hash(f.h) {
		t.Fatal("the heavier rival was not selected")
	}
	if _, ok := f.ph.Settle(1, pay); ok {
		t.Fatal("the payment is still selected")
	}
	st, ok = f.ph.Settle(1, eveTID)
	wantRival(t, "turned round", st, ok, p2.Hash(f.h), p1.Hash(f.h), pay, hw.Sub(p1W), tipW.Sub(p1W), 1)

	// Pruning every inactive history the selected one beats drops the
	// rivals from the index.
	f.ph.Prune(0)
	st, ok = f.ph.Settle(1, eveTID)
	noRival(t, "after a prune", st, ok)
	if f.ph.Has(p2.Hash(f.h)) {
		t.Fatal("p2 kept")
	}
}

// Black's R68 note: no stop at a depth. A rival forking at the pool root
// is found below a deep selected history, with the fork at the root and
// the whole history as the payment's weight after it.
func TestS806MarginAtDepth(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	grow(t, f, 2000, f.c2.Hash(f.s), credit.Root(f.h, f.pool, 3))
	root := poolentry.Root(f.h, f.pool)
	r1 := f.build(t, f.fresh(t), root, 0, f.e1)
	f.add(t, r1, []*credit.Entry{f.e1}, poolhist.Inactive)
	r1W, _ := f.ph.WeightOf(r1.Hash(f.h))
	st, ok := f.ph.Settle(2, f.d1.Txs[0].TID(f.h))
	wantRival(t, "at depth", st, ok, r1.Hash(f.h), root, f.e1.Txs[0].TID(f.h), f.ph.Weight(), r1W, 1)
	// The sums stay the walk's with the margin added.
	want, _ := f.ph.SettleWalk(2, f.d1.Txs[0].TID(f.h))
	if st.From.Cmp(want.From) != 0 || st.Bar.Cmp(want.Bar) != 0 || st.Own.Cmp(want.Own) != 0 {
		t.Fatal("the margin changed From, Bar or Own")
	}
}
