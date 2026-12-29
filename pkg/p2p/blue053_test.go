package p2p_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
)

// chainNode starts a node that follows the explicit series p whole, with
// the releases rs in its node.json.
func chainNode(t *testing.T, name string, p series.Params, rs []series.Release, edit func(*p2p.Config)) (*tnode, *series.Series) {
	t.Helper()
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id := s.ID()
	return startNodeInfo(t, name, nodepolicy.SeriesInfo{Params: p, Releases: rs}, nodepolicy.Follow{Series: &id}, edit), s
}

func batches(tn *tnode, id hash.Hash) uint64 {
	s, _ := tn.n.Engine().Series(id)
	return s.Batches()
}

// generous gives a node a tracker whose entry budget does not limit a
// test that sends releases faster than releasePace.
func generous(c *p2p.Config) {
	cfg := tracking.DefaultConfig()
	cfg.Budgets[tracking.KindEntry] = 1 << 20
	c.Tracker, _ = tracking.New(cfg, "")
}

// RED-153 (D236): a node that joins late takes a long explicit chain over
// one connection, though the sender's send queue is far smaller than the
// chain; a node that holds fewer releases ahead still takes as many as it
// holds, not one. (The pace is raised so the test is quick; the next test
// keeps it. Faster than the receiver takes them, a release dropped from
// its full inbox would wait for the next connect.) The pace is a host
// setting since D592, so the test runs in parallel.
func TestBlue053ExplicitChainCatchesUp(t *testing.T) {
	t.Parallel()
	const n = 3000
	fast := func(c *p2p.Config) { p2p.SetReleasesPace(c, 300) }
	p := testutil.OpenChainParams()
	rs := testutil.ChainReleases(p, n, func(k uint64) uint64 { return 1 + k%2 })
	a, s := chainNode(t, "a", p, rs, func(c *p2p.Config) { c.QueueSize = 256; fast(c) })
	b, _ := chainNode(t, "b", p, nil, func(c *p2p.Config) { generous(c); fast(c) })
	c, _ := chainNode(t, "c", p, nil, func(c *p2p.Config) { c.HeldReleases = 64; fast(c) })
	b.connect(a)
	eventuallyFor(t, 90*time.Second, "b to take the whole chain", func() bool { return batches(b, s.ID()) == n })
	if strings.Contains(a.log.String(), "send queue full") || strings.Contains(b.log.String(), "invalid item") {
		t.Fatalf("a:\n%s\nb:\n%s", a.log, b.log)
	}
	eventually(t, "b's running policy and node.json to keep the chain", func() bool {
		pol, err := nodepolicy.Load(filepath.Join(b.n.Dir(), nodepolicy.FileName))
		return err == nil && len(pol.Series[0].Releases) == n && len(b.n.Running().Series[0].Releases) == n
	})
	c.connect(a)
	eventuallyFor(t, 30*time.Second, "c to take what it held", func() bool { return batches(c, s.ID()) > 64 })
}

// RED-153 (D236): at the pace releases are sent, a chain longer than a
// burst reaches a peer with default budgets, and the sender is never over
// the peer's budget.
func TestBlue053ReleasesPacedWithinBudget(t *testing.T) {
	t.Parallel()
	const n = 50
	p := testutil.OpenChainParams()
	a, s := chainNode(t, "a", p, testutil.ChainReleases(p, n, func(uint64) uint64 { return 1 }), nil)
	b, _ := chainNode(t, "b", p, nil, nil)
	b.connect(a)
	eventuallyFor(t, 30*time.Second, "b to take the chain", func() bool { return batches(b, s.ID()) == n })
	for _, pr := range b.h.Peers() {
		if rep, ok := b.h.TrackerReport(pr.Addr); ok {
			for _, f := range rep.Flags {
				if f.Offence == tracking.OverBudget {
					t.Fatalf("a was over b's budget: %+v", rep)
				}
			}
		}
	}
}

// RED-152 (D236): a node that holds another version of a batch is passed
// the next batch built on the rival version on each connect, and counts no
// offence against the honest peer that passed it.
func TestBlue053RivalChainNoOffence(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 1 })
	y := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 2 }) // rival batch 0, then batch 1 on it
	a, s := chainNode(t, "a", p, x, nil)
	b, _ := chainNode(t, "b", p, y, nil)
	for i := 0; i < 3; i++ {
		b.connect(a)
		eventually(t, "b's releases to reach a", func() bool {
			return strings.Count(a.log.String(), "connected") > i
		})
		time.Sleep(300 * time.Millisecond)
		b.h.DropPeers()
	}
	if strings.Contains(a.log.String(), "invalid item") || batches(a, s.ID()) != 1 {
		t.Fatalf("a holds %d batches; log:\n%s", batches(a, s.ID()), a.log)
	}
	// Since step 4d-3b-1 (D266) the rival chain is held in a's batch
	// versions, beside the chain a runs.
	hd, ok := a.n.Engine().Versions(s.ID())
	if !ok {
		t.Fatal("no batch versions")
	}
	for _, r := range y {
		if !hd.Has(r.Batch.ID(s.Hash())) {
			t.Fatalf("rival batch %d not held; log:\n%s", r.Batch.Serial, a.log)
		}
	}
}
