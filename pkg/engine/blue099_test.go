package engine_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// selectTip lays batch layers on tip until hd selects it.
func selectTip(t *testing.T, hd *seriesver.Holder, base *series.Series, tip hash.Hash) {
	t.Helper()
	h := base.Hash()
	start := uint64(0)
	for i := 0; hd.Tip() != tip; i++ {
		if i == 80 {
			t.Fatal("eighty batch layers did not select the tip")
		}
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, tip, start, base.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if _, _, err := hd.AddBatchLayer(l); err != nil {
			t.Fatalf("batch layer %d: %v", i, err)
		}
	}
}

// sameAsWalk checks that every cached answer equals D427's walk with no
// cache, read now (C45.1, C45.3): BatchesNotFollowed, Follows of every
// pool up to upto, FollowedCount, FollowedPools, ListedPools and
// EachFollowedPoolOf. byIndex are the pools followed by index.
func sameAsWalk(t *testing.T, step string, e *engine.Engine, id hash.Hash, upto uint64, byIndex map[uint64]bool) {
	t.Helper()
	pools, nf := e.UncachedBatchFollows()
	if got := e.BatchesNotFollowed(); !reflect.DeepEqual(got, nf) {
		t.Fatalf("%s: BatchesNotFollowed %+v, the walk gives %+v", step, got, nf)
	}
	want := map[uint64]bool{}
	for _, k := range pools {
		want[k.Index] = true
	}
	for k := range byIndex {
		want[k] = true
	}
	for k := uint64(0); k < upto; k++ {
		key := engine.PoolKey{Series: id, Index: k}
		if got := e.Follows(key); got != want[k] {
			t.Fatalf("%s: Follows(%d) = %v, the walk gives %v", step, k, got, want[k])
		}
		if got, w := e.Follows(key) && !byIndex[k], e.UncachedBatchHas(key) && !byIndex[k]; got != w {
			t.Fatalf("%s: batch follow of pool %d = %v, the walk gives %v", step, k, got, w)
		}
	}
	if got := e.FollowedCount(); got != uint64(len(want)) {
		t.Fatalf("%s: FollowedCount %d, the walk gives %d", step, got, len(want))
	}
	if got := len(e.FollowedPools()); got != len(want) {
		t.Fatalf("%s: FollowedPools lists %d, the walk gives %d", step, got, len(want))
	}
	if got := len(e.ListedPools()); got != len(want) {
		t.Fatalf("%s: ListedPools lists %d, the walk gives %d", step, got, len(want))
	}
	var each int
	e.EachFollowedPoolOf(id, func(engine.PoolKey) { each++ })
	if each != len(want) {
		t.Fatalf("%s: EachFollowedPoolOf gives %d, the walk gives %d", step, each, len(want))
	}
}

// BLUE-099 (RED-218, D435), Black's C45.3: after each step the batch
// cache answers as D427's walk would at that moment: a switch at runtime
// to a larger rival, a switch back, a new release on the selected chain,
// a FollowPool that shrinks the budget, and a prune of the losing
// version. Each change reaches the cache through what it reads (the
// selected version and its batches, and the follow rules), not a hook
// on the call that made it.
func TestBlue099BatchCacheAnswersAsTheWalkAfterEachChange(t *testing.T) {
	// Held: batches 0 and 1 of 2,000 pools; batch 2 (96) comes later.
	// Rival: batch 0 of 4,000, batch 1 of 2,049.
	all := testutil.ChainReleases(func() series.Params {
		p := testutil.OpenChainParams()
		p.PoolSize, p.MaxPools = 1, 8192
		return p
	}(), 3, func(k uint64) uint64 { return []uint64{2000, 2000, 96}[k] })
	p, x, y := red217Series(t, []uint64{2000, 2000}, []uint64{4000, 2049})
	if !reflect.DeepEqual(all[:2], x) {
		t.Fatal("the held chain's releases differ between builds")
	}
	s := testutil.MustSeries(p)
	for _, r := range x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	id := s.ID()
	h := s.Hash()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	for _, b := range []uint64{0, 1, 2} {
		if err := e.FollowBatch(id, b, engine.MaxSections); err != nil {
			t.Fatal(err)
		}
	}
	const upto = 6100
	byIndex := map[uint64]bool{}
	sameAsWalk(t, "start", e, id, upto, byIndex)
	if n := e.FollowedCount(); n != 4000 {
		t.Fatalf("followed %d at start, want 4,000", n)
	}
	hd, ok := e.Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}

	selectRival(t, hd, s, y)
	sameAsWalk(t, "switch to the rival", e, id, upto, byIndex)
	if nf := e.BatchesNotFollowed(); len(nf) != 1 || nf[0].Batch != 1 || nf[0].Pools != 2049 {
		t.Fatalf("after the switch: %+v, want batch 1 of 2,049", nf)
	}

	selectTip(t, hd, s, x[1].Batch.ID(h))
	sameAsWalk(t, "switch back", e, id, upto, byIndex)
	if nf := e.BatchesNotFollowed(); len(nf) != 0 {
		t.Fatalf("after the switch back: %+v, want none", nf)
	}

	if _, err := hd.AddRelease(all[2]); err != nil {
		t.Fatal(err)
	}
	// Taken onto the selected chain, before any layer on it.
	sameAsWalk(t, "a release taken", e, id, upto, byIndex)
	selectTip(t, hd, s, all[2].Batch.ID(h))
	sameAsWalk(t, "a release on the selected chain", e, id, upto, byIndex)
	if n := e.FollowedCount(); n != 4096 {
		t.Fatalf("followed %d with batch 2 released, want 4,096", n)
	}

	// One pool by index takes a section: batch 2 no longer fits.
	if err := e.FollowPool(id, 10); err != nil {
		t.Fatal(err)
	}
	byIndex[10] = true
	sameAsWalk(t, "FollowPool", e, id, upto, byIndex)
	if nf := e.BatchesNotFollowed(); len(nf) != 1 || nf[0].Batch != 2 || nf[0].Room != 95 {
		t.Fatalf("after FollowPool: %+v, want batch 2 with room 95", nf)
	}

	hd.Prune()
	hd.Prune()
	sameAsWalk(t, "prune", e, id, upto, byIndex)

	// Batch 1 named again with a smaller most: only the rule changes (no
	// section, no batch named), and batch 1 is no longer followed, so
	// batch 2 fits again.
	if err := e.FollowBatch(id, 1, 1000); err != nil {
		t.Fatal(err)
	}
	sameAsWalk(t, "a rule's most changed", e, id, upto, byIndex)
	if nf := e.BatchesNotFollowed(); len(nf) != 1 || nf[0].Batch != 1 {
		t.Fatalf("after batch 1's most changed: %+v, want batch 1", nf)
	}
}

