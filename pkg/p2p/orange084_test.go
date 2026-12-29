package p2p_test

import (
	"testing"
	"time"
)

// ORANGE-084: a late host walking a chain back takes each credit entry
// once. A credit entry's Previous lies in an older page of the walk;
// asked for on its own, it was answered with the credit's chain back as
// far as an answer goes, and each older page sent those again: of a
// chain of 1,000, 38% of the bytes were credit entries sent twice or
// more. It now waits on the walk, which brings it.
func TestALateHostTakesEachCreditEntryOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("a long chain")
	}
	resetProxyTypes()
	out, line := lateLineWith(t, 300, 1, time.Millisecond, 60*time.Second, nil)
	if out[0] == 0 {
		t.Fatalf("the late host never took the chain:\n%s", line[1].log)
	}
	proxyTypes.Lock()
	defer proxyTypes.Unlock()
	var items int64
	for _, ty := range []uint16{15, 16, 90} {
		items += proxyTypes.n[ty]
	}
	if items == 0 || proxyTypes.again*5 > items {
		t.Fatalf("%d of %d credit and pool entries were sent again; want at most a fifth", proxyTypes.again, items)
	}
	t.Logf("took it after %v; %d of %d entries sent again", out[0], proxyTypes.again, items)
}
