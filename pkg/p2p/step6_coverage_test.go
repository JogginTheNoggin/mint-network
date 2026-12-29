package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S6-26 (G16.2, D303): matching is by coverage, full or partial. A node
// that follows one pool of a credit series still reads the series' batch
// messages: it takes a release from a peer that follows the whole series,
// and a release it takes reaches that peer.
func TestAPoolFollowerTakesTheSeriesReleases(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 4, func(uint64) uint64 { return 1 })
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id := s.ID()
	whole := startNodeInfo(t, "whole", nodepolicy.SeriesInfo{Params: p, Releases: x[:2]}, nodepolicy.Follow{Series: &id}, nil)
	pool := startNodeInfo(t, "pool", nodepolicy.SeriesInfo{Params: p, Releases: x[:2]}, nodepolicy.Follow{Series: &id, Pools: []uint64{0}}, nil)
	pool.connect(whole)
	// Connected and verified both ways, so each push below goes to the
	// other as a push (CU-02, D536: connected alone is not verified).
	eventually(t, "the two connected and verified", func() bool { return verifiedPeers(whole) == 1 && verifiedPeers(pool) == 1 })

	// The whole-series follower takes batch 2 and passes it on.
	if _, err := whole.n.AddRelease(x[2]); err != nil {
		t.Fatal(err)
	}
	whole.h.Released(x[2], "")
	eventuallyFor(t, 10*time.Second, "the pool follower to take batch 2", func() bool { return batches(pool, id) == 3 })

	// And the other way: a release the pool follower takes reaches the
	// whole-series follower.
	if _, err := pool.n.AddRelease(x[3]); err != nil {
		t.Fatal(err)
	}
	pool.h.Released(x[3], "")
	eventuallyFor(t, 10*time.Second, "the whole-series follower to take batch 3", func() bool { return batches(whole, id) == 4 })
}

// verifiedPeers counts tn's peers verified for any of its scopes.
func verifiedPeers(tn *tnode) int {
	n := 0
	for _, p := range tn.h.Peers() {
		if len(p.Categories) > 0 {
			n++
		}
	}
	return n
}
