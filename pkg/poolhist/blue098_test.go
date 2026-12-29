package poolhist_test

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// samePairs fails unless st's rival is the one D393's pairwise read names
// (RivalPairs): the same tip, spend and count.
func samePairs(t *testing.T, what string, f *fixture, st poolhist.Settle, ok bool, serial uint64, tid hash.Hash) {
	t.Helper()
	tip, spend, count, found := f.ph.RivalPairs(serial, tid)
	if !ok || !found {
		t.Fatalf("%s: selected %v %v", what, ok, found)
	}
	if count == 0 {
		if st.Rival != nil || st.Rivals != 0 {
			t.Fatalf("%s: rival %+v, the pairwise read has none", what, st.Rival)
		}
		return
	}
	if st.Rival == nil || st.Rival.Tip != tip || st.Rival.Spend != spend || st.Rivals != count {
		t.Fatalf("%s: rival %+v (%d), pairwise %s %s (%d)", what, st.Rival, st.Rivals, tip.Short(), spend.Short(), count)
	}
}

// siblingRivals builds a fixture where carol's claim of credit 2 is
// selected and n sibling pool entries at the root each hold dave's
// conflicting claim, and returns it with carol's tid.
func siblingRivals(t *testing.T, n int) (*fixture, hash.Hash) {
	t.Helper()
	f := newFixture(t)
	root := poolentry.Root(f.h, f.pool)
	p := f.build(t, f.fresh(t), root, 0, f.d1)
	f.add(t, p, []*credit.Entry{f.d1}, poolhist.Extended)
	f.layerOn(t, layer.LevelPoolEntry, p.Hash(f.h), 22)
	start := uint64(0)
	for i := 0; i < n; i++ {
		r := f.build(t, f.fresh(t), root, start, f.e1)
		start = r.Nonce + 1
		f.add(t, r, []*credit.Entry{f.e1}, poolhist.Inactive)
	}
	return f, f.d1.Txs[0].TID(f.h)
}

// settleTime is the fastest of five Settle reads (Settle changes
// nothing), so one pause of the box does not count.
func settleTime(f *fixture, tid hash.Hash) time.Duration {
	best := time.Duration(1<<63 - 1)
	for i := 0; i < 5; i++ {
		runtime.GC()
		begin := time.Now()
		f.ph.Settle(2, tid)
		best = min(best, time.Since(begin))
	}
	return best
}

// pruneTime is the time of Prune(8) twice (the second drops what the
// first spared as new, C7).
func pruneTime(f *fixture) time.Duration {
	runtime.GC()
	begin := time.Now()
	f.ph.Prune(8)
	f.ph.Prune(8)
	return time.Since(begin)
}

// linearRatio is the most a read over eight times the siblings may take,
// as a multiple of the same read over an eighth of them: a linear read
// takes about 8 times as long (Settle and Prune measured 9 to 12 times
// here, with and without the race detector), a quadratic one about 64
// times (Prune before D538 measured 21 times without the race detector
// and 33 to 46 with it) (CU-12, D537). Reads under a millisecond count as
// one, so a tiny small read does not make the ratio noise.
const linearRatio = 24

// RED-216 (BLUE-098, Black C42), Red's "Test to keep": carol's claim of
// credit 2 is selected, and 16,000 sibling pool entries at the root each
// hold dave's conflicting claim. Settle names the rival the pairwise
// read names; Prune drops what it drops with the spends index left
// holding exactly the kept pool entries' spends. Both read in linear
// time: since CU-12 (D537) that is checked against the same reads over
// 2,000 siblings in the same run, not against a wall-clock bound, which a
// loaded CI runner tripped (Prune 6.0 s under -race against 6 s; its
// drops were quadratic in the pool entries sharing a target until D538). Red
// measured Settle at 1.53 s before the fix, quadratic in the siblings.
func TestBlue098ManySiblingRivalsReadInLinearTime(t *testing.T) {
	const n = 16_000
	small, smallTid := siblingRivals(t, n/8)
	added := time.Now()
	f, carol := siblingRivals(t, n)
	t.Logf("%d siblings added in %v", n, time.Since(added))

	settleSmall, settleBig := settleTime(small, smallTid), settleTime(f, carol)
	t.Logf("Settle with %d rivals: %v; with %d: %v", n/8, settleSmall, n, settleBig)
	if settleBig > linearRatio*max(settleSmall, time.Millisecond) {
		t.Errorf("Settle over %d rivals took %v, over %d %v: more than %d times, not linear", n, settleBig, n/8, settleSmall, linearRatio)
	}
	st, ok := f.ph.Settle(2, carol)
	if st.Rivals != n || st.Rival.Spend != f.e1.Txs[0].TID(f.h) {
		t.Fatalf("rival %+v, %d rivals", st.Rival, st.Rivals)
	}
	samePairs(t, "16,000 siblings", f, st, ok, 2, carol)

	if f.ph.SpendersOf() != n+1 {
		t.Fatalf("spends index holds %d, want %d", f.ph.SpendersOf(), n+1)
	}
	pruneSmall, pruneBig := pruneTime(small), pruneTime(f)
	t.Logf("Prune(8) twice over %d siblings: %v; over %d: %v", n/8, pruneSmall, n, pruneBig)
	if pruneBig > linearRatio*max(pruneSmall, time.Millisecond) {
		t.Errorf("Prune(8) twice over %d siblings took %v, over %d %v: more than %d times, not linear", n, pruneBig, n/8, pruneSmall, linearRatio)
	}
	if got, want := f.ph.SpendersOf(), f.ph.Len(); got != want {
		t.Fatalf("after the Prune the spends index holds %d, want one per kept pool entry, %d", got, want)
	}
	st, ok = f.ph.Settle(2, carol)
	if st.Rivals != f.ph.Len()-1 {
		t.Fatalf("after the Prune %d rivals, %d pool entries", st.Rivals, f.ph.Len())
	}
	samePairs(t, "after the Prune", f, st, ok, 2, carol)
}

