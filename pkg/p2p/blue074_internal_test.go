package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-182 (D291): a peer fills its own wait bytes with pushed orphans,
// then answers this node's ask for x with an x that is itself an orphan,
// so the walk looks held up by this node's bounds. Its items on asks it
// left unanswered past askTTL are still charged; only items waiting on
// the walk's own asks go free. An answer pushed out is asked again
// however often it takes, as an honest walk at small wait bytes needs
// (no cap, D292).
func TestBlue074APeerCannotStallItselfOutOfTheBudget(t *testing.T) {
	h := waitHost(Config{})
	sec := wire.Section{Depth: 1, Series: hash.Hash{0x5e}}
	p := &peer{h: h, id: "r", sendq: make(chan wire.Message, 256), done: make(chan struct{})}
	p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	h.peers[p.id] = p
	now := time.Now()
	stale := now.Add(-askTTL - time.Second)

	// 1. Its own pushed orphans fill its wait bytes, on asks now stale.
	body := make([]byte, 1<<20)
	for i := 0; i < 8; i++ {
		orphanWait(p, hash.Hash{0x0f, byte(i)}, h.cfg.WaitBytes/8, body, stale)
	}
	if n, b := p.waitState(); n != 8 || b < h.cfg.WaitBytes-8*waitOverhead {
		t.Fatalf("the orphans keep %d items, %d bytes; want the wait bytes full", n, b)
	}

	// 2. Asked for x, it answers with an x that builds on z, unheld.
	x, z := hash.Hash{0xa1}, hash.Hash{0xa2}
	p.mu.Lock()
	p.asked[askKey{wire.AskCreditEntries, x}] = now
	p.mu.Unlock()
	h.waitOn(p, sec, wire.AskCreditEntries, []hash.Hash{z}, now)
	answer := func() {
		res := node.PoolsAdded{Results: []seriesver.Result{{Pool: creditpool.Result{
			Missing: true, Want: []creditpool.Want{{Kind: creditpool.WantCreditEntry, Hash: z}},
		}}}}
		p.keepWaiting(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, RequestID: x}, Body: body[:1024]}, res, hash.Hash{}, x, sec, now)
	}
	answer()
	p.mu.Lock()
	stalled, onRedo := p.stalledLocked(now), p.redoSet[askKey{wire.AskCreditEntries, x}]
	p.mu.Unlock()
	if !stalled || !onRedo {
		t.Fatalf("the orphan answer did not hold the walk up (stalled %v, x on redo %v): the test sets up nothing", stalled, onRedo)
	}

	// 3. A pushed orphan on an ask it left unanswered is charged.
	if !h.waitOn(p, sec, wire.AskCreditEntries, []hash.Hash{{0x0f, 3}}, now) {
		t.Fatal("while stalled by its own answer, an item on an ask left stale was not charged")
	}
	// One on the walk's own asks is not: an entry of a chain answer kept
	// waiting, or an answer kept waiting.
	c, w := hash.Hash{0xc1}, hash.Hash{0xc2}
	p.mu.Lock()
	p.asked[askKey{wire.AskCreditEntries, c}] = stale
	p.asked[askKey{wire.AskCreditEntries, w}] = stale
	p.chainSeen = map[hash.Hash]seenAt{c: {now, x}}
	p.wins = map[hash.Hash]win{w: {kind: wire.AskCreditEntries, n: 1}}
	p.mu.Unlock()
	if h.waitOn(p, sec, wire.AskCreditEntries, []hash.Hash{c}, now) || h.waitOn(p, sec, wire.AskCreditEntries, []hash.Hash{w}, now) {
		t.Fatal("while a walk is held up, an item on one of its asks was charged")
	}
	p.mu.Lock()
	p.chainSeen, p.wins = nil, nil
	p.mu.Unlock()

	// 4. Asked again and answered the same way, any number of times: on
	// redo each time, as an honest walk whose answers do not fit in the
	// wait bytes needs (C18.2, D292). Its items stay charged as above.
	for i := 0; i < 16; i++ {
		p.mu.Lock()
		p.unredoLocked(askKey{wire.AskCreditEntries, x}) // asked again
		p.mu.Unlock()
		answer()
		p.mu.Lock()
		on := p.redoSet[askKey{wire.AskCreditEntries, x}]
		p.mu.Unlock()
		if !on {
			t.Fatalf("an answer pushed out was not asked again on try %d: a cap stops an honest walk", i+2)
		}
	}
	if !h.waitOn(p, sec, wire.AskCreditEntries, []hash.Hash{{0x0f, 5}}, now) {
		t.Fatal("after many re-asks, an item on an ask left stale was not charged")
	}
}
