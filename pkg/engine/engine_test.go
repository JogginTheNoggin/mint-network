package engine_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

var P = testutil.P

func TestFollowingAndOrigins(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	e := engine.New(engine.DefaultConfig())
	claim := k.Claim(4, P("alice", 100))
	if _, err := e.TakeTx(claim, engine.Pushed); !errors.Is(err, engine.ErrUnknownSeries) {
		t.Fatalf("want ErrUnknownSeries, got %v", err)
	}
	e.AddSeries(s)
	if _, err := e.TakeTx(claim, engine.Pushed); !errors.Is(err, engine.ErrNotFollowed) {
		t.Fatalf("want ErrNotFollowed, got %v", err)
	}
	if err := e.FollowCredit(s.ID(), 6); err != nil { // credit 6 is in pool 1, with credit 4
		t.Fatal(err)
	}
	if !e.Follows(engine.PoolKey{Series: s.ID(), Index: 1}) || e.Follows(engine.PoolKey{Series: s.ID(), Index: 0}) {
		t.Fatal("following a credit follows exactly its pool")
	}
	if r, err := e.TakeTx(claim, engine.Pushed); err != nil || !r.Forward {
		t.Fatalf("followed pool: %v %+v", err, r)
	}
	if _, err := e.TakeTx(claim, engine.Pushed); !errors.Is(err, engine.ErrSeen) {
		t.Fatalf("want ErrSeen, got %v", err)
	}
	// Requested and stored data is kept but never forwarded.
	other := engine.New(engine.DefaultConfig())
	other.AddSeries(s)
	if err := other.FollowSeries(s.ID()); err != nil {
		t.Fatal(err)
	}
	if got := other.FollowedPools(); len(got) != 2 || got[0].Index != 0 || got[1].Index != 1 {
		t.Fatalf("followed %v", got)
	}
	if r, err := other.TakeTx(claim, engine.Requested); err != nil || r.Forward {
		t.Fatalf("requested tx: forward=%v err=%v", r.Forward, err)
	}
	if r, err := other.TakeTx(k.Claim(5, P("bob", 100)), engine.Stored); err != nil || r.Forward {
		t.Fatalf("stored tx: forward=%v err=%v", r.Forward, err)
	}
	if err := e.FollowPool(s.ID(), 99); err == nil {
		t.Fatal("pool out of range must fail")
	}
}

func TestSeen(t *testing.T) {
	s := engine.NewSeen(2)
	a, b, c := hash.Hash{1}, hash.Hash{2}, hash.Hash{3}
	s.Add(a)
	s.Add(b)
	if !s.Has(a) || !s.Has(b) || s.Len() != 2 {
		t.Fatal("seen")
	}
	s.Add(c)
	if s.Has(a) || !s.Has(c) || s.Len() != 2 {
		t.Fatal("oldest should drop out")
	}
	s.Add(c)
	s.Add(c)
	if !s.Has(c) || s.Has(b) {
		t.Fatal("repeated adds")
	}
}
