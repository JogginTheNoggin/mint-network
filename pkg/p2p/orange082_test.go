package p2p_test

import (
	"context"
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

// TestOrange082Adoption (ORANGE082=1) measures how long a node with a
// revert budget of O82_BUDGET (default 1) takes to select a heavier
// rival pool history of O82_N pool entries (default 64), each with one
// credit entry, forking at the pool root, after it holds one of 3, when
// a raw peer pushes it once, as fast as it can; O82_RATE sets
// p2p.chase_items_per_second (0: default). It logs the time, the CPU
// the process spent meanwhile, and the entries kept for the chase.
func TestOrange082Adoption(t *testing.T) {
	if testing.Short() || envInt("ORANGE082", 0) == 0 {
		t.Skip("ORANGE-082 measurement: set ORANGE082=1")
	}
	n, budget, rate := envInt("O82_N", 64), envInt("O82_BUDGET", 1), envInt("O82_RATE", 0)
	wait := time.Duration(envInt("O82_WAIT_S", 60)) * time.Second
	took, cpu, kept := adoptRival(t, n, budget, rate, wait)
	t.Logf("heavier rival of %d pool entries, revert budget %d, chase pace %d: selected after %v (0: not in %v), %v CPU, %d kept for the chase", n, budget, rate, took, wait, cpu, kept)
}

// TestAHeavierRivalIsTakenAtTheChasePace (ORANGE-082): a heavier rival of
// 200 pool entries from the pool root, pushed once by a peer with a
// revert budget of 1, is selected within 3 s: its entries come back over
// the budget one after another, as each waits on the one before, and the
// chase takes each as it comes, at its pace of 1,024 a second, not one a
// tick (20 s on the main of Round 26 Part A).
func TestAHeavierRivalIsTakenAtTheChasePace(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a few seconds")
	}
	took, _, _ := adoptRival(t, 200, 1, 0, 30*time.Second)
	if took == 0 || took > 3*time.Second {
		t.Fatalf("selected the heavier rival after %v (0: not in 30 s), want within 3 s", took)
	}
}

// adoptRival has a node with a revert budget of budget and a chase pace
// of rate select a pool history of 3 from a raw peer, then pushes a
// heavier rival of n from the pool root, once, and returns how long the
// node took to select it (0: not within wait), the CPU the process spent
// meanwhile, and the entries kept for the chase.
func adoptRival(t *testing.T, n, budget, rate int, wait time.Duration) (time.Duration, time.Duration, uint64) {
	t.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: budget}}, "")
		must(t, err)
		c.Tracker = tr
		c.QueueLimit = 1 << 15
		orange082Rate(c, rate)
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
	type msg struct{ ce, pe []byte }
	build := func(serial uint64, who string, n int) ([]msg, hash.Hash) {
		t.Helper()
		heads, err := poolentry.HeadsOf(run, k)
		if err != nil {
			t.Fatal(err)
		}
		before, prev := credit.Root(h, pid, serial), poolentry.Root(h, pid)
		var out []msg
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
			out = append(out, msg{ce.Encode(), pe.Encode()})
		}
		return out, prev
	}
	push := func(ms []msg) {
		for _, m := range ms {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: m.ce})
			r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: m.pe})
		}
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
	light, lighter := build(first, "alice", 3)
	heavy, heavier := build(first+1, "carol", n)
	push(light)
	for at := time.Now(); selected() != lighter; time.Sleep(5 * time.Millisecond) {
		if time.Since(at) > 10*time.Second {
			t.Logf("the first history of 3 was not selected in 10 s")
			return 0, 0, orange082Kept(a.h)
		}
	}
	cpu, start := cpuTime(), time.Now()
	push(heavy)
	var took time.Duration
	for time.Since(start) < wait {
		if selected() == heavier {
			took = time.Since(start)
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	return took, cpuTime() - cpu, orange082Kept(a.h)
}
