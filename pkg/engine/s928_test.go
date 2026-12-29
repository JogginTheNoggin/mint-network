package engine_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S9-28 step 0 (Black's term 1, D522): main's engine, with no change,
// already takes a rival claim made on the credit path and selects it when
// heavier. On pool 1 of the example series, P1 holds m4.1, the claim of
// credit 4 to alice, on the credit's root. r4.1 claims credit 4 to
// mallory, also on credit_root(4): a credit entry on an earlier credit
// head (the root, before the held claim). R1, on the pool root, names it.
//
//   - Both are taken: the credit entry's checks (the credit entry design:
//     its Previous is a held entry of the credit's chain or its root, its
//     transactions valid there, the claim against the credit's root) and
//     the pool entry's (the pool entry design: its Previous a held pool
//     entry or the pool root, its head table and head root at that point)
//     hold for it as for any rival, such as PP 11.4's r4.2.
//   - R1 is kept while lighter and P1 stays selected (PO: the heaviest
//     history after the fork; D248: strictly heavier, so a tie keeps the
//     held one, poolhist.TestTieKeepsTheHeldHistory).
//   - Once R1's history is heavier, from layers on R1 (pool entry level)
//     or on r4.1 (credit entry level, G3.6: a credit entry's layers count
//     in the pool entries that name it), R1 is selected and credit 4 is
//     held by mallory: alice's claim is void on the selected history.
func TestS928ARivalClaimOnTheCreditPathIsTakenAndSelected(t *testing.T) {
	for _, at := range []struct {
		name  string
		level layer.Level
	}{{"pool-entry layers", layer.LevelPoolEntry}, {"credit-entry layers", layer.LevelCreditEntry}} {
		t.Run(at.name, func(t *testing.T) {
			s := testutil.ExampleSeries()
			w := newWorked(t, s, 1)
			k, P := w.keys, testutil.P
			cr, lp := layer.LevelCreditEntry, layer.LevelPoolEntry
			root := poolentry.Root(w.h, w.pid)

			m41e, m41 := w.credit(4, w.root(4), k.Claim(4, P("alice", 100)))
			w.worth(cr, m41, 1)
			_, p1, _ := w.pool(heads{}, root, m41e)
			w.worth(lp, p1, 8)
			if w.tip() != p1 {
				t.Fatal("P1 not selected")
			}
			w.holds(4, map[string]uint64{"alice": 100})

			// The rival claim, on the credit's root, and the pool entry
			// naming it, on the pool root: both taken.
			r41e, r41 := w.credit(4, w.root(4), k.Claim(4, P("mallory", 100)))
			w.worth(cr, r41, 1)
			_, r1, _ := w.pool(heads{}, root, r41e)

			// Lighter: kept, not selected.
			target := r1
			if at.level == cr {
				target = r41
			}
			if sw := w.worth(at.level, target, 4); sw != nil || w.tip() != p1 {
				t.Fatal("the lighter rival claim was selected")
			}
			w.weighs("P1", p1, units(9, p1, m41))
			w.weighs("R1 at 5", r1, units(5, r1, r41))
			w.holds(4, map[string]uint64{"alice": 100})

			// Heavier: selected; credit 4 is mallory's.
			if sw := w.worth(at.level, target, 8); sw == nil || w.tip() != r1 {
				t.Fatal("the heavier rival claim was not selected")
			}
			w.weighs("R1 at 13", r1, units(13, r1, r41))
			w.holds(4, map[string]uint64{"mallory": 100})
			if head, err := w.cp().Head(4); err != nil || head != r41 {
				t.Fatalf("credit 4's head %v, want r4.1 (%v)", head, err)
			}
		})
	}
}

// S9-28's builder hook (D522): a credit entry on a credit's head after a
// chosen held pool entry, and a pool entry on that pool entry naming it,
// built from what the node holds and taken in through the same checks.
// P1 holds the claim of credit 5, P2 on it the claim of credit 4. Before
// credit 4's claim is P1 (engine.BeforeClaim); credit 5's head there is
// m5.1 and credit 4's is its root, so the rival claim r4.1 and R2 on P1
// are built there and taken in as a rival, and selected once heavier.
func TestS928TheBuilderHookBuildsOnAnEarlierPoolEntry(t *testing.T) {
	s := testutil.ExampleSeries()
	w := newWorked(t, s, 1)
	k, P := w.keys, testutil.P
	cr, lp := layer.LevelCreditEntry, layer.LevelPoolEntry
	root := poolentry.Root(w.h, w.pid)
	ctx := context.Background()

	m51e, m51 := w.credit(5, w.root(5), k.Claim(5, P("bob", 100)))
	_, p1, at1 := w.pool(heads{}, root, m51e)
	m41e, m41 := w.credit(4, w.root(4), k.Claim(4, P("alice", 100)))
	_, p2, _ := w.pool(at1, p1, m41e)
	w.worth(lp, p2, 8)
	if w.tip() != p2 {
		t.Fatal("P2 not selected")
	}
	c4, c5 := s.Credit(4), s.Credit(5)
	if par, err := w.e.BeforeClaim(w.id, c4); err != nil || par != p1 {
		t.Fatalf("before credit 4's claim: %v (%v), want P1", par, err)
	}
	if par, err := w.e.BeforeClaim(w.id, c5); err != nil || par != root {
		t.Fatalf("before credit 5's claim: %v (%v), want the pool root", par, err)
	}
	if _, err := w.e.BeforeClaim(w.id, s.Credit(6)); !errors.Is(err, engine.ErrNoClaimHeld) {
		t.Fatalf("before an unclaimed credit's claim: %v", err)
	}
	for _, c := range []struct {
		m      uint64
		parent hash.Hash
		want   hash.Hash
	}{{5, p1, m51}, {4, p1, w.root(4)}, {4, p2, m41}, {5, root, w.root(5)}} {
		if head, err := w.e.CreditHeadAt(w.id, s.Credit(c.m), c.parent); err != nil || head != c.want {
			t.Fatalf("credit %d's head at %v: %v (%v), want %v", c.m, c.parent, head, err, c.want)
		}
	}
	if _, err := w.e.CreditHeadAt(w.id, c4, m41); !errors.Is(err, engine.ErrParentNotHeld) {
		t.Fatalf("a parent that is no pool entry: %v", err)
	}

	r41e, r41, err := w.e.BuildCreditEntryOn(ctx, w.id, c4, p1, []*tx.Tx{k.Claim(4, P("mallory", 100))}, 0, 1<<20)
	if err != nil || r41e.Previous != w.root(4) {
		t.Fatalf("r4.1: %v, previous %v", err, r41e.Previous)
	}
	if _, err := w.e.AddCreditEntry(w.id, r41e, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	r2e, r2, err := w.e.BuildPoolEntryOn(ctx, w.id, w.pid, p1, []*credit.Entry{r41e}, 0, 1<<20)
	if err != nil || r2e.Previous != p1 {
		t.Fatalf("R2: %v", err)
	}
	rs, err := w.e.AddPoolPage(w.id, []*poolentry.Entry{r2e}, creditpool.Sender{})
	if err != nil || len(rs) != 1 || rs[0].Pool.Missing || rs[0].Unknown {
		t.Fatalf("R2 not taken: %+v %v", rs, err)
	}
	if w.tip() != p2 {
		t.Fatal("the lighter rival was selected")
	}
	if sw := w.worth(cr, r41, 12); sw == nil || w.tip() != r2 {
		t.Fatal("the heavier rival was not selected")
	}
	w.holds(4, map[string]uint64{"mallory": 100})
	w.holds(5, map[string]uint64{"bob": 100})
}

// S9-28, Black's term 3 on ties (D248): a rival claim that ties alice's
// claim after the fork is kept and not selected; the held history stays.
// P1 names m4.1 (alice), R1 names r4.1 (mallory), both on the pool root,
// with no layers, and each pair's hashes of equal strength, so the two
// histories weigh the same. Taken in either order, the one held first
// stays selected. Among several new rivals that tie with each other the
// lower tip hash wins (D248, D257); that choice is poolhist's and the
// tally's (TestTieKeepsTheHeldHistory), the same for every rival.
func TestS928ATiedRivalClaimKeepsTheHeldHistory(t *testing.T) {
	s := testutil.ExampleSeries()
	ctx := context.Background()
	k, P := testutil.NewKeys(s), testutil.P
	h := s.Hash()
	pid := s.PoolID(1)
	root := poolentry.Root(h, pid)
	croot := credit.Root(h, pid, 4)
	alice, mallory := k.Claim(4, P("alice", 100)), k.Claim(4, P("mallory", 100))
	m41e, m41, err := credit.Build(ctx, s, 4, croot, []*tx.Tx{alice}, 0, 1<<20)
	must(t, err)
	var r41e *credit.Entry
	var r41 hash.Hash
	for start := uint64(0); ; start = r41e.Nonce + 1 {
		r41e, r41, err = credit.Build(ctx, s, 4, croot, []*tx.Tx{mallory}, start, 1<<20)
		must(t, err)
		if r41.Strength() == m41.Strength() {
			break
		}
	}
	heads, err := poolentry.HeadsOf(s, 1)
	must(t, err)
	p1e, p1, err := poolentry.Build(ctx, s, heads, root, []*credit.Entry{m41e}, 0, 1<<20)
	must(t, err)
	var r1e *poolentry.Entry
	var r1 hash.Hash
	for start := uint64(0); ; start = r1e.Nonce + 1 {
		r1e, r1, err = poolentry.Build(ctx, s, heads, root, []*credit.Entry{r41e}, start, 1<<20)
		must(t, err)
		if r1.Strength() == p1.Strength() {
			break
		}
	}
	for _, order := range [][2]bool{{false, true}, {true, false}} {
		e := engine.New(engine.DefaultConfig())
		e.AddSeries(s)
		must(t, e.FollowPool(s.ID(), 1))
		first := p1
		for _, rival := range order {
			ce, pe := m41e, p1e
			if rival {
				ce, pe = r41e, r1e
			}
			_, err := e.AddCreditEntry(s.ID(), ce, creditpool.Sender{})
			must(t, err)
			_, err = e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{})
			must(t, err)
		}
		if order[0] {
			first = r1
		}
		cp, _ := e.CreditPools(s.ID())
		wa, _ := cp.WeightOf(p1)
		wb, _ := cp.WeightOf(r1)
		if wa.Cmp(wb) != 0 {
			t.Fatalf("the histories do not tie: %v and %v", wa, wb)
		}
		if tip, _, _ := cp.Selected(1); tip != first {
			t.Fatalf("a tie moved the selected history off the one held first")
		}
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
