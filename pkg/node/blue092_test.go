package node_test

import (
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-205: a batch named in a follow rule before its release, then
// released with more pools than a follow list holds (2^22 here), is not
// followed pool by pool at start: the node opens at once, follows the
// rule's small batch, skips the big one with a warning, and says so in
// SkippedBatches (the follow view's "skipped").
func TestBlue092StartSkipsABatchTooBigToList(t *testing.T) {
	p := testutil.OpenChainParams()
	p.PoolSize, p.MaxPools = 1, series.NoLimit
	x := testutil.ChainReleases(p, 2, func(k uint64) uint64 {
		if k == 0 {
			return 2
		}
		return 1 << 22
	})
	s := testutil.MustSeries(p)
	id := s.ID()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id, Batches: []uint64{0, 1}})
	})
	start := time.Now()
	n := f.open()
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("open took %v (the batch was followed pool by pool)", d)
	}
	if got := n.Engine().FollowedCount(); got != 1+2 { // the fixture's own pool, and batch 0
		t.Fatalf("followed %d pools, want the fixture's 1 and batch 0's 2", got)
	}
	sk := n.SkippedBatches()
	if len(sk) != 1 || !strings.Contains(sk[0], "batch 1") || !strings.Contains(sk[0], "4194304 pools") {
		t.Fatalf("skipped %q, want batch 1 named with its size", sk)
	}
}
