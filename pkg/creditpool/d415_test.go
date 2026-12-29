package creditpool_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
)

// emptyRun is a run of n credit entries of credit 1, each on the one
// before: C1, its claim, then empty entries.
func (f *fixture) emptyRun(t *testing.T, n int) []*credit.Entry {
	t.Helper()
	prev := f.c1.Hash(f.s)
	out := make([]*credit.Entry, 0, n)
	out = append(out, f.c1)
	for i := 1; i < n; i++ {
		e, m, err := credit.Build(context.Background(), f.s, 1, prev, nil, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
		prev = m
	}
	return out
}

// D415 (the D407 backlog row, Black R72 D): a node that builds more than
// PendingPerCredit credit entries of one credit, each named by a pool
// entry it builds and selects, with no Prune in between, keeps building:
// a credit entry leaves the pending set once a selected pool entry names
// it, so its credit's next entry always has a place and the builder never
// runs out of work (before D415 the 65th was turned away and the builder
// stalled with ErrNothingToBuild until a Prune).
func TestD415BuilderKeepsGoingPastPendingPerCredit(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	n := 2*creditpool.DefaultPendingPerCredit + 8
	run := f.emptyRun(t, n)
	for i, ce := range run {
		r, err := f.cs.AddCreditEntry(ce, local)
		if err != nil || !r.Pending || r.Evicted != nil {
			t.Fatalf("credit entry %d: %+v %v, want kept pending with nothing let go", i+1, r, err)
		}
		plan, names, err := f.cs.PlanPoolEntry(0)
		if err != nil {
			t.Fatalf("plan %d: %v (the builder stalled)", i+1, err)
		}
		if len(names) != 1 || names[0] != ce {
			t.Fatalf("plan %d names %d entries, want credit entry %d", i+1, len(names), i+1)
		}
		pe, _, err := poolentry.Grind(context.Background(), f.s, plan, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		if r := f.poolEntry(t, local, pe); r.Outcome != poolhist.Extended {
			t.Fatalf("pool entry %d: %+v", i+1, r)
		}
		// Named by a selected pool entry: out of the pending set, still
		// held in its chain (C7).
		if !f.cs.HoldsCredit(0, ce.Hash(f.s)) {
			t.Fatalf("credit entry %d not held after its pool entry", i+1)
		}
		if _, _, err := f.cs.PlanPoolEntry(0); err != creditpool.ErrNothingToBuild {
			t.Fatalf("after pool entry %d: %v, want nothing left pending", i+1, err)
		}
	}
	head, err := f.cs.Head(1)
	if err != nil || head != run[n-1].Hash(f.s) {
		t.Fatalf("credit 1's head %x %v, want the last of the run", head, err)
	}
	// A Prune then has nothing pending to let go and keeps every entry a
	// held pool entry names.
	if pr := f.cs.Prune(); pr.Pending != 0 || pr.CreditEntries != 0 {
		t.Fatalf("Prune after the run: %+v", pr)
	}
}

// D416 (Black R72 D): a credit entry the pending set turns away (the 65th
// pending entry of one credit, at DefaultPendingPerCredit) is only
// delayed, never lost. Held in its chain until a Prune, a pool entry that
// names it is taken at once; once a Prune has let it go, that pool entry
// asks for it (Missing, Want) and is taken when it comes again, and the
// node's own builder can build on it once the entries before it are
// selected (D415).
func TestD416TurnedAwayCreditEntryIsOnlyADelay(t *testing.T) {
	per := creditpool.DefaultPendingPerCredit
	for _, pruned := range []bool{false, true} {
		name := "held"
		if pruned {
			name = "pruned"
		}
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, creditpool.Config{})
			run := f.emptyRun(t, per+1)
			for i, ce := range run[:per] {
				if r, err := f.cs.AddCreditEntry(ce, local); err != nil || !r.Pending {
					t.Fatalf("credit entry %d: %+v %v", i+1, r, err)
				}
			}
			last := run[per]
			m := last.Hash(f.s)
			r, err := f.cs.AddCreditEntry(last, local)
			if err != nil || r.Pending || r.Missing || r.Known {
				t.Fatalf("entry %d: %+v %v, want held but turned away from the pending set", per+1, r, err)
			}
			if !f.cs.HoldsCredit(0, m) {
				t.Fatal("the turned-away entry is not held in its chain")
			}
			if pruned {
				f.cs.Prune()
				if f.cs.HoldsCredit(0, m) {
					t.Fatal("the turned-away entry is still held after a Prune")
				}
			}
			// A peer's history names the run, one credit entry per pool
			// entry.
			steps := make([][]*credit.Entry, len(run))
			for i, ce := range run {
				steps[i] = []*credit.Entry{ce}
			}
			pes := f.chain(t, steps...)
			for i, pe := range pes[:per] {
				if r := f.poolEntry(t, local, pe); r.Outcome != poolhist.Extended {
					t.Fatalf("pool entry %d: %+v", i+1, r)
				}
			}
			if pruned {
				r := f.poolEntry(t, local, pes[per])
				want := creditpool.Want{Kind: creditpool.WantCreditEntry, Hash: m}
				if !r.Missing || len(r.Want) != 1 || r.Want[0] != want {
					t.Fatalf("pool entry naming the let-go entry: %+v, want it asked for", r)
				}
				// It comes again: kept pending now, so the node's own
				// builder can name it too.
				cr, err := f.cs.AddCreditEntry(last, local)
				if err != nil || !cr.Pending {
					t.Fatalf("sent again: %+v %v, want kept pending", cr, err)
				}
				_, names, err := f.cs.PlanPoolEntry(0)
				if err != nil || len(names) != 1 || names[0].Hash(f.s) != m {
					t.Fatalf("own builder on the entry sent again: %v %v", names, err)
				}
			}
			if r := f.poolEntry(t, local, pes[per]); r.Missing || r.Outcome != poolhist.Extended {
				t.Fatalf("pool entry naming entry %d: %+v", per+1, r)
			}
			if head, err := f.cs.Head(1); err != nil || head != m {
				t.Fatalf("credit 1's head %x %v, want entry %d", head, err, per+1)
			}
		})
	}
}

