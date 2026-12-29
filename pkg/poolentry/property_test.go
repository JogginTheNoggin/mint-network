package poolentry_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Property tests of the head root (S9-13, G26.3; D436). Each property is
// a check that takes the code under test as a function, run on the real
// code (it must hold) and on a deliberately broken copy (it must fail),
// so the check is shown to catch what it is for.

// headSet is one change of a credit's head.
type headSet struct {
	serial uint64
	head   hash.Hash
}

// rootOf is a way to work out a head root from a pool's initial table and
// a sequence of head changes.
type rootOf func(h hash.Func, pool hash.Hash, start, size uint64, sets []headSet) hash.Hash

// realRoot is the head tree: each change sets the credit's head (Heads).
func realRoot(h hash.Func, pool hash.Hash, start, size uint64, sets []headSet) hash.Hash {
	t, err := poolentry.NewHeads(h, pool, start, size)
	if err != nil {
		panic(err)
	}
	for _, s := range sets {
		t.Set(s.serial, s.head)
	}
	return t.Root()
}

// chainedRoot is a broken copy: it folds each change into the root in the
// order given, as a running hash would, so the same heads reached in
// another order give another root.
func chainedRoot(h hash.Func, pool hash.Hash, start, size uint64, sets []headSet) hash.Hash {
	root := realRoot(h, pool, start, size, nil)
	for _, s := range sets {
		root = poolentry.Node(h, root, poolentry.Leaf(h, pool, s.serial, s.head))
	}
	return root
}

// headRootOrderIndependent checks the property: the head root depends
// only on each credit's head, not on the order the heads were set in.
// For pools of many sizes, a random set of final heads is reached in
// many random orders, each credit set once to its final head or first
// through other heads; every order must give the root of the final heads
// set once, in serial order.
func headRootOrderIndependent(root rootOf) error {
	h := testutil.ExampleSeries().Hash()
	r := rand.New(rand.NewSource(9_13))
	for _, size := range []uint64{1, 2, 3, 4, 7, 8, 32, 33} {
		pool := h([]byte(fmt.Sprint("pool of ", size)))
		start := uint64(r.Intn(1000))
		var final []headSet
		for i := uint64(0); i < size; i++ {
			if r.Intn(4) == 0 {
				continue // left at its credit_root
			}
			final = append(final, headSet{start + i, h([]byte(fmt.Sprint(size, " head ", i)))})
		}
		want := root(h, pool, start, size, final)
		for try := 0; try < 40; try++ {
			var sets []headSet
			for _, s := range final {
				// Some credits pass through earlier heads first.
				for j := r.Intn(3); j > 0; j-- {
					sets = append(sets, headSet{s.serial, h([]byte(fmt.Sprint("earlier ", s.serial, j)))})
				}
			}
			r.Shuffle(len(sets), func(i, j int) { sets[i], sets[j] = sets[j], sets[i] })
			// Each credit's final head comes after its earlier ones; the
			// credits' finals are spread in a random order among the rest.
			for _, i := range r.Perm(len(final)) {
				at := len(sets)
				for k, s := range sets {
					if s.serial == final[i].serial {
						at = k + 1
					}
				}
				at += r.Intn(len(sets) - at + 1)
				sets = append(sets[:at], append([]headSet{final[i]}, sets[at:]...)...)
			}
			if got := root(h, pool, start, size, sets); got != want {
				return fmt.Errorf("pool of %d, order %d: root %v, want %v", size, try, got, want)
			}
		}
	}
	return nil
}

func TestPropertyHeadRootIsOrderIndependent(t *testing.T) {
	if err := headRootOrderIndependent(realRoot); err != nil {
		t.Fatal(err)
	}
	err := headRootOrderIndependent(chainedRoot)
	if err == nil {
		t.Fatal("the check passes a head root that depends on the order: it would not catch one")
	}
	t.Logf("the broken copy is caught: %v", err)
}

// propertyPool is pool 0 of a series of 8 credits in one pool, with a
// history of credit entries ready to include: each credit's claim and a
// spend after it.
type propertyPool struct {
	s      *series.Series
	h      hash.Func
	pool   hash.Hash
	claims []*credit.Entry
	spends []*credit.Entry
}

func newPropertyPool(t *testing.T) *propertyPool {
	t.Helper()
	p := testutil.ExampleParams()
	p.PoolSize, p.MinPools, p.MaxPools = 8, 1, 1
	s := testutil.MustSeries(p)
	h := s.Hash()
	k := testutil.NewKeys(s)
	pp := &propertyPool{s: s, h: h, pool: s.PoolID(0)}
	for serial := uint64(0); serial < 8; serial++ {
		owner := fmt.Sprint("owner ", serial)
		claim := k.Claim(serial, testutil.P(owner, 100))
		c, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, pp.pool, serial), []*tx.Tx{claim}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		sp, _, err := credit.Build(context.Background(), s, serial, c.Hash(s), []*tx.Tx{k.Spend(serial, []testutil.In{k.Out(claim, 0, owner)}, testutil.P("next", 100))}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		pp.claims = append(pp.claims, c)
		pp.spends = append(pp.spends, sp)
	}
	return pp
}

