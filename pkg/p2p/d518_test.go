package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
)

// D518 (Black R80 D, backlog note): a node that catches up on a pool by
// asking, and ends heavier, passes its tip on again, so a peer it did
// not ask learns at once, not at its regular check. c—a—b: a and c hold
// the same tip with the same layer; b holds it with another. b connects
// to a, and a takes b's layer by asking (data taken by asking is not
// passed on). a's tip goes to c again; c weighs a, finds it heavier and
// takes b's layer from a. The regular check is an hour off.
func TestD518ATipIsPassedOnAgainAfterACatchUpRaisedItsWeight(t *testing.T) {
	t.Parallel()
	for _, kind := range creditKinds {
		t.Run("kind"+kind.suffix, func(t *testing.T) {
			t.Parallel()
			cs := kind.series(t, 3)
			slow := func(c *p2p.Config) {
				c.CheckEvery = time.Hour
			}
			a := cs.node(t, "a", slow)
			b := cs.node(t, "b", slow)
			c := cs.node(t, "c", slow)
			items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
			for _, tn := range []*tnode{a, b, c} {
				cs.feed(t, tn, items, tip)
			}
			addLayers(t, cs, a, tip, 0, 1, 1)
			addLayers(t, cs, c, tip, 0, 1, 1)
			addLayers(t, cs, b, tip, 1<<40, 1, 1)
			c.connect(a)
			// c weighs a for the pool on a's connect tip (D510); a re-sent
			// tip weighs it again only tipWeighAgain later.
			time.Sleep(11 * time.Second)
			b.connect(a)
			eventuallyFor(t, 20*time.Second, "c to count b's layer, taken from a", func() bool {
				return len(counted(a, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == 2 &&
					len(counted(c, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == 2
			}, a, c)
		})
	}
}
