package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-183 (D293): M is asked first for entry x and answers other asks,
// never x. H's item waiting on x has its ask deferred to M's, but only
// for askHandoff: after that H is asked, not after askTTL. Once M sends
// an entry itself, which waits on what is older, the ask stays M's while
// M walks on below it, and goes to H askHandoff after M stops. And an
// answer from H whose lowest entry waits on an entry M was asked for
// first asks H for it at once: the peer walking the chain walks it on.
func TestBlue075AnAskIsHeldOnlyByAnsweringIt(t *testing.T) {
	h := waitHost(Config{})
	// The hedge at its ceiling, askHandoff, as when the quickest first
	// answer lately took a second or more (ORANGE-080).
	h.quickest.Store(int64(askHandoff / hedgeFactor))
	sec := wire.Section{Depth: 2, Series: hash.Hash{0x5e}}
	mk := func(id string) *peer {
		p := &peer{h: h, id: id, sendq: make(chan wire.Message, 64), done: make(chan struct{})}
		p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
		h.peers[id] = p
		return p
	}
	m, hp := mk("m"), mk("h")
	x, other := hash.Hash{0xe1}, hash.Hash{0xe9}
	now := time.Now()

	// M is asked for x, and for another entry.
	h.waitOn(m, sec, wire.AskCreditEntries, []hash.Hash{x, other}, now)
	asksIn(t, m)
	h.waitOn(hp, sec, wire.AskCreditEntries, []hash.Hash{x}, now.Add(100*time.Millisecond))
	if got := asksIn(t, hp); len(got) != 0 {
		t.Fatalf("H was asked %v while M's ask was fresh", got)
	}
	// M answers the other ask, every second, and sends extras naming x
	// that wait on entries asked of it, but never x itself.
	for d := time.Second; d < askHandoff; d += time.Second {
		h.gotEntry(m, askKey{wire.AskCreditEntries, other})
		h.gotEntry(hp, askKey{wire.AskCreditEntries, x}) // not H's ask: nothing
		h.waitAsk(m, sec, wire.AskCreditEntries, []hash.Hash{{0xf0, byte(d / time.Second)}}, x, now.Add(d))
		asksIn(t, m)
		h.sendDeferred(hp, now.Add(d))
		if got := asksIn(t, hp); len(got) != 0 {
			t.Fatalf("H was asked %v within askHandoff", got)
		}
	}
	h.gotEntry(m, askKey{wire.AskCreditEntries, other})
	h.sendDeferred(hp, now.Add(askHandoff))
	if got := asksIn(t, hp); len(got) != 1 || got[0] != x {
		t.Fatalf("M, answering only another ask, held x back past askHandoff: H was asked %v", got)
	}

	// y: M sends y itself, which waits on y2, asked of M: the ask stays
	// M's while M walks on, and goes to H once M stops.
	y, y2, y3 := hash.Hash{0xe2}, hash.Hash{0xe5}, hash.Hash{0xe6}
	h.waitOn(m, sec, wire.AskCreditEntries, []hash.Hash{y}, now)
	asksIn(t, m)
	h.waitOn(hp, sec, wire.AskCreditEntries, []hash.Hash{y}, now)
	h.gotEntry(m, askKey{wire.AskCreditEntries, y})
	t1 := now.Add(3 * time.Second)
	h.waitAsk(m, sec, wire.AskCreditEntries, []hash.Hash{y2}, y, t1)
	h.gotEntry(m, askKey{wire.AskCreditEntries, y2})
	t2 := t1.Add(3 * time.Second)
	h.waitAsk(m, sec, wire.AskCreditEntries, []hash.Hash{y3}, y2, t2)
	if got := asksIn(t, m); len(got) != 2 || got[0] != y2 || got[1] != y3 {
		t.Fatalf("M's answers waiting on y2, y3 asked M for %v", got)
	}
	h.sendDeferred(hp, t2.Add(askHandoff-time.Second))
	if got := asksIn(t, hp); len(got) != 0 {
		t.Fatalf("H was asked %v while M walked on below y", got)
	}
	// H's own answer then asks H for y3: the walk below y is no longer
	// M's, so it no longer holds y.
	h.waitAsk(hp, sec, wire.AskCreditEntries, []hash.Hash{y3}, hash.Hash{0xd2}, t2.Add(askHandoff-500*time.Millisecond))
	if got := asksIn(t, hp); len(got) != 1 || got[0] != y3 {
		t.Fatalf("H's answer waiting on y3 asked H for %v", got)
	}
	h.sendDeferred(hp, t2.Add(askHandoff))
	if got := asksIn(t, hp); len(got) != 1 || got[0] != y {
		t.Fatalf("M stopped below y, and H was asked %v, want y", got)
	}

	// z: M pushed ahead of the walk and was asked first; H's answer
	// waits on z, and H is asked for it at once.
	z := hash.Hash{0xe3}
	h.waitOn(m, sec, wire.AskCreditEntries, []hash.Hash{z}, now)
	asksIn(t, m)
	h.waitAsk(hp, sec, wire.AskCreditEntries, []hash.Hash{z}, hash.Hash{0xd1}, now)
	if got := asksIn(t, hp); len(got) != 1 || got[0] != z {
		t.Fatalf("H's answer waiting on z asked H for %v, want z", got)
	}
	// A push from H on an entry M has, by contrast, waits on M's ask.
	w := hash.Hash{0xe4}
	h.waitOn(m, sec, wire.AskCreditEntries, []hash.Hash{w}, now)
	asksIn(t, m)
	h.waitAsk(hp, sec, wire.AskCreditEntries, []hash.Hash{w}, hash.Hash{}, now)
	if got := asksIn(t, hp); len(got) != 0 {
		t.Fatalf("H's push asked H for %v while M's ask was fresh", got)
	}
}
