package p2p

import (
	"testing"
	"time"
)

// ORANGE-055 (D227): a learned pace held while the peer goes on answering
// probes up again after paceReprobe windows, instead of holding for
// paceLearn windows; drops while it probes hold it again.
func TestHeldPaceProbesAgain(t *testing.T) {
	var w reqWindow
	win := time.Minute
	t0 := time.Unix(1_000_000, 0)
	// Learn a pace, then hold it: drops again while probing with as much
	// sent as before.
	for i := 0; i < 40; i++ {
		w.add(t0, win)
	}
	w.dropped(t0, t0, win)
	w.dropped(t0, t0, win)
	if w.learned(t0) != 30 || !w.probing {
		t.Fatalf("learned %d probing %v, want a probe from 30", w.learned(t0), w.probing)
	}
	t1 := t0.Add(5 * win) // a hold well after the probe began
	for i := 0; i < 40; i++ {
		w.add(t1, win)
	}
	w.dropped(t1, t1, win)
	w.dropped(t1, t1, win)
	if w.probing || w.learned(t1) != 30 {
		t.Fatalf("learned %d probing %v, want 30 held", w.learned(t1), w.probing)
	}
	// Answers within paceReprobe windows of the hold keep it held.
	w.answered(t1.Add(win), 100, win)
	if w.probing || w.learned(t1.Add(win)) != 30 {
		t.Fatalf("pace moved a window after the hold: %d probing %v", w.learned(t1.Add(win)), w.probing)
	}
	// After paceReprobe windows of answers it probes, and rises a window on.
	t2 := t1.Add(paceReprobe * win)
	w.answered(t2, 100, win)
	if !w.probing {
		t.Fatal("a held pace answered for paceReprobe windows did not probe again")
	}
	w.answered(t2.Add(win), 100, win)
	if got := w.learned(t2.Add(win)); got != 60 {
		t.Fatalf("learned %d a window into the probe, want 60", got)
	}
	// Drops in the probe with as much sent hold it again.
	for i := 0; i < 70; i++ {
		w.add(t2.Add(win), win)
	}
	t3 := t2.Add(win + time.Second)
	w.dropped(t3, t3, win)
	w.dropped(t3, t3, win)
	if w.probing || w.learned(t3) == 0 || w.learned(t3) > 60 {
		t.Fatalf("learned %d probing %v after drops in the probe", w.learned(t3), w.probing)
	}
}
