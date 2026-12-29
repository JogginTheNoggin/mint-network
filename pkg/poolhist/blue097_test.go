package poolhist_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-214 (BLUE-097, Black C41.2), Red's "Test to keep": at depth 20,000
// a head proof as of the oldest pool entry is refused within a window
// (the view token's bound) without moving the head table, any held one is
// served with no window (the full token) byte for byte as the head table
// stood there, and either way the head table stands at the tip when it
// returns, so the next Heads() rolls nothing. A rival pool entry is
// outside any window, and one within it is served.
func TestBlue097ProofWindowAndTheTableBackAtTheTip(t *testing.T) {
	const depth = 20_000
	s := testutil.ExampleSeries()
	heads, _ := poolentry.HeadsOf(s, 0)
	root := poolentry.Root(s.Hash(), s.PoolID(0))
	first, _ := s.PoolRange(0)
	serial := first + 1
	links := chain(t, s, heads, root, 1, 0)
	// What the head table says as of the oldest pool entry.
	oldHead, _ := heads.Head(serial)
	oldSib, _ := heads.Proof(serial)
	oldHash := links[0].e.Hash(s.Hash())
	links = append(links, chain(t, s, heads, oldHash, depth-1, 0)...)
	fresh, _ := poolentry.HeadsOf(s, 0)
	rival := chain(t, s, fresh, root, 1, 1)[0]

	p, err := poolhist.New(s, 0, tally.New(s.Hash(), 0))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range links {
		if _, _, err := p.Add(l.e, l.ces); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := p.Add(rival.e, rival.ces); err != nil {
		t.Fatal(err)
	}
	p.Heads() // a reader has moved the lazy table to the tip
	if !p.AtTip() {
		t.Fatal("the head table is not at the tip before the reads")
	}

	start := time.Now()
	if _, _, err := p.Proof(serial, oldHash, 64); !errors.Is(err, poolhist.ErrProofTooOld) {
		t.Fatalf("the oldest within 64: %v, want ErrProofTooOld", err)
	}
	if d := time.Since(start); d > time.Millisecond {
		t.Errorf("the refusal took %v", d)
	}
	if !p.AtTip() {
		t.Fatal("a refused read moved the head table")
	}
	if _, _, err := p.Proof(serial, rival.e.Hash(s.Hash()), 1<<30); !errors.Is(err, poolhist.ErrProofTooOld) {
		t.Fatalf("a rival pool entry within a window: %v", err)
	}

	pr, pe, err := p.Proof(serial, oldHash, -1)
	if err != nil {
		t.Fatal(err)
	}
	want := poolentry.Proof{Pool: s.PoolID(0), Serial: serial, PoolEntry: oldHash, Head: oldHead, Siblings: oldSib}
	if !reflect.DeepEqual(pr, want) || pe != links[0].e {
		t.Fatalf("no window: %+v, want %+v", pr, want)
	}
	if !p.AtTip() {
		t.Fatal("after a proof as of the oldest, the head table is not at the tip: the next Heads() pays the roll")
	}

	// Within the window: the 64th pool entry below the tip is served, the
	// 65th is not.
	in := links[depth-1-64].e.Hash(s.Hash())
	out := links[depth-1-65].e.Hash(s.Hash())
	if _, _, err := p.Proof(serial, in, 64); err != nil {
		t.Fatalf("64 below the tip: %v", err)
	}
	if _, _, err := p.Proof(serial, out, 64); !errors.Is(err, poolhist.ErrProofTooOld) {
		t.Fatalf("65 below the tip: %v", err)
	}
	if _, _, err := p.Proof(serial, hash.Hash{}, 0); err != nil {
		t.Fatalf("the tip with window 0: %v", err)
	}
	if !p.AtTip() {
		t.Fatal("the head table is not at the tip after the reads")
	}
	if _, _, err := p.Proof(serial, hash.Hash{7}, -1); !errors.Is(err, poolhist.ErrNoProof) {
		t.Fatalf("a pool entry not held: %v", err)
	}
}
