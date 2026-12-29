package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// asksIn drains p's send queue and returns the entry hashes asked.
func asksIn(t *testing.T, p *peer) []hash.Hash {
	t.Helper()
	var out []hash.Hash
	for {
		select {
		case m := <-p.sendq:
			if m.Type != wire.TypeCreditAsk {
				continue
			}
			q, err := wire.DecodeCreditAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, q.Hashes...)
		default:
			return out
		}
	}
}

// D292 (ORANGE-079 P2): an entry asked of one peer is not asked of
// another while that ask is live; the second peer's item waits on it
// uncharged, however long. Once the first peer was asked more than
// askHandoff ago and has not sent the entry, or sent it but stopped
// walking on below it (RED-183, D293), or leaves, the ask goes to the
// second.
func TestStep6iAnEntryIsAskedOfOnePeerAtATime(t *testing.T) {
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
	p, q := mk("p"), mk("q")
	x := hash.Hash{0xe1}
	now := time.Now()

	h.waitOn(p, sec, wire.AskPoolEntries, []hash.Hash{x}, now)
	if got := asksIn(t, p); len(got) != 1 || got[0] != x {
		t.Fatalf("p was asked %v, want x", got)
	}
	h.waitOn(q, sec, wire.AskPoolEntries, []hash.Hash{x}, now)
	if got := asksIn(t, q); len(got) != 0 {
		t.Fatalf("q was asked %v while p's ask was live", got)
	}
	// p sent x, which waits on what is older, asked of p: still
	// deferred, never charged.
	later := now.Add(askTTL - askHandoff)
	h.gotEntry(p, askKey{wire.AskPoolEntries, x})
	h.waitAsk(p, sec, wire.AskPoolEntries, []hash.Hash{{0xe7}}, x, later.Add(-time.Second))
	asksIn(t, p)
	if h.waitOn(q, sec, wire.AskPoolEntries, []hash.Hash{x}, later) {
		t.Fatal("an item waiting on an ask deferred to another peer was charged")
	}
	h.sendDeferred(q, later)
	if got := asksIn(t, q); len(got) != 0 {
		t.Fatalf("q was asked %v while p still answered", got)
	}
	// p stops: the ask is handed on to q.
	quiet := later.Add(askHandoff)
	h.sendDeferred(q, quiet)
	if got := asksIn(t, q); len(got) != 1 || got[0] != x {
		t.Fatalf("after p went quiet q was asked %v, want x", got)
	}
	q.mu.Lock()
	_, still := q.deferred[askKey{wire.AskPoolEntries, x}]
	q.mu.Unlock()
	if still {
		t.Fatal("the ask sent to q is still noted deferred")
	}

	// A third entry: p answers other asks but never this one; it holds
	// the ask back at most askHandoff (RED-183).
	z := hash.Hash{0xe3}
	h.waitOn(p, sec, wire.AskPoolEntries, []hash.Hash{z}, quiet)
	asksIn(t, p)
	h.waitOn(q, sec, wire.AskPoolEntries, []hash.Hash{z}, quiet)
	asksIn(t, q)
	end := quiet.Add(askHandoff)
	h.sendDeferred(q, end)
	if got := asksIn(t, q); len(got) != 1 || got[0] != z {
		t.Fatalf("p, answering only other asks, held z back past askHandoff: q was asked %v", got)
	}

	// A second entry: p leaves, and the ask goes to q at the next tick.
	y := hash.Hash{0xe2}
	h.waitOn(p, sec, wire.AskCreditEntries, []hash.Hash{y}, quiet)
	asksIn(t, p)
	h.waitOn(q, sec, wire.AskCreditEntries, []hash.Hash{y}, quiet)
	if got := asksIn(t, q); len(got) != 0 {
		t.Fatalf("q was asked %v while p's ask was fresh", got)
	}
	p.mu.Lock()
	p.leaveLocked()
	p.mu.Unlock()
	h.sendDeferred(q, quiet)
	if got := asksIn(t, q); len(got) != 1 || got[0] != y {
		t.Fatalf("after p left q was asked %v, want y", got)
	}
}
