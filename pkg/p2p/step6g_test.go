package p2p_test

import (
	"testing"
	"time"
)

// D288 (ORANGE-075 P2): late hosts in a line behind one that holds a
// chain of pool entries they lack each take the chain in a few round
// trips, as an entry ask is answered with the chain before it. Each hop
// is 20 ms a round trip; asking back a step at a time, as before, took
// over 4 s a hop for 120 entries.
func TestEntryChainAnswersCrossHopsFast(t *testing.T) {
	if testing.Short() {
		t.Skip("a timed line of hosts")
	}
	out := lateLine(t, 120, 2, 10*time.Millisecond, 30*time.Second)
	for i, d := range out {
		if d == 0 {
			t.Fatalf("late host %d never held the new pool entry: %v", i+1, out)
		}
	}
	if out[len(out)-1] > 4*time.Second {
		t.Fatalf("the chain crossed the line too slowly: %v", out)
	}
	t.Logf("each late host held the new pool entry after %v", out)
}
