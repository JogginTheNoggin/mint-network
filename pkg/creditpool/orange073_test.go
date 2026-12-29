package creditpool_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// ORANGE-073: CreditEntry and PoolEntry find each entry held, in
// whichever pool holds it, from the pool their index names, and nothing
// else; a Prune that drops nothing keeps them found.
func TestAskLookupFindsEachPool(t *testing.T) {
	const pools = 4
	p := testutil.ExplicitParams(1, pools, 4)
	s := testutil.MustSeries(p)
	for _, r := range testutil.ChainReleases(p, 1, func(uint64) uint64 { return pools }) {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	h := s.Hash()
	cs := creditpool.New(s, creditpool.Config{}, func(uint64) bool { return true })
	keys := testutil.NewKeys(s)
	var ces []*credit.Entry
	var pes []*poolentry.Entry
	for k := uint64(0); k < pools; k++ {
		pid := s.PoolID(k)
		serial, _ := s.PoolRange(k)
		ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, pid, serial), []*tx.Tx{keys.Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		heads, err := poolentry.HeadsOf(s, k)
		if err != nil {
			t.Fatal(err)
		}
		pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cs.AddCreditEntry(ce, local); err != nil {
			t.Fatal(err)
		}
		if _, err := cs.AddPoolEntry(k, pe, local); err != nil {
			t.Fatal(err)
		}
		ces, pes = append(ces, ce), append(pes, pe)
	}
	check := func(when string) {
		for k := range ces {
			if e, ok := cs.CreditEntry(ces[k].Hash(s)); !ok || e.Hash(s) != ces[k].Hash(s) {
				t.Fatalf("%s: credit entry of pool %d not found", when, k)
			}
			if e, ok := cs.PoolEntry(pes[k].Hash(h)); !ok || e.Hash(h) != pes[k].Hash(h) {
				t.Fatalf("%s: pool entry of pool %d not found", when, k)
			}
		}
		miss := hash.Hash{0xee}
		if _, ok := cs.CreditEntry(miss); ok {
			t.Fatalf("%s: a credit entry not held found", when)
		}
		if _, ok := cs.PoolEntry(miss); ok {
			t.Fatalf("%s: a pool entry not held found", when)
		}
	}
	check("taken")
	cs.Prune()
	check("after a Prune")
}
