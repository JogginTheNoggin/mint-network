package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// BLUE-101 (RED-222, D521), Black's R1 to R4 on the marks themselves.
func TestBlue101SearchMarkRules(t *testing.T) {
	const d = time.Minute
	t0 := time.Unix(1_000_000, 0)
	tip, other := hash.Hash{1}, hash.Hash{2}
	own, more := weight.OfStrength(10), weight.OfStrength(11)
	lo, lo2, hi, hi2 := weight.OfStrength(3), weight.OfStrength(4), weight.OfStrength(20), weight.OfStrength(21)
	light := searchKey{rng: "r", heavier: false}
	heavy := searchKey{rng: "r", heavier: true}

	var s searchMarks
	if s.skip(light, tip, own, lo, t0, d) {
		t.Fatal("skipped with no mark")
	}
	n, _ := s.begin(light, tip, own, lo, t0, d)
	if s.skip(light, tip, own, lo, t0.Add(time.Second), d) {
		t.Fatal("R3: an unfinished search was skipped")
	}
	s.finish(light, n, true, true, tip, own)
	// R1, R2: a clean lighter search holds whatever the peer states.
	if !s.skip(light, tip, own, lo2, t0.Add(time.Second), d) {
		t.Fatal("R2: a new lighter stated weight reopened the lighter mark")
	}
	if s.skip(light, tip, more, lo, t0.Add(time.Second), d) || s.skip(light, other, own, lo, t0.Add(time.Second), d) {
		t.Fatal("R2: a raise of own weight or a tip move did not reopen it")
	}
	// R4: skips do not extend the mark; it lapses d after its search began.
	for i := 1; i < 60; i++ {
		if !s.skip(light, tip, own, lo, t0.Add(time.Duration(i)*time.Second), d) {
			t.Fatalf("not skipped at %d s", i)
		}
	}
	if s.skip(light, tip, own, lo, t0.Add(d), d) {
		t.Fatal("R4: the mark held past d after its search started")
	}
	// A search that brought something is not clean.
	n, _ = s.begin(light, tip, own, lo, t0, d)
	s.finish(light, n, false, true, tip, more)
	if s.skip(light, tip, more, lo, t0.Add(time.Second), d) {
		t.Fatal("a lighter search that brought something new kept a skip")
	}

	// R3, heavier: unbacked (goal not reached) holds whatever is stated,
	// while own tip and weight are unchanged.
	n, _ = s.begin(heavy, tip, own, hi, t0, d)
	s.finish(heavy, n, true, false, tip, own)
	if !s.skip(heavy, tip, own, hi2, t0.Add(time.Second), d) {
		t.Fatal("R3: a higher stated weight reopened an unbacked heavier mark")
	}
	if s.skip(heavy, tip, more, hi2, t0.Add(time.Second), d) {
		t.Fatal("R3: a raise of own weight did not reopen an unbacked heavier mark")
	}
	// Reached: only a higher stated weight, or an own change, reopens it.
	n, _ = s.begin(heavy, tip, own, hi, t0, d)
	s.finish(heavy, n, false, true, other, hi)
	if !s.skip(heavy, other, hi, hi, t0.Add(time.Second), d) {
		t.Fatal("R3: the same stated weight reopened a reached heavier mark")
	}
	if s.skip(heavy, other, hi, hi2, t0.Add(time.Second), d) {
		t.Fatal("R3: a higher stated weight did not reopen a reached heavier mark")
	}
	// A finish for a search replaced since is left to the new one.
	n1, _ := s.begin(heavy, tip, own, hi, t0, d)
	n2, _ := s.begin(heavy, tip, own, hi, t0, d)
	s.finish(heavy, n1, true, false, tip, own)
	if s.skip(heavy, tip, own, hi, t0.Add(time.Second), d) {
		t.Fatal("an old search's finish closed the newer search's mark")
	}
	s.finish(heavy, n2, true, false, tip, own)
	if !s.skip(heavy, tip, own, hi, t0.Add(time.Second), d) {
		t.Fatal("the newer search's finish did not close its mark")
	}
	// The branches keep separate marks.
	if s.skip(searchKey{rng: "r2", heavier: true}, tip, own, hi, t0.Add(time.Second), d) {
		t.Fatal("another range met this range's mark")
	}
}
