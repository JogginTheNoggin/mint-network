package nodepolicy_test

import (
	"errors"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// bigBatch returns a policy listing a series of pool size 1 and no batch
// size limit whose batch 0 holds 2 pools and batch 1 holds n, the
// series, and its id (RED-205).
func bigBatch(t *testing.T, n uint64) (nodepolicy.Policy, *series.Series, hash.Hash) {
	t.Helper()
	p := testutil.OpenChainParams()
	p.PoolSize, p.MaxPools = 1, series.NoLimit
	x := testutil.ChainReleases(p, 2, func(k uint64) uint64 {
		if k == 0 {
			return 2
		}
		return n
	})
	s := testutil.MustSeries(p)
	for _, r := range x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x}}
	return pol, s, s.ID()
}

// quick fails t if f takes over a second or grows the heap by more than
// 32 MiB: a batch is never listed pool by pool (RED-205).
func quick(t *testing.T, name string, f func()) {
	t.Helper()
	runtime.GC()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	done := make(chan struct{})
	go func() { f(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: still running after 5s (a batch listed pool by pool)", name)
	}
	runtime.ReadMemStats(&b)
	if grew := int64(b.HeapAlloc) - int64(a.HeapAlloc); grew > 32<<20 {
		t.Fatalf("%s: heap grew %d MiB", name, grew>>20)
	}
}

// RED-205: from a series followed whole, a batch larger than a follow
// list holds is refused at once, with the reason, for a batch of 2^23
// pools and for one ending at the last pool id; a small batch still
// goes onto Except. A whole series less a pool, joined with a big batch
// (poon follow -batch), takes the batch's pools off Except by range.
func TestBlue092BigBatchFollowIsCountedNotListed(t *testing.T) {
	for _, n := range []uint64{1 << 23, math.MaxUint64 - 1} {
		pol, s, id := bigBatch(t, n)
		if _, cnt, ok := nodepolicy.BatchSpan(s, 1); !ok || cnt != n {
			t.Fatalf("batch 1 span %d %v, want %d", cnt, ok, n)
		}
		if err := pol.AddFollow(nodepolicy.Follow{Series: &id}); err != nil {
			t.Fatal(err)
		}
		var err error
		quick(t, "RemoveFollow", func() { err = pol.RemoveFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}) })
		if !errors.Is(err, nodepolicy.ErrInvalid) || !strings.Contains(err.Error(), "at most 4096") {
			t.Fatalf("n=%d: RemoveFollow of a big batch: %v, want a refusal naming the limit", n, err)
		}
		if f := pol.Follow; len(f) != 1 || len(f[0].Except) != 0 {
			t.Fatalf("n=%d: refused removal changed the follow list: %+v", n, f)
		}
		// Batch 0 (2 pools) still goes onto Except.
		if err := pol.RemoveFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{0}}); err != nil {
			t.Fatal(err)
		}
		if f := pol.Follow[0]; len(f.Except) != 2 {
			t.Fatalf("n=%d: except %v, want batch 0's 2 pools", n, f.Except)
		}
		// Except pool 0 and 3 (3 is in batch 1); following batch 1 puts
		// pool 3 back by range, and pool 0 stays off.
		pol2, _, _ := bigBatch(t, n)
		if err := pol2.AddFollow(nodepolicy.Follow{Series: &id}); err != nil {
			t.Fatal(err)
		}
		if err := pol2.RemoveFollow(nodepolicy.Follow{Series: &id, Pools: []uint64{0, 3}}); err != nil {
			t.Fatal(err)
		}
		quick(t, "AddFollow", func() { err = pol2.AddFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}) })
		if err != nil {
			t.Fatal(err)
		}
		if f := pol2.Follow; len(f) != 1 || len(f[0].Except) != 1 || f[0].Except[0] != 0 {
			t.Fatalf("n=%d: joined follow %+v, want whole series except pool 0", n, f)
		}
		// A batch follow alone over the limit is refused by count, at once.
		pol3, _, _ := bigBatch(t, n)
		quick(t, "AddFollow batch", func() { err = pol3.AddFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}) })
		if !errors.Is(err, nodepolicy.ErrInvalid) {
			t.Fatalf("n=%d: following a batch of %d pools: %v, want refused", n, n, err)
		}
	}
}

// RED-205: an import (Merge) naming a big batch is answered at once,
// for 2^23 pools and to the last pool id: the plan counts batches from
// their ranges, never pool by pool.
func TestBlue092ImportOfABigBatchIsQuick(t *testing.T) {
	for _, n := range []uint64{1 << 23, math.MaxUint64 - 1} {
		local, _, id := bigBatch(t, n)
		file := local
		file.Follow = []nodepolicy.Follow{{Series: &id, Batches: []uint64{1}}}
		var err error
		quick(t, "Merge", func() { _, _, err = nodepolicy.Merge(local, file, nodepolicy.MergeOptions{}) })
		if err == nil {
			t.Fatalf("n=%d: import following a batch of %d pools was taken", n, n)
		}
		// Batch 0 and a pool of batch 1 import, counted by range.
		file.Follow = []nodepolicy.Follow{{Series: &id, Batches: []uint64{0}, Pools: []uint64{1, 7}}}
		var plan nodepolicy.Plan
		quick(t, "Merge small", func() { _, plan, err = nodepolicy.Merge(local, file, nodepolicy.MergeOptions{}) })
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Follows) != 1 {
			t.Fatalf("n=%d: plan follows %+v, want the series", n, plan.Follows)
		}
		for _, c := range plan.Follows {
			if c.Followed != 3 {
				t.Fatalf("n=%d: plan counts %d pools, want 3 (batch 0's 2 and pool 7)", n, c.Followed)
			}
		}
	}
}
