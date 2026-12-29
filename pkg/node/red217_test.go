package node_test

import (
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-217 (D427): a node whose follow rule names batches that, as
// released, hold more pools together than the follow list still holds
// starts, follows the batches in the order named while they fit, and
// names the one past the budget in SkippedBatches (the follow view's
// "skipped") with the room that was left for it.
func TestRED217StartNamesTheBatchPastTheBudget(t *testing.T) {
	p := testutil.OpenChainParams()
	p.PoolSize, p.MaxPools = 1, 8192
	x := testutil.ChainReleases(p, 2, func(k uint64) uint64 { return []uint64{4000, 2049}[k] })
	id := testutil.MustSeries(p).ID()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id, Batches: []uint64{0, 1}})
	})
	n := f.open()
	defer n.Close()
	if got := n.Engine().FollowedCount(); got != 1+4000 { // the fixture's own pool, and batch 0
		t.Fatalf("followed %d pools, want the fixture's 1 and batch 0's 4,000", got)
	}
	// 4,096 less the fixture's pool and batch 0.
	sk := n.SkippedBatches()
	if len(sk) != 1 || !strings.Contains(sk[0], "batch 1") || !strings.Contains(sk[0], "2049 pools") || !strings.Contains(sk[0], "at most 95 more") {
		t.Fatalf("skipped %q, want batch 1 named with its size and the 95 left", sk)
	}
}
