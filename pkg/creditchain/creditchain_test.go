package creditchain_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// A claim, a payment and a rival payment of the same portion: the chain
// takes each against the state after its own previous entry, so both
// rivals are valid, and a payment of a portion already spent on its
// branch is refused.
func TestChainChecksEachEntryOnItsBranch(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	pool := s.PoolID(0)
	mk := func(prev hash.Hash, txs ...*tx.Tx) *credit.Entry {
		e, _, err := credit.Build(context.Background(), s, 1, prev, txs, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	c := creditchain.New(s, 1)
	if c.Root() != credit.Root(h, pool, 1) {
		t.Fatal("root")
	}
	claim := k.Claim(1, testutil.P("alice", 100))
	c1 := mk(c.Root(), claim)
	toBob := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 30), testutil.P("alice2", 70))
	toCarol := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("carol", 100))
	c2 := mk(c1.Hash(s), toBob)
	r2 := mk(c1.Hash(s), toCarol)

	if _, _, err := c.Add(c2); !errors.Is(err, creditchain.ErrOrphan) {
		t.Fatalf("orphan: %v", err)
	}
	for _, e := range []*credit.Entry{c1, c2, r2} {
		if _, known, err := c.Add(e); err != nil || known {
			t.Fatalf("add: %v %v", known, err)
		}
	}
	if _, known, _ := c.Add(c1); !known {
		t.Fatal("c1 not known")
	}
	// After C2, alice's portion is spent: a payment of it after C2 fails.
	late := mk(c2.Hash(s), toCarol)
	if _, _, err := c.Add(late); err == nil {
		t.Fatal("a double spend on one branch was taken")
	}
	// The state after each rival shows its own payment.
	v, err := c.View(c2.Hash(s))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := v.Unspent(tx.Input{TID: toBob.TID(h), Index: 0}); !ok {
		t.Fatal("bob's portion missing after C2")
	}
	v, _ = c.View(r2.Hash(s))
	if _, ok := v.Unspent(tx.Input{TID: toBob.TID(h), Index: 0}); ok {
		t.Fatal("bob's portion present after the rival")
	}
	if _, ok := v.Unspent(tx.Input{TID: toCarol.TID(h), Index: 0}); !ok {
		t.Fatal("carol's portion missing after the rival")
	}
	// A credit entry with a child cannot be dropped; a leaf can, and the
	// state moves off it.
	if c.Drop(c1.Hash(s)) {
		t.Fatal("dropped an entry with children")
	}
	if !c.Drop(r2.Hash(s)) || c.Has(r2.Hash(s)) || c.Len() != 2 {
		t.Fatal("drop a leaf")
	}
	v, _ = c.View(c2.Hash(s))
	if _, ok := v.Unspent(tx.Input{TID: toBob.TID(h), Index: 0}); !ok {
		t.Fatal("state after drop")
	}
	// Another credit's entry is refused.
	other := creditchain.New(s, 2)
	if _, _, err := other.Add(c1); !errors.Is(err, creditchain.ErrOtherCredit) {
		t.Fatalf("other credit: %v", err)
	}
}

// AddPaying asks for the roll cost of a new entry whose previous is held,
// before it is checked; over the budget nothing is held, and free again
// the same entry is taken (Black's C6, D254).
func TestAddPayingDefersOverBudget(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	mk := func(prev hash.Hash, txs ...*tx.Tx) *credit.Entry {
		e, _, err := credit.Build(context.Background(), s, 1, prev, txs, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	c := creditchain.New(s, 1)
	claim := k.Claim(1, testutil.P("alice", 100))
	c1 := mk(c.Root(), claim)
	c2 := mk(c1.Hash(s), k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100)))
	r1 := mk(c.Root(), k.Claim(1, testutil.P("dave", 100)))
	for _, e := range []*credit.Entry{c1, c2} {
		if _, _, err := c.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	var asked uint64
	if _, _, err := c.AddPaying(r1, func(n uint64) bool { asked = n; return false }); !errors.Is(err, creditchain.ErrOverBudget) {
		t.Fatalf("over budget: %v", err)
	}
	// The state stands after c1, where c2 was checked: one entry and its
	// claim back to the root.
	if asked != 2 || c.Has(r1.Hash(s)) {
		t.Fatalf("asked %d, held %v", asked, c.Has(r1.Hash(s)))
	}
	// A known entry is never charged.
	if _, known, err := c.AddPaying(c2, func(uint64) bool { t.Fatal("charged a known entry"); return false }); err != nil || !known {
		t.Fatalf("known: %v %v", known, err)
	}
	if _, known, err := c.AddPaying(r1, nil); err != nil || known {
		t.Fatalf("free: %v %v", known, err)
	}
}
