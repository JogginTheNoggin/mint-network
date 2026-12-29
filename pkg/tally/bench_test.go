package tally_test

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// target returns a distinct hash for i.
func target(h hash.Func, i uint64) hash.Hash {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], i)
	return h(b[:])
}

// BenchmarkTallyAdd counts new layers, each on its own transaction, as a
// node takes them in (step 4b, O3.2). It reports the memory the tally
// keeps per layer.
func BenchmarkTallyAdd(b *testing.B) {
	h := testutil.ExampleSeries().Hash()
	targets := make([]hash.Hash, 1<<12)
	for i := range targets {
		targets[i] = target(h, uint64(i))
	}
	tl := tally.New(h, 0)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	b.ReportAllocs()
	n := uint64(0)
	for b.Loop() {
		_, _ = tl.Add(layer.Leveled{Level: layer.LevelTx, Target: targets[n%uint64(len(targets))], Nonce: n})
		n++
	}
	b.StopTimer()
	runtime.GC()
	runtime.ReadMemStats(&after)
	b.ReportMetric(float64(after.HeapAlloc-before.HeapAlloc)/float64(n), "heapB/layer")
	runtime.KeepAlive(tl)
}

// BenchmarkTallyAddParallel adds layers from every core at once, as
// peers' layers arrive together.
func BenchmarkTallyAddParallel(b *testing.B) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 0)
	var n atomic.Uint64
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			i := n.Add(1)
			_, _ = tl.Add(layer.Leveled{Level: layer.LevelTx, Target: hash.Hash{byte(i), byte(i >> 8)}, Nonce: i})
		}
	})
}

// credits builds n credit entries of tids transactions each, with two
// layers on each credit entry and on each tid.
func credits(b *testing.B, tl *tally.Tally, h hash.Func, base uint64, n, tids int) []tally.Credit {
	b.Helper()
	out := make([]tally.Credit, n)
	for i := range out {
		m := tally.Credit{Hash: target(h, base+uint64(i)<<20)}
		for j := 0; j < tids; j++ {
			m.TIDs = append(m.TIDs, target(h, base+uint64(i)<<20+uint64(j)+1))
		}
		for k := uint64(0); k < 2; k++ {
			_, _ = tl.Add(layer.Leveled{Level: layer.LevelCreditEntry, Target: m.Hash, Nonce: k})
			for _, tid := range m.TIDs {
				_, _ = tl.Add(layer.Leveled{Level: layer.LevelTx, Target: tid, Nonce: k})
			}
		}
		out[i] = m
	}
	return out
}

// BenchmarkOwnCredit asks own(m) of a credit entry of n transactions.
func BenchmarkOwnCredit(b *testing.B) {
	h := testutil.ExampleSeries().Hash()
	for _, n := range []int{1, 16, 256} {
		b.Run(fmt.Sprintf("tids=%d", n), func(b *testing.B) {
			tl := tally.New(h, 0)
			m := credits(b, tl, h, 0, 1, n)[0]
			b.ReportAllocs()
			for b.Loop() {
				_ = tl.OwnCredit(m)
			}
		})
	}
}

// BenchmarkOwnPool asks own(p) of a pool entry of 32 credit entries.
func BenchmarkOwnPool(b *testing.B) {
	h := testutil.ExampleSeries().Hash()
	for _, n := range []int{1, 16} {
		b.Run(fmt.Sprintf("credits=32,tids=%d", n), func(b *testing.B) {
			tl := tally.New(h, 0)
			ms := credits(b, tl, h, 0, 32, n)
			p := target(h, 1<<40)
			b.ReportAllocs()
			for b.Loop() {
				_ = tl.OwnPool(p, ms)
			}
		})
	}
}

// BenchmarkHistory asks the weight of a pool history of n pool entries,
// each of 32 credit entries of one transaction: History walks them all.
func BenchmarkHistory(b *testing.B) {
	h := testutil.ExampleSeries().Hash()
	for _, n := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("pools=%d", n), func(b *testing.B) {
			tl := tally.New(h, 0)
			pools := make([]tally.Pool, n)
			for i := range pools {
				pools[i] = tally.Pool{Hash: target(h, 1<<40+uint64(i)), Credits: credits(b, tl, h, uint64(i)<<28, 32, 1)}
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = tl.History(pools)
			}
		})
	}
}
