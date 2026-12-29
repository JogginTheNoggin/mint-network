package p2p_test

import (
	"testing"
	"time"
)

// D294: three peers hold a chain of 1,000 behind 25 ms links, so each
// chain answer takes longer than the hedge to stream. The late host
// still walks it with one peer and fetches it once: a walk still
// streaming is not handed on to the others.
func TestAStreamingWalkIsNotHandedOn(t *testing.T) {
	if testing.Short() {
		t.Skip("a long chain, twice")
	}
	one, b1 := fanCatchup(t, 1000, 1, 25*time.Millisecond, 60*time.Second, nil)
	three, b3 := fanCatchup(t, 1000, 3, 25*time.Millisecond, 60*time.Second, nil)
	if one == 0 || three == 0 {
		t.Fatalf("the late host never took the chain: one peer %v, three %v", one, three)
	}
	if b3 > b1*11/10 {
		t.Fatalf("with three peers the late host fetched %d bytes, against %d from one: a walk was handed on while streaming", b3, b1)
	}
	t.Logf("one peer: %v, %d bytes; three: %v, %d bytes", one, b1, three, b3)
}
