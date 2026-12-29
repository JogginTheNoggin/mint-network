package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// rivalPoolHistory builds n pool entries of pool k of the series made of
// base, each with one credit entry, from the pool root.
func rivalPoolHistory(t *testing.T, p series.Params, base []series.Release, k uint64, n int) (*series.Series, hash.Hash, []chainLink) {
	t.Helper()
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range base {
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	pid, out := poolBranch(t, ry, k, 0, "carol", n)
	return ry, pid, out
}

// poolBranch builds n pool entries of pool k of ry from the pool root,
// each with one credit entry of the pool's serial off, the first claiming
// it for who.
func poolBranch(t *testing.T, ry *series.Series, k, off uint64, who string, n int) (hash.Hash, []chainLink) {
	t.Helper()
	h := ry.Hash()
	pid := ry.PoolID(k)
	serial, _ := ry.PoolRange(k)
	serial += off
	heads, err := poolentry.HeadsOf(ry, k)
	if err != nil {
		t.Fatal(err)
	}
	keys := testutil.NewKeys(ry)
	before, prev := credit.Root(h, pid, serial), poolentry.Root(h, pid)
	var out []chainLink
	for i := range n {
		var txs []*tx.Tx
		if i == 0 {
			txs = []*tx.Tx{keys.Claim(serial, testutil.P(who, 100))}
		}
		ce, ch, err := credit.Build(context.Background(), ry, serial, before, txs, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		pe, ph, err := poolentry.Build(context.Background(), ry, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		heads.Set(serial, ch)
		before, prev = ch, ph
		out = append(out, chainLink{h: ph, pe: pe.Encode(), ces: [][]byte{ce.Encode()}})
	}
	return pid, out
}

// C13.2 and C3 (D344): a node holds A of batch 1, which it runs, and a
// rival B of the same number, of which it holds no pool item: no peer
// pushes one (a node following other pools is never pushed them). A peer
// holds a history of one of B's pools that makes B heavier. The regular
// check weighs every pool of the rival versions, held or not, so it asks
// the peer about that pool, chases it from the pool root, fetches it
// whole, and the node selects B on the weight it computes. Without the
// rival versions' pools in the rotation, nothing asks about that pool
// and the node stays on A.
func TestC132ARivalHeavierOnlyThroughAPoolNotHeldIsSelected(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, 2)
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) { c.CheckEvery = 300 * time.Millisecond })
	id := s.ID()
	h := s.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats11)
	verified(t, a, r)
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: vs[1].Encode()})
	eventuallyFor(t, 20*time.Second, "a to hold both versions of batch 1", func() bool { return len(hd.VersionsOf(1)) == 2 })
	aid, bid := x[1].Batch.ID(h), vs[1].Batch.ID(h)
	if _, sel, _ := selectedAt(a, id, 1); sel != aid {
		t.Fatalf("a selects %s at batch 1, want A %s", sel.Short(), aid.Short())
	}
	// The second pool of B, which nothing pushes.
	k := vs[1].Batch.StartPool + 1
	_, pid, hist := rivalPoolHistory(t, p, []series.Release{x[0], vs[1]}, k, 6)
	root := poolentry.Root(h, pid)
	var srv peerServer
	stop := make(chan struct{})
	done := make(chan struct{})
	weighed := make(chan struct{}, 1)
	go func() {
		defer close(done)
		srv.run(r, sec, weight.OfStrength(200).Bytes(), stop, func(m wire.Message, ea wire.ExtensionAsk, _ int) {
			if ea.Pool == pid {
				select {
				case weighed <- struct{}{}:
				default:
				}
			}
			answerFrom(r, sec, root, hist, m, ea)
		})
	}()
	defer func() { close(stop); <-done }()
	eventuallyFor(t, 30*time.Second, "a to select B, heavier only through a pool it held nothing of", func() bool {
		_, sel, _ := selectedAt(a, id, 1)
		return sel == bid
	})
	select {
	case <-weighed:
	default:
		t.Fatal("B selected with no extension ask of its pool")
	}
	eventuallyFor(t, 30*time.Second, "the pool's history to be fetched whole", func() bool {
		cp, _ := hd.Pools(bid)
		kk, ok := cp.PoolIndex(pid)
		return ok && cp.HoldsPool(kk, hist[len(hist)-1].h)
	})
}
