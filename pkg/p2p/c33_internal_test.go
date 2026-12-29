package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C33 (Black's R54 D note, ORANGE-084 P1): a credit entry's Previous
// asked for while a pool walk with the peer is open is noted, not sent;
// once that walk ends without bringing it, while an item still waits on
// it, it is asked for after all (the pruned case, C7: the walk stops at
// a held pool entry whose credit entries were pruned, and never brings
// it). One nothing waits on is let go; nothing goes while the walk is
// open, nor to a peer gone.
func TestC33ANotedAskIsSentWhenItsWalkEndsWithoutIt(t *testing.T) {
	h := waitHost(Config{})
	now := time.Now()
	sec := wire.Section{Depth: 2, Series: hash.Hash{9}}
	walk, x, y := hash.Hash{1}, hash.Hash{2}, hash.Hash{3}
	p := &peer{h: h, id: "p", sendq: make(chan wire.Message, 8), done: make(chan struct{})}
	p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 11}}
	h.peers[p.id] = p
	p.asked = map[askKey]time.Time{{wire.AskPoolEntries, walk}: now}
	h.waitAskFor(p, sec, wire.AskCreditEntries, []hash.Hash{x, y}, walk, true, now)
	kx, ky := askKey{wire.AskCreditEntries, x}, askKey{wire.AskCreditEntries, y}
	if !p.walkNotedOf(x) || !p.walkNotedOf(y) {
		t.Fatal("the Previous asks were not noted for the walk")
	}
	if len(p.sendq) != 0 {
		t.Fatalf("%d asks sent while the walk is open", len(p.sendq))
	}
	p.waits = map[askKey][]wire.Message{kx: {{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: []byte("waits on x")}}}
	h.flushNoted(p, now)
	if len(p.sendq) != 0 {
		t.Fatal("a noted ask sent while its walk is still open")
	}
	// The walk ends without bringing x or y: x is asked, y let go.
	p.mu.Lock()
	p.unask(askKey{wire.AskPoolEntries, walk})
	p.mu.Unlock()
	h.flushNoted(p, now.Add(time.Second))
	if len(p.sendq) != 1 {
		t.Fatalf("%d asks sent once the walk ended; want 1", len(p.sendq))
	}
	m := <-p.sendq
	a, err := wire.DecodeCreditAsk(m.Body)
	if err != nil || m.Type != wire.TypeCreditAsk || m.Section != sec || a.Kind != wire.AskCreditEntries || len(a.Hashes) != 1 || a.Hashes[0] != x {
		t.Fatalf("sent %v %v: %v", m.Type, a, err)
	}
	if p.walkNotedOf(x) || p.walkNotedOf(y) {
		t.Fatal("noted asks kept after their walk ended")
	}
	if _, ok := p.asked[kx]; !ok {
		t.Fatal("the ask sent is not open")
	}
	_ = ky
	// A peer gone sends nothing.
	p.asked[askKey{wire.AskPoolEntries, walk}] = now
	h.waitAskFor(p, sec, wire.AskCreditEntries, []hash.Hash{{4}}, walk, true, now)
	if !p.walkNotedOf(hash.Hash{4}) || len(p.sendq) != 0 {
		t.Fatal("a Previous ask in a second walk not noted")
	}
	p.mu.Lock()
	p.leaveLocked()
	p.mu.Unlock()
	h.flushNoted(p, now)
	if len(p.sendq) != 0 {
		t.Fatal("an ask sent to a peer gone")
	}
}

