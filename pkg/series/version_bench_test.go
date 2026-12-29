package series_test

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// BenchmarkVersion builds the series of a rival version of the newest
// batch of an explicit chain of n batches, held by the node: every batch
// but the newest is the held one's (step 4d-2, D260).
func BenchmarkVersion(b *testing.B) {
	p := testutil.OpenChainParams()
	const most = 10000
	rs := testutil.ChainReleases(p, most, func(uint64) uint64 { return 1 })
	for _, n := range []int{10, 100, 1000, most} {
		b.Run(fmt.Sprintf("batches=%d", n), func(b *testing.B) {
			held := testutil.MustSeries(p)
			for _, r := range rs[:n] {
				if _, err := held.AddRelease(r); err != nil {
					b.Fatal(err)
				}
			}
			alt := rs[n-1].Batch
			alt.PoolCount, alt.EndPool, alt.EndCredit = 2, alt.StartPool+1, alt.StartCredit+2*p.PoolSize-1
			chain := append(append([]series.Release(nil), rs[:n-1]...), testutil.SignBatch(held, alt, "issuer"))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := held.Version(chain); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
