package tally_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// grind finds a layer on target at level v of at least strength min.
func grind(t *testing.T, h hash.Func, v layer.Level, target hash.Hash, start uint64, min int) layer.Leveled {
	t.Helper()
	l, ok := layer.GrindLeveled(h, v, target, start, min, 1<<20)
	if !ok {
		t.Fatal("no layer found")
	}
	return l
}

func w(l layer.Leveled, h hash.Func) weight.Weight { return l.Weight(h) }

func of(x hash.Hash) weight.Weight { return weight.OfStrength(x.Strength()) }

func sum(ws ...weight.Weight) weight.Weight {
	var s weight.Sum
	for _, x := range ws {
		s.Add(x)
	}
	return s.Weight()
}

func mustAdd(t *testing.T, tl *tally.Tally, l layer.Leveled, want bool) {
	t.Helper()
	got, err := tl.Add(l)
	if err != nil || got != want {
		t.Fatalf("add %v: %v %v, want %v", l.Level, got, err, want)
	}
}

// own(m) and own(p) as TE 5 states them, each layer counted once.
func TestOwnCreditAndPool(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 4)
	m := tally.Credit{Hash: h([]byte("credit entry m")), TIDs: []hash.Hash{h([]byte("tid a")), h([]byte("tid b"))}}
	m2 := tally.Credit{Hash: h([]byte("credit entry m2"))}
	p := h([]byte("pool entry p"))

	if got, want := tl.OwnCredit(m), of(m.Hash); got.Cmp(want) != 0 {
		t.Fatalf("bare own(m) %v, want %v", got, want)
	}
	lm := grind(t, h, layer.LevelCreditEntry, m.Hash, 0, 4)
	la := grind(t, h, layer.LevelTx, m.TIDs[0], 0, 4)
	lb := grind(t, h, layer.LevelTx, m.TIDs[1], 0, 4)
	lp := grind(t, h, layer.LevelPoolEntry, p, 0, 4)
	for _, l := range []layer.Leveled{lm, la, lb, lp} {
		mustAdd(t, tl, l, true)
	}
	mustAdd(t, tl, lm, false) // a layer counts once by its hash

	ownM := sum(w(lm, h), of(m.Hash), w(la, h), w(lb, h))
	if got := tl.OwnCredit(m); got.Cmp(ownM) != 0 {
		t.Fatalf("own(m) %v, want %v", got, ownM)
	}
	ownP := sum(w(lp, h), of(p), ownM, of(m2.Hash))
	if got := tl.OwnPool(p, []tally.Credit{m, m2}); got.Cmp(ownP) != 0 {
		t.Fatalf("own(p) %v, want %v", got, ownP)
	}
	p2 := h([]byte("pool entry p2"))
	hist := sum(ownP, of(p2))
	if got := tl.History([]tally.Pool{{Hash: p, Credits: []tally.Credit{m, m2}}, {Hash: p2}}); got.Cmp(hist) != 0 {
		t.Fatalf("history %v, want %v", got, hist)
	}
}

// Work at one level never counts at another, a weak layer is ignored, and
// an unknown level is refused.
func TestLevelsAndFloor(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 6)
	m := tally.Credit{Hash: h([]byte("credit entry m"))}
	// A pool-entry layer on m's hash is not a credit-entry layer on m.
	mustAdd(t, tl, grind(t, h, layer.LevelPoolEntry, m.Hash, 0, 6), true)
	if got := tl.OwnCredit(m); got.Cmp(of(m.Hash)) != 0 {
		t.Fatalf("own(m) counted another level: %v", got)
	}
	// A layer below the floor: find one of strength under 6.
	var weak layer.Leveled
	for n := uint64(0); ; n++ {
		weak = layer.Leveled{Level: layer.LevelCreditEntry, Target: m.Hash, Nonce: n}
		if weak.Strength(h) < 6 {
			break
		}
	}
	if ok, err := tl.Add(weak); ok || !errors.Is(err, tally.ErrWeak) {
		t.Fatalf("weak layer: %v %v", ok, err)
	}
	if ok, err := tl.Add(layer.Leveled{Level: layer.LevelTx + 1, Target: m.Hash}); ok || !errors.Is(err, layer.ErrLevel) {
		t.Fatalf("unknown level: %v %v", ok, err)
	}
	if got := tl.Layers(layer.LevelCreditEntry, m.Hash); !got.IsZero() {
		t.Fatalf("weak layer counted: %v", got)
	}
}

