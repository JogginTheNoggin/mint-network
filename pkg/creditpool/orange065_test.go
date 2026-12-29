package creditpool_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// TestOrange065PendingShares fills a pool's pending set past every share
// with random rival credit entries, paying and empty, on all 4 credits,
// with small limits so that each of makeRoom's cases evicts often, and
// prunes now and then. It logs a digest of every result and prune, which
// is the same for makeRoom looking at the whole pending set, as before
// ORANGE-065, and at only the share it takes from.
func TestOrange065PendingShares(t *testing.T) {
	bn := newBench(t, 6)
	h := bn.s.Hash()
	pool := bn.s.PoolID(0)
	evicted, pending, missing := 0, 0, 0
	for seed := int64(1); seed <= 6; seed++ {
		r := rand.New(rand.NewSource(seed))
		var cs *creditpool.Series
		dig := sha256.New()
		have := make([]int, bn.s.PoolSize())
		for step := 0; step < 800; step++ {
			if step%80 == 0 {
				// Pending entries leave only when included, which this test
				// does not do, so it starts again once the set is full.
				cs = creditpool.New(bn.s, creditpool.Config{MaxPending: 10, PendingPerCredit: 4, PendingRivals: 2},
					func(uint64) bool { return true })
				clear(have)
			}
			if r.Intn(60) == 0 {
				fmt.Fprintln(dig, "prune", cs.Prune())
				clear(have) // what Prune dropped is added again from the root
				continue
			}
			c := r.Intn(int(bn.s.PoolSize()))
			// The height built on, main's entry i-1, among those added.
			i := r.Intn(have[c] + 1)
			if i == len(bn.main) {
				i--
			}
			prev := credit.Root(h, pool, bn.first+uint64(c))
			if i > 0 {
				prev = bn.main[i-1].ces[c].Hash(bn.s)
			}
			var txs []*tx.Tx
			if r.Intn(3) == 0 {
				txs = []*tx.Tx{bn.txs[i][c]}
			}
			e, _, err := credit.Build(context.Background(), bn.s, bn.first+uint64(c), prev, txs, r.Uint64(), 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			if r.Intn(3) == 0 {
				e = bn.main[i].ces[c] // main's own entry, which others build on
				if i == have[c] {
					have[c]++
				}
			}
			res, err := cs.AddCreditEntry(e, creditpool.Sender{})
			var ev hash.Hash
			if res.Evicted != nil {
				ev = *res.Evicted
				evicted++
			}
			if res.Pending {
				pending++
			}
			if res.Missing {
				missing++
			}

			fmt.Fprintln(dig, step, res.Hash, res.Known, res.Missing, res.Pending, ev, err)
		}
		t.Logf("seed %d: digest %x", seed, dig.Sum(nil)[:8])
	}
	if evicted < 50 {
		t.Fatalf("only %d evictions; the test does not reach makeRoom", evicted)
	}
	t.Logf("%d evictions, %d pending, %d missing", evicted, pending, missing)
}
