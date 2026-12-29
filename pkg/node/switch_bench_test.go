package node_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// batchLayers returns m batch layers on target; the example chain's
// layers have no minimum strength, so each nonce is one.
func batchLayers(s *series.Series, target hash.Hash, m int) []layer.Leveled {
	out := make([]layer.Leveled, m)
	for i := range out {
		out[i] = layer.Leveled{Level: layer.LevelBatch, Target: target, Nonce: uint64(i)}
	}
	return out
}

// layeredNode opens a node running x with m batch layers counted on its
// newest batch, and writes them to versions.json.
func layeredNode(b *testing.B, p series.Params, x []series.Release, m int) (*node.Node, string, *series.Series) {
	b.Helper()
	n, dir := openChainNode(b, p, x)
	s, _ := n.Engine().Series(x[0].Batch.Series)
	for _, l := range batchLayers(s, x[len(x)-1].Batch.ID(s.Hash()), m) {
		if res, err := n.AddBatchLayer(s.ID(), l); err != nil || !res.Counted {
			b.Fatal(res, err)
		}
	}
	if err := n.SaveVersions(s.ID()); err != nil {
		b.Fatal(err)
	}
	return n, dir, s
}

// BenchmarkBatchLayers: what the batch layers a node keeps (D270) cost it
// as they grow: counting one more, the write of versions.json (once a
// second while layers arrive, ORANGE-068), and a start, which checks each
// again.
func BenchmarkBatchLayers(b *testing.B) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 100, func(uint64) uint64 { return 1 })
	for _, m := range []int{1000, 10000, 100000} {
		n, dir, s := layeredNode(b, p, x, m)
		target := x[len(x)-1].Batch.ID(s.Hash())
		b.Run(fmt.Sprintf("write/layers=%d", m), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := n.SaveVersions(s.ID()); err != nil {
					b.Fatal(err)
				}
			}
			// Since D272 versions.json keeps no layers, and none at all
			// with no rivals.
			size := int64(0)
			if st, err := os.Stat(filepath.Join(dir, node.VersionsFileName)); err == nil {
				size = st.Size()
			}
			b.ReportMetric(float64(size), "file-bytes")
		})
		n.Close()
		b.Run(fmt.Sprintf("open/layers=%d", m), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n, err := node.Open(dir, node.Options{})
				if err != nil {
					b.Fatal(err)
				}
				n.Close()
			}
		})
		// Counting more, last, so the writes and starts above hold m.
		n2, err := node.Open(dir, node.Options{})
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("add/layers=%d", m), func(b *testing.B) {
			i := uint64(m)
			for b.Loop() {
				if _, err := n2.AddBatchLayer(s.ID(), layer.Leveled{Level: layer.LevelBatch, Target: target, Nonce: i}); err != nil {
					b.Fatal(err)
				}
				i++
			}
		})
		n2.Close()
	}
}

// BenchmarkSwitch: a layer makes the batch versions select a rival chain
// of a node running n batches, each with a pool store on disk; the node
// writes versions.json and node.json and is reloaded (Close and Open),
// which sets the moved-out pools' stores aside (D270). The rival forks
// at batch 0 (every batch moved out) or at the newest batch (one moved
// out).
func BenchmarkSwitch(b *testing.B) {
	p := testutil.OpenChainParams()
	for _, nb := range []int{100, 1000} {
		x := testutil.ChainReleases(p, nb, func(uint64) uint64 { return 1 })
		for _, fork := range []int{nb - 1, 0} {
			y := testutil.ChainReleases(p, nb, func(k uint64) uint64 {
				if int(k) >= fork {
					return 2
				}
				return 1
			})
			b.Run(fmt.Sprintf("batches=%d/moved=%d", nb, nb-fork), func(b *testing.B) {
				for b.Loop() {
					b.StopTimer()
					n, dir := openChainNode(b, p, x)
					s, _ := n.Engine().Series(x[0].Batch.Series)
					// An empty store for each pool, as the pools would have.
					pools := filepath.Join(dir, "pools", s.ID().String())
					if err := os.MkdirAll(pools, 0o700); err != nil {
						b.Fatal(err)
					}
					for _, r := range x {
						for k := r.Batch.StartPool; k <= r.Batch.EndPool; k++ {
							l, _, err := store.Open(filepath.Join(pools, strconv.FormatUint(k, 10)+".log"), store.Options{})
							if err != nil {
								b.Fatal(err)
							}
							l.Close()
						}
					}
					for _, r := range y[fork:] {
						if res, err := n.AddRelease(r); err != nil || !res.Rival || res.Switched {
							b.Fatal(res, err)
						}
					}
					b.StartTimer()
					res, err := n.AddBatchLayer(s.ID(), layer.Leveled{Level: layer.LevelBatch, Target: y[nb-1].Batch.ID(s.Hash())})
					if err != nil || !res.Switched {
						b.Fatal(res, err)
					}
					n.Close()
					n, err = node.Open(dir, node.Options{})
					if err != nil {
						b.Fatal(err)
					}
					b.StopTimer()
					n.Close()
					b.StartTimer()
				}
			})
		}
	}
}

// BenchmarkLayerWhileWriting counts 200 batch layers, 1 ms apart, on a
// node keeping m of them while versions.json is written over and over,
// and reports the longest a layer waited (run with -benchtime 1x).
func BenchmarkLayerWhileWriting(b *testing.B) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 100, func(uint64) uint64 { return 1 })
	for _, m := range []int{10000, 100000} {
		n, _, s := layeredNode(b, p, x, m)
		target := x[len(x)-1].Batch.ID(s.Hash())
		b.Run(fmt.Sprintf("layers=%d", m), func(b *testing.B) {
			var worst time.Duration
			i := uint64(m)
			for b.Loop() {
				done := make(chan struct{})
				go func() {
					for {
						select {
						case <-done:
							return
						default:
						}
						if err := n.SaveVersions(s.ID()); err != nil {
							b.Error(err)
							return
						}
					}
				}()
				for range 200 {
					t0 := time.Now()
					if _, err := n.AddBatchLayer(s.ID(), layer.Leveled{Level: layer.LevelBatch, Target: target, Nonce: i}); err != nil {
						b.Fatal(err)
					}
					worst = max(worst, time.Since(t0))
					i++
					time.Sleep(time.Millisecond)
				}
				close(done)
			}
			b.ReportMetric(float64(worst.Nanoseconds()), "worst-ns")
		})
		n.Close()
	}
}