// afterEmpty is a way to work out the head_root of a pool entry that
// includes no credit entry, at a head table.
type afterEmpty func(s *series.Series, heads *poolentry.Heads, previous hash.Hash) hash.Hash

// realAfterEmpty is what Build writes in an empty pool entry.
func realAfterEmpty(s *series.Series, heads *poolentry.Heads, previous hash.Hash) hash.Hash {
	e, _, err := poolentry.Build(context.Background(), s, heads, previous, nil, 0, 1<<16)
	if err != nil {
		panic(err)
	}
	return e.HeadRoot
}

// steppedAfterEmpty is a broken copy: it moves the head root on at every
// pool entry, empty or not, by hashing the root before with the previous
// pool entry.
func steppedAfterEmpty(s *series.Series, heads *poolentry.Heads, previous hash.Hash) hash.Hash {
	return poolentry.Node(s.Hash(), heads.Root(), previous)
}

// emptyRepeatsHeadRoot checks the property: a pool entry that includes no
// credit entry repeats the head root after the pool entry before it, at
// the pool root and after any history, and an empty entry whose head_root
// differs is refused (TE 4.2 rule 3, HR addendum).
func emptyRepeatsHeadRoot(pp *propertyPool, after afterEmpty) error {
	r := rand.New(rand.NewSource(9_13_2))
	for try := 0; try < 24; try++ {
		heads, err := poolentry.HeadsOf(pp.s, 0)
		if err != nil {
			return err
		}
		prev := poolentry.Root(pp.h, pp.pool)
		// A random history: some pool entries with claims, then spends,
		// with empty ones between.
		var steps [][]*credit.Entry
		claimed := r.Perm(8)[:1+r.Intn(8)]
		var claims, spends []*credit.Entry
		for _, i := range claimed {
			claims = append(claims, pp.claims[i])
			if r.Intn(2) == 0 {
				spends = append(spends, pp.spends[i])
			}
		}
		steps = append(steps, claims)
		for i := r.Intn(3); i > 0; i-- {
			steps = append(steps, nil)
		}
		if len(spends) > 0 {
			steps = append(steps, spends)
		}
		steps = append(steps, nil)
		for n, ces := range steps {
			slices.SortFunc(ces, func(a, b *credit.Entry) int { return cmp.Compare(a.Serial, b.Serial) })
			before := heads.Root()
			var e *poolentry.Entry
			if len(ces) == 0 {
				e = &poolentry.Entry{Pool: pp.pool, Previous: prev, HeadRoot: after(pp.s, heads, prev)}
				if e.HeadRoot != before {
					return fmt.Errorf("try %d, pool entry %d: an empty pool entry's head_root %v is not the root before it, %v", try, n, e.HeadRoot, before)
				}
				bad := *e
				bad.HeadRoot = poolentry.Node(pp.h, before, prev)
				if _, _, err := poolentry.Check(pp.s, heads, prev, &bad, nil); !errors.Is(err, poolentry.ErrHeadRoot) {
					return fmt.Errorf("try %d: an empty pool entry with another head_root: %v", try, err)
				}
			} else {
				e, _, err = poolentry.Build(context.Background(), pp.s, heads, prev, ces, 0, 1<<16)
				if err != nil {
					return err
				}
			}
			eh, _, err := poolentry.Check(pp.s, heads, prev, e, ces)
			if err != nil {
				return fmt.Errorf("try %d, pool entry %d: %w", try, n, err)
			}
			for _, ce := range ces {
				heads.Set(ce.Serial, ce.Hash(pp.s))
			}
			if len(ces) == 0 && heads.Root() != before {
				return fmt.Errorf("try %d: the head table moved at an empty pool entry", try)
			}
			prev = eh
		}
	}
	return nil
}

func TestPropertyEmptyPoolEntryRepeatsTheHeadRoot(t *testing.T) {
	pp := newPropertyPool(t)
	if err := emptyRepeatsHeadRoot(pp, realAfterEmpty); err != nil {
		t.Fatal(err)
	}
	err := emptyRepeatsHeadRoot(pp, steppedAfterEmpty)
	if err == nil {
		t.Fatal("the check passes an empty pool entry that moves the head root: it would not catch one")
	}
	t.Logf("the broken copy is caught: %v", err)
}

// The head root of a pool entry does not depend on the order its credit
// entries are given in: Build sorts them by credit_serial_id, so any
// order of the same credit entries gives the same pool entry.
func TestPropertyPoolEntryOfAnyOrderIsTheSame(t *testing.T) {
	pp := newPropertyPool(t)
	heads, err := poolentry.HeadsOf(pp.s, 0)
	if err != nil {
		t.Fatal(err)
	}
	prev := poolentry.Root(pp.h, pp.pool)
	want := poolentry.Plan(pp.s, heads, prev, pp.claims)
	r := rand.New(rand.NewSource(9_13_3))
	for try := 0; try < 40; try++ {
		order := append([]*credit.Entry(nil), pp.claims...)
		r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		got := poolentry.Plan(pp.s, heads, prev, order)
		if got.HeadRoot != want.HeadRoot || fmt.Sprint(got.Credits) != fmt.Sprint(want.Credits) {
			t.Fatalf("order %d: another pool entry", try)
		}
	}
}
