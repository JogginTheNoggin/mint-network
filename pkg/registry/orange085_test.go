package registry_test

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/registry"
	seriespkg "github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// BenchmarkO85BatchFile (ORANGE-085, S7-10/S7-09): reading a batch file of
// n releases (ParseBatches, JSON), against decoding the same releases as
// a peer sends them (seriespkg.DecodeRelease, the wire form). A node reads
// each outside source once per p2p.registry_seconds (floor 60 s).
func BenchmarkO85BatchFile(b *testing.B) {
	for _, n := range []int{64, 1024, 4096} {
		p := testutil.ExplicitParams(1, 2, 4)
		rs := testutil.ChainReleases(p, n, func(uint64) uint64 { return 1 })
		data, err := registry.EncodeBatches(rs)
		if err != nil {
			b.Fatal(err)
		}
		var wire [][]byte
		size := 0
		for _, r := range rs {
			wire = append(wire, r.Encode())
			size += len(wire[len(wire)-1])
		}
		b.Run(fmt.Sprintf("releases=%d/batch-file", n), func(b *testing.B) {
			for b.Loop() {
				if got, err := registry.ParseBatches(data); err != nil || len(got) != n {
					b.Fatal(len(got), err)
				}
			}
			b.ReportMetric(float64(len(data)), "fileB")
		})
		b.Run(fmt.Sprintf("releases=%d/wire", n), func(b *testing.B) {
			for b.Loop() {
				for _, w := range wire {
					if _, err := seriespkg.DecodeRelease(w); err != nil {
						b.Fatal(err)
					}
				}
			}
			b.ReportMetric(float64(size), "wireB")
		})
	}
}
