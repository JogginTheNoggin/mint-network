package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D510: a node that comes back (the sim's kill and restart) holds the
// tip a peer sends it on connect, but not the layers the peer counted on
// it meanwhile. The held push has the node weigh the peer for that pool
// at once, so it reaches the peer's weight well before its regular check,
// here an hour off, on the credit path alone. Before, nothing weighed the
// peer until the check, a minute on at the default.
func TestD510AHeldConnectTipIsWeighedAtOnce(t *testing.T) {
	t.Parallel()
	for _, kind := range creditKinds {
		t.Run("kind"+kind.suffix, func(t *testing.T) {
			t.Parallel()
			cs := kind.series(t, 2)
			slow := func(c *p2p.Config) {
				c.CheckEvery = time.Hour
			}
			a := cs.node(t, "a", slow)
			b := cs.node(t, "b", slow)
			items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
			cs.feed(t, a, items, tip)
			cs.feed(t, b, items, tip)
			r := dialRawWith(t, a, []wire.Section{cs.sec}, feats9)
			verified(t, a, r)
			var next uint64
			for i := 0; i < 3; i++ {
				l, ok := layer.GrindLeveled(cs.h, layer.LevelPoolEntry, tip, next, max(cs.run.MinLayerStrength(), 1), 1<<26)
				if !ok {
					t.Fatal("no layer")
				}
				next = l.Nonce + 1
				r.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: cs.sec}, Body: wire.EncodeLeveled(cs.pid, l)})
			}
			eventually(t, "a to count the layers on the tip", func() bool {
				r.readUntil(time.Now().Add(time.Millisecond))
				return len(counted(a, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == 3
			})
			want := cs.poolWeightOf(a)
			if !want.Greater(cs.poolWeightOf(b)) {
				t.Fatal("a's layers added no weight over b's")
			}
			b.connect(a)
			eventuallyFor(t, 15*time.Second, "b to reach a's weight on the tip it holds, before any check", func() bool {
				return cs.selected(b) == tip && cs.poolWeightOf(b).Cmp(want) == 0
			})
		})
	}
}

// addLayers grinds n pool-entry layers on tip from nonce start and sends
// them to tn from a raw peer, then waits until tn counts want of them.
func addLayers(t *testing.T, cs *creditSeries, tn *tnode, tip hash.Hash, start uint64, n, want int) {
	t.Helper()
	r := dialRawWith(t, tn, []wire.Section{cs.sec}, feats9)
	verified(t, tn, r)
	next := start
	for i := 0; i < n; i++ {
		l, ok := layer.GrindLeveled(cs.h, layer.LevelPoolEntry, tip, next, max(cs.run.MinLayerStrength(), 1), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		next = l.Nonce + 1
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: cs.sec}, Body: wire.EncodeLeveled(cs.pid, l)})
	}
	eventually(t, "the layers to be counted", func() bool {
		r.readUntil(time.Now().Add(time.Millisecond))
		return len(counted(tn, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == want
	})
	r.c.Close()
}

// D510: two nodes hold the same tip, and each counted layers on it the
// other did not (two builders, each adding layers while the other was
// away). On connect, each holds the other's tip already; the heavier one
// weighs the lighter and, finding the same tip lighter, asks its layers
// all the same, so both reach the union well before the regular check
// (an hour off). Before, only a heavier answer asked anything, so the
// heavier node never took the lighter one's layers until a check.
func TestD510DifferentLayersOnTheSameTipMeetAtOnce(t *testing.T) {
	t.Parallel()
	for _, kind := range creditKinds {
		t.Run("kind"+kind.suffix, func(t *testing.T) {
			t.Parallel()
			cs := kind.series(t, 2)
			slow := func(c *p2p.Config) {
				c.CheckEvery = time.Hour
			}
			a := cs.node(t, "a", slow)
			b := cs.node(t, "b", slow)
			items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
			cs.feed(t, a, items, tip)
			cs.feed(t, b, items, tip)
			addLayers(t, cs, a, tip, 0, 3, 3)
			addLayers(t, cs, b, tip, 1<<40, 1, 1)
			wa, wb := cs.poolWeightOf(a), cs.poolWeightOf(b)
			if !wa.Greater(wb) {
				t.Fatal("a is not the heavier")
			}
			b.connect(a)
			eventuallyFor(t, 15*time.Second, "both to count all four layers on the tip, before any check", func() bool {
				return len(counted(a, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == 4 &&
					len(counted(b, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == 4 &&
					cs.poolWeightOf(a).Cmp(cs.poolWeightOf(b)) == 0 && cs.poolWeightOf(a).Greater(wa)
			})
		})
	}
}
