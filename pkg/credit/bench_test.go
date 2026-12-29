package credit_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// BenchmarkCreditEntryTry is the credit entry builder's cost per nonce
// tried, by the number of transactions (O1.4, ORANGE-059). The minimum is
// out of reach, so every try is counted. Compare entry.BenchmarkBuildTry.
func BenchmarkCreditEntryTry(b *testing.B) {
	for _, id := range []hash.ID{hash.SHA256, hash.SHA512_256, hash.BLAKE3} {
		for _, n := range []int{1, 16, 256} {
			b.Run(fmt.Sprintf("%s/txs=%d", id.Name(), n), func(b *testing.B) {
				p := testutil.ExampleParams()
				p.HashID, p.PoolSize, p.MinEntryStrength = id, 1024, 255
				p = testutil.WithCredits(p, 1024)
				s := testutil.MustSeries(p)
				txs := make([]*tx.Tx, n)
				for i := range txs {
					// Only the tid counts here, so the transactions are unsigned.
					txs[i] = &tx.Tx{Credit: s.Credit(uint64(i)), Outputs: []tx.Output{{Address: hash.Hash{1}, Amount: p.Supply}}}
				}
				b.ReportAllocs()
				b.ResetTimer()
				_, _, err := credit.Build(context.Background(), s, 0, hash.Hash{2}, txs, 0, uint64(b.N))
				if !errors.Is(err, credit.ErrNotFound) {
					b.Fatal(err)
				}
			})
		}
	}
}
