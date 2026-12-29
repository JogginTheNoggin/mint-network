package credit_test

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// BenchmarkOrange084StatedWork: what p2p's statedItem works out of a
// credit entry each time it is written to a peer at entry-weights 2
// (S6-10): decode it, work out its hash, then its tids again for the
// tally's stat. It runs in each peer's write loop, so an entry passed on
// to n peers costs it n times (ORANGE-084).
func BenchmarkOrange084StatedWork(b *testing.B) {
	for _, n := range []int{1, 16, 256} {
		b.Run(fmt.Sprintf("txs=%d", n), func(b *testing.B) {
			p := testutil.ExampleParams()
			p.PoolSize = 1024
			p = testutil.WithCredits(p, 1024)
			s := testutil.MustSeries(p)
			e := &credit.Entry{Serial: 0, Previous: hash.Hash{2}}
			for i := 0; i < n; i++ {
				e.Txs = append(e.Txs, &tx.Tx{Credit: s.Credit(uint64(i)), Outputs: []tx.Output{{Address: hash.Hash{1}, Amount: p.Supply}}})
			}
			body := e.Encode()
			b.ReportAllocs()
			for b.Loop() {
				d, err := credit.Decode(body)
				if err != nil {
					b.Fatal(err)
				}
				_ = d.Hash(s)
				_ = d.TIDs(s.Hash())
			}
		})
	}
}
