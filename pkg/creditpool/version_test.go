package creditpool_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// The pools of each batch version are held under that version's series
// (Series.Version): a credit entry and a pool entry of the rival version
// are taken by the rival's pools, and the held version's pools answer
// them as another history, never invalid (Black's C4, D260).
func TestVersionPoolsJudgeTheirOwnVersion(t *testing.T) {
	p := testutil.OpenChainParams()
	rs := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	held := testutil.MustSeries(p)
	for _, r := range rs {
		if _, err := held.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	alt := rs[1].Batch
	alt.PoolCount, alt.EndPool, alt.EndCredit = 2, alt.StartPool+1, alt.StartCredit+2*p.PoolSize-1
	rival, err := held.Version([]series.Release{rs[0], testutil.SignBatch(held, alt, "issuer")})
	if err != nil {
		t.Fatal(err)
	}
	all := func(uint64) bool { return true }
	heldPools := creditpool.New(held, creditpool.Config{}, all)
	rivalPools := creditpool.New(rival, creditpool.Config{}, all)

	serial, _ := rival.PoolRange(1)
	k := testutil.NewKeys(rival)
	claim := k.Claim(serial, testutil.P("alice", 100))
	e, _, err := credit.Build(context.Background(), rival, serial, credit.Root(rival.Hash(), rival.PoolID(1), serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := rivalPools.AddCreditEntry(e, creditpool.Sender{}); err != nil || !r.Pending {
		t.Fatalf("the rival's pools: %+v %v", r, err)
	}
	_, err = heldPools.AddCreditEntry(e, creditpool.Sender{})
	if err == nil || !creditpool.OtherHistory(err) || creditpool.Invalid(err) {
		t.Fatalf("the held pools on the rival's credit entry: %v", err)
	}
	heads, err := poolentry.HeadsOf(rival, 1)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), rival, heads, poolentry.Root(rival.Hash(), rival.PoolID(1)), []*credit.Entry{e}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := rivalPools.AddPoolEntry(1, pe, creditpool.Sender{}); err != nil || r.Missing {
		t.Fatalf("the rival's pool entry: %+v %v", r, err)
	}
	_, err = heldPools.AddPoolEntry(1, pe, creditpool.Sender{})
	if err == nil || !creditpool.OtherHistory(err) || creditpool.Invalid(err) {
		t.Fatalf("the held pools on the rival's pool entry: %v", err)
	}
}
