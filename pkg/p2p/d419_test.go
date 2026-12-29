package p2p_test

import (
	"testing"
	"time"
)

// pushReady waits until each node given has verified as many peers as
// given, so a push reaches them: a push goes only to a peer verified for
// the section, and with no regular check, as here, nothing sends a missed
// one later. A fixed sleep after connecting was not always enough on a
// loaded box (D595).
func pushReady(t *testing.T, want map[*tnode]int) {
	t.Helper()
	var nodes []*tnode
	for tn := range want {
		nodes = append(nodes, tn)
	}
	eventuallyFor(t, 15*time.Second, "the peers to be verified both ways", func() bool {
		for tn, n := range want {
			if verifiedPeers(tn) != n {
				return false
			}
		}
		return true
	}, nodes...)
}
