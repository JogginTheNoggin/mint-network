package seriesver_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// BenchmarkO85KeepVersions (ORANGE-085, S7-03): a holder of a chain of 10
// batches and keep rival versions of the newest, at credit.keep_versions
// = keep (the floor 2, the default 4 and the ceiling 256): what a Prune
// that drops nothing, and one tick of the age timer (PruneAgedPools),
// cost with that many versions held, and the heap each version adds.
func BenchmarkO85KeepVersions(b *testing.B) {
	for _, keep := range []int{2, 4, 256} {
		base, rs := chainOf(b, 10)
		hd, err := seriesver.New(base, seriesver.Config{KeepVersions: keep})
		if err != nil {
			b.Fatal(err)
		}
		var m0, m1 runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&m0)
		for i := 0; i < keep; i++ {
			bt := rs[9].Batch
			bt.ClaimAddress[0], bt.ClaimAddress[1] = byte(i), byte(i>>8)+1
			if r, err := hd.AddRelease(testutil.SignBatch(base, bt, "issuer")); err != nil || r.Known || r.Missing {
				b.Fatal(r, err)
			}
		}
		runtime.GC()
		runtime.ReadMemStats(&m1)
		hd.Prune() // the spare round
		hd.Prune()
		b.Run(fmt.Sprintf("keep=%d/prune", keep), func(b *testing.B) {
			for b.Loop() {
				if pr := hd.Prune(); pr.Versions != 0 {
					b.Fatalf("dropped %d versions at keep %d", pr.Versions, keep)
				}
			}
			b.ReportMetric(float64(int64(m1.HeapAlloc)-int64(m0.HeapAlloc))/float64(keep), "heapB/version")
		})
		// An outside source lists a rival version already held: not on
		// the selected chain, so series.Holds says no and the release is
		// taken again (S7-09, takeOutside).
		bt := rs[9].Batch
		bt.ClaimAddress[0], bt.ClaimAddress[1] = 0, 1
		again := testutil.SignBatch(base, bt, "issuer")
		b.Run(fmt.Sprintf("keep=%d/held-rival-again", keep), func(b *testing.B) {
			for b.Loop() {
				if r, err := hd.AddRelease(again); err != nil || !r.Known {
					b.Fatal(r, err)
				}
			}
		})
		b.Run(fmt.Sprintf("keep=%d/age-tick", keep), func(b *testing.B) {
			for b.Loop() {
				hd.PruneAgedPools()
			}
		})
	}
}
