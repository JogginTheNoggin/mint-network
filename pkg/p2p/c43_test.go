package p2p_test

import (
	"os"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C43 (Black, CREDIT-ROUND-72D; D408 to D410): a catch-up walk on the
// credit path that stops at the ask bound (maxAsked, 4,096) goes on until
// the history is placed, on every path, with the pool-wide path on and
// off until CO-06 folded them into one credit-path run (D605). The three paths also
// join the whole-step test (S8-21, step8Joins), at both its ends.

// lastPoolEntry returns the hash of the last pool entry in items.
func (cs *creditSeries) lastPoolEntry(t *testing.T, items []item) hash.Hash {
	t.Helper()
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].ty == wire.TypePoolEntry {
			pe, err := poolentry.Decode(items[i].body)
			if err != nil {
				t.Fatal(err)
			}
			return pe.Hash(cs.h)
		}
	}
	t.Fatal("no pool entry")
	return hash.Hash{}
}

// C43 test 1: an empty node takes a run of 100,000 bare pool entries
// (the size of ORANGE-018's pool-wide test) through the connect tips
// (S6-20, path 3). Long (about 8 minutes): it runs only when
// C43_BARE is set, which also sets the length, so a plain go test ./...
// stays under its 10-minute timeout. CI's "heavier history, large items
// and long runs" step sets C43_BARE=100000 with a 30-minute timeout.
// Skipped with -short and under the race detector.
func TestC43EmptyNodeTakesAHundredThousandBareRun(t *testing.T) {
	if testing.Short() || raceOn {
		t.Skip("long: run without -short and -race")
	}
	if os.Getenv("C43_BARE") == "" {
		t.Skip("long: set C43_BARE (100000 in CI's long-runs step)")
	}
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		bareRunTaken(t, envInt("C43_BARE", 100000), time.Duration(envInt("C43_WAIT_S", 1800))*time.Second, edit)
	})
}

// C43 test 2 (path 2): b holds a history of the pool, three pool
// entries each with a credit entry; a holds a heavier rival forking from
// the pool root about 10,000 pool entries back (C43_RIVAL), a bare run. b
// connects to a and selects the
// rival: the walk back from the pushed tip stops at the ask bound, and
// the regular check's chase steps back from b's tip to the pool root and
// pages the rival from there. Long: skipped with -short and under the
// race detector.
func TestC43HeavierRivalFromThePoolRootIsSelected(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceOn {
		t.Skip("long: run without -short and -race")
	}
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		rivalSelected(t, newCreditSeries(t, nil), envInt("C43_RIVAL", 10000), edit)
	})
}

// rivalSelected is C43 test 2 in series cs: b holds three pool entries,
// each with a credit entry (under the floor of 4 pending credit entries
// of one credit, so the whole-step test's floor end holds them); a holds
// a heavier rival of n bare pool entries from the pool root. b connects
// to a and selects the rival.
func rivalSelected(t *testing.T, cs *creditSeries, n int, edit func(*p2p.Config)) {
	t.Helper()
	with := func(more func(*p2p.Config)) func(*p2p.Config) {
		return func(c *p2p.Config) {
			c.QueueLimit = 1 << 15
			generous(c)
			if more != nil {
				more(c)
			}
			if edit != nil {
				edit(c)
			}
		}
	}
	a := cs.node(t, "a", with(nil))
	b := cs.node(t, "b", with(func(c *p2p.Config) { c.CheckEvery = time.Second }))
	// b's history carries a credit entry on each pool entry, so it shares
	// no pool entry with a's bare run.
	heavy, heavier := cs.chain(t, cs.first, "", n, false, 0)
	light, lighter := cs.chain(t, cs.first, "alice", 3, true, 1)
	cs.feed(t, a, heavy, heavier)
	cs.feed(t, b, light, lighter)
	if cs.selected(b) != lighter {
		t.Fatal("b does not hold its own history")
	}
	b.connect(a)
	eventuallyFor(t, 15*time.Minute, "b to select a's heavier rival", func() bool { return cs.selected(b) == heavier })
}

// shortPaceWindow gives the C43 walking node d a 10-second request pace
// window in place of the default minute (RequestPace stays at its
// default). The pace is a delay, never a loss: a walk that fills the
// window yields and goes on once the window has room, and a full window
// empties only after one whole window, so about a third of the runs
// waited a minute (Black, CREDIT-ROUND-74D on ORANGE-087 P2). C43's
// pushed-tip walk is not about the pace, so this keeps that minute out
// of its runs (D425); the pace itself is tested on its own
// (TestLongChaseIsPaced and the round 9 and round 10 pace tests).
func shortPaceWindow(c *p2p.Config) {
	c.RequestPaceWindow = 10 * time.Second
}

