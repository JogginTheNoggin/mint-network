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
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C33.1 (Black, CREDIT-ROUND-55D): the pruned case end to end. Host x
// holds pool entry E but not E's credit entry (dropped as if pruned, C7;
// Prune itself keeps every credit entry a held pool entry names, so the
// test drops it directly). Its peer a is sent the tip pool entry of a
// history 160 pool entries past E, several pages long, whose first credit
// entry after E names E's as its Previous. x walks the history back with
// a, the walk stops at E, and x still fetches E's credit entry and takes
// the whole history, with no new push and the regular check off, well
// before 4×askTTL. The asks a walk notes for an older page are sent when
// the walk ends (C33, flushNoted) or kept past the walk's own expiry
// (TestC331ANotedAskOutlastsItsWalksExpiry); here the credit's chain
// answer may bring E's credit entry first.
func TestC331APrunedPreviousIsFetchedOnceItsWalkEnds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a long chain")
	}
	const n, k = 200, 40 // history length; x holds up to entry k (E)
	roomy := func(c *p2p.Config) { c.QueueLimit = 1 << 14 }
	in := newItemNet(t, 1, roomy)
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	pk := in.x[1].Batch.StartPool
	serial, _ := run.PoolRange(pk)
	keys := testutil.NewKeys(run)

	// The base entries newItemNet pushed to a, built again for x.
	claim := keys.Claim(serial, testutil.P("alice", 100))
	ce0, _, err := credit.Build(context.Background(), run, serial, credit.Root(in.h, in.pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(run, pk)
	if err != nil {
		t.Fatal(err)
	}
	pe0, _, err := poolentry.Build(context.Background(), run, heads, poolentry.Root(in.h, in.pid), []*credit.Entry{ce0}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if ce0.Hash(run) != in.ce || pe0.Hash(in.h) != in.pe {
		t.Fatal("the base entries did not build the same")
	}
	heads.Set(serial, in.ce)

	// One credit, one entry per pool entry: each credit entry's Previous
	// is in the pool entry before.
	type item struct{ ce, pe []byte }
	items := make([]item, n+1)
	ceHash := make([]hash.Hash, n+1)
	peHash := make([]hash.Hash, n+1)
	before, prev := in.ce, in.pe
	for i := 0; i <= n; i++ {
		ce, ch, err := credit.Build(context.Background(), run, serial, before, nil, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		heads.Set(serial, ch)
		before, prev = ch, ph
		items[i] = item{ce.Encode(), pe.Encode()}
		ceHash[i], peHash[i] = ch, ph
	}
	holdsPool := func(tn *tnode, ph hash.Hash) bool {
		hd, ok := tn.n.Engine().Versions(in.id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(in.batch)
		if !ok {
			return false
		}
		kk, ok := cp.PoolIndex(in.pid)
		return ok && cp.HoldsPool(kk, ph)
	}
	holdsCredit := func(tn *tnode, m hash.Hash) bool {
		hd, ok := tn.n.Engine().Versions(in.id)
		if !ok {
			return false
		}
		_, ok = hd.CreditEntry(m)
		return ok
	}

	// a holds everything but the tip.
	ra := in.raw(t, 0)
	push := func(r *rawPeer, ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: in.sec}, Body: body})
	}
	for i := 0; i < n; i++ {
		push(ra, wire.TypeCreditEntry, items[i].ce)
		push(ra, wire.TypePoolEntry, items[i].pe)
	}
	eventuallyFor(t, 30*time.Second, "a to hold the history", func() bool { return holdsPool(a, peHash[n-1]) })

	// x holds the history up to E, then loses E's credit entry.
	x, _ := chainNode(t, "x", testutil.OpenChainParams(), in.x, func(c *p2p.Config) {
		roomy(c)
		c.CheckEvery = -1 // the regular check off
	})
	rx := dialRawWith(t, x, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
	verified(t, x, rx)
	push(rx, wire.TypeCreditEntry, ce0.Encode())
	push(rx, wire.TypePoolEntry, pe0.Encode())
	for i := 0; i <= k; i++ {
		push(rx, wire.TypeCreditEntry, items[i].ce)
		push(rx, wire.TypePoolEntry, items[i].pe)
	}
	eventuallyFor(t, 30*time.Second, "x to hold E", func() bool { return holdsPool(x, peHash[k]) })
	rx.c.Close()
	eventually(t, "the raw peer gone", func() bool { return len(x.h.Peers()) == 0 })
	hd, _ := x.n.Engine().Versions(in.id)
	cp, _ := hd.Pools(in.batch)
	if !cp.DropCreditEntry(ceHash[k]) {
		t.Fatal("E's credit entry not dropped")
	}
	if holdsCredit(x, ceHash[k]) || !holdsPool(x, peHash[k]) {
		t.Fatal("x should hold E without its credit entry")
	}

	// a takes the tip's credit entry before x connects, so x is sent
	// only the tip pool entry, and walks the pool history back with a.
	push(ra, wire.TypeCreditEntry, items[n].ce)
	eventually(t, "a to hold the tip's credit entry", func() bool { return holdsCredit(a, ceHash[n]) })
	x.connect(a)
	linkedFor(t, in.sec, [2]*tnode{x, a})
	start := time.Now()
	push(ra, wire.TypePoolEntry, items[n].pe)
	// askTTL is 30 s: the noted ask must go out when the walk ends, not
	// when it would expire, 4×askTTL on.
	eventuallyFor(t, 60*time.Second, "x to take the whole history after E", func() bool {
		return holdsPool(x, peHash[n]) && holdsCredit(x, ceHash[k])
	}, x)
	t.Logf("x took %d pool entries after E, and E's credit entry again, in %v", n-k, time.Since(start))
}

// C33.1's walk-only case (CU-12, D577; backlog row "In the C33.1
// end-to-end case..."): the peer x walks with answers pool asks but no
// credit ask but the one for E's credit entry, and its pages end above
// E, so only the ask the walk notes can bring E's credit entry. In TestC331APrunedPreviousIsFetchedOnceItsWalkEnds a
// node answers the credit's chain ask first. x takes the whole history
// and E's credit entry, with the regular check off; the ask for E's
// credit entry is read after the walk's last page was asked, so it was
// sent when the walk ended (C33, flushNoted), and well before 4×askTTL.
func TestC331AWalkOnlyPeerBringsThePrunedPreviousAfterTheWalk(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("a long chain")
	}
	const n, k = 200, 40 // history length; x holds up to entry k (E)
	roomy := func(c *p2p.Config) { c.QueueLimit = 1 << 14 }
	in := newItemNet(t, 1, roomy)
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	pk := in.x[1].Batch.StartPool
	serial, _ := run.PoolRange(pk)
	keys := testutil.NewKeys(run)

	// The base entries newItemNet pushed to a, built again for x.
	claim := keys.Claim(serial, testutil.P("alice", 100))
	ce0, _, err := credit.Build(context.Background(), run, serial, credit.Root(in.h, in.pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(run, pk)
	if err != nil {
		t.Fatal(err)
	}
	pe0, _, err := poolentry.Build(context.Background(), run, heads, poolentry.Root(in.h, in.pid), []*credit.Entry{ce0}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if ce0.Hash(run) != in.ce || pe0.Hash(in.h) != in.pe {
		t.Fatal("the base entries did not build the same")
	}
	heads.Set(serial, in.ce)

	// One credit, one entry per pool entry: each credit entry's Previous
	// is in the pool entry before.
	type item struct{ ce, pe []byte }
	items := make([]item, n+1)
	ceHash := make([]hash.Hash, n+1)
	peHash := make([]hash.Hash, n+1)
	before, prev := in.ce, in.pe
	for i := 0; i <= n; i++ {
		ce, ch, err := credit.Build(context.Background(), run, serial, before, nil, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		heads.Set(serial, ch)
		before, prev = ch, ph
		items[i] = item{ce.Encode(), pe.Encode()}
		ceHash[i], peHash[i] = ch, ph
	}
	holdsPool := func(tn *tnode, ph hash.Hash) bool {
		hd, ok := tn.n.Engine().Versions(in.id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(in.batch)
		if !ok {
			return false
		}
		kk, ok := cp.PoolIndex(in.pid)
		return ok && cp.HoldsPool(kk, ph)
	}
	holdsCredit := func(tn *tnode, m hash.Hash) bool {
		hd, ok := tn.n.Engine().Versions(in.id)
		if !ok {
			return false
		}
		_, ok = hd.CreditEntry(m)
		return ok
	}

	push := func(r *rawPeer, ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: in.sec}, Body: body})
	}

	// x holds the history up to E, then loses E's credit entry.
	x, _ := chainNode(t, "x", testutil.OpenChainParams(), in.x, func(c *p2p.Config) {
		roomy(c)
		c.CheckEvery = -1 // the regular check off
	})
	rx := dialRawWith(t, x, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
	verified(t, x, rx)
	push(rx, wire.TypeCreditEntry, ce0.Encode())
	push(rx, wire.TypePoolEntry, pe0.Encode())
	for i := 0; i <= k; i++ {
		push(rx, wire.TypeCreditEntry, items[i].ce)
		push(rx, wire.TypePoolEntry, items[i].pe)
	}
	eventuallyFor(t, 30*time.Second, "x to hold E", func() bool { return holdsPool(x, peHash[k]) })
	rx.c.Close()
	eventually(t, "the raw peer gone", func() bool { return len(x.h.Peers()) == 0 })
	hd, _ := x.n.Engine().Versions(in.id)
	cp, _ := hd.Pools(in.batch)
	if !cp.DropCreditEntry(ceHash[k]) {
		t.Fatal("E's credit entry not dropped")
	}
	if holdsCredit(x, ceHash[k]) || !holdsPool(x, peHash[k]) {
		t.Fatal("x should hold E without its credit entry")
	}

	// The walk-only peer holds the whole history and answers pool asks,
	// and of the credit asks only the one for E's credit entry.
	s := newServePeer(dialRawWith(t, x, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}}), in.sec)
	verified(t, x, s.r)
	prev = in.ce
	for i := 0; i <= n; i++ {
		s.holdPool(in.h, items[i].pe)
		s.holdCredit(ceHash[i], prev, items[i].ce)
		prev = ceHash[i]
	}
	// Its pool pages never reach back to E, and its credit chain answers
	// stop halfway, above the walk's last page: the credit entry after
	// E's comes only in the walk's last page, so E's credit entry is
	// first wanted by an item of the walk, and no answer brings it but
	// an ask for it.
	low := map[hash.Hash]bool{peHash[k]: true}
	for i := 0; i <= n/2; i++ {
		low[ceHash[i]] = true
	}
	s.setPageEnd(func(x hash.Hash) bool { return low[x] })
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { defer close(done); s.answerAsks(stop) }()
	t.Cleanup(func() { close(stop); <-done })
	t.Cleanup(func() {
		if t.Failed() {
			name := map[hash.Hash]string{}
			for i := range peHash {
				name[peHash[i]], name[ceHash[i]] = fmt.Sprintf("pe%d", i), fmt.Sprintf("ce%d", i)
			}
			for _, a := range s.asked() {
				t.Logf("asked kind %d %s answered %v at %v", a.kind, name[a.x], a.answered, a.at.Format("15:04:05.000"))
			}
		}
	})
	start := time.Now()
	s.push(peHash[n]) // the tip, its credit entry first
	eventuallyFor(t, 60*time.Second, "x to take the whole history after E", func() bool {
		return holdsPool(x, peHash[n]) && holdsCredit(x, ceHash[k])
	}, x)
	took := time.Since(start)
	var lastPool, eAsk time.Time
	pools := 0
	for _, a := range s.asked() {
		switch {
		case a.kind == wire.AskPoolEntries:
			pools++
			lastPool = a.at
		case a.x == ceHash[k]:
			if eAsk.IsZero() {
				eAsk = a.at
			}
		}
	}
	t.Logf("x took %d pool entries after E and E's credit entry in %v: %d pool asks, E's credit entry asked %v after the last", n-k, took, pools, eAsk.Sub(lastPool))
	if pools < 2 {
		t.Fatalf("%d pool asks: the history should take more than one page", pools)
	}
	if eAsk.IsZero() || eAsk.Before(lastPool) {
		t.Fatalf("E's credit entry asked at %v, the walk's last page asked at %v: not after the walk", eAsk, lastPool)
	}
	// Before D576 it went only when the walk's ask expired, 150 s on.
	if d := eAsk.Sub(lastPool); d > time.Second {
		t.Fatalf("E's credit entry asked %v after the walk's last page, want within a second", d)
	}
}
