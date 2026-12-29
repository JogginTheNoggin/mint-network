package engine_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Each known series has credit pools, and they take in only what the
// engine follows (step 4c-2b, D254).
func TestCreditPoolsFollowTheEngine(t *testing.T) {
	s := testutil.ExampleSeries()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	cs, ok := e.CreditPools(s.ID())
	if !ok {
		t.Fatal("no credit pools for a known series")
	}
	k := testutil.NewKeys(s)
	c1, _, err := credit.Build(context.Background(), s, 1, credit.Root(s.Hash(), s.PoolID(0), 1),
		[]*tx.Tx{k.Claim(1, testutil.P("alice", 100))}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cs.AddCreditEntry(c1, creditpool.Sender{}); !errors.Is(err, creditpool.ErrNotFollowed) {
		t.Fatalf("unfollowed pool: %v", err)
	}
	if err := e.FollowPool(s.ID(), 0); err != nil {
		t.Fatal(err)
	}
	if r, err := cs.AddCreditEntry(c1, creditpool.Sender{}); err != nil || !r.Pending {
		t.Fatalf("followed pool: %+v %v", r, err)
	}
}