// pushedTipTaken is C43's path 1: d and b connect while both hold
// nothing, so d gets no connect tips (S6-20); then b connects to a, which
// holds a run of n bare pool entries, and takes it. What reaches d is
// pushed: the entries b was sent as asked, which b passes on as new
// (ORANGE-072 P4), newest first, each waiting on the one before, and
// then one more pool entry pushed to a and passed on by b. d holds
// nothing of the pool, so each starts a walk back with b, held to the
// ask bound. d takes the whole run.
func pushedTipTaken(t *testing.T, cs *creditSeries, n int, wait time.Duration, edit func(*p2p.Config)) {
	t.Helper()
	with := func(c *p2p.Config) {
		c.CheckEvery = time.Second
		if edit != nil {
			edit(c)
		}
	}
	all, tip := cs.chain(t, cs.first, "", n+1, false, 0)
	run, last := all[:n], all[n:]
	a := cs.node(t, "a", func(c *p2p.Config) { c.QueueLimit = 1 << 15; generous(c); with(c) })
	cs.feed(t, a, run, cs.lastPoolEntry(t, run))
	b := cs.node(t, "b", with)
	d := cs.node(t, "d", func(c *p2p.Config) { shortPaceWindow(c); with(c) })
	d.connect(b)
	linked(t, cs, [2]*tnode{d, b})
	b.connect(a)
	eventuallyFor(t, wait, "b to take a's run", func() bool { return cs.selected(b) == cs.lastPoolEntry(t, run) })
	r := dialRawWith(t, a, []wire.Section{cs.sec}, feats9)
	verified(t, a, r)
	for _, it := range last {
		r.write(wire.Message{Header: wire.Header{Type: it.ty, Section: cs.sec}, Body: it.body})
	}
	eventuallyFor(t, wait, "d to take the run behind the pushed tip", func() bool {
		r.readUntil(time.Now().Add(time.Millisecond))
		return cs.selected(d) == tip
	})
	eventuallyFor(t, 30*time.Second, "d to drop the pool from its unplaced pools once placed", func() bool {
		kept, _, _, _, _ := p2p.UnplacedCounts(d.h)
		return kept == 0
	})
}

// C43 test 3 (path 1), short form: a pushed tip of a pool d holds nothing
// of, 300 entries ahead, is taken, and the pool d noted while its walk
// waited is dropped once the tip is placed.
func TestC43PushedTipOfAnUnheldPoolIsTaken(t *testing.T) {
	t.Parallel()
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		pushedTipTaken(t, newCreditSeries(t, nil), 300, 2*time.Minute, edit)
	})
}

// C43 test 3 (path 1), past the ask bound: 4,200 entries ahead
// (C43_PUSHED). Long: skipped with -short and under the race detector.
func TestC43PushedTipPastTheAskBoundIsTaken(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceOn {
		t.Skip("long: run without -short and -race")
	}
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		pushedTipTaken(t, newCreditSeries(t, nil), envInt("C43_PUSHED", 4200), 10*time.Minute, edit)
	})
}

// C43, shown lighter: a raw peer pushes a pool entry whose pool entry
// before it d does not hold, so d notes the pool; d's regular check asks
// the peer its weight of the pool, the peer answers it holds none, and
// with no other peer to weigh with, d drops the pool. Nothing is kept for
// a pool no peer states heavier.
func TestC43PoolShownLighterIsDropped(t *testing.T) {
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		cs := newCreditSeries(t, nil)
		d := cs.node(t, "d", func(c *p2p.Config) {
			c.CheckEvery = 200 * time.Millisecond
			if edit != nil {
				edit(c)
			}
		})
		items, _ := cs.chain(t, cs.first, "", 2, false, 0)
		r := dialRawWith(t, d, []wire.Section{cs.sec}, feats11)
		verified(t, d, r)
		r.write(wire.Message{Header: wire.Header{Type: items[1].ty, Section: cs.sec}, Body: items[1].body})
		eventually(t, "d to note the pool", func() bool {
			r.readUntil(time.Now().Add(time.Millisecond))
			_, noted, _, _, _ := p2p.UnplacedCounts(d.h)
			return noted > 0
		})
		until := time.Now().Add(10 * time.Second)
		for time.Now().Before(until) {
			m, _, err := r.readUntil(until)
			if err != nil || m.Type != wire.TypeWeightAsk {
				continue
			}
			a, err := wire.DecodeWeightAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			rep := wire.WeightReply{Status: wire.WeightNotHeld, Pool: a.Pool}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
			break
		}
		eventually(t, "d to drop the pool shown lighter", func() bool {
			r.readUntil(time.Now().Add(time.Millisecond))
			kept, _, _, _, lighter := p2p.UnplacedCounts(d.h)
			return kept == 0 && lighter > 0
		})
	})
}

// c43Join is the run past the ask bound each path takes in the whole-step
// test: 4,200 pool entries (C43_JOIN), above maxAsked (4,096).
func c43Join() int { return envInt("C43_JOIN", 4200) }

// C43's three paths join the whole-step test (S8-21): each runs with
// every bounded step 8 setting at its floor and at its ceiling, on
// each kind of series (creditKinds: batch
// versions, and an implied series, C46.2). Skipped with -short, as they
// feed 4,200 pool entries.
func init() {
	join := func(kind creditKind, name string, f func(t *testing.T, cs *creditSeries, edit func(*p2p.Config))) step8Join {
		return step8Join{name: name + kind.suffix, run: func(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
			if testing.Short() {
				t.Skip("feeds 4,200 pool entries: run without -short")
			}
			cs := kind.series(t, 2)
			cs.at = at
			var edit func(*p2p.Config)
			f(t, cs, edit)
		}}
	}
	for _, kind := range creditKinds {
		step8Joins = append(step8Joins,
			join(kind, "C43/connect-tips-unheld-pool", func(t *testing.T, cs *creditSeries, edit func(*p2p.Config)) {
				bareRunTakenIn(t, cs, c43Join(), 5*time.Minute, edit)
			}),
			join(kind, "C43/pushed-tip-unheld-pool", func(t *testing.T, cs *creditSeries, edit func(*p2p.Config)) {
				pushedTipTaken(t, cs, c43Join(), 5*time.Minute, edit)
			}),
			join(kind, "C43/rival-from-pool-root", func(t *testing.T, cs *creditSeries, edit func(*p2p.Config)) {
				rivalSelected(t, cs, c43Join(), edit)
			}),
		)
	}
}
