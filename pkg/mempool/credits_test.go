package mempool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

var P = testutil.P

// credFix is credit 1 of the example series with its claim in a first
// credit entry: the chain's head after it is the view the set checks at.
type credFix struct {
	s     *series.Series
	k     *testutil.Keys
	ch    *creditchain.Chain
	claim *tx.Tx
	c1    hash.Hash
	m     series.CreditID
}

func newCredFix(t *testing.T) *credFix {
	t.Helper()
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	ch := creditchain.New(s, 1)
	claim := k.Claim(1, P("alice", 100))
	f := &credFix{s: s, k: k, ch: ch, claim: claim, m: claim.Credit}
	f.c1 = f.include(t, ch.Root(), claim)
	return f
}

// include builds a credit entry on prev holding txs and adds it to the
// chain, returning its hash.
func (f *credFix) include(t *testing.T, prev hash.Hash, txs ...*tx.Tx) hash.Hash {
	t.Helper()
	e, m, err := credit.Build(context.Background(), f.s, 1, prev, txs, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.ch.Add(e); err != nil {
		t.Fatal(err)
	}
	return m
}

func (f *credFix) at(t *testing.T, head hash.Hash) tx.View {
	t.Helper()
	v, err := f.ch.View(head)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (f *credFix) tid(x *tx.Tx) hash.Hash { return x.TID(f.s.Hash()) }

// S8-01: a transaction valid at its credit's head is held and one that is
// not is refused; of two that conflict the first seen stays; one spending
// a pending output is not held. Only the invalid one is called invalid
// (B3.21).
func TestS801CreditsHoldsAtTheHeadFirstSeenWins(t *testing.T) {
	f := newCredFix(t)
	c := mempool.NewCredits(0, 0)
	v := f.at(t, f.c1)
	toBob := f.k.Spend(1, []testutil.In{f.k.Out(f.claim, 0, "alice")}, P("bob", 100))
	toEve := f.k.Spend(1, []testutil.In{f.k.Out(f.claim, 0, "alice")}, P("eve", 100))
	if _, err := c.Add(f.s, v, toBob, f.tid(toBob), false); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Add(f.s, v, toBob, f.tid(toBob), false); !errors.Is(err, mempool.ErrKnown) {
		t.Errorf("again: %v, want ErrKnown", err)
	}
	if _, err := c.Add(f.s, v, toEve, f.tid(toEve), true); !errors.Is(err, mempool.ErrConflict) || errors.Is(err, mempool.ErrInvalid) {
		t.Errorf("rival: %v, want ErrConflict and not invalid (even when own)", err)
	}
	onward := f.k.Spend(1, []testutil.In{f.k.Out(toBob, 0, "bob")}, P("carol", 100))
	if _, err := c.Add(f.s, v, onward, f.tid(onward), false); !errors.Is(err, mempool.ErrDependsOnPending) || errors.Is(err, mempool.ErrInvalid) {
		t.Errorf("onward: %v, want ErrDependsOnPending and not invalid", err)
	}
	// Not valid at the head: a second claim, and a spend of a portion
	// the head does not hold.
	again := f.k.Claim(1, P("mallory", 100))
	if _, err := c.Add(f.s, v, again, f.tid(again), false); !errors.Is(err, mempool.ErrInvalid) {
		t.Errorf("second claim: %v, want ErrInvalid", err)
	}
	ghost := f.k.Spend(1, []testutil.In{f.k.Out(toEve, 0, "eve")}, P("x", 100))
	if _, err := c.Add(f.s, v, ghost, f.tid(ghost), false); !errors.Is(err, mempool.ErrInvalid) {
		t.Errorf("unheld portion: %v, want ErrInvalid", err)
	}
	if got := c.Items(f.m); len(got) != 1 || got[0].TID != f.tid(toBob) {
		t.Fatalf("held %v, want only the first seen", got)
	}
	if c.Len() != 1 || !c.Has(f.tid(toBob)) {
		t.Fatalf("len %d", c.Len())
	}
}

// S8-01, G13.3: once a credit entry including a pending transaction is
// the head, the recheck lets it go; after a switch to a head where it is
// valid again, it is taken again, and one the new head makes invalid
// goes.
func TestS801CreditsRecheckAfterIncludedAndSwitch(t *testing.T) {
	f := newCredFix(t)
	c := mempool.NewCredits(0, 0)
	toBob := f.k.Spend(1, []testutil.In{f.k.Out(f.claim, 0, "alice")}, P("bob", 100))
	if _, err := c.Add(f.s, f.at(t, f.c1), toBob, f.tid(toBob), false); err != nil {
		t.Fatal(err)
	}
	c2 := f.include(t, f.c1, toBob)
	if d := c.Recheck(f.s, f.m, f.at(t, c2)); len(d) != 1 || d[0] != f.tid(toBob) || c.Len() != 0 {
		t.Fatalf("included: dropped %v, len %d", d, c.Len())
	}
	if c.Count(f.m) != 0 || len(c.Held()) != 0 {
		t.Fatal("an empty credit is still listed")
	}
	// A switch back to C1 and a rival at C1: the rival is held at C1,
	// and a switch to C2 (where alice's portion is spent) drops it.
	toEve := f.k.Spend(1, []testutil.In{f.k.Out(f.claim, 0, "alice")}, P("eve", 100))
	if _, err := c.Add(f.s, f.at(t, f.c1), toEve, f.tid(toEve), false); err != nil {
		t.Fatal(err)
	}
	if d := c.Recheck(f.s, f.m, f.at(t, f.c1)); len(d) != 0 {
		t.Fatalf("still valid, dropped %v", d)
	}
	if d := c.Recheck(f.s, f.m, f.at(t, c2)); len(d) != 1 || d[0] != f.tid(toEve) {
		t.Fatalf("switch: dropped %v", d)
	}
}

// RK10.1: the per-credit bound holds, and a peer filling a credit (or the
// whole set) cannot crowd out this node's own payment; a peer's
// transaction never lets one go.
func TestS801CreditsPeerCannotCrowdOutOwnPayment(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	ch := creditchain.New(s, 1)
	claim := k.Claim(1, P("a0", 25), P("a1", 25), P("a2", 25), P("a3", 25))
	e, c1, err := credit.Build(context.Background(), s, 1, ch.Root(), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := ch.Add(e); err != nil {
		t.Fatal(err)
	}
	v, err := ch.View(c1)
	if err != nil {
		t.Fatal(err)
	}
	pay := func(i uint32, owner string) *tx.Tx {
		return k.Spend(1, []testutil.In{k.Out(claim, i, owner)}, P("to-"+owner, 25))
	}
	c := mempool.NewCredits(2, 0)
	p0, p1 := pay(0, "a0"), pay(1, "a1")
	for _, x := range []*tx.Tx{p0, p1} {
		if _, err := c.Add(s, v, x, x.TID(s.Hash()), false); err != nil {
			t.Fatal(err)
		}
	}
	p2 := pay(2, "a2")
	if _, err := c.Add(s, v, p2, p2.TID(s.Hash()), false); !errors.Is(err, mempool.ErrFull) || errors.Is(err, mempool.ErrInvalid) {
		t.Fatalf("peer over the bound: %v, want ErrFull and not invalid", err)
	}
	own := pay(3, "a3")
	ev, err := c.Add(s, v, own, own.TID(s.Hash()), true)
	if err != nil {
		t.Fatalf("own payment refused: %v", err)
	}
	if ev == nil || *ev != p1.TID(s.Hash()) {
		t.Fatalf("evicted %v, want the newest peer transaction", ev)
	}
	if c.Count(own.Credit) != 2 || !c.Has(own.TID(s.Hash())) || !c.Has(p0.TID(s.Hash())) {
		t.Fatal("bound not kept")
	}
	// A peer cannot now push the own payment out.
	if _, err := c.Add(s, v, p2, p2.TID(s.Hash()), false); !errors.Is(err, mempool.ErrFull) || !c.Has(own.TID(s.Hash())) {
		t.Fatalf("peer after own: %v", err)
	}

	// The whole set full with another credit's peer transactions: the own
	// payment of credit 1 takes room from the credit holding the most.
	ch2 := creditchain.New(s, 2)
	claim2 := k.Claim(2, P("b0", 50), P("b1", 50))
	e2, h2, err := credit.Build(context.Background(), s, 2, ch2.Root(), []*tx.Tx{claim2}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := ch2.Add(e2); err != nil {
		t.Fatal(err)
	}
	v2, err := ch2.View(h2)
	if err != nil {
		t.Fatal(err)
	}
	all := mempool.NewCredits(4, 2)
	for i, owner := range []string{"b0", "b1"} {
		x := k.Spend(2, []testutil.In{k.Out(claim2, uint32(i), owner)}, P("to-"+owner, 50))
		if _, err := all.Add(s, v2, x, x.TID(s.Hash()), false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := all.Add(s, v, p0, p0.TID(s.Hash()), false); !errors.Is(err, mempool.ErrFull) {
		t.Fatalf("peer over the total: %v", err)
	}
	if ev, err := all.Add(s, v, own, own.TID(s.Hash()), true); err != nil || ev == nil {
		t.Fatalf("own payment over the total: %v, evicted %v", err, ev)
	}
	if all.Len() != 2 || all.Count(own.Credit) != 1 {
		t.Fatalf("len %d", all.Len())
	}
}
