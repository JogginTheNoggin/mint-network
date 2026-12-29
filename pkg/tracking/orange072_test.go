package tracking_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
)

// ORANGE-072: Within says whether one more unit fits the budget without
// spending it, and adds no flag when it does not.
func TestWithinDoesNotSpend(t *testing.T) {
	cfg := tracking.DefaultConfig()
	cfg.Budgets = map[string]int{tracking.KindLayer: 2}
	tr := newTracker(t, cfg)
	a := "10.0.0.1:1"
	for i := 0; i < 5; i++ {
		if !tr.Within(a, tracking.KindLayer, t0) {
			t.Fatalf("check %d: over budget though nothing was spent", i)
		}
	}
	tr.Budget(a, tracking.KindLayer, t0)
	tr.Budget(a, tracking.KindLayer, t0)
	if tr.Within(a, tracking.KindLayer, t0) {
		t.Fatal("within a spent budget")
	}
	if st := tr.Status(a, t0); st.FlagTotal != 0 {
		t.Fatalf("flag total %v: a check flagged", st.FlagTotal)
	}
	if !tr.Within(a, tracking.KindLayer, t0.Add(2*time.Minute)) {
		t.Fatal("budget did not recover")
	}
	if !tr.Within(a, tracking.KindTx, t0) {
		t.Fatal("a kind with no budget is limited")
	}
}
