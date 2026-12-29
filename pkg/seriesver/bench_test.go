package seriesver_test

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// chainOf returns a base series holding an explicit chain of n batches of
// one pool each, and the chain's releases. Closed batches are allowed, so
// rivals of one batch can differ in their claim address.
func chainOf(b testing.TB, n int) (*series.Series, []series.Release) {
	b.Helper()
	p := testutil.ExplicitParams(1, 2, 4)
	rs := testutil.ChainReleases(p, n, func(uint64) uint64 { return 1 })
	base := testutil.MustSeries(p)
	for _, r := range rs {
		if _, err := base.AddRelease(r); err != nil {
			b.Fatal(err)
		}
	}
	return base, rs
}

// BenchmarkNew builds the versions of a node holding n batches (4d-3a).
func BenchmarkNew(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("batches=%d", n), func(b *testing.B) {
			base, _ := chainOf(b, n)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := seriesver.New(base, seriesver.Config{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkAddRival takes in a rival release of the newest batch of a
// chain of n batches, each a new version.
func BenchmarkAddRival(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("batches=%d", n), func(b *testing.B) {
			base, rs := chainOf(b, n)
			const rivals = 512
			var alt []series.Release
			for i := 0; i < rivals; i++ {
				bt := rs[n-1].Batch
				bt.ClaimAddress[0], bt.ClaimAddress[1] = byte(i), byte(i>>8)+1
				alt = append(alt, testutil.SignBatch(base, bt, "issuer"))
			}
			var hd *seriesver.Holder
			i := rivals
			b.ReportAllocs()
			for b.Loop() {
				if i == rivals {
					b.StopTimer()
					var err error
					if hd, err = seriesver.New(base, seriesver.Config{}); err != nil {
						b.Fatal(err)
					}
					i = 0
					b.StartTimer()
				}
				if r, err := hd.AddRelease(alt[i]); err != nil || r.Known || r.Missing {
					b.Fatal(r, err)
				}
				i++
			}
		})
	}
}

// BenchmarkIndexWide works out every pool id of one wide batch of the
// running chain with IndexStep (RED-172, D273), as the node's background
// worker does after the release is taken.
func BenchmarkIndexWide(b *testing.B) {
	for _, pools := range []uint64{4096, 65536} {
		p := testutil.ExplicitParams(1, pools, 4)
		rs := testutil.ChainReleases(p, 2, func(k uint64) uint64 {
			if k == 1 {
				return pools
			}
			return 1
		})
		base := testutil.MustSeries(p)
		for _, r := range rs {
			if _, err := base.AddRelease(r); err != nil {
				b.Fatal(err)
			}
		}
		tip := rs[1].Batch.ID(base.Hash())
		b.Run(fmt.Sprintf("pools=%d", pools), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				hd, err := seriesver.New(base, seriesver.Config{})
				if err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
				steps := 0
				for hd.IndexStep(tip) {
					steps++
				}
				b.ReportMetric(float64(steps), "steps")
			}
		})
	}
}
