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
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// branchOf builds a history of in's pool of n pool entries from the
// pool root, each with one credit entry on the pool's first serial,
// the first claiming it to name.
func branchOf(t *testing.T, in *itemNet, name string, n int) []chainLink {
	t.Helper()
	run, _ := in.nodes[0].n.Engine().Series(in.id)
	k := in.x[1].Batch.StartPool
	serial, _ := run.PoolRange(k)
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	before, prev := credit.Root(in.h, in.pid, serial), poolentry.Root(in.h, in.pid)
	var out []chainLink
	for i := 0; i < n; i++ {
		var txs []*tx.Tx
		if i == 0 {
			txs = []*tx.Tx{testutil.NewKeys(run).Claim(serial, testutil.P(name, 100))}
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
		out = append(out, chainLink{h: ph, pe: pe.Encode(), ces: [][]byte{ce.Encode()}})
	}
	return out
}

// pushLinks pushes links to tn from a raw peer and waits until it holds
// the last.
func pushLinks(t *testing.T, in *itemNet, tn *tnode, links []chainLink) {
	t.Helper()
	r := dialRawWith(t, tn, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
	verified(t, tn, r)
	for _, l := range links {
		for _, ce := range l.ces {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ce})
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: l.pe})
	}
	hd, _ := tn.n.Engine().Versions(in.id)
	eventually(t, "the links to be held", func() bool { _, ok := hd.PoolEntry(links[len(links)-1].h); return ok })
}

// S6-09 (Red's notes on S6-08, CREDIT-ROUND-50D; D340): an extension ask
// whose reply never comes, dropped on the way or never sent, times out
// and is asked again from the same anchor, extRetries times; then
// paging that peer for the pool stops, left to the next check.
func TestS609AnUnansweredExtensionAskIsAskedAgain(t *testing.T) {
	defer p2p.SetExtTTL(200 * time.Millisecond)()
	in := newItemNet(t, 1, nil)
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
	r := dialRawWith(t, b, []wire.Section{in.sec}, feats10)
	verified(t, b, r)
	// Only r serves (any pusher is at the credit-items floor since S9-23
	// but answers nothing).
	if !b.h.Extend(r.id.String(), in.id, in.pid, wire.ExtWithCredits, 8) {
		t.Fatal("no peer to ask")
	}
	var anchors []hash.Hash
	for end := time.Now().Add(4 * time.Second); ; {
		m, _, err := r.readUntil(end)
		if err != nil {
			break
		}
		if m.Type == wire.TypeExtensionAsk {
			a, _ := wire.DecodeExtensionAsk(m.Body)
			anchors = append(anchors, a.Anchor) // never answered
		}
	}
	root := poolentry.Root(in.h, in.pid)
	if len(anchors) != 3 {
		t.Fatalf("%d asks, want the ask and 2 more", len(anchors))
	}
	for _, a := range anchors {
		if a != root {
			t.Fatalf("asked again from %s, not the same anchor", a.Short())
		}
	}
	if n := p2p.ExtRetried(b.h); n != 2 {
		t.Fatalf("%d asked again, want 2", n)
	}
}

// S6-09 (Red's notes, D340): a step back goes twice as far each time,
// never capped, to the pool root at most. A node 9 pool entries deep on
// its own branch finds the fork at the pool root in 4 steps back (1, 2,
// 4, then 8 cut at the root), not 9, and takes the peer's history.
func TestS609AStepBackGoesTwiceAsFarEachTime(t *testing.T) {
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 12))
	root := poolentry.Root(in.h, in.pid)
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
	own := branchOf(t, in, "zed", 9)
	pushLinks(t, in, b, own)
	r := dialRawWith(t, b, []wire.Section{in.sec}, feats10)
	verified(t, b, r)
	stop := make(chan struct{})
	done := make(chan struct{})
	asks := 0
	go func() { defer close(done); serveExt(r, in.sec, root, hist, stop, &asks) }()
	before := p2p.ExtAsks(b.h)
	// Only r serves (any pusher is at the credit-items floor since S9-23
	// but answers nothing).
	if !b.h.Extend(r.id.String(), in.id, in.pid, wire.ExtWithCredits, 64) {
		t.Fatal("no peer to ask")
	}
	tip := hist[len(hist)-1].h
	eventuallyFor(t, 30*time.Second, "b to take and select the peer's history", func() bool { return selTip(b, in) == tip })
	close(stop)
	<-done
	if got := p2p.ExtAsks(b.h) - before; got != 1+4 {
		t.Fatalf("%d asks, want the first and 4 steps back, the last from the root bringing the history", got)
	}
}
