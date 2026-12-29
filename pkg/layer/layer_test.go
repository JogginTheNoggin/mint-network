package layer

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

func sha() hash.Func {
	f, _ := hash.Lookup(hash.SHA256)
	return f
}

func TestGrindKeepsBest(t *testing.T) {
	h := sha()
	e := h([]byte("entry"))
	best, s := Grind(h, e, 0, 4000)
	if best.Strength(h) != s || s < 6 {
		t.Fatalf("best strength %d, recomputed %d", s, best.Strength(h))
	}
	// No nonce in the range beats it.
	for n := uint64(0); n < 4000; n++ {
		if (Layer{Entry: e, Nonce: n}).Strength(h) > s {
			t.Fatal("Grind missed a stronger layer")
		}
	}
	if best.Weight(h).String() == "0" {
		t.Fatal("weight is at least 1")
	}
}

func TestLayerBoundToEntry(t *testing.T) {
	h := sha()
	a, b := h([]byte("a")), h([]byte("b"))
	l := Layer{Entry: a, Nonce: 7}
	if l.Hash(h) == (Layer{Entry: b, Nonce: 7}).Hash(h) {
		t.Fatal("layer hash must depend on the entry")
	}
}

func TestGrindTo(t *testing.T) {
	h := sha()
	e := h([]byte("x"))
	l, ok := GrindTo(h, e, 0, 8, 1<<20)
	if !ok || l.Strength(h) < 8 {
		t.Fatal("GrindTo failed")
	}
	if _, ok := GrindTo(h, e, 0, 200, 10); ok {
		t.Fatal("impossible strength found")
	}
}

// TE 2.8: the level is inside the layer hash, so the same target and nonce
// at two levels are two different layers, and a level past 3 is unreadable.
func TestLeveled(t *testing.T) {
	h := sha()
	target := h([]byte("target"))
	a := Leveled{Level: LevelCreditEntry, Target: target, Nonce: 7}
	b := a
	b.Level = LevelTx
	if a.Hash(h) == b.Hash(h) {
		t.Fatal("levels share a hash")
	}
	if a.Hash(h) != h([]byte("PO-layer"), []byte{2}, target[:], []byte{0, 0, 0, 0, 0, 0, 0, 7}) {
		t.Fatal("byte form")
	}
	r := encoding.NewReader(a.Encode())
	if got := DecodeLeveledFrom(r); r.Finish() != nil || got != a {
		t.Fatal("round trip")
	}
	bad := a.Encode()
	bad[0] = 4
	r = encoding.NewReader(bad)
	DecodeLeveledFrom(r)
	if !errors.Is(r.Finish(), ErrLevel) {
		t.Fatalf("level 4: %v", r.Finish())
	}
	if l, ok := GrindLeveled(h, LevelBatch, target, 0, 4, 1<<12); !ok || l.Strength(h) < 4 {
		t.Fatal("grind")
	}
}
