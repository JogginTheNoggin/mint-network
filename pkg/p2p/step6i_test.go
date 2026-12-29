package p2p_test

import (
	"testing"
	"time"
)

// D292 (ORANGE-079 P2): a late host connected to three hosts that hold a
// chain it lacks walks it with one of them, so it fetches about what it
// fetches from one host alone, not three times as much.
func TestALateHostWithThreePeersFetchesTheChainOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("a long chain, twice")
	}
	one, b1 := fanCatchup(t, 300, 1, time.Millisecond, 60*time.Second, nil)
	three, b3 := fanCatchup(t, 300, 3, time.Millisecond, 60*time.Second, nil)
	if one == 0 || three == 0 {
		t.Fatalf("the late host never took the chain: one peer %v, three %v", one, three)
	}
	if b3 > b1*5/4 {
		t.Fatalf("with three peers the late host fetched %d bytes, against %d from one: the chain is fetched more than once", b3, b1)
	}
	t.Logf("one peer: %v, %d bytes; three: %v, %d bytes", one, b1, three, b3)
}