// C33.1 (Black, CREDIT-ROUND-55D), the walk's ask left open until it
// expires: a Previous noted just after the walk's ask is not dropped in
// the same expiry sweep, with what waits on it. It lasts as long as its
// walk, and flushNoted sends it once the walk's ask has expired. Before
// the fix both expired at 4×askTTL in one sweep and the ask was never
// sent.
func TestC331ANotedAskOutlastsItsWalksExpiry(t *testing.T) {
	h := waitHost(Config{})
	t0 := time.Now()
	sec := wire.Section{Depth: 2, Series: hash.Hash{9}}
	walk, x := hash.Hash{1}, hash.Hash{2}
	p := &peer{h: h, id: "p", sendq: make(chan wire.Message, 8), done: make(chan struct{})}
	p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 11}}
	h.peers[p.id] = p
	p.asked = map[askKey]time.Time{{wire.AskPoolEntries, walk}: t0}
	h.waitAskFor(p, sec, wire.AskCreditEntries, []hash.Hash{x}, walk, true, t0.Add(time.Second))
	kx := askKey{wire.AskCreditEntries, x}
	if !p.walkNotedOf(x) || len(p.sendq) != 0 {
		t.Fatal("the Previous ask not noted for the walk")
	}
	p.waits = map[askKey][]wire.Message{kx: {{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: []byte("waits on x")}}}
	// One sweep past both asks' 4×askTTL: the walk's ask expires, the
	// noted one stays with what waits on it.
	sweep := t0.Add(4*askTTL + 2*time.Second)
	p.mu.Lock()
	p.expireLocked(sweep)
	_, walkOpen := p.asked[askKey{wire.AskPoolEntries, walk}]
	_, noted := p.asked[kx]
	waiting := len(p.waits[kx])
	p.mu.Unlock()
	if walkOpen {
		t.Fatal("the walk's ask did not expire")
	}
	if !noted || waiting != 1 {
		t.Fatalf("the noted ask expired with its walk (open %v, %d waiting)", noted, waiting)
	}
	h.flushNoted(p, sweep)
	if len(p.sendq) != 1 {
		t.Fatalf("%d asks sent once the walk expired; want 1", len(p.sendq))
	}
	m := <-p.sendq
	a, err := wire.DecodeCreditAsk(m.Body)
	if err != nil || a.Kind != wire.AskCreditEntries || len(a.Hashes) != 1 || a.Hashes[0] != x {
		t.Fatalf("sent %v: %v", a, err)
	}
	// Sent, it expires as any ask does, 4×askTTL from when it went.
	p.mu.Lock()
	p.expireLocked(sweep.Add(4 * askTTL))
	_, still := p.asked[kx]
	p.mu.Unlock()
	if still {
		t.Fatal("the ask sent never expires")
	}
}

// C33.1, an extension paging: a Previous noted for an extension ask
// waits while that ask is open and is sent once it closes at its reply.
func TestC331ANotedAskOfAnExtensionIsSentWhenItCloses(t *testing.T) {
	h := waitHost(Config{})
	now := time.Now()
	sec := wire.Section{Depth: 2, Series: hash.Hash{9}}
	rid, x := hash.Hash{5}, hash.Hash{6}
	p := &peer{h: h, id: "p", sendq: make(chan wire.Message, 8), done: make(chan struct{})}
	p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 11}}
	h.peers[p.id] = p
	p.asked = map[askKey]time.Time{}
	p.extAsks = map[hash.Hash]*extAsk{rid: {}}
	h.waitAskFor(p, sec, wire.AskCreditEntries, []hash.Hash{x}, rid, true, now)
	kx := askKey{wire.AskCreditEntries, x}
	if !p.walkNotedOf(x) || len(p.sendq) != 0 {
		t.Fatal("the Previous ask not noted for the extension ask")
	}
	p.waits = map[askKey][]wire.Message{kx: {{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: []byte("waits on x")}}}
	h.flushNoted(p, now)
	if len(p.sendq) != 0 {
		t.Fatal("sent while the extension ask is open")
	}
	p.closeExtAsk(rid)
	h.flushNoted(p, now.Add(time.Second))
	if len(p.sendq) != 1 {
		t.Fatalf("%d asks sent once the extension ask closed; want 1", len(p.sendq))
	}
}