// RED-216's second "Test to keep" (Black C42.1 e): a held tip whose
// history holds two conflicting spends on two branches is counted once,
// with the lower tid, as the pairwise read counts it.
//
// The selected history pays bob's and alice2's portions of credit 1 in
// one transaction. A rival history after p2 spends bob's portion in rA
// and, after rA forks, alice2's portion in rB: rB's history holds both
// conflicts, rA on one branch and rB on another. rC, rA's first child,
// holds only rA's.
//
// With bFirst, rB is rA's first child instead, so both conflicts are on
// one branch at two positions. With xLow, rA's spend has the lower tid;
// otherwise rB's has.
func TestBlue098ALeafUnderTwoConflictsOnTwoBranchesCountsOnce(t *testing.T) {
	for _, bFirst := range []bool{false, true} {
		for _, xLow := range []bool{false, true} {
			twoConflicts(t, bFirst, xLow)
		}
	}
}

func twoConflicts(t *testing.T, bFirst, xLow bool) {
	f := newFixture(t)
	ctx := context.Background()
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	pay := f.c2.Txs[0]
	bob, alice2 := f.k.Out(pay, 0, "bob"), f.k.Out(pay, 1, "alice2")
	both := f.k.Spend(1, []testutil.In{bob, alice2}, testutil.P("frank", 100))
	c3, _, err := credit.Build(ctx, f.s, 1, f.c2.Hash(f.s), []*tx.Tx{both}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads := f.fresh(t)
	for _, step := range []struct {
		prev hash.Hash
		e    *poolentry.Entry
		ces  []*credit.Entry
	}{{root(f), p1, []*credit.Entry{f.c1}}, {p1.Hash(f.h), p2, []*credit.Entry{f.c2, f.d1}}} {
		if _, _, err := poolentry.Check(f.s, heads, step.prev, step.e, step.ces); err != nil {
			t.Fatal(err)
		}
	}
	p3 := f.build(t, heads, p2.Hash(f.h), 0, c3)
	f.add(t, p3, []*credit.Entry{c3}, poolhist.Extended)
	f.layerOn(t, layer.LevelPoolEntry, p3.Hash(f.h), 22)

	toY := f.k.Spend(1, []testutil.In{alice2}, testutil.P("yara", 70))
	var toX *tx.Tx
	for i := 0; ; i++ {
		toX = f.k.Spend(1, []testutil.In{bob}, testutil.P("xavier", 30-uint64(i)), testutil.P("bob", uint64(i)))
		if (toX.TID(f.h).Compare(toY.TID(f.h)) < 0) == xLow {
			break
		}
	}
	cx, _, err := credit.Build(ctx, f.s, 1, f.c2.Hash(f.s), []*tx.Tx{toX}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	rA := f.build(t, heads, p2.Hash(f.h), 0, cx)
	f.add(t, rA, []*credit.Entry{cx}, poolhist.Inactive)
	if _, _, err := poolentry.Check(f.s, heads, p2.Hash(f.h), rA, []*credit.Entry{cx}); err != nil {
		t.Fatal(err)
	}
	x3 := empty3(t, f, credit.Root(f.h, f.pool, 3))
	rC := f.build(t, heads, rA.Hash(f.h), 0, x3)
	cy, _, err := credit.Build(ctx, f.s, 1, cx.Hash(f.s), []*tx.Tx{toY}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	rB := f.build(t, heads, rA.Hash(f.h), 0, cy)
	if bFirst {
		f.add(t, rB, []*credit.Entry{cy}, poolhist.Inactive)
		f.add(t, rC, []*credit.Entry{x3}, poolhist.Inactive)
	} else {
		f.add(t, rC, []*credit.Entry{x3}, poolhist.Inactive)
		f.add(t, rB, []*credit.Entry{cy}, poolhist.Inactive)
	}
	if f.ph.Tip() != p3.Hash(f.h) {
		t.Fatal("the payment is not selected")
	}

	tid := both.TID(f.h)
	st, ok := f.ph.Settle(1, tid)
	if !ok || st.Rivals != 2 {
		t.Fatalf("rivals %d (selected %v), want 2: rB once, rC", st.Rivals, ok)
	}
	low := toX.TID(f.h)
	if y := toY.TID(f.h); y.Compare(low) < 0 {
		low = y
	}
	if st.Rival.Tip == rB.Hash(f.h) && st.Rival.Spend != low {
		t.Fatalf("rB named with spend %s, want the lower tid %s", st.Rival.Spend.Short(), low.Short())
	}
	samePairs(t, "two conflicts on two branches", f, st, ok, 1, tid)
	// Make rB the heaviest so it is the one named.
	f.layerOn(t, layer.LevelPoolEntry, rB.Hash(f.h), 16)
	f.ph.Reselect()
	if f.ph.Tip() != p3.Hash(f.h) {
		t.Fatal("rB outweighed the payment")
	}
	st, ok = f.ph.Settle(1, tid)
	if st.Rival == nil || st.Rival.Tip != rB.Hash(f.h) || st.Rival.Spend != low || st.Rivals != 2 {
		t.Fatalf("rB heaviest: %+v (%d), want spend %s", st.Rival, st.Rivals, low.Short())
	}
	samePairs(t, "rB named", f, st, ok, 1, tid)
}

func root(f *fixture) hash.Hash { return poolentry.Root(f.h, f.pool) }
