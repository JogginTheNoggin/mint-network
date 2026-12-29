package creditpool

import (
	"encoding/binary"
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// ORANGE-085 (step 7 end): what the S7-04 pending bounds cost at their
// floors and ceilings. The pending sets are filled directly, through
// holdPending, with empty credit entries that each name a previous entry
// not pending, so every one is a leaf an eviction may look at: the most
// an eviction or an age sweep has to walk for a set of that size.

// o85Series returns a version's pools over pools pools of 32 credits,
// with cfg.
func o85Series(tb testing.TB, pools uint64, cfg Config) *Series {
	tb.Helper()
	p := testutil.ExplicitParams(1, pools, 32)
	rs := testutil.ChainReleases(p, 1, func(uint64) uint64 { return pools })
	s := testutil.MustSeries(p)
	for _, r := range rs {
		if _, err := s.AddRelease(r); err != nil {
			tb.Fatal(err)
		}
	}
	return New(s, cfg, func(uint64) bool { return true })
}

// o85Fill keeps n pending entries in pool k, spread over credits credits
// of the pool, all kept at at.
func o85Fill(tb testing.TB, c *Series, k uint64, n, credits int, at time.Time) *pool {
	tb.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.pool(k)
	if err != nil {
		tb.Fatal(err)
	}
	first := k * c.s.PoolSize()
	for i := 0; i < n; i++ {
		e := &credit.Entry{Pool: c.s.PoolID(k), Serial: first + uint64(i%credits)}
		binary.BigEndian.PutUint64(e.Previous[:], k)
		binary.BigEndian.PutUint64(e.Previous[8:], uint64(i))
		e.Previous[31] = 0xA5
		var m hash.Hash
		binary.BigEndian.PutUint64(m[:], k)
		binary.BigEndian.PutUint64(m[8:], uint64(i))
		m[31] = 0x5A
		c.holdPending(p, m, e, at)
	}
	return p
}

// BenchmarkO85AgeSweep: one tick of the node's age timer (RED-206,
// PruneAged) over pools pools of n pending entries each, none past its
// age: what the timer holds the series' lock for each minute, per held
// batch version.
func BenchmarkO85AgeSweep(b *testing.B) {
	now := time.Unix(1_800_000_000, 0)
	for _, c := range []struct{ pools, n int }{{32, 256}, {1024, 64}, {1024, 2048}} {
		cs := o85Series(b, uint64(c.pools), Config{Now: func() time.Time { return now }, MaxPending: 1 << 20, PendingPerCredit: 4096})
		for k := 0; k < c.pools; k++ {
			o85Fill(b, cs, uint64(k), c.n, 32, now)
		}
		b.Run(fmt.Sprintf("pools=%d/pending=%d", c.pools, c.n), func(b *testing.B) {
			for b.Loop() {
				if pr := cs.PruneAged(); pr.Pending != 0 {
					b.Fatal("let go entries not past their age")
				}
			}
		})
		// A Prune with no pool changed since the last one (ORANGE-064's
		// quiet pools) walks the same pending sets for their ages.
		cs.Prune()
		b.Run(fmt.Sprintf("pools=%d/pending=%d/quiet-prune", c.pools, c.n), func(b *testing.B) {
			for b.Loop() {
				cs.Prune()
			}
		})
	}
}

// BenchmarkO85Evict: what choosing the entry to let go costs one arrival
// (makeRoom, RED-163) when its credit holds per pending entries (the
// credit.pending_per_credit floor, default and ceiling), and when the
// pool holds max entries over 32 credits evenly (the credit.max_pending
// floor, default and ceiling divided over the pool's credits).
func BenchmarkO85Evict(b *testing.B) {
	now := time.Unix(1_800_000_000, 0)
	for _, per := range []int{4, 64, 4096} {
		cs := o85Series(b, 1, Config{Now: func() time.Time { return now }, PendingPerCredit: per, MaxPending: 1 << 20})
		p := o85Fill(b, cs, 0, per, 1, now)
		e := &credit.Entry{Pool: cs.s.PoolID(0), Serial: 0, Txs: nil}
		e.Previous[0] = 0xEE
		b.Run(fmt.Sprintf("per_credit=%d", per), func(b *testing.B) {
			for b.Loop() {
				if v, keep := cs.makeRoom(p, e); keep || v != nil {
					b.Fatal("an empty entry put out an empty one")
				}
			}
		})
	}
	for _, max := range []int{64, 4096, 1 << 17} {
		cs := o85Series(b, 1, Config{Now: func() time.Time { return now }, PendingPerCredit: 4096, MaxPending: max})
		p := o85Fill(b, cs, 0, max, 32, now)
		e := &credit.Entry{Pool: cs.s.PoolID(0), Serial: 0}
		e.Previous[0] = 0xEE
		b.Run(fmt.Sprintf("max_pending=%d", max), func(b *testing.B) {
			for b.Loop() {
				cs.makeRoom(p, e)
			}
		})
	}
}

// TestO85AgeSweepStillLetsGo: the age sweep lets go every leaf past its
// age, in a pool whose entries arrived at different times, and none
// younger, through PruneAged and through Prune (the prototype's oldest
// bound must never hide an aged entry).
func TestO85AgeSweepStillLetsGo(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	age := 10 * time.Minute
	cs := o85Series(t, 2, Config{Now: func() time.Time { return now }, PendingAge: age, MaxPending: 1 << 20, PendingPerCredit: 4096})
	o85Fill(t, cs, 0, 50, 32, now)
	o85Fill(t, cs, 1, 50, 32, now.Add(-time.Hour)) // logged long ago (C35.3)
	if pr := cs.PruneAged(); pr.Pending != 50 {
		t.Fatalf("let go %d; want pool 1's 50, kept an hour ago", pr.Pending)
	}
	now = now.Add(5 * time.Minute)
	if pr := cs.PruneAged(); pr.Pending != 0 {
		t.Fatalf("let go %d at 5 minutes", pr.Pending)
	}
	// Newer entries join pool 0 at 5 minutes; at 11 minutes only the
	// first 50 are past their age.
	cs.mu.Lock()
	p := cs.pools[0]
	for i := 0; i < 20; i++ {
		e := &credit.Entry{Pool: cs.s.PoolID(0), Serial: uint64(i % 32)}
		e.Previous[0], e.Previous[1] = 0xB0, byte(i)
		var m hash.Hash
		m[0], m[1] = 0xB1, byte(i)
		cs.holdPending(p, m, e, time.Time{})
	}
	cs.mu.Unlock()
	now = now.Add(6 * time.Minute)
	if pr := cs.PruneAged(); pr.Pending != 50 {
		t.Fatalf("let go %d at 11 minutes; want the first 50", pr.Pending)
	}
	now = now.Add(5 * time.Minute)
	if pr := cs.PruneAged(); pr.Pending != 20 {
		t.Fatalf("let go %d at 16 minutes; want the later 20", pr.Pending)
	}
	if n := len(cs.pools); n != 0 {
		// Nothing else held: both pools are forgotten (RED-176).
		t.Fatalf("%d pools kept with nothing held", n)
	}
}
