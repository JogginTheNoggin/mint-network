package nodepolicy_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S7-01 (G17.1): a follow names a batch as well as an issuer, a series,
// pools or credits. AddFollow merges a batch into the series' entry (and
// a whole series takes it in), RemoveFollow takes it off (or, from a whole
// series, puts its pools on Except), and every level round-trips. A pool
// or credit followed only through its batch is not taken off alone.
func TestS701FollowAtTheBatchLevel(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 2 })
	s := testutil.MustSeries(p)
	for _, r := range x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	id := s.ID()
	issuer := p.Issuer
	b1lo, b1hi := x[1].Batch.StartPool, x[1].Batch.EndPool
	if b1hi != b1lo+1 {
		t.Fatalf("batch 1 should have two pools, has %d..%d", b1lo, b1hi)
	}
	fresh := func() nodepolicy.Policy {
		pol := nodepolicy.Default()
		pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x}}
		return pol
	}
	only := func(pol nodepolicy.Policy) nodepolicy.Follow {
		t.Helper()
		if len(pol.Follow) != 1 {
			t.Fatalf("follow list %+v, want one entry", pol.Follow)
		}
		return pol.Follow[0]
	}

	// Each level adds and comes off again, leaving nothing.
	for name, f := range map[string]nodepolicy.Follow{
		"issuer": {Issuer: &issuer},
		"series": {Series: &id},
		"pool":   {Series: &id, Pools: []uint64{b1lo}},
		"batch":  {Series: &id, Batches: []uint64{1}},
		"credit": {Series: &id, Credits: []uint64{0}},
	} {
		pol := fresh()
		if err := pol.AddFollow(f); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := pol.Validate(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := pol.RemoveFollow(f); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(pol.Follow) != 0 {
			t.Fatalf("%s: left %+v", name, pol.Follow)
		}
	}

	// A batch is kept as a batch, merged with pools and credits, and
	// follows exactly its pools.
	pol := fresh()
	if err := pol.AddFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}); err != nil {
		t.Fatal(err)
	}
	if f := only(pol); !slices.Equal(f.Batches, []uint64{1}) || len(f.Pools) != 0 {
		t.Fatalf("follow %+v, want batch 1", f)
	}
	acc := []nodepolicy.Accepted{{Series: s}}
	for k := uint64(0); k < s.PoolCount(); k++ {
		if want := k >= b1lo && k <= b1hi; pol.FollowsPool(acc, id, k) != want {
			t.Fatalf("pool %d followed %v, want %v", k, !want, want)
		}
	}
	if err := pol.AddFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{2, 1}, Pools: []uint64{0}}); err != nil {
		t.Fatal(err)
	}
	if f := only(pol); !slices.Equal(f.Batches, []uint64{1, 2}) || !slices.Equal(f.Pools, []uint64{0}) {
		t.Fatalf("follow %+v, want batches 1 and 2 and pool 0", f)
	}
	// A pool or credit of a batch followed whole does not come off alone.
	for _, f := range []nodepolicy.Follow{{Series: &id, Pools: []uint64{b1lo}}, {Series: &id, Credits: []uint64{b1lo * p.PoolSize}}} {
		if err := pol.RemoveFollow(f); err == nil || !strings.Contains(err.Error(), "through batch 1") {
			t.Fatalf("removing %+v: %v", f, err)
		}
	}
	if err := pol.RemoveFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{2}}); err != nil {
		t.Fatal(err)
	}
	if f := only(pol); !slices.Equal(f.Batches, []uint64{1}) || !slices.Equal(f.Pools, []uint64{0}) {
		t.Fatalf("follow %+v, want batch 1 and pool 0", f)
	}
	// Removing a batch with nothing else named does not drop the series.
	if err := pol.RemoveFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}); err != nil {
		t.Fatal(err)
	}
	if f := only(pol); len(f.Batches) != 0 || !slices.Equal(f.Pools, []uint64{0}) {
		t.Fatalf("follow %+v, want pool 0 only", f)
	}

	// A whole series takes a batch in; a batch off a whole series puts its
	// pools on Except, and following the batch again takes them back.
	pol = fresh()
	if err := pol.AddFollow(nodepolicy.Follow{Series: &id}); err != nil {
		t.Fatal(err)
	}
	if err := pol.AddFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}); err != nil {
		t.Fatal(err)
	}
	if f := only(pol); len(f.Batches) != 0 || len(f.Except) != 0 || len(f.Pools) != 0 {
		t.Fatalf("follow %+v, want the whole series", f)
	}
	if err := pol.RemoveFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}); err != nil {
		t.Fatal(err)
	}
	if f := only(pol); len(f.Pools) != 0 || !slices.Equal(f.Except, []uint64{b1lo, b1hi}) {
		t.Fatalf("follow %+v, want batch 1's pools excepted", f)
	}
	for k := uint64(0); k < s.PoolCount(); k++ {
		if want := k < b1lo || k > b1hi; pol.FollowsPool(acc, id, k) != want {
			t.Fatalf("pool %d followed %v, want %v", k, !want, want)
		}
	}
	if err := pol.AddFollow(nodepolicy.Follow{Series: &id, Batches: []uint64{1}}); err != nil {
		t.Fatal(err)
	}
	if f := only(pol); len(f.Except) != 0 || len(f.Pools) != 0 || len(f.Batches) != 0 {
		t.Fatalf("follow %+v, want the whole series again", f)
	}
	for k := uint64(0); k < s.PoolCount(); k++ {
		if !pol.FollowsPool(acc, id, k) {
			t.Fatalf("pool %d not followed after batch 1 came back", k)
		}
	}

	// Checks: an issuer or except with a batch, a batch no series can have.
	pol = fresh()
	for _, f := range []nodepolicy.Follow{
		{Issuer: &issuer, Batches: []uint64{1}},
		{Series: &id, Batches: []uint64{1}, Except: []uint64{0}},
		{Series: &id, Batches: []uint64{math.MaxUint64}},
	} {
		if err := pol.AddFollow(f); err == nil {
			t.Fatalf("%+v taken", f)
		}
	}
}
