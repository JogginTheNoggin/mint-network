package tracking_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
)

// ORANGE-054 finding 1 (D225): chases that switched this node to a
// heavier history do not count against the sender's chase budget, so an
// honest peer is not flagged over budget for being right.
func TestChasesWonAreNotOverBudget(t *testing.T) {
	tr := newTracker(t, tracking.Config{ChaseBudget: 3})
	now := time.Now()
	for i := 0; i < 10; i++ {
		ok, a := tr.StartChase("10.0.0.1:1", now)
		if !ok || a != tracking.None {
			t.Fatalf("chase %d refused (%v) though every earlier one switched", i, a)
		}
		tr.ChaseOutcome("10.0.0.1:1", "s", true, now)
	}
	// Chases that led nowhere still count.
	refused := false
	for i := 0; i < 5; i++ {
		ok, _ := tr.StartChase("10.0.0.2:1", now)
		tr.ChaseOutcome("10.0.0.2:1", "s", false, now)
		refused = refused || !ok
	}
	if !refused {
		t.Fatal("chases that led nowhere were never refused")
	}
}
