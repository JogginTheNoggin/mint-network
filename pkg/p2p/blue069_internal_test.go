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

// waitHost is a Host with only what keepWaiting and the expiry use.
func waitHost(cfg Config) *Host {
	cfg.fill()
	return &Host{cfg: cfg, peers: map[string]*peer{}}
}

// orphanWait opens an ask to p for credit entry x, as waitOn does for an
// orphan, at, and keeps an item waiting on it that counts size bytes,
// its overhead with its body (waitSize).
func orphanWait(p *peer, x hash.Hash, size int, body []byte, at time.Time) {
	k := askKey{wire.AskCreditEntries, x}
	p.mu.Lock()
	if p.asked == nil {
		p.asked = map[askKey]time.Time{}
	}
	p.asked[k] = at
	p.askedN[k.kind]++
	p.mu.Unlock()
	res := node.PoolsAdded{Results: []seriesver.Result{{Pool: creditpool.Result{
		Missing: true, Want: []creditpool.Want{{Kind: creditpool.WantCreditEntry, Hash: x}},
	}}}}
	p.keepWaiting(wire.Message{Type: wire.TypeCreditEntry, Body: body[:max(size-waitOverhead, 0)]}, res, hash.Hash{}, hash.Hash{}, wire.Section{}, time.Now())
}

func (p *peer) waitState() (n, bytes int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.waitN, p.waitBytes
}

// RED-177 (D281): the items kept waiting on asks are bounded by their
// bytes, per peer and in all, whatever their count; past either an item
// is dropped. The settings take their defaults, keep none below 0, and
// are held to their ceilings.
func TestBlue069WaitingItemsAreBoundedByBytes(t *testing.T) {
	const mib = 1 << 20
	h := waitHost(Config{WaitBytes: 3 * mib, WaitBytesTotal: 7 * mib})
	body := make([]byte, mib) // shared: only the counted sizes matter
	ps := make([]*peer, 4)
	now := time.Now()
	for i := range ps {
		ps[i] = &peer{h: h, id: string(rune('a' + i))}
		h.peers[ps[i].id] = ps[i]
		for j := 0; j < 255; j++ {
			orphanWait(ps[i], hash.Hash{byte(i), byte(j), 1}, mib, body, now)
		}
	}
	total := 0
	for i, p := range ps {
		n, b := p.waitState()
		if b > 3*mib || n != b/mib {
			t.Fatalf("peer %d keeps %d items, %d bytes, over its 3 MiB", i, n, b)
		}
		total += b
	}
	if total != 7*mib || h.waitTotal.Load() != int64(total) {
		t.Fatalf("the peers keep %d bytes, the node counts %d; the ceiling is 7 MiB", total, h.waitTotal.Load())
	}
	for _, c := range []struct{ in, def, ceil, want int }{
		{0, DefaultWaitBytes, MaxWaitBytes, DefaultWaitBytes},
		{-1, DefaultWaitBytes, MaxWaitBytes, 0},
		{MaxWaitBytes + 1, DefaultWaitBytes, MaxWaitBytes, MaxWaitBytes},
		{5, DefaultWaitBytes, MaxWaitBytes, 5},
	} {
		if got := waitBudget(c.in, c.def, c.ceil); got != c.want {
			t.Fatalf("waitBudget(%d) = %d, want %d", c.in, got, c.want)
		}
	}
	none := waitHost(Config{WaitBytes: -1})
	p := &peer{h: none}
	orphanWait(p, hash.Hash{9}, 1, body, now)
	if n, _ := p.waitState(); n != 0 {
		t.Fatal("WaitBytes below 0 kept an item")
	}
}

// RED-177 (D281): asks a peer leaves unanswered go after 4×askTTL with
// what waits on them, though the peer sends nothing more; an ask
// forgotten, or a peer gone, drops its waiting items and gives their
// bytes back to the node.
func TestBlue069WaitingItemsGoWithTheirAsk(t *testing.T) {
	h := waitHost(Config{})
	body := make([]byte, 1000)
	now := time.Now()
	p := &peer{h: h, id: "p"}
	h.peers[p.id] = p
	old := now.Add(-4*askTTL - time.Second)
	for j := 0; j < 10; j++ {
		orphanWait(p, hash.Hash{1, byte(j)}, 1000, body, old)
	}
	orphanWait(p, hash.Hash{2}, 1000, body, now)
	orphanWait(p, hash.Hash{3}, 1000, body, now)
	if n, b := p.waitState(); n != 12 || b != 12000 || h.waitTotal.Load() != 12000 {
		t.Fatalf("kept %d items, %d bytes, node %d", n, b, h.waitTotal.Load())
	}
	h.expireAsks(now)
	if n, b := p.waitState(); n != 2 || b != 2000 || h.waitTotal.Load() != 2000 || len(p.asked) != 2 {
		t.Fatalf("after the expiry: %d items, %d bytes, node %d, %d asks", n, b, h.waitTotal.Load(), len(p.asked))
	}
	p.forget(wire.AskCreditEntries, hash.Hash{2})
	if n, b := p.waitState(); n != 1 || b != 1000 || h.waitTotal.Load() != 1000 {
		t.Fatalf("after forget: %d items, %d bytes, node %d", n, b, h.waitTotal.Load())
	}
	if ws := p.takeWaiting(wire.AskCreditEntries, hash.Hash{3}); len(ws) != 1 || h.waitTotal.Load() != 0 {
		t.Fatalf("takeWaiting: %d items, node %d", len(ws), h.waitTotal.Load())
	}
	orphanWait(p, hash.Hash{4}, 1000, body, now)
	p.mu.Lock()
	p.dropAllWaiting()
	p.mu.Unlock()
	if n, b := p.waitState(); n != 0 || b != 0 || h.waitTotal.Load() != 0 {
		t.Fatalf("a peer gone: %d items, %d bytes, node %d", n, b, h.waitTotal.Load())
	}
	// The walk's releases go on the same expiry.
	p.mu.Lock()
	p.walk, p.walkBytes, p.lastWalk = map[hash.Hash]walked{{1}: {size: 10}}, 10, old
	p.mu.Unlock()
	h.expireAsks(now)
	if p.walk != nil || p.walkBytes != 0 {
		t.Fatal("releases kept for a walk asked 4×askTTL ago were not dropped")
	}
}
