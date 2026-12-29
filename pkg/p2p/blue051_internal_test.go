package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// overBudgetMinutes drives a reqWindow the way paced does for two hours:
// the node always has work and sends whenever its pace allows (pace a
// window, or the learned pace), and the peer answers its first budget
// requests each minute and drops the rest, which the node notices a few
// seconds later. It returns the minutes in which the node sent more than
// budget: one over-budget flag each at the peer.
func overBudgetMinutes(budget int) []int {
	const pace = 480
	win := time.Minute
	var w reqWindow
	t0 := time.Unix(1_000_020, 0).Truncate(win)
	type drop struct{ sent, seen time.Time }
	var drops []drop
	var over []int
	for sec := 0; sec < 2*3600; sec++ {
		now := t0.Add(time.Duration(sec) * time.Second)
		for len(drops) > 0 && !drops[0].seen.After(now) {
			w.dropped(drops[0].sent, now, win)
			drops = drops[1:]
		}
		if sec%60 == 0 {
			sentThisMinute = 0
		}
		limit := pace
		if l := w.learned(now); l > 0 && l < limit {
			limit = l
		}
		// Up to a 60th of the pace a second, as a busy asker spreads it.
		for i := 0; i < max(1, limit/60) && w.count(now, win) < limit; i++ {
			w.add(now, win)
			sentThisMinute++
			if sentThisMinute <= budget {
				w.answered(now, pace, win)
			} else {
				if sentThisMinute == budget+1 {
					over = append(over, sec/60)
				}
				drops = append(drops, drop{now, now.Add(5 * time.Second)})
			}
		}
	}
	return over
}

var sentThisMinute int

// RED-149 (D231): against a peer whose request budget stays below this
// node's pace, a held pace's re-probes back off, so the node goes over
// the budget about as rarely as before D227 (D133: one flag at most each
// paceLearn windows once settled), never often enough to be timed out
// (10 flags of an hour each at the tracker's defaults).
func TestBlue051ReprobeBacksOff(t *testing.T) {
	for _, budget := range []int{50, 100, 200, 300, 400} {
		over := overBudgetMinutes(budget)
		// The most flags alive at once: each lasts an hour.
		most := 0
		for i := range over {
			n := 0
			for _, m := range over[i:] {
				if m-over[i] < 60 {
					n++
				}
			}
			most = max(most, n)
		}
		t.Logf("budget %d: over it in minutes %v (at most %d in an hour)", budget, over, most)
		if most >= 10 {
			t.Fatalf("budget %d: %d flags in an hour reach the time-out", budget, most)
		}
	}
	// A re-probe that reaches this node's own pace ends the held pace,
	// but the backoff stays until paceLearn windows pass with no drops.
	var w reqWindow
	w.reprobes = 5
	w.limit, w.until, w.probing, w.reprobing = 300, time.Unix(2_000_000, 0), true, true
	w.answered(time.Unix(1_000_000, 0), 480, time.Minute)
	if w.limit != 0 || w.reprobes != 5 {
		t.Fatalf("limit %d reprobes %d after the probe reached the pace", w.limit, w.reprobes)
	}
	// Drops long after: the backoff starts over.
	late := time.Unix(2_000_000, 0).Add(time.Hour)
	for i := 0; i < 40; i++ {
		w.add(late, time.Minute)
	}
	w.dropped(late, late, time.Minute)
	w.dropped(late, late, time.Minute)
	if w.reprobes != 0 {
		t.Fatalf("reprobes %d after a long quiet", w.reprobes)
	}
	if reprobeWait(0, time.Minute) != paceReprobe*time.Minute || reprobeWait(20, time.Minute) != paceLearn*time.Minute {
		t.Fatal("reprobeWait bounds")
	}
}

// RED-148 (D231): a stranded transaction goes to each peer once and is
// kept until strandedFanout peers had it; pushed back by a peer it was
// not sent to, it spread and is forgotten; pushed back by one it was sent
// to, it is kept.
func TestBlue051StrandedFanoutAndSeen(t *testing.T) {
	var s strandedSet
	k := engine.PoolKey{Index: 1}
	tid, other := hash.Hash{1}, hash.Hash{2}
	now := time.Unix(1_000_000, 0)
	s.add(k, tid, now)
	s.add(k, other, now)
	pending := []hash.Hash{tid, other}
	if got := s.take(k, pending, 10, "a"); len(got) != 2 {
		t.Fatalf("first peer: %v", got)
	}
	if got := s.take(k, pending, 10, "a"); len(got) != 0 {
		t.Fatalf("the same peer again: %v", got)
	}
	s.seen(k, tid, "a") // pushed back by the peer it went to: kept
	if s.count() != 2 {
		t.Fatalf("%d stranded after a push back from its own peer", s.count())
	}
	s.seen(k, tid, "z") // pushed by a peer it was not sent to: spread
	if s.count() != 1 {
		t.Fatalf("%d stranded after it was seen from elsewhere", s.count())
	}
	for i, key := range []string{"b", "c"} {
		if got := s.take(k, pending, 10, key); len(got) != 1 || pending[got[0]] != other {
			t.Fatalf("peer %d: %v", i+2, got)
		}
	}
	if s.count() != 0 {
		t.Fatalf("%d stranded after %d peers had it", s.count(), strandedFanout)
	}
	// One no longer pending is forgotten.
	s.add(k, tid, now)
	s.take(k, nil, 10, "d")
	if s.count() != 0 {
		t.Fatal("a stranded transaction no longer pending was kept")
	}
}
