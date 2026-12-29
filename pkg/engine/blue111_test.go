package engine_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// RED-233 (BLUE-111, D618): a rival claim on a credit already claimed at
// its head has its witnesses verified by PreverifyTx, off the lock, so
// TakeTx refuses it as already claimed with none verified under the lock.
// Its verdict, and its error, are the same as before; a rival claim with a
// bad witness is still refused as one.
func TestBlue111RivalClaimIsVerifiedOffTheLock(t *testing.T) {
	e, s, k, n := countingEngine(t)
	first, _ := s.PoolRange(1)
	claim := k.Claim(first, testutil.P("alice", 50), testutil.P("alice2", 50))
	if _, err := e.HoldCreditTx(s.ID(), claim, true); err != nil {
		t.Fatal(err)
	}
	ce, _, err := e.BuildCreditEntry(context.Background(), s.ID(), s.Credit(first), 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddCreditEntry(s.ID(), ce, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	pe, _, err := e.BuildPoolEntry(context.Background(), s.ID(), s.PoolID(1), 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}

	outs := make([]testutil.Pay, 100)
	for i := range outs {
		outs[i] = testutil.P(fmt.Sprintf("rival%d", i), 1)
	}
	rival := k.Claim(first, outs...)
	n.Store(0)
	e.PreverifyTx(rival)
	if got := n.Load(); got != 100 {
		t.Fatalf("rival claim: %d satisfy calls ahead, want 100", got)
	}
	if _, err := e.TakeTx(rival, engine.Pushed); !errors.Is(err, tx.ErrAlreadyClaimed) {
		t.Fatalf("rival claim: %v", err)
	}
	if got := n.Load(); got != 100 {
		t.Fatalf("rival claim: %d satisfy calls under the lock, want 0", got-100)
	}

	// One bad witness: checked ahead (as many calls as the parallel check
	// starts before it stops), and still refused as a bad witness, as
	// before.
	bad := k.Claim(first, append(outs[:98:98], testutil.P("rival98", 2))...)
	bad.Witnesses[0] = rival.Witnesses[0] // signs the other rival's tid
	n.Store(0)
	e.PreverifyTx(bad)
	if n.Load() == 0 {
		t.Fatal("bad rival: not checked ahead")
	}
	if _, err := e.TakeTx(bad, engine.Pushed); !errors.Is(err, tx.ErrWitness) {
		t.Fatalf("bad rival: %v", err)
	}
}
