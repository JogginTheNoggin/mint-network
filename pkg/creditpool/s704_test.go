package creditpool_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
)

// S7-04 (G17.2c, C7, D351): a pending credit entry kept longer than
// PendingAge, unnamed by a held pool entry, is let go at Prune, in a
// quiet pool too, a chain from its tip back; one sent again is taken and
// kept pending again (one let go is new to the node, not a known item);
// a credit entry a held pool entry names is never let go, whatever its
// age; and a younger child keeps its aged previous entry pending.
func TestS704PendingEntriesPastTheirAgeGoAndComeBack(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	clock := func() time.Time { return now }
	age := 10 * time.Minute
	f := newFixture(t, creditpool.Config{PendingAge: age, Now: clock})

	// D1 is held by pool entry P1; C1 and C2 (C2 builds on C1) are
	// pending only.
	f.credit(t, local, f.d1)
	p1 := f.chain(t, []*credit.Entry{f.d1})[0]
	if r := f.poolEntry(t, local, p1); r.Outcome != poolhist.Extended {
		t.Fatalf("P1: %+v", r)
	}
	f.credit(t, local, f.c1)
	now = now.Add(5 * time.Minute)
	f.credit(t, local, f.c2)
	f.cs.Prune() // P1's spare round

	// At 11 minutes C1 is past its age but C2, built on it, is not: both
	// stay, and nothing else goes.
	now = now.Add(6 * time.Minute)
	if pr := f.cs.Prune(); pr.Pending != 0 {
		t.Fatalf("let go %d before any leaf was past its age", pr.Pending)
	}
	// At 16 minutes C2 is past it too: C2 goes, then C1 from the tip
	// back; D1, named by P1, stays held.
	now = now.Add(5 * time.Minute)
	pr := f.cs.Prune()
	if pr.Pending != 2 {
		t.Fatalf("let go %d pending entries; want C2 and C1", pr.Pending)
	}
	for name, e := range map[string]*credit.Entry{"C1": f.c1, "C2": f.c2} {
		if f.cs.HoldsCredit(0, e.Hash(f.s)) {
			t.Fatalf("%s still held after its age", name)
		}
	}
	if !f.cs.HoldsCredit(0, f.d1.Hash(f.s)) {
		t.Fatal("D1, named by a held pool entry, was let go (C7)")
	}
	// Sent again, C1 is taken as new and kept pending.
	r, err := f.cs.AddCreditEntry(f.c1, local)
	if err != nil || r.Known || !r.Pending {
		t.Fatalf("C1 sent again: %+v %v", r, err)
	}
	// A pending entry younger than its age stays through any Prune.
	if pr := f.cs.Prune(); pr.Pending != 0 || !f.cs.HoldsCredit(0, f.c1.Hash(f.s)) {
		t.Fatalf("C1, kept again just now, let go: %+v", pr)
	}
}
