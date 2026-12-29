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

// TestOrange083Adoption (ORANGE083=1): as TestOrange082Adoption, with a
// first history of O83_LIGHT pool entries (default 3) and a heavier
// rival from the pool root of O83_N (default O83_LIGHT+8), revert
// budget O83_BUDGET (default 1), and p2p.chase_steps_per_second
// O83_STEPS (0: default). It logs both times, the CPU, the entries kept
// and the rolls the chase let through.
func TestOrange083Adoption(t *testing.T) {
	if testing.Short() || envInt("ORANGE083", 0) == 0 {
		t.Skip("ORANGE-083 measurement: set ORANGE083=1")
	}
	light := envInt("O83_LIGHT", 3)
	n, budget, steps := envInt("O83_N", light+8), envInt("O83_BUDGET", 1), envInt("O83_STEPS", 0)
	wait := time.Duration(envInt("O83_WAIT_S", 120)) * time.Second
	took, cpu, kept, rolls, lightTook := adoptRivalOver(t, light, n, budget, steps, wait)
	t.Logf("first history of %d taken after %v; heavier rival of %d, revert budget %d, chase steps %d: selected after %v (0: not in %v), %v CPU, %d kept for the chase, %d rolls through the chase", light, lightTook, n, budget, steps, took, wait, cpu, kept, rolls)
}

// adoptRivalOver is adoptRival with a first history of light and the
// chase's steps a second, and also returns the rolls the chase let
// through and how long the first history took.
func adoptRivalOver(t *testing.T, light, n, budget, steps int, wait time.Duration) (time.Duration, time.Duration, uint64, uint64, time.Duration) {
	t.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: budget}}, "")
		must(t, err)
		c.Tracker = tr
		c.QueueLimit = 1 << 15
		orange083Steps(c, steps)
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
	lightMs, lighter := build(first, "alice", light)
	heavy, heavier := build(first+1, "carol", n)
	lightAt := time.Now()
	push(lightMs)
	for selected() != lighter {
		if time.Since(lightAt) > wait {
			t.Logf("the first history of %d was not selected in %v", light, wait)
			return 0, 0, orange082Kept(a.h), orange083Rolls(a.h), 0
		}
		time.Sleep(5 * time.Millisecond)
	}
	lightTook := time.Since(lightAt)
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
	return took, cpuTime() - cpu, orange082Kept(a.h), orange083Rolls(a.h), lightTook
}
