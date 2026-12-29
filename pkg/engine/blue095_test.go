package engine_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

var peerSender = creditpool.Sender{Spend: func(uint64) bool { return true }}

// headOf returns credit m's head in e's selected history.
func headOf(t *testing.T, e *engine.Engine, s *series.Series, m series.CreditID) hash.Hash {
	t.Helper()
	cp, _ := e.CreditPools(s.ID())
	head, err := cp.Head(m.Serial)
	if err != nil {
		t.Fatal(err)
	}
	return head
}

// creditOn builds a credit entry for m on previous holding txs, from
// nonce start (so two builds of the same txs differ), and gives it to e
// as from, failing if it is not kept pending.
func creditOn(t *testing.T, e *engine.Engine, s *series.Series, m series.CreditID, previous hash.Hash, txs []*tx.Tx, start uint64, from creditpool.Sender) *credit.Entry {
	t.Helper()
	ce, _, err := credit.Build(context.Background(), s, m.Serial, previous, txs, start, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := e.AddCreditEntry(s.ID(), ce, from); err != nil || r.Pool.Missing || r.Unknown {
		t.Fatalf("credit entry: %+v %v", r, err)
	}
	return ce
}

// buildPool builds and takes in pool 0's next pool entry on e.
func buildPool(t *testing.T, e *engine.Engine, s *series.Series) *poolentry.Entry {
	t.Helper()
	pe, _, err := e.BuildPoolEntry(context.Background(), s.ID(), s.PoolID(0), 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if rs, err := e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		t.Fatalf("own pool entry: %+v %v", rs, err)
	}
	return pe
}

// RED-210 (D363, Black C38), Red's "Test to keep": in each cycle a
// stranger's empty credit entry on the credit's head arrives first, then
// the node builds its paying one; the pool entry the node builds names
// the paying entry, and the payment leaves the pending set in that cycle.
// Red measured the empty entry named in five cycles of five.
func TestBlue095AStrangersEmptyEntryNeverKeepsAPaymentOut(t *testing.T) {
	s := testutil.ExampleSeries()
	e := builderEngine(t, s)
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	claim := k.Claim(1, testutil.P("alice", 100))
	if _, err := e.TakeTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	buildBoth(t, e, s, m)
	prev, who := claim, "alice"
	for cycle, to := range []string{"bob", "carol", "dave"} {
		pay := k.Spend(1, []testutil.In{k.Out(prev, 0, who)}, testutil.P(to, 100))
		if _, err := e.HoldCreditTx(s.ID(), pay, true); err != nil {
			t.Fatalf("cycle %d: payment: %v", cycle, err)
		}
		empty := creditOn(t, e, s, m, headOf(t, e, s, m), nil, 0, peerSender)
		paying, _, err := e.BuildCreditEntry(context.Background(), s.ID(), m, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.AddCreditEntry(s.ID(), paying, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
		buildPool(t, e, s)
		if got := headOf(t, e, s, m); got != paying.Hash(s) {
			t.Fatalf("cycle %d: the pool entry named %v, not the paying entry (empty %v)", cycle, got.Short(), empty.Hash(s).Short())
		}
		if n := e.CreditPendingLen(s.ID()); n != 0 {
			t.Fatalf("cycle %d: the payment is still pending (%d held)", cycle, n)
		}
		prev, who = pay, to
	}
}

// RED-210, Black C38 path 2: whose entry it is plays no part. A peer's
// paying entry is named over the node's own empty one that came first;
// of two paying entries with as many transactions, the first seen is
// named, a peer's over the node's own.
func TestBlue095WhatAnEntryCarriesDecidesNotWhoseItIs(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	claim := k.Claim(1, testutil.P("alice", 100))
	pay := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100))
	setup := func() *engine.Engine {
		e := builderEngine(t, s)
		if _, err := e.TakeTx(claim, engine.Local); err != nil {
			t.Fatal(err)
		}
		buildBoth(t, e, s, m)
		return e
	}

	e := setup()
	head := headOf(t, e, s, m)
	creditOn(t, e, s, m, head, nil, 0, creditpool.Sender{}) // own, empty, first
	peer := creditOn(t, e, s, m, head, []*tx.Tx{pay}, 0, peerSender)
	buildPool(t, e, s)
	if headOf(t, e, s, m) != peer.Hash(s) {
		t.Fatal("the node's own empty entry was named over a peer's paying one")
	}

	e = setup()
	head = headOf(t, e, s, m)
	first := creditOn(t, e, s, m, head, []*tx.Tx{pay}, 0, peerSender)
	own := creditOn(t, e, s, m, head, []*tx.Tx{pay}, first.Nonce+1, creditpool.Sender{})
	if own.Hash(s) == first.Hash(s) {
		t.Fatal("the two paying entries are the same")
	}
	// Planned again and again: the same answer every time, not map order.
	for i := 0; i < 20; i++ {
		cp, _ := e.CreditPools(s.ID())
		_, named, err := cp.PlanPoolEntry(0)
		if err != nil || len(named) != 1 || named[0].Hash(s) != first.Hash(s) {
			t.Fatalf("plan %d named %v (%v), want the first seen, a peer's", i, named, err)
		}
	}
}

// RED-210, Black C38 (C9): the choice is only what this node builds. A
// node whose own plan names the paying entry still takes and selects a
// heavier peer history whose pool entry names the empty one.
func TestBlue095AHeavierHistoryNamingTheEmptyEntryStillWins(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	claim := k.Claim(1, testutil.P("alice", 100))
	a, b := builderEngine(t, s), builderEngine(t, s)
	if _, err := a.TakeTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	ce, pe := buildBoth(t, a, s, m)
	give(t, b, s, ce, pe)
	head := headOf(t, a, s, m)
	pay := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100))

	// a holds only an empty entry and builds a pool entry naming it.
	empty := creditOn(t, a, s, m, head, nil, 0, peerSender)
	emptyPE := buildPool(t, a, s)
	// b holds the empty entry and a paying one; its own plan names the
	// paying one.
	creditOn(t, b, s, m, head, nil, 0, peerSender)
	paying := creditOn(t, b, s, m, head, []*tx.Tx{pay}, 0, peerSender)
	cp, _ := b.CreditPools(s.ID())
	if _, named, err := cp.PlanPoolEntry(0); err != nil || len(named) != 1 || named[0].Hash(s) != paying.Hash(s) {
		t.Fatalf("b's plan: %v %v", named, err)
	}
	if rs, err := b.AddPoolPage(s.ID(), []*poolentry.Entry{emptyPE}, peerSender); err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		t.Fatalf("peer's pool entry: %+v %v", rs, err)
	}
	for i, start := 0, uint64(0); i < 64 && selected(t, b, s) != emptyPE.Hash(h); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, emptyPE.Hash(h), start, s.MinLayerStrength(), 1<<20)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if _, _, err := b.AddLayer(s.ID(), s.PoolID(0), l); err != nil {
			t.Fatal(err)
		}
	}
	if selected(t, b, s) != emptyPE.Hash(h) || headOf(t, b, s, m) != empty.Hash(s) {
		t.Fatal("b did not select the heavier history naming the empty entry")
	}
}
