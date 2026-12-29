package poolhist_test

import (
	"context"
	"math/rand"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// b57link is one pool entry and the credit entries it includes.
type b57link struct {
	e   *poolentry.Entry
	ces []*credit.Entry
}

// b57chain builds n pool entries after prev, with heads the table at prev
// (left at the chain's end). With full set, each includes one credit
// entry per credit of the pool, extending its head; otherwise none. tag
// keeps rival chains apart.
func b57chain(t testing.TB, s *series.Series, heads *poolentry.Heads, prev hash.Hash, n int, tag uint64, full bool) []b57link {
	t.Helper()
	first, _ := s.PoolRange(0)
	out := make([]b57link, n)
	for i := range out {
		var ces []*credit.Entry
		for c := uint64(0); full && c < s.PoolSize(); c++ {
			head, _ := heads.Head(first + c)
			ces = append(ces, &credit.Entry{Pool: heads.Pool(), Serial: first + c, Previous: head, Nonce: tag<<32 | uint64(i)})
		}
		e, _, err := poolentry.Build(context.Background(), s, heads, prev, ces, tag<<32, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := poolentry.Check(s, heads, prev, e, ces); err != nil {
			t.Fatal(err)
		}
		out[i] = b57link{e, ces}
		prev = e.Hash(s.Hash())
	}
	return out
}

// RED-160: after every pool entry, layer and prune in histories that fork
// and switch at random, each held history's weight equals own(p) summed
// along it from the tally, no held history is strictly heavier after its
// fork than the selected one, the head table is the selected history's,
// and RollCost is the roll Add makes.
func TestBlue057WeightsMatchTheSum(t *testing.T) {
	switches := 0
	for seed := int64(1); seed <= 6; seed++ {
		r := rand.New(rand.NewSource(seed))
		s := testutil.ExampleSeries()
		h := s.Hash()
		tl := tally.New(h, 0)
		p, err := poolhist.New(s, 0, tl)
		if err != nil {
			t.Fatal(err)
		}
		root := poolentry.Root(h, s.PoolID(0))
		parent := map[hash.Hash]hash.Hash{}
		links := map[hash.Hash]b57link{}
		steps := map[hash.Hash]uint64{root: 0}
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
		credits := func(l b57link) []tally.Credit {
			var out []tally.Credit
			for _, ce := range l.ces {
				out = append(out, tally.Credit{Hash: ce.Hash(s), TIDs: ce.TIDs(h)})
			}
			return out
		}
		sum := func(tip hash.Hash) weight.Weight {
			var w weight.Sum
			for _, x := range path(tip) {
				w.Add(tl.OwnPool(x, credits(links[x])))
			}
			return w.Weight()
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
		check := func(step string) {
			t.Helper()
			tip := p.Tip()
			tipW := sum(tip)
			if p.Heads().Root() != headsAt(tip).Root() {
				t.Fatalf("seed %d %s: head table is not the selected history's", seed, step)
			}
			if p.Weight().Cmp(tipW) != 0 {
				t.Fatalf("seed %d %s: weight %v, summed %v", seed, step, p.Weight(), tipW)
			}
			for _, x := range held {
				w, ok := p.WeightOf(x)
				if !ok {
					t.Fatalf("seed %d %s: a held pool entry is not held", seed, step)
				}
				if want := sum(x); w.Cmp(want) != 0 {
					t.Fatalf("seed %d %s: weight of %s is %v, summed %v", seed, step, x.Short(), w, want)
				}
				f := forkOf(tip, x)
				fw := sum(f)
				if w.Sub(fw).Greater(tipW.Sub(fw)) {
					t.Fatalf("seed %d %s: a held history is heavier after its fork", seed, step)
				}
				// Heads() above left the table at the tip, and the table
				// moves only when asked (D250): one way, tip to x, a step for
				// each pool entry and each of its credit entries (ORANGE-083).
				want := uint64(0)
				if x != tip {
					want = steps[tip] - steps[f] + steps[x] - steps[f]
				}
				if got := p.RollCost(x); got != want {
					t.Fatalf("seed %d %s: roll cost %d, want %d", seed, step, got, want)
				}
			}
		}
		addFrom := func(prev hash.Hash, n int, tag uint64) {
			var heads *poolentry.Heads
			if prev == root {
				heads, _ = poolentry.HeadsOf(s, 0)
			} else {
				heads = headsAt(prev)
			}
			for _, l := range b57chain(t, s, heads, prev, n, tag, true) {
				eh := l.e.Hash(h)
				parent[eh], links[eh], steps[eh] = prev, l, steps[prev]+1+uint64(len(l.ces))
				out, _, err := p.Add(l.e, l.ces)
				if err != nil {
					t.Fatalf("seed %d: add: %v", seed, err)
				}
				if out == poolhist.Switched {
					switches++
				}
				held = append(held, eh)
				prev = eh
				check("add")
			}
		}
		addFrom(root, 10, 0)
		for step := 0; step < 120; step++ {
			switch r.Intn(5) {
			case 0, 1: // a rival from anywhere held, or the root
				from := root
				if r.Intn(4) > 0 {
					from = held[r.Intn(len(held))]
				}
				addFrom(from, 1+r.Intn(4), uint64(step+1))
			case 2: // prune
				p.Prune(r.Intn(4))
				kept := held[:0]
				for _, x := range held {
					if p.Has(x) {
						kept = append(kept, x)
					}
				}
				held = kept
				check("prune")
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
	}
	if switches < 10 {
		t.Fatalf("only %d switches: the test does not exercise switching", switches)
	}
}

// RED-160: with a long selected history and many rivals at the root, a
// layer on a rival (Touch, then Reselect) and asking the weight walk no
// history: the old code took about 30 ms a layer here (10,000 entries,
// 100 rivals), and grew with both.
func TestBlue057LayerCostFlat(t *testing.T) {
	if testing.Short() {
		t.Skip("builds 10,000 pool entries")
	}
	const height, rivals = 10_000, 100
	s := testutil.ExampleSeries()
	h := s.Hash()
	tl := tally.New(h, 0)
	p, err := poolhist.New(s, 0, tl)
	if err != nil {
		t.Fatal(err)
	}
	root := poolentry.Root(h, s.PoolID(0))
	heads, _ := poolentry.HeadsOf(s, 0)
	for _, l := range b57chain(t, s, heads, root, height, 0, false) {
		if _, _, err := p.Add(l.e, l.ces); err != nil {
			t.Fatal(err)
		}
	}
	fresh, _ := poolentry.HeadsOf(s, 0)
	var rival []hash.Hash
	for i := range rivals {
		l := b57chain(t, s, fresh, root, 1, uint64(i+1), false)[0]
		if _, _, err := p.Add(l.e, l.ces); err != nil {
			t.Fatal(err)
		}
		rival = append(rival, l.e.Hash(h))
	}
	tip := p.Tip()
	const n = 50
	start := time.Now()
	for i := range n {
		target := rival[i%rivals]
		if _, err := tl.Add(layer.Leveled{Level: layer.LevelPoolEntry, Target: target, Nonce: uint64(i)}); err != nil {
			t.Fatal(err)
		}
		p.Touch(layer.LevelPoolEntry, target)
		if p.Reselect() != nil {
			t.Fatal("a cheap rival was selected")
		}
		p.Weight()
	}
	per := time.Since(start) / n
	if p.Tip() != tip {
		t.Fatal("the tip moved")
	}
	if per > 5*time.Millisecond {
		t.Fatalf("a layer took %v with %d rivals at height %d", per, rivals, height)
	}
	t.Logf("%v a layer", per)
}
