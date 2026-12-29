package engine_test

import (
	"context"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-236 (BLUE-114, D624): of a series of ListAll pools or more followed
// whole, ListedPools lists the pools in use on the credit path: none at
// first, a pool once it holds a pending transaction, and still that pool
// once the transaction is in a credit entry and a pool entry and no longer
// pending. Each pool is listed once.
func TestBlue114ListedPoolsOfALargeSeriesAreThoseInUse(t *testing.T) {
	s := testutil.MustSeries(testutil.WithCredits(testutil.ExampleParams(), 4*(engine.ListAll+5000)))
	id := s.ID()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowSeries(id); err != nil {
		t.Fatal(err)
	}
	if err := e.FollowPool(id, 3); err != nil {
		t.Fatal(err)
	}
	keys := func() []uint64 {
		var out []uint64
		for _, k := range e.ListedPools() {
			if k.Series == id {
				out = append(out, k.Index)
			}
		}
		return out
	}
	if got := keys(); !slices.Equal(got, []uint64{3}) {
		t.Fatalf("listed %v before any pool is in use, want only pool 3 (followed by index)", got)
	}

	const k = 70000
	first, _ := s.PoolRange(k)
	k3, _ := s.PoolRange(3)
	keysOf := testutil.NewKeys(s)
	for _, serial := range []uint64{first, k3} {
		if _, err := e.HoldCreditTx(id, keysOf.Claim(serial, testutil.P("alice", 100)), true); err != nil {
			t.Fatal(err)
		}
	}
	if got := keys(); !slices.Equal(got, []uint64{3, k}) {
		t.Fatalf("listed %v with claims pending in pools 3 and %d", got, k)
	}

	ctx := context.Background()
	ce, _, err := e.BuildCreditEntry(ctx, id, s.Credit(first), 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddCreditEntry(id, ce, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	pe, _, err := e.BuildPoolEntry(ctx, id, s.PoolID(k), 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddPoolPage(id, []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	if n := len(e.CreditPoolPending(id, s.PoolID(k))); n != 0 {
		t.Fatalf("%d credits of pool %d still pending after its pool entry", n, k)
	}
	if got := e.PoolsInUse(id); !slices.Contains(got, k) {
		t.Fatalf("PoolsInUse %v without pool %d, which holds a credit entry and a pool entry", got, k)
	}
	if got := keys(); !slices.Equal(got, []uint64{3, k}) {
		t.Fatalf("listed %v after the pool entry", got)
	}
}
