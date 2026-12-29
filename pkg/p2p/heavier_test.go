package p2p_test

import (
	"testing"
	"time"
)

func eventuallyFor(t *testing.T, d time.Duration, what string, cond func() bool, nodes ...*tnode) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			for _, n := range nodes {
				t.Logf("%s: %s", n.name, n.state())
			}
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
