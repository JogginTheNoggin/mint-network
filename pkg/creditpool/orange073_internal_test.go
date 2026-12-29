package creditpool

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// BenchmarkCreditAskLookup: what answering one hash of a credit ask
// (step 6b, D278) costs a version's pools that hold items in n pools,
// for a hash they do not hold: CreditEntry and PoolEntry look in every
// pool in turn, under the series' lock.
func BenchmarkCreditAskLookup(b *testing.B) {
	for _, n := range []uint64{32, 1024, 16384} {
		p := testutil.ExplicitParams(1, n, 4)
		rs := testutil.ChainReleases(p, 1, func(uint64) uint64 { return n })
		s := testutil.MustSeries(p)
		for _, r := range rs {
			if _, err := s.AddRelease(r); err != nil {
				b.Fatal(err)
			}
		}
		c := New(s, Config{}, func(uint64) bool { return true })
		c.mu.Lock()
		for k := uint64(0); k < n; k++ {
			if _, err := c.pool(k); err != nil {
				b.Fatal(err)
			}
		}
		c.mu.Unlock()
		var miss hash.Hash
		miss[0] = 0xEE
		b.Run(fmt.Sprintf("pools=%d/credit-entry", n), func(b *testing.B) {
			for b.Loop() {
				if _, ok := c.CreditEntry(miss); ok {
					b.Fatal("held")
				}
			}
		})
		b.Run(fmt.Sprintf("pools=%d/pool-entry", n), func(b *testing.B) {
			for b.Loop() {
				if _, ok := c.PoolEntry(miss); ok {
					b.Fatal("held")
				}
			}
		})
	}
}
