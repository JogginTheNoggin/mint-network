package batchver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/batchver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// S7-03 (G17.2b, C5, C7, C9, C12.1): at credit.keep_versions' floor, 2,
// Prune keeps the selected chain and the two heaviest rivals, and drops
// the lighter ones (their batch layers released, C5); a version taken
// since the last Prune is spared; and a dropped version, added again and
// shown heavier, is selected (C7, C12.1): the setting only delays.
func TestS703AtTheFloorTheHeaviestRivalsStayAndADroppedOneIsTakenAgain(t *testing.T) {
	const floor = 2
	f := newFixture(t)
	b0, _ := f.add(t, f.batch(0, f.root, 0), batchver.Extended)
	b1, _ := f.add(t, f.batch(1, b0, 0), batchver.Extended)
	f.v.SetPools(b1, pow(20))
	var rivals []hash.Hash
	for i := 1; i <= 5; i++ {
		r, _ := f.add(t, f.batch(1, b0, byte(i)), batchver.Inactive)
		f.v.SetPools(r, pow(uint(i+10))) // all lighter than b1; r5 heaviest
		rivals = append(rivals, r)
	}
	if n := f.v.Prune(floor); n != 0 {
		t.Fatalf("pruned %d versions taken since the last Prune", n)
	}
	if n := f.v.Prune(floor); n != 3 {
		t.Fatalf("pruned %d at the floor; want the 3 lightest", n)
	}
	for i, r := range rivals {
		if want := i >= 3; f.v.Has(r) != want {
			t.Fatalf("rival %d held %v, want %v", i+1, !want, want)
		}
	}
	if !f.v.Has(b1) || !f.v.Has(b0) || f.v.Tip() != b1 {
		t.Fatal("the selected chain was touched")
	}
	// The lightest, dropped, comes back and is shown heavier: taken and
	// selected, and kept by the next Prunes at the floor.
	back := f.batch(1, b0, 1)
	id, _ := f.add(t, back, batchver.Inactive)
	if id != rivals[0] {
		t.Fatal("not the same version")
	}
	if _, sw := f.v.SetPools(id, pow(21)); sw == nil || f.v.Tip() != id {
		t.Fatal("the dropped version, shown heavier, was not selected")
	}
	f.v.Prune(floor)
	f.v.Prune(floor)
	if !f.v.Has(id) || f.v.Tip() != id {
		t.Fatal("the selected version was pruned")
	}
}
