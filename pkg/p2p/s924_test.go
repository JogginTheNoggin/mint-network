package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S9-24 (D477; Black R76 D amendments 1 and 4): S9-22's case joins the
// whole-step test at every step 8 floor and ceiling, pool-wide path on
// and off. a follows batches 0 and 1 of an open chain by number, 2,047
// pools each (4,094, within the host's 4,096 sections). Its peer b holds
// the issuer's rival chain, batch 0 of 4,000 pools and batch 1 of 2,049,
// made heavier by a history in its batch 1's first pool. a connects:
// nothing is pushed to it by hand; it takes the rival chain from b,
// weighs the competing versions' pools, fetches the heavier history and
// selects the heavier version, though following it whole would pass the
// budget. a's follows
// stay within the host's sections (D427, D428) and its host keeps
// running.
func init() {
	step8Joins = append(step8Joins, step8Join{name: "S9-22/rival-release-past-the-follow-budget", run: rivalPastTheFollowBudget})
}

func rivalPastTheFollowBudget(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
	a, b, id, tip := rivalPastTheBudgetNodes(t, at)
	a.connect(b)
	eventuallyFor(t, 2*time.Minute, "a to select the heavier rival chain", func() bool {
		hd, ok := a.n.Engine().Versions(id)
		return ok && hd.Tip() == tip
	}, a, b)
	if got := a.n.Engine().FollowedCount(); got > engine.MaxSections {
		t.Fatalf("a follows %d pools after the switch, past the host's %d sections", got, engine.MaxSections)
	}
	if c := len(a.h.Coverage()); c == 0 || c > engine.MaxSections {
		t.Fatalf("a's host covers %d sections", c)
	}
}

// rivalPastTheBudgetNodes starts S9-22's nodes: b holding the heavier
// rival chain, and a following batches 0 and 1 of the chain it runs,
// not connected. It returns them, the series id and the rival chain's
// tip.
func rivalPastTheBudgetNodes(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy) (a, b *tnode, id, tip hash.Hash) {
	t.Helper()
	p := red217Params()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 2047 })
	rs := testutil.MustSeries(p)
	var y []series.Release
	for _, n := range []uint64{4000, 2049} {
		b, err := rs.NextBatch(n, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(rs, b, "issuer")
		if _, err := rs.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		y = append(y, r)
	}
	base := testutil.MustSeries(p)
	id = base.ID()
	h := base.Hash()
	info := nodepolicy.SeriesInfo{Params: p, Releases: x}
	edit := func(c *p2p.Config) {
		c.CheckEvery = 300 * time.Millisecond
	}

	polB := at(info, id, []uint64{1})
	b = startNodePolicy(t, "b", polB, engine.PoolKey{Series: id, Index: 1}, edit)
	hdB, ok := b.n.Engine().Versions(id)
	if !ok {
		t.Fatal("b holds no batch versions")
	}
	for i, r := range y {
		if _, err := hdB.AddRelease(r); err != nil {
			t.Fatalf("rival batch %d at b: %v", i, err)
		}
	}
	// b's rival chain is heavier by a history in its batch 1's first
	// pool, as a holder's claim and the entries on it would make it.
	tip = y[1].Batch.ID(h)
	_, hist := poolBranch(t, rs, y[1].Batch.StartPool, 0, "carol", 4)
	var local creditpool.Sender
	for i, l := range hist {
		for _, c := range l.ces {
			ce, err := credit.Decode(c)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := b.n.AddCreditEntry(id, ce, local); err != nil {
				t.Fatalf("rival credit entry %d at b: %v", i, err)
			}
		}
		pe, err := poolentry.Decode(l.pe)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := b.n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil {
			t.Fatalf("rival pool entry %d at b: %v", i, err)
		}
	}
	if hdB.Tip() != tip {
		t.Fatalf("b selects %v, not the rival chain's tip %v", hdB.Tip().Short(), tip.Short())
	}

	polA := at(info, id, []uint64{1})
	polA.Follow = []nodepolicy.Follow{{Series: &id, Batches: []uint64{0, 1}}}
	if err := polA.Validate(); err != nil {
		t.Fatal(err)
	}
	a = startNodePolicy(t, "a", polA, engine.PoolKey{Series: id, Index: 1}, edit)
	if got := a.n.Engine().FollowedCount(); got != 4094 {
		t.Fatalf("a follows %d pools before it hears of the rival, want 4,094", got)
	}
	return a, b, id, tip
}
