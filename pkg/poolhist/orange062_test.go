package poolhist_test

import (
	"math/rand"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// TestOrange062RunningWeightAndLazyTable checks, after every pool entry
// and every layer, in histories that fork and switch at random, that the
// running weight equals the weight summed from the root, that no held
// history is strictly heavier after its fork than the selected one, and
// that the head table is the one the selected history gives from scratch.
func TestOrange062RunningWeightAndLazyTable(t *testing.T) {
	total := 0
	for seed := int64(1); seed <= 8; seed++ {
		r := rand.New(rand.NewSource(seed))
		switches := 0
		s := testutil.ExampleSeries()
		h := s.Hash()
		tl := tally.New(h, 0)
		p, err := poolhist.New(s, 0, tl)
		if err != nil {
			t.Fatal(err)
		}
		root := poolentry.Root(h, s.PoolID(0))
		parent := map[hash.Hash]hash.Hash{}
		links := map[hash.Hash]link{}
		var held []hash.Hash
		path := func(tip hash.Hash) []hash.Hash { // oldest first
			var out []hash.Hash
			for x := tip; x != root; x = parent[x] {
				out = append(out, x)
			}
			for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
				out[i], out[j] = out[j], out[i]
			}
			return out
		}
		headsAt := func(tip hash.Hash) *poolentry.Heads {
			heads, _ := poolentry.HeadsOf(s, 0)
			prev := root
			for _, x := range path(tip) {
				if _, _, err := poolentry.Check(s, heads, prev, links[x].e, links[x].ces); err != nil {
					t.Fatal(err)
				}
				prev = x
			}
			return heads
		}
		weightOf := func(x hash.Hash) weight.Weight {
			if x == root {
				return weight.Zero
			}
			w, ok := p.WeightOf(x)
			if !ok {
				t.Fatal("not held")
			}
			return w
		}
		forkOf := func(a, b hash.Hash) hash.Hash {
			on := map[hash.Hash]bool{root: true}
			for _, x := range path(a) {
				on[x] = true
			}
			f := root
			for _, x := range path(b) {
				if on[x] {
					f = x
				}
			}
			return f
		}
		check := func(step string) {
			t.Helper()
			tip := p.Tip()
			if got, want := p.Weight(), weightOf(tip); got.Cmp(want) != 0 {
				t.Fatalf("seed %d %s: running weight %v, summed %v", seed, step, got, want)
			}
			for _, x := range held {
				f := forkOf(tip, x)
				if weightOf(x).Sub(weightOf(f)).Greater(weightOf(tip).Sub(weightOf(f))) {
					t.Fatalf("seed %d %s: a held history is heavier after its fork", seed, step)
				}
			}
			if p.Heads().Root() != headsAt(tip).Root() {
				t.Fatalf("seed %d %s: head table is not the selected history's", seed, step)
			}
		}
		addFrom := func(prev hash.Hash, n int, tag uint64) {
			var heads *poolentry.Heads
			if prev == root {
				heads, _ = poolentry.HeadsOf(s, 0)
			} else {
				heads = headsAt(prev)
			}
			for _, l := range chain(t, s, heads, prev, n, tag) {
				eh := l.e.Hash(h)
				parent[eh], links[eh] = prev, l
				out, _, err := p.Add(l.e, l.ces)
				if out == poolhist.Switched {
					switches++
				}
				if err != nil {
					t.Fatalf("seed %d: add: %v", seed, err)
				}
				held = append(held, eh)
				prev = eh
				check("add")
			}
		}
		addFrom(root, 12, 0)
		for step := 0; step < 150; step++ {
			switch r.Intn(3) {
			case 0: // a rival from anywhere held, or the root
				from := root
				if r.Intn(4) > 0 {
					from = held[r.Intn(len(held))]
				}
				addFrom(from, 1+r.Intn(4), uint64(step+1))
			default: // a layer on a random pool entry, credit entry or tid
				x := links[held[r.Intn(len(held))]]
				v, target := layer.LevelPoolEntry, x.e.Hash(h)
				if r.Intn(2) == 0 {
					v, target = layer.LevelCreditEntry, x.ces[r.Intn(len(x.ces))].Hash(s)
				}
				if _, err := tl.Add(layer.Leveled{Level: v, Target: target, Nonce: r.Uint64()}); err != nil {
					t.Fatal(err)
				}
				p.Touch(v, target)
				if p.Reselect() != nil {
					switches++
				}
				check("layer")
			}
		}
		total += switches
	}
	if total < 10 {
		t.Fatalf("only %d switches: the test does not exercise switching", total)
	}
	t.Logf("%d switches", total)
}
