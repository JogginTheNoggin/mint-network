package creditpool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-162: a weak or malformed credit entry or pool entry is refused on
// its own, with no fetch list, before anything it names is asked for; a
// pool entry that passes asks for at most one credit entry per credit.
func TestBlue059FormBeforeMissing(t *testing.T) {
	p := testutil.ExampleParams()
	p.MinEntryStrength = 8
	s := testutil.MustSeries(p)
	h := s.Hash()
	cs := creditpool.New(s, creditpool.Config{}, func(uint64) bool { return true })
	pool := s.PoolID(0)
	random := func(i byte) hash.Hash { return hash.Hash{0xee, i} }

	// A credit entry: weak, after an entry not held.
	weak := &credit.Entry{Pool: pool, Serial: 1, Previous: random(1)}
	for ; weak.Hash(s).Strength() >= 8; weak.Nonce++ {
	}
	r, err := cs.AddCreditEntry(weak, local)
	if !errors.Is(err, credit.ErrWeak) || !creditpool.Invalid(err) || r.Missing || len(r.Want) != 0 {
		t.Fatalf("weak credit entry: %+v %v", r, err)
	}
	// The same with enough work is only missing its previous.
	strong := &credit.Entry{Pool: pool, Serial: 1, Previous: random(1)}
	for ; strong.Hash(s).Strength() < 8; strong.Nonce++ {
	}
	if r, err := cs.AddCreditEntry(strong, local); err != nil || !r.Missing || len(r.Want) != 1 {
		t.Fatalf("strong orphan credit entry: %+v %v", r, err)
	}

	// Pool entries: too many credits, another pool's id, weak, one credit
	// entry twice; none asks for anything.
	many := &poolentry.Entry{Pool: pool, Previous: random(2), HeadRoot: random(3)}
	for i := range 100_000 {
		many.Credits = append(many.Credits, hash.Hash{0xcc, byte(i), byte(i >> 8), byte(i >> 16)})
	}
	grind := func(e *poolentry.Entry, strong bool) *poolentry.Entry {
		for (e.Hash(h).Strength() >= 8) != strong {
			e.Nonce++
		}
		return e
	}
	cases := []struct {
		name string
		e    *poolentry.Entry
		want error
	}{
		{"more credits than the pool", grind(many, true), poolentry.ErrCreditCount},
		{"a pool id of no pool here", grind(&poolentry.Entry{Pool: random(9), Previous: random(2), Credits: []hash.Hash{random(4)}}, true), poolentry.ErrWrongPool},
		{"weak", grind(&poolentry.Entry{Pool: pool, Previous: random(2), Credits: []hash.Hash{random(4), random(5)}}, false), poolentry.ErrWeak},
		{"one credit entry twice", grind(&poolentry.Entry{Pool: pool, Previous: random(2), Credits: []hash.Hash{random(4), random(4)}}, true), poolentry.ErrOrder},
	}
	for _, c := range cases {
		r, err := cs.AddPoolEntry(0, c.e, local)
		// A pool entry of a pool id none of this version's belongs to
		// another history: refused here, never invalid (D260). One of
		// this version's own pool ids is taken in by that pool
		// (RED-165, TestBlue061OwnPoolIDs).
		other := errors.Is(c.want, poolentry.ErrWrongPool)
		if !errors.Is(err, c.want) || creditpool.Invalid(err) == other || creditpool.OtherHistory(err) != other || r.Missing || len(r.Want) != 0 {
			t.Fatalf("%s: %+v %v", c.name, r, err)
		}
	}
	// A well-formed pool entry naming entries not held is missing them,
	// one per credit at most, and its previous.
	ok := grind(&poolentry.Entry{Pool: pool, Previous: random(2), Credits: []hash.Hash{random(4), random(5), random(6), random(7)}}, true)
	if r, err := cs.AddPoolEntry(0, ok, local); err != nil || !r.Missing || len(r.Want) != 5 {
		t.Fatalf("well-formed orphan: %d wants, %v", len(r.Want), err)
	}
}

// RED-163: empty rivals on a credit's head no longer hold the pending set:
// past a credit's share of rivals they are not kept pending, an honest
// payment on the head takes one's place, an entry of another credit is
// kept pending, the honest payment stays pending across Prune, and a run
// of held entries that are not pending asks for a Prune.
func TestBlue059PendingShares(t *testing.T) {
	f := newFixture(t, creditpool.Config{MaxPending: 64})
	// Credit 1's head is C1.
	f.credit(t, local, f.c1)
	f.poolEntry(t, local, f.chain(t, []*credit.Entry{f.c1})[0])
	f.cs.Prune()
	c1 := f.c1.Hash(f.s)
	empty := func(i uint64) *credit.Entry {
		e, _, err := credit.Build(context.Background(), f.s, 1, c1, nil, i<<20, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	kept := 0
	var due bool
	for i := range uint64(100) {
		r, err := f.cs.AddCreditEntry(empty(i+1), local)
		if err != nil || r.Missing {
			t.Fatalf("rival %d: %+v %v", i, r, err)
		}
		if r.Pending {
			kept++
		}
		due = due || r.PruneDue
	}
	if kept != creditpool.DefaultPendingRivals {
		t.Fatalf("%d empty rivals kept pending, want %d", kept, creditpool.DefaultPendingRivals)
	}
	if !due {
		t.Fatal("96 held entries that are not pending did not ask for a Prune")
	}
	// The honest payment on the head puts out an empty rival.
	r, err := f.cs.AddCreditEntry(f.c2, local)
	if err != nil || !r.Pending || r.Evicted == nil {
		t.Fatalf("honest payment: %+v %v", r, err)
	}
	// Another credit's claim is pending.
	if r, err := f.cs.AddCreditEntry(f.d1, local); err != nil || !r.Pending {
		t.Fatalf("another credit: %+v %v", r, err)
	}
	f.cs.Prune()
	c2 := f.c2.Hash(f.s)
	if r, err := f.cs.AddCreditEntry(f.c2, local); err != nil || !r.Known || !r.Pending {
		t.Fatalf("the honest payment after Prune: %+v %v", r, err)
	}
	if !f.cs.HoldsCredit(0, c2) {
		t.Fatal("the honest payment was dropped")
	}

	// A full pool: a credit with fewer pending entries takes a place from
	// the most crowded one, and an empty entry never puts out one that
	// pays.
	g := newFixture(t, creditpool.Config{MaxPending: 8, PendingRivals: 100, PendingPerCredit: 100})
	g.credit(t, local, g.c1)
	g.poolEntry(t, local, g.chain(t, []*credit.Entry{g.c1})[0])
	g.cs.Prune()
	gc1 := g.c1.Hash(g.s)
	for i := range uint64(8) {
		e, _, _ := credit.Build(context.Background(), g.s, 1, gc1, nil, (i+1)<<20, 1<<16)
		if r, err := g.cs.AddCreditEntry(e, local); err != nil || !r.Pending {
			t.Fatalf("filling: %+v %v", r, err)
		}
	}
	if r, err := g.cs.AddCreditEntry(g.d1, local); err != nil || !r.Pending || r.Evicted == nil {
		t.Fatalf("a fresh credit in a full pool: %+v %v", r, err)
	}
	e, _, _ := credit.Build(context.Background(), g.s, 1, gc1, nil, 99<<20, 1<<16)
	if r, err := g.cs.AddCreditEntry(e, local); err != nil || r.Pending {
		t.Fatalf("one more empty rival in a full pool: %+v %v", r, err)
	}
}
