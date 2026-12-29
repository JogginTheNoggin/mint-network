package poolentry_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// Orange's step 3 benchmarks (O1.4, O2.1, O2.2, O2.5; ORANGE-059).

func sized(b *testing.B, size uint64, min uint16) *series.Series {
	b.Helper()
	p := testutil.ExampleParams()
	p.PoolSize, p.MinEntryStrength = size, min
	p = testutil.WithCredits(p, size)
	return testutil.MustSeries(p)
}

// BenchmarkHeadRootInitial builds one pool's initial head table and tree.
func BenchmarkHeadRootInitial(b *testing.B) {
	for _, size := range []uint64{32, 1024, 1 << 16} {
		b.Run(fmt.Sprintf("pool=%d", size), func(b *testing.B) {
			s := sized(b, size, 0)
			b.ReportAllocs()
			for b.Loop() {
				poolentry.HeadsOf(s, 0)
			}
		})
	}
}

// BenchmarkHeadTreeSet is one credit's head changed: its leaf and the d
// nodes above it.
func BenchmarkHeadTreeSet(b *testing.B) {
	for _, size := range []uint64{32, 1024, 1 << 16} {
		b.Run(fmt.Sprintf("pool=%d", size), func(b *testing.B) {
			s := sized(b, size, 0)
			t, _ := poolentry.HeadsOf(s, 0)
			first, _ := s.PoolRange(0)
			i := uint64(0)
			b.ReportAllocs()
			for b.Loop() {
				t.Set(first+i%size, hash.Hash{byte(i), byte(i >> 8)})
				i++
			}
		})
	}
}

// BenchmarkHeadProof makes and checks one head proof at the tip.
func BenchmarkHeadProof(b *testing.B) {
	for _, size := range []uint64{32, 1 << 16} {
		b.Run(fmt.Sprintf("pool=%d", size), func(b *testing.B) {
			s := sized(b, size, 0)
			t, _ := poolentry.HeadsOf(s, 0)
			first, _ := s.PoolRange(0)
			head, _ := t.Head(first + 3)
			b.Run("make", func(b *testing.B) {
				for b.Loop() {
					t.Proof(first + 3)
				}
			})
			sib, _ := t.Proof(first + 3)
			p := poolentry.Proof{Pool: s.PoolID(0), Serial: first + 3, Head: head, Siblings: sib}
			b.Run("check", func(b *testing.B) {
				for b.Loop() {
					if err := poolentry.CheckProof(s.Hash(), first, size, p, t.Root()); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

// BenchmarkPoolEntryBuild is a pool entry built from c credit entries,
// head root included, with one nonce tried (the minimum is 0).
func BenchmarkPoolEntryBuild(b *testing.B) {
	for _, c := range []int{1, 8, 32} {
		b.Run(fmt.Sprintf("entries=%d", c), func(b *testing.B) {
			s := sized(b, 32, 0)
			t, _ := poolentry.HeadsOf(s, 0)
			first, _ := s.PoolRange(0)
			ces := make([]*credit.Entry, c)
			for i := range ces {
				head, _ := t.Head(first + uint64(i))
				ces[i] = &credit.Entry{Pool: s.PoolID(0), Serial: first + uint64(i), Previous: head}
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, _, err := poolentry.Build(context.Background(), s, t, hash.Hash{}, ces, 0, 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkPoolEntryTry is the pool entry builder's cost per nonce tried
// once its prefix is made (the minimum is out of reach).
func BenchmarkPoolEntryTry(b *testing.B) {
	s := sized(b, 32, 255)
	t, _ := poolentry.HeadsOf(s, 0)
	first, _ := s.PoolRange(0)
	ces := make([]*credit.Entry, 32)
	for i := range ces {
		head, _ := t.Head(first + uint64(i))
		ces[i] = &credit.Entry{Pool: s.PoolID(0), Serial: first + uint64(i), Previous: head}
	}
	b.ReportAllocs()
	b.ResetTimer()
	if _, _, err := poolentry.Build(context.Background(), s, t, hash.Hash{}, ces, 0, uint64(b.N)); !errors.Is(err, poolentry.ErrNotFound) {
		b.Fatal(err)
	}
}
