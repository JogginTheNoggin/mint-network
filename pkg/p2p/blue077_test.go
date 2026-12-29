package p2p_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-185 (D297): the chase pays its rolls from one budget of steps a
// second. With a sender's revert budget of 1 and the chase's at 1 step a
// second, each entry of a branch over the sender's budget is taken in
// again only as a second with nothing else spent comes round: a branch
// of five entries takes over a second and a half, where an unpaced chase
// took it in a fraction of one. Every entry is still taken, with no
// offence (C6).
func TestBlue077TheChaseIsPacedByItsRollWork(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("waits a few seconds")
	}
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: 1}}, "")
		must(t, err)
		c.Tracker = tr
		c.ChaseStepRate = 1
	})
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}})
	verified(t, a, r)

	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	serial, _ := run.PoolRange(k)
	keys := testutil.NewKeys(run)
	prev := credit.Root(h, pid, serial)
	var es []*credit.Entry
	var ms []hash.Hash
	for i := range 5 {
		var e *credit.Entry
		var m hash.Hash
		var err error
		if i == 0 {
			e, m, err = credit.Build(context.Background(), run, serial, prev, []*tx.Tx{keys.Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
		} else {
			e, m, err = credit.Build(context.Background(), run, serial, prev, nil, 0, 1<<16)
		}
		if err != nil {
			t.Fatal(err)
		}
		es, ms, prev = append(es, e), append(ms, m), m
	}
	holds := func(m hash.Hash) bool {
		hd, ok := a.n.Engine().Versions(id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(x[1].Batch.ID(h))
		return ok && cp.HoldsCredit(k, m)
	}
	start := time.Now()
	for _, e := range es {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: e.Encode()})
	}
	eventuallyFor(t, 20*time.Second, "a to hold every entry, through the paced chase", func() bool {
		for _, m := range ms {
			if !holds(m) {
				return false
			}
		}
		return true
	})
	took := time.Since(start)
	if a.h.ChaseRollsTaken() == 0 {
		t.Fatal("no roll was paid from the chase's budget: the test no longer reaches it")
	}
	if took < 1500*time.Millisecond {
		t.Fatalf("a branch of five over its sender's budget was taken in %v at 1 step a second: the chase is not paced by its rolls", took)
	}
	if strings.Contains(a.log.String(), "invalid item") {
		t.Fatalf("an offence was counted:\n%s", a.log)
	}
	t.Logf("taken after %v, %d rolls paid from the chase's budget", took, a.h.ChaseRollsTaken())
}
