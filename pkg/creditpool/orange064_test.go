package creditpool_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
)

// Prune skips a pool that took nothing in since the last Prune and had no
// fresh pool entries to spare (ORANGE-064). Fed the same items, a series
// pruned that way and one that walks every pool at each Prune drop the
// same counts and hold the same entries, through extensions, a pending
// tail, a rival page, a switch by a layer, and repeated Prunes.
func TestOrange064PruneSkipsUnchangedPools(t *testing.T) {
	bn := newBench(t, 60)
	cfg := creditpool.Config{KeepInactive: 1, MaxPending: 64}
	a := creditpool.New(bn.s, cfg, func(uint64) bool { return true })
	b := creditpool.New(bn.s, cfg, func(uint64) bool { return true })
	var all []step
	compare := func(at string) {
		t.Helper()
		pa, pb := a.Prune(), b.PruneAll()
		if pa != pb {
			t.Fatalf("%s: pruned %+v, walking every pool %+v", at, pa, pb)
		}
		for _, st := range all {
			ph := st.pe.Hash(bn.s.Hash())
			if a.HoldsPool(0, ph) != b.HoldsPool(0, ph) {
				t.Fatalf("%s: pool entry held differently", at)
			}
			for _, ce := range st.ces {
				m := ce.Hash(bn.s)
				if a.HoldsCredit(0, m) != b.HoldsCredit(0, m) {
					t.Fatalf("%s: credit entry held differently", at)
				}
			}
		}
	}
	feed := func(steps []step) {
		bn.add(t, a, steps)
		bn.add(t, b, steps)
		all = append(all, steps...)
	}
	feed(bn.main[:30])
	compare("after 30")
	compare("again")
	compare("again")
	// A pending tail of 5 heights past the tip.
	for _, st := range bn.main[30:35] {
		for _, ce := range st.ces {
			if _, err := a.AddCreditEntry(ce, creditpool.Sender{}); err != nil {
				t.Fatal(err)
			}
			if _, err := b.AddCreditEntry(ce, creditpool.Sender{}); err != nil {
				t.Fatal(err)
			}
		}
	}
	all = append(all, bn.main[30:35]...)
	compare("pending")
	// Two rival pages forking 10 and 20 back, then the main history grows.
	for i, depth := range []int{10, 20} {
		fork := 30 - depth
		rival := bn.build(t, bn.headsAt(t, fork), fork, 30, &bn.main[fork-1], uint64(i+1)<<32)
		page := make([]*poolentry.Entry, len(rival))
		for j, st := range rival {
			page[j] = st.pe
			for _, ce := range st.ces {
				_, _ = a.AddCreditEntry(ce, creditpool.Sender{})
				_, _ = b.AddCreditEntry(ce, creditpool.Sender{})
			}
		}
		if _, err := a.AddPoolPage(0, page, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
		if _, err := b.AddPoolPage(0, page, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
		all = append(all, rival...)
		compare("rival")
		compare("rival again")
		// Layers on the rival's tip until one counts and may switch.
		tip := rival[len(rival)-1].pe.Hash(bn.s.Hash())
		for n := uint64(0); n < 1<<12; n++ {
			l := layer.Leveled{Level: layer.LevelPoolEntry, Target: tip, Nonce: n}
			_, _, _ = a.AddLayer(0, l)
			_, _, _ = b.AddLayer(0, l)
		}
		compare("layers")
		compare("layers again")
	}
	feed(bn.main[30:45])
	compare("grown")
	compare("grown again")
	compare("grown again")
}
