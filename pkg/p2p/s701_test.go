package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S7-01 with Black's amendment (CREDIT-ROUND-55D, C13.2, C31): a node
// that follows only batch 1 of a series still weighs and fetches every
// pool of a rival version of batch 1, and selects the rival when it is
// heavier only through a pool the node does not follow. Following less
// never makes a heavier version unacceptable.
func TestS701ABatchFollowerSelectsARivalHeavierThroughAPoolItDoesNotFollow(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, 2)
	s := testutil.MustSeries(p)
	id := s.ID()
	a := startNodeInfo(t, "a", nodepolicy.SeriesInfo{Params: p, Releases: x}, nodepolicy.Follow{Series: &id, Batches: []uint64{1}},
		func(c *p2p.Config) { c.CheckEvery = 300 * time.Millisecond })
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	// a follows batch 1's pool only.
	if cov := a.h.Coverage(); len(cov) != 1 || cov[0].Pool != run.PoolID(x[1].Batch.StartPool) {
		t.Fatalf("a covers %v, want batch 1's pool", cov)
	}
	r := dialRawWith(t, a, []wire.Section{sec}, feats11)
	verified(t, a, r)
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: vs[1].Encode()})
	eventuallyFor(t, 20*time.Second, "a to hold both versions of batch 1", func() bool { return len(hd.VersionsOf(1)) == 2 })
	aid, bid := x[1].Batch.ID(h), vs[1].Batch.ID(h)
	if _, sel, _ := selectedAt(a, id, 1); sel != aid {
		t.Fatalf("a selects %s at batch 1, want A %s", sel.Short(), aid.Short())
	}
	// B's second pool: an index no pool of A's batch 1 has, so a follows
	// it in no version.
	k := vs[1].Batch.StartPool + 1
	if k <= x[1].Batch.EndPool {
		t.Fatalf("pool %d is one of A's", k)
	}
	_, pid, hist := rivalPoolHistory(t, p, []series.Release{x[0], vs[1]}, k, 6)
	root := poolentry.Root(h, pid)
	var srv peerServer
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.run(r, sec, weight.OfStrength(200).Bytes(), stop, func(m wire.Message, ea wire.ExtensionAsk, _ int) {
			answerFrom(r, sec, root, hist, m, ea)
		})
	}()
	defer func() { close(stop); <-done }()
	eventuallyFor(t, 30*time.Second, "a, following batch 1 only, to select B, heavier through a pool it does not follow", func() bool {
		_, sel, _ := selectedAt(a, id, 1)
		return sel == bid
	})
}

// S7-01, the later-batch half of Black's amendment: the weight that makes
// rival B of batch 1 heavier is only in a pool of batch 2 built on B, a
// batch the node does not follow. The node still weighs it and selects B
// at batch 1.
func TestS701ABatchFollowerSelectsARivalHeavierThroughALaterBatch(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, 2)
	s := testutil.MustSeries(p)
	id := s.ID()
	a := startNodeInfo(t, "a", nodepolicy.SeriesInfo{Params: p, Releases: x}, nodepolicy.Follow{Series: &id, Batches: []uint64{1}},
		func(c *p2p.Config) { c.CheckEvery = 300 * time.Millisecond })
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	// Batch 2 on B.
	ry := testutil.MustSeries(p)
	for _, rel := range []series.Release{x[0], vs[1]} {
		if _, err := ry.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	b2, err := ry.NextBatch(1, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	r2 := testutil.SignBatch(ry, b2, "issuer")
	if _, err := ry.AddRelease(r2); err != nil {
		t.Fatal(err)
	}
	r := dialRawWith(t, a, []wire.Section{sec}, feats11)
	verified(t, a, r)
	hd, _ := a.n.Engine().Versions(id)
	for _, rel := range []series.Release{vs[1], r2} {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: rel.Encode()})
	}
	eventuallyFor(t, 20*time.Second, "a to hold B and batch 2 on it", func() bool {
		return len(hd.VersionsOf(1)) == 2 && len(hd.VersionsOf(2)) == 1
	})
	aid, bid := x[1].Batch.ID(h), vs[1].Batch.ID(h)
	if _, sel, _ := selectedAt(a, id, 1); sel != aid {
		t.Fatalf("a selects %s at batch 1, want A %s", sel.Short(), aid.Short())
	}
	k := r2.Batch.StartPool
	_, pid, hist := rivalPoolHistory(t, p, []series.Release{x[0], vs[1], r2}, k, 6)
	root := poolentry.Root(h, pid)
	var srv peerServer
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.run(r, sec, weight.OfStrength(200).Bytes(), stop, func(m wire.Message, ea wire.ExtensionAsk, _ int) {
			answerFrom(r, sec, root, hist, m, ea)
		})
	}()
	defer func() { close(stop); <-done }()
	eventuallyFor(t, 30*time.Second, "a, following batch 1 only, to select B, heavier only through batch 2", func() bool {
		_, sel, _ := selectedAt(a, id, 1)
		return sel == bid
	})
}
