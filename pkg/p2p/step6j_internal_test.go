package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D294 (ORANGE-080 P2): an ask held back for another peer goes out as
// soon as its hedge passes, on the handOnEvery timer, not on the 1 s ask
// timer; the timer looks at no peer while none is held back. And an
// entry of a chain answer that notes, without sending, its ask for the
// entry before it in the same answer does not take the place of the ask
// that answer really made below it, so a walk still streaming is not
// handed on.
func TestStep6jAHeldAskGoesOnceItsHedgePasses(t *testing.T) {
	h := waitHost(Config{})
	sec := wire.Section{Depth: 2, Series: hash.Hash{0x5e}}
	mk := func(id string) *peer {
		p := &peer{h: h, id: id, sendq: make(chan wire.Message, 64), done: make(chan struct{})}
		p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
		h.peers[id] = p
		return p
	}
	p, q := mk("p"), mk("q")
	x := hash.Hash{0xe1}
	now := time.Now()
	hd := h.hedge()
	if handOnEvery > hd/2 {
		t.Fatalf("handOnEvery %v is over half the least hedge %v", handOnEvery, hd)
	}

	h.waitOn(p, sec, wire.AskPoolEntries, []hash.Hash{x}, now)
	asksIn(t, p)
	h.handOnDue(now) // nothing held back: looks at no peer
	h.waitOn(q, sec, wire.AskPoolEntries, []hash.Hash{x}, now)
	if n := h.deferredN.Load(); n != 1 {
		t.Fatalf("%d asks counted held back, want 1", n)
	}
	h.handOnDue(now.Add(hd - time.Millisecond))
	if got := asksIn(t, q); len(got) != 0 {
		t.Fatalf("q was asked %v within the hedge", got)
	}
	h.handOnDue(now.Add(hd))
	if got := asksIn(t, q); len(got) != 1 || got[0] != x {
		t.Fatalf("once the hedge passed q was asked %v, want x", got)
	}
	if n := h.deferredN.Load(); n != 0 {
		t.Fatalf("%d asks counted held back after the hand-on, want 0", n)
	}

	// A walk below: p sent y, whose answer's lowest entry asked p for a;
	// a later entry of the same answer waits on the one before it,
	// noted without sending. The ask for y stays linked to a's.
	y, a, noted := hash.Hash{0xe2}, hash.Hash{0xe3}, hash.Hash{0xe4}
	t0 := now.Add(time.Second)
	h.waitOn(p, sec, wire.AskPoolEntries, []hash.Hash{y}, t0)
	asksIn(t, p)
	h.waitOn(q, sec, wire.AskPoolEntries, []hash.Hash{y}, t0)
	h.waitAsk(p, sec, wire.AskPoolEntries, []hash.Hash{a}, y, t0)
	p.mu.Lock()
	p.chainSeen = map[hash.Hash]seenAt{noted: {t0, y}}
	p.mu.Unlock()
	h.waitAsk(p, sec, wire.AskPoolEntries, []hash.Hash{noted}, y, t0)
	if got := asksIn(t, p); len(got) != 1 || got[0] != a {
		t.Fatalf("p was asked %v, want a only", got)
	}
	h.gotEntry(p, askKey{wire.AskPoolEntries, y})
	h.askMu.Lock()
	below := h.entryAsks[askKey{wire.AskPoolEntries, y}].below
	h.askMu.Unlock()
	if below != (askKey{wire.AskPoolEntries, a}) {
		t.Fatalf("the ask for y links to %v, want the ask for a", below)
	}

	// q leaves with an ask held back: the count goes back.
	if n := h.deferredN.Load(); n != 1 {
		t.Fatalf("%d asks counted held back, want 1", n)
	}
	q.mu.Lock()
	q.leaveLocked()
	q.mu.Unlock()
	if n := h.deferredN.Load(); n != 0 {
		t.Fatalf("%d asks counted held back after q left, want 0", n)
	}
}
