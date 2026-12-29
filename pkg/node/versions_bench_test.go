package node_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// openChainNode opens a node in a new directory that runs the first n
// releases of the explicit chain x.
func openChainNode(b testing.TB, p series.Params, x []series.Release) (*node.Node, string) {
	b.Helper()
	s, err := series.New(p)
	if err != nil {
		b.Fatal(err)
	}
	id := s.ID()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x}}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	pol.RPC.Listen = "off"
	dir := b.TempDir()
	if err := nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol); err != nil {
		b.Fatal(err)
	}
	n, err := node.Open(dir, node.Options{})
	if err != nil {
		b.Fatal(err)
	}
	return n, dir
}

// BenchmarkTakeRival takes in a rival chain of m releases, forking at
// batch 0 of a running chain of 1,001 batches, one release at a time as
// peers pass them on; it reports the time per rival release (D266).
func BenchmarkTakeRival(b *testing.B) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 1001, func(uint64) uint64 { return 1 })
	for _, m := range []int{10, 100, 1000} {
		y := testutil.ChainReleases(p, m, func(uint64) uint64 { return 2 })
		b.Run(fmt.Sprintf("rivals=%d", m), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				n, _ := openChainNode(b, p, x)
				b.StartTimer()
				for _, r := range y {
					if res, err := n.AddRelease(r); err != nil || !res.Rival || !res.Added {
						b.Fatal(res, err)
					}
				}
				b.StopTimer()
				n.Close()
				b.StartTimer()
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*m), "ns/rival")
		})
	}
}

// BenchmarkOpenWithRivals opens a node whose versions.json keeps a rival
// chain of m releases, each checked in full again on start (D266).
func BenchmarkOpenWithRivals(b *testing.B) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 1001, func(uint64) uint64 { return 1 })
	for _, m := range []int{0, 100, 1000} {
		y := testutil.ChainReleases(p, m, func(uint64) uint64 { return 2 })
		b.Run(fmt.Sprintf("rivals=%d", m), func(b *testing.B) {
			n, dir := openChainNode(b, p, x)
			for _, r := range y {
				if _, err := n.AddRelease(r); err != nil {
					b.Fatal(err)
				}
			}
			n.Close()
			b.ReportAllocs()
			for b.Loop() {
				n, err := node.Open(dir, node.Options{})
				if err != nil {
					b.Fatal(err)
				}
				n.Close()
			}
		})
	}
}
