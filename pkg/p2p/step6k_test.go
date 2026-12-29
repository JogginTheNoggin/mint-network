package p2p_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Step 6k (D296, C6): a credit entry whose roll cost is over its sender's
// revert budget is kept for the chase and taken in again uncharged, not
// dropped. The sender has a revert budget of 1, so only the first entry
// with a roll cost in each window gets through on the budget (a step
// forward along the chain costs the state steps of the entry stepped
// over). It pushes a branch of four entries and a rival claim at the
// credit root, each once, and every entry ends up held, with no offence.
// Without the chase the branch stops at the first entry over the budget.
func TestStep6kAnEntryOverItsRollBudgetIsTakenByTheChase(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: 1}}, "")
		must(t, err)
		c.Tracker = tr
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
	build := func(prev hash.Hash, txs ...*tx.Tx) (*credit.Entry, hash.Hash) {
		t.Helper()
		e, m, err := credit.Build(context.Background(), run, serial, prev, txs, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return e, m
	}
	root := credit.Root(h, pid, serial)
	c1, m1 := build(root, keys.Claim(serial, testutil.P("alice", 100)))
	c2, m2 := build(m1)
	c3, m3 := build(m2)
	d1, md := build(root, keys.Claim(serial, testutil.P("bob", 100)))
	c4, m4 := build(m3)
	push := func(e *credit.Entry) {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: e.Encode()})
	}
	holds := func(m hash.Hash) bool {
		hd, ok := a.n.Engine().Versions(id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(x[1].Batch.ID(h))
		return ok && cp.HoldsCredit(k, m)
	}
	for _, e := range []*credit.Entry{c1, c2, c3, d1, c4} {
		push(e)
	}
	eventuallyFor(t, 10*time.Second, "a to hold every entry pushed, through the chase", func() bool {
		return holds(m1) && holds(m2) && holds(m3) && holds(md) && holds(m4)
	})
	if a.h.ChaseItemsKept() == 0 {
		t.Fatal("every entry was taken without the chase: the test no longer reaches the budget")
	}
	if strings.Contains(a.log.String(), "invalid item") {
		t.Fatalf("an offence was counted:\n%s", a.log)
	}
}

// Step 6k (D296, C6.6): a heavier rival pool history forking at the pool
// root, pushed by a peer with a revert budget of 1 after the node holds a
// shorter one, is selected: its pool entries over the budget go to the
// chase and are taken in uncharged. Without the chase the node keeps the
// lighter history.
func TestStep6kAHeavierRivalFromThePoolRootIsSelectedThroughTheChase(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: 1}}, "")
		must(t, err)
		c.Tracker = tr
	})
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}})
	verified(t, a, r)
	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	first, _ := run.PoolRange(k)
	keys := testutil.NewKeys(run)

	// branch pushes a pool history of n pool entries from the pool root,
	// each with one credit entry of serial, the first claiming it to who,
	// and returns its last pool entry's hash.
	branch := func(serial uint64, who string, n int) hash.Hash {
		t.Helper()
		heads, err := poolentry.HeadsOf(run, k)
		if err != nil {
			t.Fatal(err)
		}
		before, prev := credit.Root(h, pid, serial), poolentry.Root(h, pid)
		for i := range n {
			var txs []*tx.Tx
			if i == 0 {
				txs = []*tx.Tx{keys.Claim(serial, testutil.P(who, 100))}
			}
			ce, ch, err := credit.Build(context.Background(), run, serial, before, txs, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			heads.Set(serial, ch)
			before, prev = ch, ph
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: ce.Encode()})
			r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: pe.Encode()})
		}
		return prev
	}
	selected := func() hash.Hash {
		hd, ok := a.n.Engine().Versions(id)
		if !ok {
			return hash.Hash{}
		}
		cp, ok := hd.Pools(x[1].Batch.ID(h))
		if !ok {
			return hash.Hash{}
		}
		tip, _, err := cp.Selected(k)
		if err != nil {
			return hash.Hash{}
		}
		return tip
	}
	lighter := branch(first, "alice", 3)
	eventuallyFor(t, 10*time.Second, "a to select the first history", func() bool { return selected() == lighter })
	heavier := branch(first+1, "carol", 8)
	eventuallyFor(t, 15*time.Second, "a to select the heavier rival from the pool root", func() bool { return selected() == heavier })
	if a.h.ChaseItemsKept() == 0 {
		t.Fatal("the rival was taken without the chase: the test no longer reaches the budget")
	}
	if strings.Contains(a.log.String(), "invalid item") {
		t.Fatalf("an offence was counted:\n%s", a.log)
	}
}
