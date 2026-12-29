package p2p_test

import (
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

func init() {
	step8Joins = append(step8Joins, step8Join{name: "followed-batch-after-a-switch", run: followedBatchAfterASwitch})
}

// The followed pool range after a switch (backlog, Black R56 D; D421),
// joined to the whole-step test: a node following only batch 1 of a
// series, A with one pool, follows that pool. A peer sends rival B of
// batch 1, with two pools, and a history in B's second pool that makes B
// heavier. Once the node selects B it follows both of B's pools, with no
// restart: the batch's pools are read from the selected version each
// time. Before, the pools were fixed at start from the running chain, so
// B's second pool was followed only from the next start.
func followedBatchAfterASwitch(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, 2)
	id := testutil.MustSeries(p).ID()
	pol := at(nodepolicy.SeriesInfo{Params: p, Releases: x}, id, []uint64{x[1].Batch.StartPool})
	pol.Follow = []nodepolicy.Follow{{Series: &id, Batches: []uint64{1}}}
	if err := pol.Validate(); err != nil {
		t.Fatal(err)
	}
	a := startNodePolicy(t, "a", pol, engine.PoolKey{Series: id, Index: 1}, func(c *p2p.Config) {
		c.CheckEvery = 300 * time.Millisecond
	})
	followed := func(ks ...uint64) []engine.PoolKey {
		var out []engine.PoolKey
		for _, k := range ks {
			out = append(out, engine.PoolKey{Series: id, Index: k})
		}
		return out
	}
	eng := a.n.Engine()
	if got := eng.FollowedPools(); !slices.Equal(got, followed(1)) {
		t.Fatalf("a follows %v before the switch, want batch 1's pool of A", got)
	}
	run, _ := eng.Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats11)
	verified(t, a, r)
	hd, _ := eng.Versions(id)
	// As a batch push (84).
	r.write(wire.AsBatch(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: vs[1].Encode()}))
	eventuallyFor(t, 20*time.Second, "a to hold both versions of batch 1", func() bool { return len(hd.VersionsOf(1)) == 2 })
	if got := eng.FollowedPools(); !slices.Equal(got, followed(1)) {
		t.Fatalf("a follows %v while it selects A, want batch 1's pool of A", got)
	}
	k := vs[1].Batch.StartPool + 1
	_, pid, hist := rivalPoolHistory(t, p, []series.Release{x[0], vs[1]}, k, 6)
	root := poolentry.Root(h, pid)
	var srv peerServer
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		srv.run(r, sec, weight.OfStrength(200).Bytes(), stop, func(m wire.Message, ea wire.ExtensionAsk, _ int) {
			answerFrom(r, sec, root, hist, m, ea)
		})
	}()
	defer func() { close(stop); <-done }()
	bid := vs[1].Batch.ID(h)
	eventuallyFor(t, 30*time.Second, "a to select B", func() bool {
		_, sel, _ := selectedAt(a, id, 1)
		return sel == bid
	})
	if got := eng.FollowedPools(); !slices.Equal(got, followed(1, 2)) {
		t.Fatalf("a follows %v after the switch to B, want both of B's pools", got)
	}
	if !eng.Follows(engine.PoolKey{Series: id, Index: k}) || eng.FollowedCount() != 2 {
		t.Fatalf("B's second pool not followed after the switch (count %d)", eng.FollowedCount())
	}
}
