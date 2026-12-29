package engine_test

import (
	"errors"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

func blue094Engine(t *testing.T, cfg engine.Config) (*engine.Engine, *series.Series, *testutil.Keys, engine.PoolKey) {
	t.Helper()
	s := testutil.ExampleSeries()
	e := engine.New(cfg)
	e.AddSeries(s)
	if err := e.FollowPool(s.ID(), 0); err != nil {
		t.Fatal(err)
	}
	return e, s, testutil.NewKeys(s), engine.PoolKey{Series: s.ID(), Index: 0}
}

// RED-209, Black C37 path 4: a held transaction past PendingTxAge leaves
// by PruneAgedCreditTx (the node's aging timer) with no other call; a
// younger one stays. Sent again, the aged one is taken again.
func TestBlue094PendingTxAge(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	cfg := engine.DefaultConfig()
	cfg.PendingTxAge = 10 * time.Minute
	cfg.Credit = creditpool.Config{Now: func() time.Time { return now }}
	e, s, k, _ := blue094Engine(t, cfg)
	old := k.Claim(1, testutil.P("alice", 100))
	young := k.Claim(2, testutil.P("bob", 100))
	if _, err := e.TakeTx(old, engine.Pushed); err != nil {
		t.Fatal(err)
	}
	now = now.Add(6 * time.Minute)
	if _, err := e.TakeTx(young, engine.Pushed); err != nil {
		t.Fatal(err)
	}
	now = now.Add(5 * time.Minute) // old at 11 minutes, young at 5
	if n := e.PruneAgedCreditTx(); n != 1 {
		t.Fatalf("let go %d, want 1", n)
	}
	if len(e.CreditPending(s.ID(), old.Credit)) != 0 || len(e.CreditPending(s.ID(), young.Credit)) != 1 {
		t.Fatal("want only the young one held")
	}
	if _, err := e.HoldCreditTx(s.ID(), old, false); err != nil {
		t.Fatalf("sent again: %v", err)
	}
	// No age: nothing goes.
	cfg.PendingTxAge = -1
	e2, s2, k2, _ := blue094Engine(t, cfg)
	if _, err := e2.TakeTx(k2.Claim(1, testutil.P("alice", 100)), engine.Pushed); err != nil {
		t.Fatal(err)
	}
	now = now.Add(365 * 24 * time.Hour)
	if n := e2.PruneAgedCreditTx(); n != 0 || e2.CreditPendingLen(s2.ID()) != 1 {
		t.Fatalf("no age bound: let go %d", n)
	}
}

// RED-209 (optional part): a full set refuses a peer's transaction
// before its witness check, but still checks this node's own before
// letting a peer's go, so a bad own transaction pushes out nothing.
func TestBlue094FullSetRefusesAPeerBeforeTheCheck(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	c := mempool.NewCredits(4, 1)
	v := emptyView{}
	first := k.Claim(1, testutil.P("alice", 100))
	if _, err := c.Add(s, v, first, first.TID(s.Hash()), false); err != nil {
		t.Fatal(err)
	}
	bad := k.Claim(2, testutil.P("bob", 100))
	bad.Witnesses = nil // fails the check
	if _, err := c.Add(s, v, bad, bad.TID(s.Hash()), false); !errors.Is(err, mempool.ErrFull) {
		t.Fatalf("bad peer transaction into a full set: %v, want ErrFull", err)
	}
	if _, err := c.Add(s, v, bad, bad.TID(s.Hash()), true); !errors.Is(err, mempool.ErrInvalid) {
		t.Fatalf("bad own transaction: %v, want ErrInvalid", err)
	}
	if !c.Has(first.TID(s.Hash())) || c.Len() != 1 {
		t.Fatal("a bad own transaction pushed out a peer's")
	}
}

// emptyView is the state before anything is included.
type emptyView struct{}

func (emptyView) Unspent(tx.Input) (tx.Portion, bool) { return tx.Portion{}, false }
func (emptyView) Claimed(uint64) bool                 { return false }
