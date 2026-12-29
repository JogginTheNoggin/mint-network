package credit_test

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// BenchmarkCreditEntryHash: what working out a credit entry's hash costs,
// by its transactions (its tids are hashed again each time). Step 6b's
// receiver works it out for every pushed credit entry, to see whether it
// answers an ask (ORANGE-073).
func BenchmarkCreditEntryHash(b *testing.B) {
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
			b.ReportAllocs()
			for b.Loop() {
				_ = e.Hash(s)
			}
		})
	}
}
