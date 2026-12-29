package p2p_test

import (
	"context"
	"fmt"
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

// TestOrange083Alternating (ORANGE083ALT=1): RED-185's sender. A raw
// peer with a revert budget of 1 pushes two branches of O83_DEPTH pool
// entries (default 300) forking at the pool root, each pool entry with
// one credit entry for every credit of a pool of O83_CREDITS (default
// 32), then O83_EXTRA (default 64) more on each branch in turn, so each
// is rolled down one branch and up the other. Every one is over the
// budget and taken free by the chase within p2p.chase_steps_per_second
// O83_STEPS (0: default). It logs how long the turns took, the node's
// CPU meanwhile and the rolls the chase let through.
func TestOrange083Alternating(t *testing.T) {
	if testing.Short() || envInt("ORANGE083ALT", 0) == 0 {
		t.Skip("ORANGE-083 measurement: set ORANGE083ALT=1")
	}
	depth, credits := envInt("O83_DEPTH", 300), uint64(envInt("O83_CREDITS", 32))
	extra, steps := envInt("O83_EXTRA", 64), envInt("O83_STEPS", 0)
	wait := time.Duration(envInt("O83_WAIT_S", 120)) * time.Second
	took, cpu, rolls, held := alternate(t, depth, credits, extra, steps, wait)
	t.Logf("depth %d, %d credits a pool entry, %d turns on each branch, chase steps %d: the turns took %v (%d of %d pool entries held), %v CPU (%.0f%% of a core), %d rolls through the chase", depth, credits, extra, steps, took, held, 2*(depth+extra), cpu, 100*cpu.Seconds()/took.Seconds(), rolls)
}

func alternate(t *testing.T, depth int, credits uint64, extra, steps int, wait time.Duration) (time.Duration, time.Duration, uint64, int) {
	t.Helper()
	p := testutil.ExplicitParams(1, 2, credits)
	p.AllowClosed, p.AllowRotation = false, false
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: 1}}, "")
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
	type msg struct {
		ces [][]byte
		chs []hash.Hash
		pe  []byte
		ph  hash.Hash
	}
	branch := func(tag uint64, n int) []msg {
		t.Helper()
		heads, err := poolentry.HeadsOf(run, k)
		must(t, err)
		befores := make([]hash.Hash, credits)
		for c := range credits {
			befores[c] = credit.Root(h, pid, first+c)
		}
		prev := poolentry.Root(h, pid)
		out := make([]msg, n)
		for i := range n {
			var ces []*credit.Entry
			var m msg
			for c := range credits {
				var txs []*tx.Tx
				if i == 0 {
					txs = []*tx.Tx{keys.Claim(first+c, testutil.P(fmt.Sprintf("o%d-%d", tag, c), 100))}
				}
				ce, ch, err := credit.Build(context.Background(), run, first+c, befores[c], txs, tag<<40, 1<<20)
				must(t, err)
				befores[c] = ch
				ces = append(ces, ce)
				m.ces = append(m.ces, ce.Encode())
				m.chs = append(m.chs, ch)
			}
			pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, ces, tag<<40, 1<<20)
			must(t, err)
			for c := range credits {
				heads.Set(first+c, befores[c])
			}
			prev, m.pe, m.ph = ph, pe.Encode(), ph
			out[i] = m
		}
		return out
	}
	ba, bb := branch(1, depth+extra), branch(2, depth+extra)
	push := func(m msg) {
		for _, ce := range m.ces {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: ce})
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: m.pe})
	}
	holds := func(ph hash.Hash) bool {
		hd, ok := a.n.Engine().Versions(id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(x[1].Batch.ID(h))
		return ok && cp.HoldsPool(k, ph)
	}
	// until waits for m to be held. The raw peer answers no asks: a
	// credit entry of the branch not selected may be pruned from the
	// pending set before its pool entry comes (D252), and the pool entry
	// then asks for it again, so each second m is sent again, as an
	// honest peer would answer.
	resent := 0
	defer func() { t.Logf("pool entries sent again after a second: %d", resent) }()
	until := func(m msg, d time.Duration) bool {
		last := time.Now()
		for start := time.Now(); time.Since(start) < d; time.Sleep(2 * time.Millisecond) {
			if holds(m.ph) {
				return true
			}
			if time.Since(last) > time.Second {
				push(m)
				resent++
				last = time.Now()
			}
		}
		return false
	}
	heldOf := func(m msg) int {
		hd, _ := a.n.Engine().Versions(id)
		cp, _ := hd.Pools(x[1].Batch.ID(h))
		n := 0
		for _, ch := range m.chs {
			if cp.HoldsCredit(k, ch) {
				n++
			}
		}
		return n
	}
	for bi, br := range [][]msg{ba[:depth], bb[:depth]} {
		for i, m := range br {
			push(m)
			if !until(m, wait) {
				t.Fatalf("pool entry %d of the first %d of branch %d was not held in %v, %d of its credit entries held (%d kept, %d rolls)", i, depth, bi, wait, heldOf(m), orange082Kept(a.h), orange083Rolls(a.h))
			}
		}
	}
	rolls0 := orange083Rolls(a.h)
	cpu, start := cpuTime(), time.Now()
	held := 2 * depth
	for i := range extra {
		for _, br := range [][]msg{ba, bb} {
			push(br[depth+i])
			if !until(br[depth+i], wait) {
				return time.Since(start), cpuTime() - cpu, orange083Rolls(a.h) - rolls0, held
			}
			held++
		}
	}
	return time.Since(start), cpuTime() - cpu, orange083Rolls(a.h) - rolls0, held
}
