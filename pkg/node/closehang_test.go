package node_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
)

// Black's R104 D note (D627): an aging tick takes the node's lock
// (emitDropped), and Close waits for the tick. Close used to wait under
// that lock, so a tick that reached the lock first never ended and
// neither did Close. Here the test holds the lock until a tick waits on
// it and Close has started (or Close stopped the timer first, as it does
// now when no tick is running); once the lock is let go both must end.
func TestCloseDoesNotWaitForAnAgingTickUnderTheLock(t *testing.T) {
	t.Cleanup(node.SetAgingEvery(time.Millisecond))
	f := newFixture(t)
	n := f.open()
	release := node.HoldMu(n)
	done := make(chan error, 1)
	go func() { done <- n.Close() }()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		st := allStacks()
		ticking := strings.Contains(st, "(*Node).emitDropped")
		if strings.Contains(st, "(*Node).Close") && (ticking || node.AgingStopped(n)) {
			break
		}
		if time.Now().After(deadline) {
			release()
			t.Fatal("Close did not start, or the aging timer neither stopped nor waited on the lock, within 5 s")
		}
	}
	release()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("close: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Close did not end within 10 s: it waits for an aging tick that waits for its lock")
	}
	if err := n.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}

// allStacks returns every goroutine's stack, growing the buffer until
// it holds them all: goroutines other tests left can fill a fixed one.
func allStacks() string {
	for n := 1 << 20; ; n *= 2 {
		buf := make([]byte, n)
		if m := runtime.Stack(buf, true); m < n {
			return string(buf[:m])
		}
	}
}
