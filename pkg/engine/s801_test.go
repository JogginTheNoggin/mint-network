package engine_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// S8-01 in the engine: a transaction HandleTx takes is also held per
// credit at the credit's head; once a pool entry including a credit
// entry that holds it is selected, it leaves the pending set; a payment
// valid at the new head is then held, and a rival of it is not.
func TestS801EngineHoldsPerCreditAndDropsWhenIncluded(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowPool(s.ID(), 0); err != nil {
		t.Fatal(err)
	}
	k := testutil.NewKeys(s)
	claim := k.Claim(1, testutil.P("alice", 100))
	if _, err := e.TakeTx(claim, engine.Local); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if got := e.CreditPending(s.ID(), claim.Credit); len(got) != 1 || got[0].TID != claim.TID(h) {
		t.Fatalf("held per credit %v", got)
	}
	// Not followed: nothing held, and the answer says why.
	other := k.Claim(s.Credits()-1, testutil.P("bob", 100))
	if _, err := e.HoldCreditTx(s.ID(), other, false); !errors.Is(err, engine.ErrNotFollowed) {
		t.Fatalf("unfollowed credit: %v", err)
	}

	ce, _, err := credit.Build(context.Background(), s, 1, credit.Root(h, s.PoolID(0), 1), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddCreditEntry(s.ID(), ce, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, s.PoolID(0)), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	if n := e.CreditPendingLen(s.ID()); n != 0 {
		t.Fatalf("included claim still pending per credit (%d held)", n)
	}

	toBob := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100))
	toEve := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("eve", 100))
	if _, err := e.HoldCreditTx(s.ID(), toBob, true); err != nil {
		t.Fatalf("payment at the new head: %v", err)
	}
	if _, err := e.HoldCreditTx(s.ID(), toEve, false); !errors.Is(err, mempool.ErrConflict) {
		t.Fatalf("rival: %v", err)
	}
	if got := e.CreditPending(s.ID(), claim.Credit); len(got) != 1 || got[0].TID != toBob.TID(h) {
		t.Fatalf("held %v", got)
	}
}
