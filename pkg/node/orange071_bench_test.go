package node_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// itemsNode opens a node running a 100-batch explicit chain with a pool
// entry (holding one credit entry) in the first pool of batch 1, and
// returns what a benchmark needs to add items to that pool.
type itemsNode struct {
	n    *node.Node
	dir  string
	s    *series.Series
	id   hash.Hash
	pid  hash.Hash
	pe   *poolentry.Entry
	ce   *credit.Entry
	ser  uint64
	path string
}

func openItemsNode(b *testing.B) *itemsNode { return openItemsNodeT(b) }

func openItemsNodeT(b testing.TB) *itemsNode {
	b.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 100, func(uint64) uint64 { return 1 })
	n, dir := openChainNode(b, p, x)
	s, _ := n.Engine().Series(x[0].Batch.Series)
	h, id := s.Hash(), s.ID()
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
	return &itemsNode{n: n, dir: dir, s: s, id: id, pid: pid, pe: pe, ce: ce, ser: serial,
		path: filepath.Join(dir, node.PoolItemsDirName, id.String(), x[1].Batch.ID(h).String()+".log")}
}

func (in *itemsNode) layer(nonce uint64) layer.Leveled {
	return layer.Leveled{Level: layer.LevelPoolEntry, Target: in.pe.Hash(in.s.Hash()), Nonce: nonce}
}

// BenchmarkPoolItemLog: what a batch version's pool item log (D274)
// costs as it grows: taking in one more pool entry layer (kept in the
// log), the log's size per item, and a start, which takes every item in
// again before the versions select. Pool entry layers are the smallest
// item; credit entries are timed by BenchmarkPoolItemLogCredits.
func BenchmarkPoolItemLog(b *testing.B) {
	for _, m := range []int{10000, 100000, 1000000} {
		in := openItemsNode(b)
		for i := 0; i < m; i++ {
			if res, err := in.n.AddLayer(in.id, in.pid, in.layer(uint64(i))); err != nil || !res.Counted {
				b.Fatal(res, err)
			}
		}
		in.n.Close()
		b.Run(fmt.Sprintf("open/items=%d", m), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n, err := node.Open(in.dir, node.Options{})
				if err != nil {
					b.Fatal(err)
				}
				n.Close()
			}
			st, err := os.Stat(in.path)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportMetric(float64(st.Size())/float64(m), "bytes/item")
		})
		// One more item, last, so the starts above hold m.
		var err error
		if in.n, err = node.Open(in.dir, node.Options{}); err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("add/items=%d", m), func(b *testing.B) {
			i := uint64(m)
			for b.Loop() {
				if _, err := in.n.AddLayer(in.id, in.pid, in.layer(i)); err != nil {
					b.Fatal(err)
				}
				i++
			}
		})
		in.n.Close()
	}
}

// BenchmarkPoolItemLogCredits: the same for credit entries, a chain of m
// empty credit entries on one credit, each kept in the log and checked
// again on start.
func BenchmarkPoolItemLogCredits(b *testing.B) {
	for _, m := range []int{1000, 5000} {
		in := openItemsNode(b)
		h := in.s.Hash()
		prev := in.ce.Hash(in.s)
		var local creditpool.Sender
		for i := 0; i < m; i++ {
			e, _, err := credit.Build(context.Background(), in.s, in.ser, prev, nil, 0, 1<<16)
			if err != nil {
				b.Fatal(err)
			}
			if res, err := in.n.AddCreditEntry(in.id, e, local); err != nil || res.Results[0].Pool.Known {
				b.Fatal(res, err)
			}
			prev = e.Hash(in.s)
		}
		_ = h
		in.n.Close()
		b.Run(fmt.Sprintf("open/items=%d", m), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n, err := node.Open(in.dir, node.Options{})
				if err != nil {
					b.Fatal(err)
				}
				n.Close()
			}
			st, _ := os.Stat(in.path)
			b.ReportMetric(float64(st.Size())/float64(m), "bytes/item")
		})
	}
}

// BenchmarkSwitchingWindow counts batch layers on a node that has
// switched chains and not yet been reloaded, keeping m batch layers: each
// call goes through switchVersions again until the reload.
func BenchmarkSwitchingWindow(b *testing.B) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 100, func(uint64) uint64 { return 1 })
	y := testutil.ChainReleases(p, 100, func(k uint64) uint64 {
		if k == 99 {
			return 2
		}
		return 1
	})
	for _, m := range []int{1000, 100000} {
		n, _, s := layeredNode(b, p, x, m)
		h := s.Hash()
		if res, err := n.AddRelease(y[99]); err != nil || !res.Rival {
			b.Fatal(res, err)
		}
		// Layers on the rival's batch until it is heavier and the node switches.
		switched := false
		for i := 0; i <= 4*m && !switched; i++ {
			res, err := n.AddBatchLayer(s.ID(), layer.Leveled{Level: layer.LevelBatch, Target: y[99].Batch.ID(h), Nonce: uint64(i)})
			if err != nil {
				b.Fatal(err)
			}
			switched = res.Switched
		}
		if !switched {
			b.Fatal("the node did not switch")
		}
		nonce := uint64(10 * m)
		b.Run(fmt.Sprintf("layers=%d", m), func(b *testing.B) {
			for b.Loop() {
				if _, err := n.AddBatchLayer(s.ID(), layer.Leveled{Level: layer.LevelBatch, Target: y[99].Batch.ID(h), Nonce: nonce}); err != nil {
					b.Fatal(err)
				}
				nonce++
			}
		})
		n.Close()
	}
}
