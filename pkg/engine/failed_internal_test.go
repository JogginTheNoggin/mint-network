package engine

import (
	"errors"
	"testing"
	"time"
)

// A panic under the engine's lock fails the engine (Black's Round 28
// condition, D174; RED-085, D177): Failed is closed, Err is ErrFailed
// with the panic, the panic goes on up to the caller, the lock is
// released, and nothing more runs under it. Moved from the pool-wide
// body-source tests, which went with CO-10 (D623).
func TestUnderFailsTheEngine(t *testing.T) {
	e := New(DefaultConfig())
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("the panic did not reach the caller")
			}
		}()
		e.under(func() { panic("injected fault") })
	}()
	select {
	case <-e.Failed():
	default:
		t.Fatal("Failed not closed after a panic under the lock")
	}
	if err := e.Err(); !errors.Is(err, ErrFailed) {
		t.Fatalf("Err: %v", err)
	}
	done := make(chan bool, 1)
	go func() {
		ran := false
		ok := e.under(func() { ran = true })
		done <- ok || ran
	}()
	select {
	case ran := <-done:
		if ran {
			t.Fatal("ran under the lock after the failure")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the engine's lock is still held after the fault")
	}
}
