package poolentry_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// The head root addendum's example: a pool of 6 credits, serials 600 to
// 605, has depth 3 and 8 leaves, the last two padding.
func TestHeadTreeOfSix(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	pool := h([]byte("a pool"))
	tr := mustHeads(t)(poolentry.NewHeads(h, pool, 600, 6))
	if d := poolentry.Depth(6); d != 3 {
		t.Fatalf("depth %d", d)
	}
	leaf := func(serial uint64) hash.Hash {
		return poolentry.Leaf(h, pool, serial, credit.Root(h, pool, serial))
	}
	n := func(a, b hash.Hash) hash.Hash { return poolentry.Node(h, a, b) }
	e := poolentry.Empty(h, pool)
	C, D := n(leaf(600), leaf(601)), n(leaf(602), leaf(603))
	E, F := n(leaf(604), leaf(605)), n(e, e)
	if want := n(n(C, D), n(E, F)); tr.Root() != want {
		t.Fatal("initial head root")
	}
	// Only 603 changes: L3, D, A and the root.
	head := h([]byte("credit entry of 603"))
	if old := tr.Set(603, head); old != credit.Root(h, pool, 603) {
		t.Fatal("old head")
	}
	D = n(leaf(602), poolentry.Leaf(h, pool, 603, head))
	if want := n(n(C, D), n(E, F)); tr.Root() != want {
		t.Fatal("head root after 603")
	}
	sib, ok := tr.Proof(603)
	if !ok || len(sib) != 3 {
		t.Fatalf("proof %v %d", ok, len(sib))
	}
	p := poolentry.Proof{Pool: pool, Serial: 603, Head: head, Siblings: sib}
	if err := poolentry.CheckProof(h, 600, 6, p, tr.Root()); err != nil {
		t.Fatal(err)
	}
	bad := p
	bad.Head = credit.Root(h, pool, 603)
	if err := poolentry.CheckProof(h, 600, 6, bad, tr.Root()); !errors.Is(err, poolentry.ErrProof) {
		t.Fatalf("old head: %v", err)
	}
	bad = p
	bad.Siblings = sib[:2]
	if err := poolentry.CheckProof(h, 600, 6, bad, tr.Root()); !errors.Is(err, poolentry.ErrSiblings) {
		t.Fatalf("short: %v", err)
	}
	bad = p
	bad.Siblings = append(append([]hash.Hash{}, sib...), e)
	if err := poolentry.CheckProof(h, 600, 6, bad, tr.Root()); !errors.Is(err, poolentry.ErrSiblings) {
		t.Fatalf("long: %v", err)
	}
	// Padding (position 6) and serials outside the pool are refused by
	// position.
	for _, serial := range []uint64{606, 607, 599} {
		bad = p
		bad.Serial = serial
		if err := poolentry.CheckProof(h, 600, 6, bad, tr.Root()); !errors.Is(err, poolentry.ErrOutside) {
			t.Fatalf("serial %d: %v", serial, err)
		}
	}
	// An untouched credit's proof shows its credit_root.
	sib, _ = tr.Proof(600)
	if err := poolentry.CheckProof(h, 600, 6, poolentry.Proof{Pool: pool, Serial: 600, Head: credit.Root(h, pool, 600), Siblings: sib}, tr.Root()); err != nil {
		t.Fatalf("untouched: %v", err)
	}
	// A pool of one credit has depth 0: its root is its leaf.
	one := mustHeads(t)(poolentry.NewHeads(h, pool, 7, 1))
	if one.Root() != leaf(7) {
		t.Fatal("pool of one")
	}
}

// Updating d nodes per changed credit gives the root a fresh tree over the
// same heads gives.
func TestHeadTreeIncremental(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	pool := h([]byte("pool"))
	for _, size := range []uint64{1, 2, 3, 5, 8, 33} {
		a := mustHeads(t)(poolentry.NewHeads(h, pool, 0, size))
		for i := uint64(0); i < size; i += 2 {
			a.Set(i, h([]byte{byte(i)}))
		}
		b := mustHeads(t)(poolentry.NewHeads(h, pool, 0, size))
		for i := size; i > 0; i-- {
			if (i-1)%2 == 0 {
				b.Set(i-1, h([]byte{byte(i - 1)}))
			}
		}
		if a.Root() != b.Root() {
			t.Fatalf("size %d: order changed the root", size)
		}
		for i := uint64(0); i < size; i++ {
			sib, _ := a.Proof(i)
			head, _ := a.Head(i)
			if err := poolentry.CheckProof(h, 0, size, poolentry.Proof{Pool: pool, Serial: i, Head: head, Siblings: sib}, a.Root()); err != nil {
				t.Fatalf("size %d serial %d: %v", size, i, err)
			}
		}
	}
}

