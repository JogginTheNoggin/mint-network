package rpc_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// creditHistory gives f's pool 1 a selected pool history of depth pool
// entries on the credit path, each naming one credit entry holding one
// payment, turn by turn on the pool's credits 4 to 7: each credit's claim,
// then its owner paying herself. Turns keep each credit under the pending
// set's 64 entries per credit (creditpool.DefaultPendingPerCredit), as a
// node's Prune would. It returns the tid of credit 5's last payment.
func creditHistory(tb testing.TB, f *fixture, depth int) hash.Hash {
	tb.Helper()
	ctx := context.Background()
	id, h := f.s.ID(), f.s.Hash()
	prev := map[uint64]*tx.Tx{}
	for i := 0; i < depth; i++ {
		m := 4 + uint64(i%4)
		t := f.k.Claim(m, P("alice", 100))
		if p, ok := prev[m]; ok {
			t = f.k.Spend(m, []testutil.In{f.k.Out(p, 0, "alice")}, P("alice", 100))
		}
		if _, err := f.n.SubmitTx(t); err != nil {
			tb.Fatalf("payment %d: %v", i, err)
		}
		if _, _, err := f.n.BuildCredit(ctx, id, m, 1<<20); err != nil {
			tb.Fatalf("credit entry %d: %v", i, err)
		}
		if _, _, err := f.n.BuildPool(ctx, id, 1, 1<<20); err != nil {
			tb.Fatalf("pool entry %d: %v", i, err)
		}
		prev[m] = t
	}
	return prev[5].TID(h)
}

// O12.2 (S8-10, S8-11; D407): the reads a watcher makes at the tip of a
// credit-path pool history, through the RPC with JSON, at history depths
// 32 and 240 pool entries, with one payment pending at the tip. Each
// should answer in under 10 ms and not grow with the depth: the pages and
// the head reads are bounded; only the credit chain's default page grows,
// up to DefaultCreditChainPage entries (credit-chain-tip reads its last
// 16 instead).
//
//	go test ./pkg/rpc -run '^$' -bench O122TipReads -benchtime 200x
func BenchmarkO122TipReads(b *testing.B) {
	for _, depth := range []int{32, 240} {
		f := newFixtureTB(b)
		id := f.s.ID()
		start := time.Now()
		last := creditHistory(b, f, depth)
		b.Logf("depth %d built in %v", depth, time.Since(start).Round(time.Millisecond))
		alice := f.k.Addr("alice")
		// A pending payment at the tip, as a watcher sees one.
		if hs, err := f.c.CreditHoldings(id, 5); err == nil && len(hs) == 1 {
			in := tx.Input{TID: hs[0].TID, Index: hs[0].Index}
			spent := f.k.Spend(5, []testutil.In{{Input: in, Owner: "alice"}}, P("bob", 100))
			if _, err := f.n.SubmitTx(spent); err != nil {
				b.Fatal(err)
			}
		}
		chainFrom := uint64(0)
		if n := uint64(depth / 4); n > 16 {
			chainFrom = n - 16
		}
		reads := []struct {
			name string
			do   func() error
		}{
			{"status", func() error { _, err := f.c.Status(); return err }},
			{"credit-pools", func() error { _, err := f.c.CreditPools(&id, 0, 0); return err }},
			{"pool-history", func() error { _, err := f.c.PoolHistory(id, 1, rpc.PoolHistoryQuery{}); return err }},
			{"credit-chain-tip", func() error { _, err := f.c.CreditChainPage(id, 5, chainFrom, 16); return err }},
			{"credit-chain-page", func() error { _, err := f.c.CreditChain(id, 5); return err }},
			{"head-proof", func() error { _, err := f.c.HeadProof(id, 5, hash.Hash{}); return err }},
			{"settlement", func() error {
				_, err := f.c.Settlement(id, 5, last, engine.LevelPoolEntry, weight.Zero)
				return err
			}},
			{"credit-holdings", func() error { _, err := f.c.CreditHoldings(id, 5); return err }},
			{"credit-pending", func() error { _, err := f.c.CreditPending(id, 5); return err }},
			{"credit-address", func() error {
				_, err := f.c.CreditAddress(rpc.CreditAddressQuery{Series: &id, Address: alice})
				return err
			}},
			{"batches", func() error { _, err := f.c.BatchChain(id, 0, 0); return err }},
		}
		for _, r := range reads {
			b.Run(fmt.Sprintf("depth=%d/%s", depth, r.name), func(b *testing.B) {
				if err := r.do(); err != nil {
					b.Fatal(err)
				}
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := r.do(); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(float64(b.Elapsed().Microseconds())/float64(b.N)/1000, "ms/read")
			})
		}
	}
}
