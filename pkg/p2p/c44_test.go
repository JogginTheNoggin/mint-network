package p2p_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C44 (Black, CREDIT-ROUND-73D; D417, D418): catch-up of every followed
// pool of the held versions never waits on a reconnect or a new push. The
// regular check sweeps the followed pools, held or not, so a pool past
// the tips sent on connect (maxTips) or not noted at maxUnplaced is still
// found heavier and fetched. Each test runs with the pool-wide path on
// and off, and joins the whole-step test (step8Joins).

// newCreditSeriesN is newCreditSeries with n batches of one pool each;
// the pool items are built on batch 1's pool, and inBatch gives the
// others.
func newCreditSeriesN(t *testing.T, n int) *creditSeries {
	t.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, n, func(uint64) uint64 { return 1 })
	run, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range x {
		if _, err := run.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	cs := &creditSeries{p: p, x: x, run: run, id: run.ID(), h: run.Hash(), sec: wire.SeriesSection(p.Issuer, run.ID())}
	cs.keys = testutil.NewKeys(run)
	return cs.inBatch(1)
}

// inBatch returns cs with its pool items built on batch i's pool. The
// batch is read from the running series, so an implied series (no
// releases, C46) works as an explicit one does.
func (cs *creditSeries) inBatch(i int) *creditSeries {
	c := *cs
	b, ok := c.run.Batch(uint64(i))
	if !ok {
		panic(fmt.Sprintf("no batch %d", i))
	}
	c.k = b.StartPool
	c.pid = c.run.PoolID(c.k)
	c.batch, _ = c.run.BatchID(uint64(i))
	c.first, _ = c.run.PoolRange(c.k)
	return &c
}

// everyPoolTaken has a hold a bare run of runs[i] pool entries in the
// pool of batch i+1 of cs (n = len(runs)+1 batches), then a fresh node d
// connect to a once and take every pool's history, with nothing pushed
// after the connect and no reconnect. d's regular check runs each 200 ms.
func everyPoolTaken(t *testing.T, cs *creditSeries, runs []int, wait time.Duration, edit func(*p2p.Config)) *tnode {
	t.Helper()
	with := func(c *p2p.Config) {
		if edit != nil {
			edit(c)
		}
	}
	a := cs.node(t, "a", func(c *p2p.Config) { c.QueueLimit = 1 << 15; generous(c); with(c) })
	tips := make([]hash.Hash, len(runs))
	pools := make([]*creditSeries, len(runs))
	for i, n := range runs {
		pools[i] = cs.inBatch(i + 1)
		var run []item
		run, tips[i] = pools[i].chain(t, pools[i].first, "", n, false, 0)
		pools[i].feed(t, a, run, tips[i])
	}
	d := cs.node(t, "d", func(c *p2p.Config) { c.CheckEvery = 200 * time.Millisecond; with(c) })
	d.connect(a)
	for i := range runs {
		eventuallyFor(t, wait, fmt.Sprintf("d to take pool %d's history", i), func() bool { return pools[i].selected(d) == tips[i] })
	}
	return d
}

// C44 test 1 (path 1): a holds a history in each of 4 pools and sends only
// 2 tips on connect (maxTips lowered to 2). A fresh node connected once,
// with no new pushes, takes all 4 pools' histories: the 2 pools whose
// tips it never got come up in the regular check's sweep.
func TestC44EveryPoolPastTheConnectTipsIsTaken(t *testing.T) {
	t.Parallel()
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		everyPoolTaken(t, newCreditSeriesN(t, 5), []int{6, 6, 6, 6}, time.Minute, withTipsMax(edit, 2))
	})
}

// withTipsMax is edit with the host's maxTips lowered to n (D592).
func withTipsMax(edit func(*p2p.Config), n int) func(*p2p.Config) {
	return func(c *p2p.Config) {
		p2p.SetTipsMax(c, n)
		if edit != nil {
			edit(c)
		}
	}
}

// C44 test 2 (path 2): a holds a run of 4,200 bare pool entries (past the
// ask bound) in each of 2 pools; d keeps only 1 unplaced pool
// (maxUnplaced lowered to 1). d connects once and gets both tips; each
// walk back stops at the ask bound, one pool is noted and the other is
// turned away at the bound. d still takes both, with no new push.
// Skipped with -short: it feeds 8,400 pool entries.
func TestC44PoolTurnedAwayAtMaxUnplacedIsTaken(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("feeds 8,400 pool entries: run without -short")
	}
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		turnedAwayTaken(t, newCreditSeriesN(t, 3), edit)
	})
}

// turnedAwayTaken is C44 test 2 in series cs (3 batches).
func turnedAwayTaken(t *testing.T, cs *creditSeries, edit func(*p2p.Config)) {
	t.Helper()
	n := envInt("C44_RUN", 4200)
	// d's sweep, each 200 ms, weighs both pools as soon as it knows them
	// and pages them from the root, which can take both before either
	// walk reaches the ask bound: more so since it asks only what has
	// room (D446), and on an implied series (C46.2), which needs no
	// release before its pools are known. The first check waits a
	// second, past the walks; the pool turned away is still taken only
	// by the sweep. The walks fill the ask window, so the window is 10
	// seconds, not a minute (shortPaceWindow, as C43's pushed-tip walk
	// has, D425): the pace delays the paging, and this test is not about
	// the pace.
	e := edit
	edit = func(c *p2p.Config) {
		c.CheckEvery = time.Second
		p2p.SetUnplacedMax(c, 1)
		shortPaceWindow(c)
		if e != nil {
			e(c)
		}
	}
	wait := 5 * time.Minute
	if cs.x == nil && cs.run.PoolCount() > 64 {
		// An implied series' sweep walks all its pools at the ask pace
		// before it comes back to the pool turned away: on the testnet's
		// 1,024 pools about 1 to 2 minutes alone, more under a loaded run
		// (D446). The tests run it on the small copy's 32 (D474).
		wait = 10 * time.Minute
	}
	d := everyPoolTaken(t, cs, []int{n, n}, wait, edit)
	if _, _, full, _, _ := p2p.UnplacedCounts(d.h); full == 0 {
		t.Fatal("no pool was turned away at maxUnplaced: the test no longer reaches the bound")
	}
}

// C44's two paths join the whole-step test (S8-21), at both ends, on
// each kind of series (creditKinds:
// batch versions, and an implied series, C46.2). The second is skipped
// with -short.
func init() {
	at := func(kind creditKind, f func(t *testing.T, cs *creditSeries, edit func(*p2p.Config)), batches int, short, swept bool) func(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
		return func(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
			if !short && testing.Short() {
				t.Skip("feeds 8,400 pool entries: run without -short")
			}
			cs := kind.series(t, batches)
			if swept {
				cs = kind.sweptSeries(t, batches)
			}
			cs.at = at
			var edit func(*p2p.Config)
			f(t, cs, edit)
		}
	}
	for _, kind := range creditKinds {
		step8Joins = append(step8Joins,
			step8Join{name: "C44/past-the-connect-tips" + kind.suffix, run: at(kind, func(t *testing.T, cs *creditSeries, edit func(*p2p.Config)) {
				everyPoolTaken(t, cs, []int{6, 6, 6, 6}, time.Minute, withTipsMax(edit, 2))
			}, 5, true, false)},
			step8Join{name: "C44/turned-away-at-max-unplaced" + kind.suffix, run: at(kind, turnedAwayTaken, 3, false, true)},
		)
	}
}