// RED-218, Red's test to keep: 4,096 batches of one pool, all followed
// by number. Red measured, on main 2adf6ca (4 vCPU), Follows of the last
// pool at 442 µs (0.1 µs before D427) and Status over every pool at
// 0.9 s (6 ms before). With the cache a follow check is a lookup: Follows
// stays within a few times a one-batch follow, and a check of every
// listed pool within twice the 32-batch case (loose bounds, so -race
// passes). Engine.Status, the pool-wide read Red timed, went with CO-10
// (D623); the per-pool walk it paid for is the follow check.
func TestBlue099ManyBatchFollowsAreALookup(t *testing.T) {
	if testing.Short() {
		t.Skip("signs 4,096 releases")
	}
	run := func(b int) (follows, status time.Duration) {
		p := testutil.OpenChainParams()
		p.PoolSize, p.MaxPools = 1, 8192
		per := uint64(4096 / b)
		x := testutil.ChainReleases(p, b, func(uint64) uint64 { return per })
		s := testutil.MustSeries(p)
		for _, r := range x {
			if _, err := s.AddRelease(r); err != nil {
				t.Fatal(err)
			}
		}
		id := s.ID()
		e := engine.New(engine.DefaultConfig())
		e.AddSeries(s)
		for k := 0; k < b; k++ {
			if err := e.FollowBatch(id, uint64(k), engine.MaxSections); err != nil {
				t.Fatal(err)
			}
		}
		keys := e.ListedPools()
		if len(keys) != 4096 {
			t.Fatalf("B=%d: listed %d, want 4,096", b, len(keys))
		}
		start := time.Now()
		for _, k := range keys {
			if !e.Follows(k) {
				t.Fatalf("listed pool %v is not followed", k)
			}
		}
		status = time.Since(start)
		last := engine.PoolKey{Series: id, Index: 4095}
		start = time.Now()
		for i := 0; i < 2000; i++ {
			if !e.Follows(last) {
				t.Fatal("the last pool is not followed")
			}
		}
		follows = time.Since(start) / 2000
		return follows, status
	}
	f1, _ := run(1)
	f32, s32 := run(32)
	f4096, s4096 := run(4096)
	t.Logf("Follows: B=1 %v, B=32 %v, B=4096 %v; checks x4096: B=32 %v, B=4096 %v", f1, f32, f4096, s32, s4096)
	if f4096 > 5*f1+2*time.Microsecond {
		t.Fatalf("Follows at 4,096 batches takes %v, a one-batch follow %v", f4096, f1)
	}
	if s4096 > 2*s32+5*time.Millisecond {
		t.Fatalf("checking 4,096 pools in 4,096 batches takes %v, in 32 batches %v", s4096, s32)
	}
}

// BLUE-099 (C45.2): a series with no batch versions (its batches follow
// from it, with an issuer) takes releases into the same series value, so
// the cache also compares the batches the selected value holds: a
// release taken moves what batch 1 resolves to with no switch.
func TestBlue099ReleaseIntoTheSameSeriesValue(t *testing.T) {
	s := testutil.MustSeries(testutil.IssuedParams(4, 1, 8))
	id := s.ID()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if _, ok := e.Versions(id); ok {
		t.Fatal("an implied series has batch versions")
	}
	if err := e.FollowBatch(id, 1, engine.MaxSections); err != nil {
		t.Fatal(err)
	}
	none := map[uint64]bool{}
	sameAsWalk(t, "before the release", e, id, 32, none)
	if e.FollowedCount() != 0 {
		t.Fatal("batch 1 is followed before its release")
	}
	if _, err := s.AddRelease(testutil.Release(s, 1)); err != nil {
		t.Fatal(err)
	}
	sameAsWalk(t, "batch 1 released", e, id, 32, none)
	if e.FollowedCount() != 4 {
		t.Fatalf("followed %d with batch 1 released, want its 4 pools", e.FollowedCount())
	}
	if _, err := s.AddRelease(testutil.Release(s, 2)); err != nil {
		t.Fatal(err)
	}
	sameAsWalk(t, "batch 2 released", e, id, 32, none)
}
