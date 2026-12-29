package engine_test

import (
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// D421: a batch followed by number is its pools in the selected version,
// read each time: every read of what the node follows names them, a
// batch with more pools than the rule's most is not followed, a batch
// not released yet is followed once it is, and the pool-wide path keeps
// state only for the pools of the series it was opened with.
func TestFollowBatchReadsTheBatchsPools(t *testing.T) {
	p := testutil.OpenChainParams()
	rs := testutil.ChainReleases(p, 4, func(k uint64) uint64 { return 1 + k%2 })
	s := testutil.MustSeries(p)
	for _, r := range rs[:3] {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	id := s.ID()
	e := engine.New(engine.DefaultConfig())
	if err := e.FollowBatch(id, 1, 2); err == nil {
		t.Fatal("a batch of an unknown series followed")
	}
	e.AddSeries(s)
	if err := e.FollowBatch(id, 1, 0); err == nil {
		t.Fatal("most 0 taken")
	}
	// Batch 1 holds pools 1 and 2, batch 2 pool 3; batch 3 (pools 4 and
	// 5) is not released yet.
	for _, f := range []struct{ b, most uint64 }{{1, 2}, {2, 1}, {3, 2}} {
		if err := e.FollowBatch(id, f.b, f.most); err != nil {
			t.Fatal(err)
		}
	}
	want := []engine.PoolKey{{Series: id, Index: 1}, {Series: id, Index: 2}, {Series: id, Index: 3}}
	check := func(want []engine.PoolKey) {
		t.Helper()
		if got := e.FollowedPools(); !slices.Equal(got, want) {
			t.Fatalf("FollowedPools %v, want %v", got, want)
		}
		if got := e.ListedPools(); !slices.Equal(got, want) {
			t.Fatalf("ListedPools %v, want %v", got, want)
		}
		if n := e.FollowedCount(); n != uint64(len(want)) {
			t.Fatalf("FollowedCount %d, want %d", n, len(want))
		}
		var each []engine.PoolKey
		e.EachFollowedPoolOf(id, func(k engine.PoolKey) { each = append(each, k) })
		slices.SortFunc(each, func(a, b engine.PoolKey) int { return int(a.Index) - int(b.Index) })
		if !slices.Equal(each, want) {
			t.Fatalf("EachFollowedPoolOf %v, want %v", each, want)
		}
		for k := uint64(0); k < 7; k++ {
			if got := e.Follows(engine.PoolKey{Series: id, Index: k}); got != slices.Contains(want, engine.PoolKey{Series: id, Index: k}) {
				t.Fatalf("Follows pool %d: %v", k, got)
			}
		}
		if got := e.FollowedSeries(); len(got) != 1 || got[0] != id {
			t.Fatalf("FollowedSeries %v", got)
		}
	}
	check(want)
	// Batch 3 released: followed now, with no new rule.
	if _, err := s.AddRelease(rs[3]); err != nil {
		t.Fatal(err)
	}
	hd, ok := e.Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	if _, err := hd.AddRelease(rs[3]); err != nil {
		t.Fatal(err)
	}
	check(append(want, engine.PoolKey{Series: id, Index: 4}, engine.PoolKey{Series: id, Index: 5}))
	// A rule whose most is below the batch's pools follows none of it.
	e2 := engine.New(engine.DefaultConfig())
	e2.AddSeries(s)
	if err := e2.FollowBatch(id, 1, 1); err != nil {
		t.Fatal(err)
	}
	if got := e2.FollowedPools(); len(got) != 0 {
		t.Fatalf("a batch of 2 pools followed with most 1: %v", got)
	}
}
