package batchver_test

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/batchver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// TestOrange065SelectionFromScratch runs random rivals, pool weights,
// layers and prunes, and after every step works out from the held
// versions alone what a Versions must report (ORANGE-065):
//
//   - Selected(k) and IsSelected follow the chain from Tip to the root;
//   - no held chain is strictly heavier after its fork than the selected
//     one;
//   - From(id) is the weight from id along its heaviest held chain.
//
// Pool weights are small integers so that ties are common. The test also
// logs a digest of every outcome, switch and prune count, which is the
// same for the walk-everything code that ORANGE-065 replaced.
func TestOrange065SelectionFromScratch(t *testing.T) {
	switches := 0
	for seed := int64(1); seed <= 8; seed++ {
		f := newFixture(t)
		r := rand.New(rand.NewSource(seed))
		parent := map[hash.Hash]hash.Hash{}
		serial := map[hash.Hash]uint64{}
		var order []hash.Hash // every version ever added, in order
		dig := sha256.New()
		note := func(parts ...any) { fmt.Fprintln(dig, parts...) }
		claim := 0
		held := func() []hash.Hash {
			var out []hash.Hash
			for _, id := range order {
				if f.v.Has(id) {
					out = append(out, id)
				}
			}
			return out
		}
		noteSwitch := func(sw *batchver.Switch) {
			if sw == nil {
				return
			}
			switches++
			note("switch", sw.Fork, sw.Out, sw.In)
		}
		for step := 0; step < 300; step++ {
			hs := held()
			switch op := r.Intn(10); {
			case op < 4 || len(hs) == 0: // a new version
				prev, k := f.root, uint64(0)
				if len(hs) > 0 && r.Intn(8) != 0 {
					p := hs[r.Intn(len(hs))]
					prev, k = p, serial[p]+1
				}
				claim++
				b := f.batch(k, prev, byte(claim))
				b.ClaimAddress[1] = byte(claim >> 8)
				out, sw, err := f.v.Add(b)
				if err != nil {
					t.Fatalf("seed %d step %d: add: %v", seed, step, err)
				}
				id := b.ID(f.h)
				parent[id], serial[id] = prev, k
				order = append(order, id)
				note("add", id, out)
				noteSwitch(sw)
			case op < 8: // a pool weight
				id := hs[r.Intn(len(hs))]
				w := weight.FromUint64(uint64(r.Intn(6)))
				_, sw := f.v.SetPools(id, w)
				note("pools", id, w)
				noteSwitch(sw)
			case op < 9: // a batch layer
				id := hs[r.Intn(len(hs))]
				l, ok := layer.GrindLeveled(f.h, layer.LevelBatch, id, uint64(step), 1, 1<<20)
				if !ok {
					t.Fatal("no layer")
				}
				counted, sw, err := f.v.AddLayer(l)
				if err != nil {
					t.Fatal(err)
				}
				note("layer", id, counted)
				noteSwitch(sw)
			default:
				keep := r.Intn(4)
				note("prune", keep, f.v.Prune(keep))
			}
			checkFromScratch(t, f, seed, step, parent, held())
		}
		var sum [8]byte
		copy(sum[:], dig.Sum(nil))
		t.Logf("seed %d: digest %x", seed, binary.BigEndian.Uint64(sum[:]))
	}
	if switches < 10 {
		t.Fatalf("only %d switches; the test does not reach Reselect", switches)
	}
	t.Logf("%d switches", switches)
}

func checkFromScratch(t *testing.T, f *fixture, seed int64, step int, parent map[hash.Hash]hash.Hash, hs []hash.Hash) {
	t.Helper()
	fail := func(format string, a ...any) {
		t.Helper()
		t.Fatalf("seed %d step %d: %s", seed, step, fmt.Sprintf(format, a...))
	}
	isHeld := map[hash.Hash]bool{}
	for _, id := range hs {
		isHeld[id] = true
	}
	hasKid := map[hash.Hash]bool{}
	for _, id := range hs {
		hasKid[parent[id]] = true
	}
	own := func(id hash.Hash) weight.Weight {
		w, ok := f.v.Weight(id)
		if !ok {
			fail("weight of a held version")
		}
		return w
	}
	// The selected chain, tip first, and its index.
	var chain []hash.Hash
	onChain := map[hash.Hash]bool{}
	for x := f.v.Tip(); x != f.root; x = parent[x] {
		if !isHeld[x] {
			fail("the selected chain has a version not held")
		}
		chain = append(chain, x)
		onChain[x] = true
	}
	for k := range chain {
		_, id, ok := f.v.Selected(uint64(k))
		if !ok || id != chain[len(chain)-1-k] {
			fail("Selected(%d) is not the chain's", k)
		}
	}
	if _, _, ok := f.v.Selected(uint64(len(chain))); ok {
		fail("Selected past the tip")
	}
	for _, id := range hs {
		if f.v.IsSelected(id) != onChain[id] {
			fail("IsSelected disagrees with the chain")
		}
	}
	if len(hs) > 0 && hasKid[f.v.Tip()] {
		fail("the tip is not a leaf")
	}
	// after sums the weights from x back to (not including) stop.
	after := func(x, stop hash.Hash) weight.Weight {
		var s weight.Sum
		for ; x != stop; x = parent[x] {
			s.Add(own(x))
		}
		return s.Weight()
	}
	for _, l := range hs {
		if hasKid[l] || l == f.v.Tip() {
			continue
		}
		fk := l
		for fk != f.root && !onChain[fk] {
			fk = parent[fk]
		}
		if after(l, fk).Greater(after(f.v.Tip(), fk)) {
			fail("a held chain is heavier after its fork than the selected one")
		}
	}
	// From: the heaviest held chain built on id.
	for _, id := range hs {
		var best weight.Weight
		for _, l := range hs {
			if hasKid[l] {
				continue
			}
			x := l
			for x != f.root && x != id {
				x = parent[x]
			}
			if x == id {
				if w := after(l, parent[id]); w.Greater(best) {
					best = w
				}
			}
		}
		got, ok := f.v.From(id)
		if !ok || got.Cmp(best) != 0 {
			fail("From = %v, want %v", got, best)
		}
	}
}
