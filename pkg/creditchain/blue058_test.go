package creditchain_test

import (
	"context"
	"math/rand"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// RED-161: a rival near the root of a long credit reports the roll it
// costs before Add (entries and transactions, to and back), RollCost
// agrees with a count along the tree at random, and Prune lets go of the
// rivals nothing names while the credit's state stays right.
func TestBlue058RollCostAndPrune(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	nonce := uint64(0)
	mk := func(prev hash.Hash, txs ...*tx.Tx) *credit.Entry {
		nonce += 1 << 20
		e, _, err := credit.Build(context.Background(), s, 1, prev, txs, nonce, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	c := creditchain.New(s, 1)
	add := func(e *credit.Entry) hash.Hash {
		t.Helper()
		m, _, err := c.Add(e)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	claim := k.Claim(1, testutil.P("alice", 100))
	first := add(mk(c.Root(), claim))
	const depth = 2000
	honest := []hash.Hash{first}
	head := first
	for range depth {
		head = add(mk(head))
		honest = append(honest, head)
	}
	// Add leaves the state after an entry's previous one; View moves it.
	if _, err := c.View(head); err != nil {
		t.Fatal(err)
	}
	// The state stands at the head: a rival after the claim moves it back
	// over 2,000 empty entries.
	if got := c.RollCost(first); got != depth {
		t.Fatalf("roll to the claim: %d, want %d", got, depth)
	}
	if got := c.RollCost(head); got != 0 {
		t.Fatalf("roll to where the state stands: %d", got)
	}
	var rivals []hash.Hash
	for range 20 {
		rivals = append(rivals, add(mk(first)))
		// The state stands after the claim, where the rival was checked:
		// the next honest entry rolls forward over the whole branch.
		if got, want := c.RollCost(head), uint64(len(honest)-1); got != want {
			t.Fatalf("roll back to the head: %d, want %d", got, want)
		}
		head = add(mk(head))
		honest = append(honest, head)
	}
	if _, err := c.View(head); err != nil {
		t.Fatal(err)
	}
	// To the root: the claim's entry and its transaction too.
	if got := c.RollCost(c.Root()); got != uint64(len(honest))+1 {
		t.Fatalf("roll to the root: %d, want %d", got, len(honest)+1)
	}
	if c.Leaves() != 21 {
		t.Fatalf("%d tips, want 21", c.Leaves())
	}

	// Prune keeps the honest branch only; the state is moved off a dropped
	// rival first.
	if _, err := c.View(rivals[3]); err != nil {
		t.Fatal(err)
	}
	named := map[hash.Hash]bool{}
	for _, m := range honest {
		named[m] = true
	}
	if n := c.Prune(func(m hash.Hash) bool { return named[m] }); n != len(rivals) {
		t.Fatalf("pruned %d, want %d", n, len(rivals))
	}
	if c.Len() != len(honest) || c.Leaves() != 1 {
		t.Fatalf("%d held, %d tips after pruning", c.Len(), c.Leaves())
	}
	for _, r := range rivals {
		if c.Has(r) {
			t.Fatal("a rival was kept")
		}
	}
	// The credit goes on: a payment on the head checks against the state.
	pay := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100))
	add(mk(head, pay))
	// A dropped rival is taken again when asked (pruning only delays).
	add(mk(first))

	// At random: RollCost is the count of steps along the tree.
	r := rand.New(rand.NewSource(1))
	c = creditchain.New(s, 1)
	type info struct {
		parent hash.Hash
		steps  uint64
	}
	at := map[hash.Hash]info{}
	root := c.Root()
	held := []hash.Hash{root}
	cur := root
	stepsOf := func(m hash.Hash) uint64 { return at[m].steps }
	forkOf := func(a, b hash.Hash) hash.Hash {
		on := map[hash.Hash]bool{}
		for x := a; ; x = at[x].parent {
			on[x] = true
			if x == root {
				break
			}
		}
		for x := b; ; x = at[x].parent {
			if on[x] {
				return x
			}
		}
	}
	c1 := mk(root, claim)
	m := add(c1)
	at[m] = info{root, 2}
	held = append(held, m)
	for step := 0; step < 300; step++ {
		prev := held[1+r.Intn(len(held)-1)]
		f := forkOf(cur, prev)
		want := stepsOf(cur) - stepsOf(f) + stepsOf(prev) - stepsOf(f)
		if got := c.RollCost(prev); got != want {
			t.Fatalf("step %d: roll %d, want %d", step, got, want)
		}
		m := add(mk(prev))
		at[m], cur = info{prev, stepsOf(prev) + 1}, prev
		held = append(held, m)
	}
}
