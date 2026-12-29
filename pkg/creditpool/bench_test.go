package creditpool_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// bench is a history of pool 0 of the example series: each pool entry
// includes one credit entry for each of the pool's 4 credits, each with
// one payment of that credit's last portion.
type bench struct {
	s     *series.Series
	k     *testutil.Keys
	first uint64
	txs   [][]*tx.Tx // txs[i][c]: credit first+c's payment at height i+1
	main  []step
}

type step struct {
	ces []*credit.Entry
	pe  *poolentry.Entry
}

func newBench(b testing.TB, n int) *bench {
	b.Helper()
	s := testutil.ExampleSeries()
	first, _ := s.PoolRange(0)
	bn := &bench{s: s, k: testutil.NewKeys(s), first: first}
	last := make([]*tx.Tx, s.PoolSize())
	for i := 0; i < n; i++ {
		row := make([]*tx.Tx, s.PoolSize())
		for c := range row {
			serial := first + uint64(c)
			name := fmt.Sprintf("owner%d", c)
			if last[c] == nil {
				row[c] = bn.k.Claim(serial, testutil.P(name, 100))
			} else {
				row[c] = bn.k.Spend(serial, []testutil.In{bn.k.Out(last[c], 0, name)}, testutil.P(name, 100))
			}
			last[c] = row[c]
		}
		bn.txs = append(bn.txs, row)
	}
	heads, _ := poolentry.HeadsOf(s, 0)
	bn.main = bn.build(b, heads, 0, n, nil, 0)
	return bn
}

// build makes pool entries for heights from+1 to to, after the entries of
// prev (nil: the roots), with nonces from start, and leaves heads after
// them.
func (bn *bench) build(b testing.TB, heads *poolentry.Heads, from, to int, prev *step, start uint64) []step {
	b.Helper()
	s, h := bn.s, bn.s.Hash()
	pool := s.PoolID(0)
	prevPool := poolentry.Root(h, pool)
	prevCE := make([]hash.Hash, s.PoolSize())
	for c := range prevCE {
		prevCE[c] = credit.Root(h, pool, bn.first+uint64(c))
	}
	if prev != nil {
		prevPool = prev.pe.Hash(h)
		for c, ce := range prev.ces {
			prevCE[c] = ce.Hash(s)
		}
	}
	var out []step
	for i := from; i < to; i++ {
		st := step{}
		for c := range prevCE {
			e, eh, err := credit.Build(context.Background(), s, bn.first+uint64(c), prevCE[c], []*tx.Tx{bn.txs[i][c]}, start, 1<<20)
			if err != nil {
				b.Fatal(err)
			}
			st.ces, prevCE[c] = append(st.ces, e), eh
		}
		pe, ph, err := poolentry.Build(context.Background(), s, heads, prevPool, st.ces, start, 1<<20)
		if err != nil {
			b.Fatal(err)
		}
		if _, _, err := poolentry.Check(s, heads, prevPool, pe, st.ces); err != nil {
			b.Fatal(err)
		}
		st.pe, prevPool = pe, ph
		out = append(out, st)
	}
	return out
}

// headsAt returns the head table after the first i main entries.
func (bn *bench) headsAt(b testing.TB, i int) *poolentry.Heads {
	b.Helper()
	heads, _ := poolentry.HeadsOf(bn.s, 0)
	prev := poolentry.Root(bn.s.Hash(), bn.s.PoolID(0))
	for _, st := range bn.main[:i] {
		if _, _, err := poolentry.Check(bn.s, heads, prev, st.pe, st.ces); err != nil {
			b.Fatal(err)
		}
		prev = st.pe.Hash(bn.s.Hash())
	}
	return heads
}

func (bn *bench) load(b testing.TB, steps []step, cfg creditpool.Config) *creditpool.Series {
	b.Helper()
	cs := creditpool.New(bn.s, cfg, func(uint64) bool { return true })
	bn.add(b, cs, steps)
	return cs
}

func (bn *bench) add(b testing.TB, cs *creditpool.Series, steps []step) {
	b.Helper()
	for _, st := range steps {
		for _, ce := range st.ces {
			if _, err := cs.AddCreditEntry(ce, creditpool.Sender{}); err != nil {
				b.Fatal(err)
			}
		}
		r, err := cs.AddPoolEntry(0, st.pe, creditpool.Sender{})
		if err != nil || r.Missing || r.Deferred {
			b.Fatal(r, err)
		}
	}
}

// BenchmarkCreditPoolExtend takes in one height of the selected history:
// 4 credit entries, then the pool entry that includes them.
func BenchmarkCreditPoolExtend(b *testing.B) {
	bn := newBench(b, 1024)
	var cs *creditpool.Series
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		j := i % len(bn.main)
		if j == 0 {
			b.StopTimer()
			cs = creditpool.New(bn.s, creditpool.Config{}, func(uint64) bool { return true })
			b.StartTimer()
		}
		bn.add(b, cs, bn.main[j:j+1])
	}
}

