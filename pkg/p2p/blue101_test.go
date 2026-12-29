package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// heavier101 connects a raw peer to tn that pushes tn's tip and states
// stated (heavier) for it. It answers the chase's extension from tn's
// tip with "follows", no pool entry, nothing more (so D447's layered
// search starts) and each layered ask the same way (so the search ends
// at the pool root without this node counting the stated weight). It
// returns how many layered asks it got within wait.
func heavier101(t *testing.T, cs *creditSeries, tn *tnode, tipEntry []byte, stated weight.Weight, wait time.Duration) int {
	t.Helper()
	r := dialRawWith(t, tn, []wire.Section{cs.sec}, feats11)
	defer r.c.Close()
	verified(t, tn, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: cs.sec}, Body: tipEntry})
	layered := 0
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
			a, err := wire.DecodeExtensionAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			if a.Variant == wire.ExtWithLayers {
				layered++
			}
			rep := wire.ExtensionReply{Status: wire.ExtFollows, Pool: a.Pool, Anchor: a.Anchor, Stated: stated.Bytes()}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: cs.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		}
	}
	return layered
}

// BLUE-101 (RED-222, D521), Black's R6 (ii) and (iii): a peer states a
// heavier weight it does not back. The node's layered search (D447)
// reaches the pool root without counting it. Reconnects that state ever
// higher weights get no new layered search inside the bound, as nothing
// the peer states holds or reopens an unbacked mark. Once this node's
// own weight rises (an honest new layer), the next one is searched at
// once.
func TestBlue101AnUnbackedHeavierWeightIsSearchedOncePerBound(t *testing.T) {
	t.Parallel()
	cs := creditKinds[0].series(t, 2)
	a := cs.node(t, "a", func(c *p2p.Config) {
		c.CheckEvery = time.Hour
	})
	items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
	cs.feed(t, a, items, tip)
	tipEntry := items[len(items)-1].body
	own := cs.poolWeightOf(a)
	stated := weight.OfStrength(200)
	if !stated.Greater(own) {
		t.Fatal("the stated weight is not heavier")
	}
	if n := heavier101(t, cs, a, tipEntry, stated, 3*time.Second); n < 1 {
		t.Fatal("no layered search for an unbacked heavier weight")
	}
	eventually(t, "the search to finish", func() bool {
		done, _, _ := a.h.LayerSearches()
		return done >= 1
	})
	for i := 1; i <= 3; i++ {
		if n := heavier101(t, cs, a, tipEntry, weight.OfStrength(200+i), 1500*time.Millisecond); n != 0 {
			t.Fatalf("reconnect %d with a higher unbacked weight got %d layered asks inside the bound", i, n)
		}
	}
	if _, skipped, _ := a.h.LayerSearches(); skipped < 3 {
		t.Fatalf("skipped %d searches, want 3", skipped)
	}
	addLayers(t, cs, a, tip, 0, 1, 1)
	if n := heavier101(t, cs, a, tipEntry, weight.OfStrength(210), 3*time.Second); n < 1 {
		t.Fatal("no layered search after this node's own weight rose")
	}
}
