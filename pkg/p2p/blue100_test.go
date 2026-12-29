package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// entryBack returns the pool entry depth pool entries before tip on tn.
func entryBack(t *testing.T, cs *creditSeries, tn *tnode, tip hash.Hash, depth int) hash.Hash {
	t.Helper()
	hd, ok := tn.n.Engine().PoolHome(cs.id)
	if !ok {
		t.Fatal("no pool home")
	}
	x := tip
	for i := 0; i < depth; i++ {
		e, ok := hd.PoolEntry(x)
		if !ok {
			t.Fatalf("pool entry %d back not held", i)
		}
		x = e.Previous
	}
	return x
}

// blue100Pair starts a and b on one history of n pool entries, with
// the regular check an hour off and the pool-wide path off.
func blue100Pair(t *testing.T, n int) (*creditSeries, *tnode, *tnode, hash.Hash) {
	t.Helper()
	cs := creditKinds[0].series(t, 2)
	slow := func(c *p2p.Config) {
		c.CheckEvery = time.Hour
	}
	a := cs.node(t, "a", slow)
	b := cs.node(t, "b", slow)
	items, tip := cs.chain(t, cs.first, "alice", n, true, 1)
	cs.feed(t, a, items, tip)
	cs.feed(t, b, items, tip)
	return cs, a, b, tip
}

// BLUE-100 (RED-221, D511), Black's B4 (i): the heavier node's extra
// layer sits 100 pool entries before the tip, past the first segment of
// 64. The lighter node's search (D447, started by the stated weight)
// does not stop at a first segment that brings nothing new; it goes back
// a segment at a time until it counts the stated weight, and takes the
// layer.
func TestBlue100ALayerDeeperThanTheFirstSegmentIsTaken(t *testing.T) {
	t.Parallel()
	cs, a, b, tip := blue100Pair(t, 150)
	deep := entryBack(t, cs, a, tip, 100)
	addLayers(t, cs, a, deep, 0, 1, 1)
	want := cs.poolWeightOf(a)
	if !want.Greater(cs.poolWeightOf(b)) {
		t.Fatal("a's layer added no weight")
	}
	b.connect(a)
	eventuallyFor(t, 30*time.Second, "b to take a's layer 100 pool entries back, before any check", func() bool {
		return len(counted(b, cs.id, cs.pid, layer.LevelPoolEntry, deep)) == 1 && cs.poolWeightOf(b).Cmp(want) == 0
	})
	if _, _, seg := b.h.LayerSearches(); seg < 1 {
		t.Fatalf("b's search went back %d segments past the first, want at least 1", seg)
	}
}

// BLUE-100, Black's B4 (iii): D510's case has no weight to reach. The
// heavier node a weighs the lighter b on the same tip, and b's one
// layer sits 140 pool entries back, in the segment that starts at the
// pool root. a's search goes back to the root and takes it; b takes a's
// layers on the tip. Both end on the union.
func TestBlue100TheBeat0SearchReachesThePoolRoot(t *testing.T) {
	t.Parallel()
	cs, a, b, tip := blue100Pair(t, 150)
	deep := entryBack(t, cs, b, tip, 140)
	addLayers(t, cs, a, tip, 0, 3, 3)
	addLayers(t, cs, b, deep, 1<<40, 1, 1)
	wa := cs.poolWeightOf(a)
	if !wa.Greater(cs.poolWeightOf(b)) {
		t.Fatal("a is not the heavier")
	}
	b.connect(a)
	eventuallyFor(t, 30*time.Second, "both to count all four layers, before any check", func() bool {
		return len(counted(a, cs.id, cs.pid, layer.LevelPoolEntry, deep)) == 1 &&
			len(counted(b, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == 3 &&
			cs.poolWeightOf(a).Cmp(cs.poolWeightOf(b)) == 0 && cs.poolWeightOf(a).Greater(wa)
	})
}

// held100 is a raw peer's handshake for the mark tests: it connects to
// tn, pushes tn's own tip, answers the weight ask with stated, and
// returns the raw peer and the first extension ask it gets within wait
// (ok false if none).
func held100(t *testing.T, cs *creditSeries, tn *tnode, tipEntry []byte, stated weight.Weight, wait time.Duration) (*rawPeer, wire.Message, bool) {
	t.Helper()
	r := dialRawWith(t, tn, []wire.Section{cs.sec}, feats11)
	verified(t, tn, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: cs.sec}, Body: tipEntry})
	end := time.Now().Add(wait)
	for time.Now().Before(end) {
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil {
			continue
		}
		switch m.Type {
		case wire.TypeWeightAsk:
			a, err := wire.DecodeWeightAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			rep := wire.WeightReply{Status: wire.WeightHeld, Pool: a.Pool, Stated: stated.Bytes()}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: cs.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		case wire.TypeExtensionAsk:
			return r, m, true
		}
	}
	return r, wire.Message{}, false
}

