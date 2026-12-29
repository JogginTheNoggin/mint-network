package node_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// appendDeadLayers appends m batch layer records to the node's batch
// layer log in dir that count on no batch the node holds, as the layers
// of pruned versions are.
func appendDeadLayers(b *testing.B, dir string, id hash.Hash, m int) {
	b.Helper()
	lg, _, err := store.Open(filepath.Join(dir, node.BatchLayersFileName), store.Options{NoSync: true})
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < m; i++ {
		l := layer.Leveled{Level: layer.LevelBatch, Target: hash.Hash(sha256.Sum256([]byte(fmt.Sprint("gone", i)))), Nonce: uint64(i)}
		w := encoding.NewWriter(hash.Size + layer.LeveledSize)
		w.Raw(id[:])
		l.EncodeTo(w)
		if err := lg.Append(store.Record{Kind: store.KindLayer, Data: w.Bytes()}); err != nil {
			b.Fatal(err)
		}
	}
	if err := lg.Close(); err != nil {
		b.Fatal(err)
	}
}

// BenchmarkBatchLayerLog: what batchlayers.log (D272) costs a node keeping
// m batch layers: the start, which counts each again; a start whose log
// is more than half dead, which writes it again (compaction); and the
// file's size per layer.
func BenchmarkBatchLayerLog(b *testing.B) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 100, func(uint64) uint64 { return 1 })
	for _, m := range []int{100000, 1000000} {
		n, dir, s := layeredNode(b, p, x, m)
		id := s.ID()
		n.Close()
		path := filepath.Join(dir, node.BatchLayersFileName)
		b.Run(fmt.Sprintf("open/layers=%d", m), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n, err := node.Open(dir, node.Options{})
				if err != nil {
					b.Fatal(err)
				}
				n.Close()
			}
			st, _ := os.Stat(path)
			b.ReportMetric(float64(st.Size())/float64(m), "bytes/layer")
		})
		live, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("compact/layers=%d", m), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				if err := os.WriteFile(path, live, 0o600); err != nil {
					b.Fatal(err)
				}
				appendDeadLayers(b, dir, id, m+1)
				b.StartTimer()
				n, err := node.Open(dir, node.Options{})
				if err != nil {
					b.Fatal(err)
				}
				b.StopTimer()
				n.Close()
				b.StartTimer()
			}
			st, _ := os.Stat(path)
			if st.Size() > int64(len(live))+int64(len(live))/10 {
				b.Fatalf("not written again: %d bytes, %d live", st.Size(), len(live))
			}
		})
	}
}

// BenchmarkPoolLayerRouted counts pool entry layers on a pool of the
// running chain of an explicit series through the node's one home of its
// pools (node.AddLayer, C13, D272), which routes by pool id and weighs the
// version again, against the version's creditpool directly, as a second
// copy of the pools took them before D272, with and without a rival of
// the newest batch held.
func BenchmarkPoolLayerRouted(b *testing.B) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 100, func(uint64) uint64 { return 1 })
	for _, rivals := range []int{0, 1} {
		n, _ := openChainNode(b, p, x)
		s, _ := n.Engine().Series(x[0].Batch.Series)
		h, id := s.Hash(), s.ID()
		if rivals > 0 {
			// A rival of the newest batch, held beside it.
			y := testutil.ChainReleases(p, 100, func(k uint64) uint64 {
				if k == 99 {
					return 2
				}
				return 1
			})
			if res, err := n.AddRelease(y[99]); err != nil || !res.Rival {
				b.Fatal(res, err)
			}
		}
		// A pool entry with one credit entry in the first pool of batch 1.
		k := x[1].Batch.StartPool
		serial, _ := s.PoolRange(k)
		pid := s.PoolID(k)
		claim := testutil.NewKeys(s).Claim(serial, testutil.P("alice", 100))
		ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
		if err != nil {
			b.Fatal(err)
		}
		heads, err := poolentry.HeadsOf(s, k)
		if err != nil {
			b.Fatal(err)
		}
		pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
		if err != nil {
			b.Fatal(err)
		}
		var local creditpool.Sender
		if _, err := n.AddCreditEntry(id, ce, local); err != nil {
			b.Fatal(err)
		}
		if _, err := n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil {
			b.Fatal(err)
		}
		hd, _ := n.Engine().Versions(id)
		cp, _ := hd.Pools(x[1].Batch.ID(h))
		nonce := uint64(0)
		b.Run(fmt.Sprintf("node/rivals=%d", rivals), func(b *testing.B) {
			for b.Loop() {
				if res, err := n.AddLayer(id, pid, layer.Leveled{Level: layer.LevelPoolEntry, Target: pe.Hash(h), Nonce: nonce}); err != nil || !res.Counted {
					b.Fatal(res, err)
				}
				nonce++
			}
		})
		b.Run(fmt.Sprintf("creditpool/rivals=%d", rivals), func(b *testing.B) {
			for b.Loop() {
				if _, counted, err := cp.AddLayer(k, layer.Leveled{Level: layer.LevelPoolEntry, Target: pe.Hash(h), Nonce: nonce}); err != nil || !counted {
					b.Fatal(counted, err)
				}
				nonce++
			}
		})
		n.Close()
	}
}
