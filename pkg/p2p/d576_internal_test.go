package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D576: a pool walk whose answer reached history held here counts as
// ended for flushNoted while its own ask stays open, so the credit asks
// noted for it go at once, each once. A peer that sends the same last
// page again, any number of times, makes the node send nothing more: the
// walk is noted ended once, the noted asks are gone once sent, and the
// walk's own ask keeps its expiry. Only an open walk of the peer can be
// noted ended.
func TestD576AWalkThatReachedHeldHistorySendsItsNotedAsksOnce(t *testing.T) {
	h := waitHost(Config{})
	now := time.Now()
	sec := wire.Section{Depth: 2, Series: hash.Hash{9}}
	walk, x := hash.Hash{1}, hash.Hash{2}
	p := &peer{h: h, id: "p", sendq: make(chan wire.Message, 8), done: make(chan struct{})}
	p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 11}}
	h.peers[p.id] = p
	wk := askKey{wire.AskPoolEntries, walk}
	p.asked = map[askKey]time.Time{wk: now}
	h.waitAskFor(p, sec, wire.AskCreditEntries, []hash.Hash{x}, walk, true, now)
	kx := askKey{wire.AskCreditEntries, x}
	p.waits = map[askKey][]wire.Message{kx: {{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: []byte("waits on x")}}}
	if !p.walkNotedOf(x) || len(p.sendq) != 0 {
		t.Fatal("the Previous ask was not noted for the walk")
	}
	if p.endWalk(hash.Hash{7}) {
		t.Fatal("a walk not open with the peer was noted ended")
	}
	if !p.endWalk(walk) {
		t.Fatal("the open walk was not noted ended")
	}
	h.flushNoted(p, now)
	if len(p.sendq) != 1 {
		t.Fatalf("%d asks sent once the walk reached held history; want 1", len(p.sendq))
	}
	m := <-p.sendq
	if a, err := wire.DecodeCreditAsk(m.Body); err != nil || len(a.Hashes) != 1 || a.Hashes[0] != x {
		t.Fatalf("sent %v: %v", a, err)
	}
	if _, ok := p.asked[wk]; !ok {
		t.Fatal("the walk's own ask was closed: it keeps its expiry")
	}
	// The same last page again and again.
	for i := 0; i < 100; i++ {
		if p.endWalk(walk) {
			t.Fatal("a walk noted ended twice")
		}
		h.flushNoted(p, now.Add(time.Duration(i)*time.Millisecond))
	}
	if len(p.sendq) != 0 {
		t.Fatalf("%d more asks sent for repeated last pages", len(p.sendq))
	}
	// Once the walk's ask closes, its note goes with it.
	p.mu.Lock()
	p.unask(wk)
	p.mu.Unlock()
	h.flushNoted(p, now.Add(time.Second))
	p.mu.Lock()
	n := len(p.walkEnded)
	p.mu.Unlock()
	if n != 0 {
		t.Fatalf("%d walks still noted ended after their asks closed", n)
	}
}