// BLUE-100, Red's second test to keep and Black's B2 and B4 (ii): a
// peer pushes the node's own tip and states it lighter (D510), and the
// node starts a layered search. The peer drops the connection before
// answering: the search did not finish, so on a reconnect from the same
// host the node searches again. The peer then answers "not heavier",
// which finishes the search with nothing new: reconnects with the same
// stated weight are not searched again (the node pages the history at
// most once in the bound), nor is one with another lighter stated weight
// (RED-222); one after this node's own weight rose is.
func TestBlue100AReconnectSearchesAgainOnlyWhenTheLastOneDidNotFinish(t *testing.T) {
	t.Parallel()
	cs := creditKinds[0].series(t, 2)
	a := cs.node(t, "a", func(c *p2p.Config) {
		c.CheckEvery = time.Hour
	})
	items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
	cs.feed(t, a, items, tip)
	tipEntry := items[len(items)-1].body
	lighter := weight.OfStrength(1)
	if !cs.poolWeightOf(a).Greater(lighter) {
		t.Fatal("the stated weight is not lighter")
	}

	r1, m, ok := held100(t, cs, a, tipEntry, lighter, 10*time.Second)
	if !ok {
		t.Fatal("no layered search after a held push stated lighter")
	}
	if x, err := wire.DecodeExtensionAsk(m.Body); err != nil || x.Variant != wire.ExtWithLayers {
		t.Fatalf("the search asked variant %d (%v), want with layers", x.Variant, err)
	}
	r1.c.Close() // cut off, unanswered

	r2, m, ok := held100(t, cs, a, tipEntry, lighter, 10*time.Second)
	if !ok {
		t.Fatal("a search cut off was not run again on a reconnect")
	}
	x, err := wire.DecodeExtensionAsk(m.Body)
	if err != nil {
		t.Fatal(err)
	}
	rep := wire.ExtensionReply{Status: wire.ExtNotHeavier, Pool: x.Pool, Anchor: x.Anchor, Stated: lighter.Bytes()}
	r2.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: cs.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	eventually(t, "the search to finish", func() bool {
		r2.readUntil(time.Now().Add(time.Millisecond))
		done, _, _ := a.h.LayerSearches()
		return done >= 1
	})
	r2.c.Close()

	for i := 0; i < 3; i++ {
		r, _, ok := held100(t, cs, a, tipEntry, lighter, 1500*time.Millisecond)
		if ok {
			t.Fatalf("reconnect %d with the same stated weight was searched again inside the bound", i+1)
		}
		r.c.Close()
	}
	if _, skipped, _ := a.h.LayerSearches(); skipped < 3 {
		t.Fatalf("skipped %d searches, want 3", skipped)
	}
	// Another stated weight no longer reopens D510's mark (RED-222,
	// D521); a raise of this node's own weight does.
	r, _, ok := held100(t, cs, a, tipEntry, weight.OfStrength(2), 1500*time.Millisecond)
	if ok {
		t.Fatal("a reconnect with another lighter stated weight was searched again inside the bound")
	}
	r.c.Close()
	addLayers(t, cs, a, tip, 0, 1, 1)
	r, _, ok = held100(t, cs, a, tipEntry, weight.OfStrength(2), 10*time.Second)
	if !ok {
		t.Fatal("a reconnect after this node's weight rose was not searched")
	}
	r.c.Close()
}

// BLUE-100, Red's first test to keep (one pool, so it runs quickly): a
// and b share a history of 640 pool entries, and a counts one more layer
// on the tip. b takes it from its first segment and stops there, as it
// then counts a's stated weight: a few extension asks, not the ten pages
// a paging from the pool root takes.
func TestBlue100ALayerOnTheTipIsTakenFromTheFirstSegment(t *testing.T) {
	t.Parallel()
	cs, a, b, tip := blue100Pair(t, 640)
	addLayers(t, cs, a, tip, 0, 1, 1)
	want := cs.poolWeightOf(a)
	before := b.h.ExtAsked()
	b.connect(a)
	eventuallyFor(t, 30*time.Second, "b to reach a's weight", func() bool {
		return cs.poolWeightOf(b).Cmp(want) == 0
	})
	if n := b.h.ExtAsked() - before; n > 4 {
		t.Fatalf("b sent %d extension asks for one layer on the tip, want at most 4 (a root paging is 10)", n)
	}
}