// TE 4.2, a pool of the example series (4 credits): P1 includes credit 1's
// claim, P2 its spend and credit 2's claim, P3 is empty.
func TestPoolEntryRules(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	ctx := context.Background()
	mk := func(serial uint64, prev hash.Hash, txs ...*tx.Tx) *credit.Entry {
		e, _, err := credit.Build(ctx, s, serial, prev, txs, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	pool := s.PoolID(0)
	claim1 := k.Claim(1, testutil.P("A", 100))
	c1 := mk(1, credit.Root(h, pool, 1), claim1)
	c2 := mk(1, c1.Hash(s), k.Spend(1, []testutil.In{k.Out(claim1, 0, "A")}, testutil.P("B", 100)))
	d1 := mk(2, credit.Root(h, pool, 2), k.Claim(2, testutil.P("C", 100)))

	heads := mustHeads(t)(poolentry.HeadsOf(s, 0))
	initial := heads.Root()
	root := poolentry.Root(h, pool)
	add := func(prev hash.Hash, ces ...*credit.Entry) (*poolentry.Entry, hash.Hash) {
		t.Helper()
		e, eh, err := poolentry.Build(ctx, s, heads, prev, ces, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := poolentry.Check(s, heads, prev, e, order(ces))
		if err != nil || got != eh {
			t.Fatalf("pool entry: %v", err)
		}
		return e, eh
	}
	p1, h1 := add(root, c1)
	if p1.HeadRoot == initial {
		t.Fatal("head root unchanged")
	}
	afterP1 := heads.Root()
	p2, h2 := add(h1, d1, c2) // built in any order, listed by serial
	if p2.Credits[0] != c2.Hash(s) || p2.Credits[1] != d1.Hash(s) {
		t.Fatal("not in serial order")
	}
	p3, _ := add(h2)
	if p3.HeadRoot != p2.HeadRoot {
		t.Fatal("an empty pool entry must repeat the head root")
	}

	// Failures leave the table as it was.
	before := heads.Root()
	fails := []struct {
		name string
		prev hash.Hash
		e    *poolentry.Entry
		ces  []*credit.Entry
		want error
	}{
		{"already included", h2, &poolentry.Entry{Pool: pool, Previous: h2, Credits: []hash.Hash{c1.Hash(s)}, HeadRoot: before}, []*credit.Entry{c1}, poolentry.ErrNotHead},
		{"wrong head root", h2, &poolentry.Entry{Pool: pool, Previous: h2, HeadRoot: initial}, nil, poolentry.ErrHeadRoot},
		{"wrong previous", h2, &poolentry.Entry{Pool: pool, Previous: h1, HeadRoot: before}, nil, poolentry.ErrPrevious},
		{"other pool", h2, &poolentry.Entry{Pool: s.PoolID(1), Previous: h2, HeadRoot: before}, nil, poolentry.ErrWrongPool},
		{"missing", h2, &poolentry.Entry{Pool: pool, Previous: h2, Credits: []hash.Hash{c2.Hash(s)}, HeadRoot: before}, nil, poolentry.ErrMissing},
	}
	for _, f := range fails {
		if _, _, err := poolentry.Check(s, heads, f.prev, f.e, f.ces); !errors.Is(err, f.want) {
			t.Errorf("%s: %v, want %v", f.name, err, f.want)
		}
		if heads.Root() != before {
			t.Fatalf("%s changed the table", f.name)
		}
	}
	// Two entries of one credit, or out of order, are refused after the
	// first was applied, and the table is put back.
	e1 := mk(1, c2.Hash(s))
	e2 := mk(1, e1.Hash(s))
	if _, _, err := poolentry.Check(s, heads, h2, &poolentry.Entry{Pool: pool, Previous: h2, Credits: []hash.Hash{e1.Hash(s), e2.Hash(s)}, HeadRoot: before}, []*credit.Entry{e1, e2}); !errors.Is(err, poolentry.ErrOrder) {
		t.Fatalf("two of one credit: %v", err)
	}
	if heads.Root() != before {
		t.Fatal("not put back")
	}
	// Undo sets the table back to after P1.
	_, u, err := poolentry.Check(s, heads, h2, p3, nil)
	if err != nil {
		t.Fatal(err)
	}
	heads.Revert(u)
	heads2 := mustHeads(t)(poolentry.HeadsOf(s, 0))
	poolentry.Check(s, heads2, root, p1, []*credit.Entry{c1})
	if heads2.Root() != afterP1 {
		t.Fatal("replay")
	}
	d, err := poolentry.Decode(p2.Encode())
	if err != nil || d.Hash(h) != h2 || len(p2.Encode()) != p2.Size() {
		t.Fatalf("round trip: %v", err)
	}
}

func order(ces []*credit.Entry) []*credit.Entry {
	out := append([]*credit.Entry(nil), ces...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Serial < out[j-1].Serial; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// mustHeads fails the test when a head table cannot be built.
func mustHeads(t *testing.T) func(*poolentry.Heads, error) *poolentry.Heads {
	return func(h *poolentry.Heads, err error) *poolentry.Heads {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
}