// A transaction's layers follow its tid into whichever credit entry
// includes it (G9.3), as after a switch carries it to another entry.
func TestTxLayersFollowTheTid(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 4)
	tid := h([]byte("carried tid"))
	lt := grind(t, h, layer.LevelTx, tid, 0, 4)
	mustAdd(t, tl, lt, true)
	for _, name := range []string{"old entry", "rival entry"} {
		m := tally.Credit{Hash: h([]byte(name)), TIDs: []hash.Hash{tid}}
		if got, want := tl.OwnCredit(m), sum(of(m.Hash), w(lt, h)); got.Cmp(want) != 0 {
			t.Fatalf("%s: own(m) %v, want %v", name, got, want)
		}
	}
}

// Layers taken in from many goroutines sum to the same total.
func TestConcurrentAdds(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 0)
	target := h([]byte("busy credit entry"))
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for n := 0; n < 100; n++ {
				// Two goroutines add each nonce, so half the adds repeat.
				_, _ = tl.Add(layer.Leveled{Level: layer.LevelCreditEntry, Target: target, Nonce: uint64(g/2*100 + n)})
			}
		}(g)
	}
	wg.Wait()
	var want weight.Sum
	for n := 0; n < 400; n++ {
		want.Add(layer.Leveled{Level: layer.LevelCreditEntry, Target: target, Nonce: uint64(n)}.Weight(h))
	}
	if got := tl.Layers(layer.LevelCreditEntry, target); got.Cmp(want.Weight()) != 0 {
		t.Fatalf("concurrent sum %v", got)
	}
}

// A target is forgotten only at its last holder (Black's C5, D248).
func TestReleaseForgetsAtTheLastHolder(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 0)
	tid := h([]byte("shared tid"))
	tl.Hold(layer.LevelTx, tid) // pending
	tl.Hold(layer.LevelTx, tid) // in a kept credit entry
	mustAdd(t, tl, grind(t, h, layer.LevelTx, tid, 0, 2), true)
	if tl.Release(layer.LevelTx, tid) || tl.Layers(layer.LevelTx, tid).IsZero() || tl.Holders(layer.LevelTx, tid) != 1 {
		t.Fatal("forgot at the first of two holders")
	}
	if !tl.Release(layer.LevelTx, tid) || !tl.Layers(layer.LevelTx, tid).IsZero() || tl.Holders(layer.LevelTx, tid) != 0 {
		t.Fatal("kept after the last holder")
	}
	if tl.Release(layer.LevelTx, tid) {
		t.Fatal("a release without a hold forgot")
	}
}

// Layers reads a target's sum without emptying it: asked twice it gives
// the same weight, and the layers still count in own(m) (D257).
func TestLayersReadsWithoutEmptying(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 0)
	target := hash.Hash{1}
	l, ok := layer.GrindLeveled(h, layer.LevelCreditEntry, target, 0, 3, 1<<20)
	if !ok {
		t.Fatal("no layer")
	}
	if _, err := tl.Add(l); err != nil {
		t.Fatal(err)
	}
	w := tl.Layers(layer.LevelCreditEntry, target)
	if w.IsZero() || tl.Layers(layer.LevelCreditEntry, target).Cmp(w) != 0 {
		t.Fatal("Layers emptied the sum")
	}
	own := tl.OwnCredit(tally.Credit{Hash: target})
	if own.Cmp(w.Add(weight.OfStrength(target.Strength()))) != 0 {
		t.Fatal("own(m) lost the layers after Layers")
	}
}
