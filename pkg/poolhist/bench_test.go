package poolhist_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// link is one pool entry of a benchmark chain and its credit entries.
type link struct {
	e   *poolentry.Entry
	ces []*credit.Entry
}

// chain builds n pool entries after prev, with heads the table at prev
// (left at the chain's end). Each includes one credit entry per credit of
// the pool, each extending its credit's head. poolhist.Add takes credit
// entries as already checked against their credit (credit.Check), so they
// carry no transactions here; tag keeps rival chains apart.
func chain(b testing.TB, s *series.Series, heads *poolentry.Heads, prev hash.Hash, n int, tag uint64) []link {
	b.Helper()
	first, _ := s.PoolRange(0)
	out := make([]link, n)
	for i := range out {
		var ces []*credit.Entry
		for c := uint64(0); c < s.PoolSize(); c++ {
			head, _ := heads.Head(first + c)
			ces = append(ces, &credit.Entry{Pool: heads.Pool(), Serial: first + c, Previous: head, Nonce: tag<<32 | uint64(i)})
		}
		e, _, err := poolentry.Build(context.Background(), s, heads, prev, ces, tag<<32, 1<<20)
		if err != nil {
			b.Fatal(err)
		}
		if _, _, err := poolentry.Check(s, heads, prev, e, ces); err != nil {
			b.Fatal(err)
		}
		out[i] = link{e, ces}
		prev = e.Hash(s.Hash())
	}
	return out
}

// mainChain builds a history of n pool entries from pool 0's root.
func mainChain(b *testing.B, n int) (*series.Series, []link) {
	b.Helper()
	s := testutil.ExampleSeries()
	heads, _ := poolentry.HeadsOf(s, 0)
	return s, chain(b, s, heads, poolentry.Root(s.Hash(), s.PoolID(0)), n, 0)
}

// load returns a Pool holding links.
func load(b *testing.B, s *series.Series, links []link) (*poolhist.Pool, *tally.Tally) {
	b.Helper()
	t := tally.New(s.Hash(), 0)
	p, err := poolhist.New(s, 0, t)
	if err != nil {
		b.Fatal(err)
	}
	for _, l := range links {
		if _, _, err := p.Add(l.e, l.ces); err != nil {
			b.Fatal(err)
		}
	}
	return p, t
}

func setup(b *testing.B, n int) (*series.Series, *poolhist.Pool, *tally.Tally, []link) {
	b.Helper()
	s, main := mainChain(b, n)
	p, t := load(b, s, main)
	return s, p, t, main
}

// BenchmarkPoolExtend adds pool entries that extend the selected history.
func BenchmarkPoolExtend(b *testing.B) {
	s := testutil.ExampleSeries()
	heads, _ := poolentry.HeadsOf(s, 0)
	links := chain(b, s, heads, poolentry.Root(s.Hash(), s.PoolID(0)), 4096, 0)
	var p *poolhist.Pool
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		j := i % len(links)
		if j == 0 {
			b.StopTimer()
			p, _ = poolhist.New(s, 0, tally.New(s.Hash(), 0))
			b.StartTimer()
		}
		if _, _, err := p.Add(links[j].e, links[j].ces); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkPoolWeight asks the selected history's weight.
func BenchmarkPoolWeight(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("height=%d", n), func(b *testing.B) {
			_, p, _, _ := setup(b, n)
			b.ReportAllocs()
			for b.Loop() {
				_ = p.Weight()
			}
		})
	}
}

// BenchmarkPoolLayer takes in a layer on the tip's newest credit entry,
// as the caller does for each layer: tally.Add, Touch, Reselect.
func BenchmarkPoolLayer(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("height=%d", n), func(b *testing.B) {
			s, p, t, main := setup(b, n)
			target := main[n-1].ces[0].Hash(s)
			b.ReportAllocs()
			nonce := uint64(0)
			for b.Loop() {
				_, _ = t.Add(layer.Leveled{Level: layer.LevelCreditEntry, Target: target, Nonce: nonce})
				nonce++
				p.Touch(layer.LevelCreditEntry, target)
				if sw := p.Reselect(); sw != nil {
					b.Fatal("switched")
				}
			}
		})
	}
}

// BenchmarkPoolRival adds a rival history that forks depth pool entries
// back from the tip of a history of 1,000, one pool entry at a time, as a
// chase delivers it. The figure is per rival pool entry.
func BenchmarkPoolRival(b *testing.B) {
	for _, depth := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("depth=%d", depth), func(b *testing.B) {
			const n = 1000
			s, main := mainChain(b, n)
			heads, _ := poolentry.HeadsOf(s, 0)
			prev := poolentry.Root(s.Hash(), s.PoolID(0))
			for _, l := range main[:n-depth] {
				if _, _, err := poolentry.Check(s, heads, prev, l.e, l.ces); err != nil {
					b.Fatal(err)
				}
				prev = l.e.Hash(s.Hash())
			}
			rival := chain(b, s, heads, prev, depth, 1)
			b.ReportAllocs()
			b.ResetTimer()
			for done := 0; done < b.N; {
				b.StopTimer()
				p, _ := load(b, s, main)
				b.StartTimer()
				for _, l := range rival {
					if done == b.N {
						break
					}
					if _, _, err := p.Add(l.e, l.ces); err != nil {
						b.Fatal(err)
					}
					done++
				}
			}
		})
	}
}