// BenchmarkCreditPoolRivalPage takes in a rival forking depth heights back
// from the tip of a history of 1,001: its credit entries, then its pool
// entries through AddPoolPage as one page. The figure is per height.
func BenchmarkCreditPoolRivalPage(b *testing.B) {
	const n = 1001
	bn := newBench(b, n)
	for _, depth := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("depth=%d", depth), func(b *testing.B) {
			fork := n - depth
			rival := bn.build(b, bn.headsAt(b, fork), fork, n, &bn.main[fork-1], 1<<32)
			page := make([]*poolentry.Entry, len(rival))
			for i, st := range rival {
				page[i] = st.pe
			}
			b.ReportAllocs()
			b.ResetTimer()
			for done := 0; done < b.N; done += depth {
				b.StopTimer()
				cs := bn.load(b, bn.main, creditpool.Config{})
				b.StartTimer()
				for _, st := range rival {
					for _, ce := range st.ces {
						if _, err := cs.AddCreditEntry(ce, creditpool.Sender{}); err != nil {
							b.Fatal(err)
						}
					}
				}
				rs, err := cs.AddPoolPage(0, page, creditpool.Sender{})
				if err != nil || len(rs) != len(page) {
					b.Fatal(len(rs), err)
				}
			}
		})
	}
}

// BenchmarkCreditPoolPrune runs Prune on a history of 1,000 heights with
// n pending credit entries that build on their credits' heads, so it
// keeps them all: the walk Prune makes at every call.
func BenchmarkCreditPoolPrune(b *testing.B) {
	const n = 1000
	bn := newBench(b, n+1024)
	for _, pend := range []int{0, 1024, 4096} {
		b.Run(fmt.Sprintf("pending=%d", pend), func(b *testing.B) {
			cs := bn.load(b, bn.main[:n], creditpool.Config{PendingPerCredit: 1024})
			cs.Prune() // the included entries leave the pending set
			// Pending: the credit entries of the next heights, which build on
			// the heads through each other (4 per height).
			for _, st := range bn.main[n : n+pend/4] {
				for _, ce := range st.ces {
					r, err := cs.AddCreditEntry(ce, creditpool.Sender{})
					if err != nil || !r.Pending {
						b.Fatal(r, err)
					}
				}
			}
			cs.Prune()
			b.ReportAllocs()
			for b.Loop() {
				if pr := cs.Prune(); pr.Pending != 0 || pr.CreditEntries != 0 || pr.PoolEntries != 0 {
					b.Fatal(pr)
				}
			}
		})
	}
}

// BenchmarkCreditPoolPruneMany runs Prune over a series of 1,024 followed
// pools, each holding one pending credit entry and unchanged since the
// last Prune: the call a node makes on a timer while most pools are idle
// (#513, ORANGE-064 P1).
func BenchmarkCreditPoolPruneMany(b *testing.B) {
	const pools = 1024
	s := testutil.MustSeries(testutil.WithCredits(testutil.ExampleParams(), 4*pools))
	k := testutil.NewKeys(s)
	cs := creditpool.New(s, creditpool.Config{}, func(uint64) bool { return true })
	for p := uint64(0); p < pools; p++ {
		first, _ := s.PoolRange(p)
		t := k.Claim(first, testutil.P("owner", 100))
		e, _, err := credit.Build(context.Background(), s, first, credit.Root(s.Hash(), s.PoolID(p), first), []*tx.Tx{t}, 0, 1<<20)
		if err != nil {
			b.Fatal(err)
		}
		if r, err := cs.AddCreditEntry(e, creditpool.Sender{}); err != nil || !r.Pending {
			b.Fatal(r, err)
		}
	}
	cs.Prune()
	b.ReportAllocs()
	for b.Loop() {
		if pr := cs.Prune(); pr != (creditpool.Pruned{}) {
			b.Fatal(pr)
		}
	}
}

// BenchmarkCreditPoolLayer takes in a layer on the tip's newest credit
// entry of a history of 1,000 heights.
func BenchmarkCreditPoolLayer(b *testing.B) {
	bn := newBench(b, 1000)
	cs := bn.load(b, bn.main, creditpool.Config{})
	target := bn.main[999].ces[0].Hash(bn.s)
	b.ReportAllocs()
	nonce := uint64(0)
	for b.Loop() {
		// Strength under the series' minimum is refused by the tally after
		// the hold check; find layers that count once, outside the loop, is
		// too slow, so this times the hold check and the tally's refusal or
		// count alike.
		_, _, _ = cs.AddLayer(0, layer.Leveled{Level: layer.LevelCreditEntry, Target: target, Nonce: nonce})
		nonce++
	}
}
