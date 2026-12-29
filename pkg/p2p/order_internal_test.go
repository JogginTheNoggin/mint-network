package p2p

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-18 (D316): an item of a batch in a run not yet announced is held,
// one of another batch or series is not, and the announcement hands the
// held items back in the order they came; past maxHeldItems nothing more
// is held.
func TestRunOrderHoldsItemsUntilAnnounced(t *testing.T) {
	var o runOrder
	s, b := hash.Hash{1}, hash.Hash{2}
	if o.any(s) || o.hold(s, b, heldItem{}) {
		t.Fatal("held with no run")
	}
	o.taken(s, b)
	if !o.any(s) || o.any(hash.Hash{9}) {
		t.Fatal("run not noted")
	}
	if o.hold(s, hash.Hash{3}, heldItem{}) || o.hold(hash.Hash{9}, b, heldItem{}) {
		t.Fatal("an item of another batch or series held")
	}
	for i := range 3 {
		if !o.hold(s, b, heldItem{t: wire.TypeCreditEntry, skip: string(rune('a' + i))}) {
			t.Fatal("not held")
		}
	}
	got := o.announced(s)
	if len(got) != 3 || got[0].skip != "a" || got[2].skip != "c" || o.any(s) || o.n != 0 {
		t.Fatalf("announced %+v", got)
	}
	o.taken(s, b)
	o.n = maxHeldItems
	if o.hold(s, b, heldItem{}) {
		t.Fatal("held past the bound")
	}
}
