package creditpool_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
)

// RED-206 (D352, Black C35): PruneAged, the node's timer, lets go pending
// entries past their age without a Prune, from the tip back; a credit
// entry a held pool entry names stays (C7); one let go and sent again is
// taken as new, not as known (C12.3); and the pool entries taken since
// the last Prune keep their spare round through any number of ticks
// (C9.3, C23): only the next real Prune uses it.
func TestBlue093AgedPendingEntriesGoOnTheTimerAlone(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	clock := func() time.Time { return now }
	f := newFixture(t, creditpool.Config{PendingAge: 10 * time.Minute, Now: clock})

	f.credit(t, local, f.d1)
	p1 := f.chain(t, []*credit.Entry{f.d1})[0]
	if r := f.poolEntry(t, local, p1); r.Outcome != poolhist.Extended {
		t.Fatalf("P1: %+v", r)
	}
	f.credit(t, local, f.c1, f.c2)
	if f.cs.Fresh(0) != 1 {
		t.Fatalf("fresh %d, want P1", f.cs.Fresh(0))
	}
	// Young: a tick lets nothing go.
	if pr := f.cs.PruneAged(); pr.Pending != 0 || pr.CreditEntries != 0 {
		t.Fatalf("young entries let go: %+v", pr)
	}
	now = now.Add(11 * time.Minute)
	pr := f.cs.PruneAged()
	// D1 left the pending set when P1 was selected (D415) and, named by
	// P1, stays in its chain; C2 and C1 leave both.
	if pr.Pending != 2 || pr.CreditEntries != 2 {
		t.Fatalf("tick past the age: %+v, want C2 and C1 let go and dropped from the chain", pr)
	}
	for name, e := range map[string]*credit.Entry{"C1": f.c1, "C2": f.c2} {
		if f.cs.HoldsCredit(0, e.Hash(f.s)) {
			t.Fatalf("%s still held after its age", name)
		}
	}
	if !f.cs.HoldsCredit(0, f.d1.Hash(f.s)) || !f.cs.HoldsPool(0, p1.Hash(f.h)) {
		t.Fatal("D1 or P1 let go by the age drop (C7)")
	}
	for i := 0; i < 5; i++ {
		f.cs.PruneAged()
	}
	if f.cs.Fresh(0) != 1 {
		t.Fatalf("ticks used P1's spare round: fresh %d", f.cs.Fresh(0))
	}
	// Sent again, C1 is new to the node and kept pending.
	r, err := f.cs.AddCreditEntry(f.c1, local)
	if err != nil || r.Known || !r.Pending {
		t.Fatalf("C1 sent again: %+v %v", r, err)
	}
	// Only a real Prune uses the spare round.
	f.cs.Prune()
	if f.cs.Fresh(0) != 0 {
		t.Fatalf("Prune left fresh %d", f.cs.Fresh(0))
	}
}

// RED-206 (C35.3): a credit entry's arrival time (Sender.At) sets its age,
// so one logged long ago goes at the first tick after a restart; a zero
// time, or one ahead of the clock, counts as now, never as past its age.
func TestBlue093ArrivalTimeSetsThePendingAge(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	clock := func() time.Time { return now }
	f := newFixture(t, creditpool.Config{PendingAge: 10 * time.Minute, Now: clock})
	old := creditpool.Sender{At: now.Add(-time.Hour)}
	if r, err := f.cs.AddCreditEntry(f.c1, old); err != nil || !r.Pending {
		t.Fatalf("C1: %+v %v", r, err)
	}
	for name, at := range map[string]time.Time{"zero": {}, "ahead": now.Add(240 * time.Hour)} {
		if r, err := f.cs.AddCreditEntry(f.d1, creditpool.Sender{At: at}); err != nil || !r.Pending && !r.Known {
			t.Fatalf("D1 (%s): %+v %v", name, r, err)
		}
	}
	if pr := f.cs.PruneAged(); pr.Pending != 1 || f.cs.HoldsCredit(0, f.c1.Hash(f.s)) {
		t.Fatalf("tick: %+v, want only C1 (logged an hour ago) let go", pr)
	}
	if !f.cs.HoldsCredit(0, f.d1.Hash(f.s)) {
		t.Fatal("D1, with no time or one ahead, let go as aged")
	}
	now = now.Add(11 * time.Minute)
	if pr := f.cs.PruneAged(); pr.Pending != 1 {
		t.Fatalf("D1 past its age from arrival: %+v", pr)
	}
}
