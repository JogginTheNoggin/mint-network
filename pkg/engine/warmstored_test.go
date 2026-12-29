package engine_test

import (
	"errors"
	"runtime"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// ORANGE-021: WarmStored checks stored transactions' witnesses ahead,
// each once, without their owners, so taking them back in order (the
// node's creditpending.log, TakeTx with Stored) verifies nothing more; a
// witness that fails is not remembered, and the take refuses it as
// before. Moved from the pool-wide entry replay, which went with CO-10
// (D623).
func TestWarmStored(t *testing.T) {
	if runtime.GOMAXPROCS(0) < 2 {
		t.Skip("on one core, taking them back checks the witnesses itself")
	}
	e, s, k, n := countingEngine(t)
	first, last := s.PoolRange(1)
	var claims []*tx.Tx
	for m := first; m <= last; m++ {
		claims = append(claims, k.Claim(m, P("alice", 100)))
	}
	// A transaction listed twice is checked once.
	e.WarmStored(append(append([]*tx.Tx(nil), claims...), claims...))
	if got := n.Load(); got != int64(len(claims)) {
		t.Fatalf("%d satisfy calls ahead, want %d", got, len(claims))
	}
	n.Store(0)
	for i, c := range claims {
		if _, err := e.TakeTx(c, engine.Stored); err != nil {
			t.Fatalf("claim %d: %v", i, err)
		}
	}
	if got := n.Load(); got != 0 {
		t.Fatalf("%d satisfy calls taking them back, want 0", got)
	}

	// A forged witness: warming does not remember it, and the take
	// refuses it.
	e2, s2, k2, _ := countingEngine(t)
	first2, _ := s2.PoolRange(1)
	good := k2.Claim(first2, P("alice", 100))
	other := k2.Claim(first2+1, P("bob", 100))
	bad := *k2.Claim(first2+2, P("carol", 100))
	bad.Witnesses = append(bad.Witnesses[:0:0], other.Witnesses...)
	before := s2.Remembered()
	e2.WarmStored([]*tx.Tx{good, other, &bad})
	if got := s2.Remembered() - before; got != 2 {
		t.Fatalf("%d witnesses remembered, want 2", got)
	}
	if _, err := e2.TakeTx(good, engine.Stored); err != nil {
		t.Fatal(err)
	}
	if _, err := e2.TakeTx(&bad, engine.Stored); !errors.Is(err, mempool.ErrInvalid) {
		t.Fatalf("forged witness: %v", err)
	}
}
