package batchver_test

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/batchver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// versions holds a selected chain of b batches, each with pools of weight
// 2^20, and rivals one-batch rival versions spread evenly along it, each
// with pools of weight 2^10, so none is selected.
type versions struct {
	v      *batchver.Versions
	ids    []hash.Hash // the selected chain, batch 0 first
	rivals []hash.Hash
}

func newVersions(b testing.TB, batches, rivals int) *versions {
	b.Helper()
	s := testutil.ExampleSeries()
	h := s.Hash()
	b0, _ := s.Batch(0)
	root := b0.Previous
	out := &versions{v: batchver.New(s, root, tally.New(h, 0))}
	mk := func(k uint64, prev hash.Hash, claim uint32) series.Batch {
		return series.Batch{Series: s.ID(), Serial: k, Previous: prev, PoolCount: 1,
			StartPool: k, EndPool: k, StartCredit: 4 * k, EndCredit: 4*k + 3,
			ClaimAddress: hash.Hash{byte(claim), byte(claim >> 8), byte(claim >> 16), 1}}
	}
	prev := root
	for k := 0; k < batches; k++ {
		bt := mk(uint64(k), prev, 0)
		if _, _, err := out.v.Add(bt); err != nil {
			b.Fatal(err)
		}
		prev = bt.ID(h)
		out.ids = append(out.ids, prev)
		out.v.SetPools(prev, weight.OfStrength(20))
	}
	for i := 0; i < rivals; i++ {
		k := i * batches / rivals
		p := root
		if k > 0 {
			p = out.ids[k-1]
		}
		bt := mk(uint64(k), p, uint32(i+1))
		if _, _, err := out.v.Add(bt); err != nil {
			b.Fatal(err)
		}
		id := bt.ID(h)
		out.rivals = append(out.rivals, id)
		if _, sw := out.v.SetPools(id, weight.OfStrength(10)); sw != nil {
			b.Fatal("a rival was selected")
		}
	}
	return out
}

func eachShape(b *testing.B, f func(b *testing.B, vs *versions)) {
	for _, batches := range []int{32, 1024} {
		for _, rivals := range []int{0, 16, 256} {
			b.Run(fmt.Sprintf("batches=%d/rivals=%d", batches, rivals), func(b *testing.B) {
				f(b, newVersions(b, batches, rivals))
			})
		}
	}
}

// BenchmarkSetPoolsSelected reports a new pool weight for the selected
// tip, as the engine does whenever one of its pools' selected history
// gains weight (4d-3).
func BenchmarkSetPoolsSelected(b *testing.B) {
	eachShape(b, func(b *testing.B, vs *versions) {
		tip := vs.ids[len(vs.ids)-1]
		w := weight.OfStrength(20)
		b.ReportAllocs()
		for b.Loop() {
			w = w.Add(weight.OfStrength(0))
			if _, sw := vs.v.SetPools(tip, w); sw != nil {
				b.Fatal("switched")
			}
		}
	})
}

// BenchmarkSetPoolsRival reports the same pool weight again for a rival.
func BenchmarkSetPoolsRival(b *testing.B) {
	eachShape(b, func(b *testing.B, vs *versions) {
		if len(vs.rivals) == 0 {
			b.Skip("no rivals")
		}
		r := vs.rivals[len(vs.rivals)/2]
		b.ReportAllocs()
		for b.Loop() {
			if _, sw := vs.v.SetPools(r, weight.OfStrength(10)); sw != nil {
				b.Fatal("switched")
			}
		}
	})
}

// BenchmarkFrom asks from(batch 0) of the selected chain.
func BenchmarkFrom(b *testing.B) {
	eachShape(b, func(b *testing.B, vs *versions) {
		b.ReportAllocs()
		for b.Loop() {
			if _, ok := vs.v.From(vs.ids[0]); !ok {
				b.Fatal("not held")
			}
		}
	})
}

// BenchmarkSelected asks the selected version of batch 0.
func BenchmarkSelected(b *testing.B) {
	eachShape(b, func(b *testing.B, vs *versions) {
		b.ReportAllocs()
		for b.Loop() {
			if _, _, ok := vs.v.Selected(0); !ok {
				b.Fatal("none")
			}
		}
	})
}
