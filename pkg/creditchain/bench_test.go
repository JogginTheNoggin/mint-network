package creditchain_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// payments builds n credit entries of credit 1 after prev, each with one
// payment of the last one's portion, starting from portion from (nil: a
// claim first). A rival branch takes the same payments from another
// nonce start, so its entries differ.
func payments(b *testing.B, s *series.Series, k *testutil.Keys, prev hash.Hash, from *tx.Tx, n int, start uint64) ([]*credit.Entry, *tx.Tx) {
	b.Helper()
	out := make([]*credit.Entry, n)
	last := from
	for i := range out {
		var t *tx.Tx
		if last == nil {
			t = k.Claim(1, testutil.P("alice", 100))
		} else {
			t = k.Spend(1, []testutil.In{k.Out(last, 0, "alice")}, testutil.P("alice", 100))
		}
		e, _, err := credit.Build(context.Background(), s, 1, prev, []*tx.Tx{t}, start, 1<<20)
		if err != nil {
			b.Fatal(err)
		}
		out[i], prev, last = e, e.Hash(s), t
	}
	return out, last
}

func load(b *testing.B, s *series.Series, es []*credit.Entry) *creditchain.Chain {
	b.Helper()
	c := creditchain.New(s, 1)
	for _, e := range es {
		if _, _, err := c.Add(e); err != nil {
			b.Fatal(err)
		}
	}
	return c
}

// BenchmarkChainAdd adds credit entries of one payment each that extend
// the chain, each checked in full (credit.Check).
func BenchmarkChainAdd(b *testing.B) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	es, _ := payments(b, s, k, credit.Root(s.Hash(), s.PoolID(0), 1), nil, 1024, 0)
	var c *creditchain.Chain
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		j := i % len(es)
		if j == 0 {
			b.StopTimer()
			c = creditchain.New(s, 1)
			b.StartTimer()
		}
		if _, _, err := c.Add(es[j]); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkChainStep moves the state one entry back and forth at the tip
// of a chain of n entries, as asking the view at a pending entry's
// previous and then at the head does.
func BenchmarkChainStep(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("len=%d", n), func(b *testing.B) {
			s := testutil.ExampleSeries()
			k := testutil.NewKeys(s)
			es, _ := payments(b, s, k, credit.Root(s.Hash(), s.PoolID(0), 1), nil, n, 0)
			c := load(b, s, es)
			a, z := es[n-2].Hash(s), es[n-1].Hash(s)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := c.View(a); err != nil {
					b.Fatal(err)
				}
				if _, err := c.View(z); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkChainRival adds a rival branch forking depth entries back from
// the tip of a chain of 1,001, one entry at a time, as a chase delivers
// it. The figure is per rival entry.
func BenchmarkChainRival(b *testing.B) {
	for _, depth := range []int{10, 100, 1000} {
		b.Run(fmt.Sprintf("depth=%d", depth), func(b *testing.B) {
			const n = 1001
			s := testutil.ExampleSeries()
			k := testutil.NewKeys(s)
			root := credit.Root(s.Hash(), s.PoolID(0), 1)
			es, _ := payments(b, s, k, root, nil, n, 0)
			prev, from := es[n-depth-1].Hash(s), es[n-depth-1].Txs[0]
			rival, _ := payments(b, s, k, prev, from, depth, 1<<32)
			b.ReportAllocs()
			b.ResetTimer()
			for done := 0; done < b.N; {
				b.StopTimer()
				c := load(b, s, es)
				b.StartTimer()
				for _, e := range rival {
					if done == b.N {
						break
					}
					if _, known, err := c.Add(e); err != nil || known {
						b.Fatal(known, err)
					}
					done++
				}
			}
		})
	}
}