// D415: when the selected history switches, the credit entries of the
// pool entries no longer selected that the new history leaves out, and
// that build on their credit's head there, are kept pending again, so the
// node's builder names them on the new history; the ones the new history
// includes stay out of the pending set. Here the switch comes from a
// layer (AddLayer).
func TestD415SwitchKeepsDisplacedEntriesPending(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	f.credit(t, local, f.c1, f.d1)
	p1 := f.chain(t, []*credit.Entry{f.c1, f.d1})[0]
	if r := f.poolEntry(t, local, p1); r.Outcome != poolhist.Extended {
		t.Fatalf("P1: %+v", r)
	}
	if _, _, err := f.cs.PlanPoolEntry(0); err != creditpool.ErrNothingToBuild {
		t.Fatalf("after P1: %v, want C1 and D1 out of the pending set", err)
	}
	// R1 {C1}, a rival that leaves D1 out, made heavier by a layer.
	r1 := f.chain(t, []*credit.Entry{f.c1})[0]
	if r := f.poolEntry(t, local, r1); r.Outcome != poolhist.Inactive {
		t.Fatalf("R1: %+v", r)
	}
	rh := r1.Hash(f.h)
	r, counted, err := f.cs.AddLayer(0, f.layer(t, layer.LevelPoolEntry, rh, 20))
	if err != nil || !counted || r.Outcome != poolhist.Switched {
		t.Fatalf("layer on R1: %+v %v %v", r, counted, err)
	}
	if f.tip(t) != rh {
		t.Fatal("R1 not selected")
	}
	plan, names, err := f.cs.PlanPoolEntry(0)
	if err != nil || len(names) != 1 || names[0] != f.d1 {
		t.Fatalf("plan on R1: %v %v, want D1 (displaced, pending again)", names, err)
	}
	if plan.Previous != rh {
		t.Fatal("the plan does not build on R1")
	}
	// C1, which R1 includes, is not pending: it is named once.
	for _, ce := range names {
		if ce.Hash(f.s) == f.c1.Hash(f.s) {
			t.Fatal("C1 kept pending though R1 includes it")
		}
	}
}
