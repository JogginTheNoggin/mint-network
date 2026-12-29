package p2p

import (
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-184 (D295): one peer keeps a walk of 250 linked asks live, only
// its lowest within the hedge, and 24 other peers each hold back an ask
// on every entry of it. One tick of the hand-on timer follows each link
// about once, not once per ask held back on the chain, and decides every
// ask as a walk from scratch would: a second walk broken half way down
// (an entry not got) is covered only below the break.
func TestBlue076TheHandOnTimerWalksEachChainOnce(t *testing.T) {
	const depth, others = 250, 24
	h := waitHost(Config{})
	now := time.Now()
	sec := wire.Section{Depth: 2, Series: hash.Hash{0x5e}}
	mk := func(id string) *peer {
		p := &peer{h: h, id: id, sendq: make(chan wire.Message, 1024), done: make(chan struct{})}
		p.asked = map[askKey]time.Time{}
		h.peers[id] = p
		return p
	}
	w := mk("w")
	h.entryAsks = map[askKey]entryAsk{}
	key := func(walk, d int) askKey {
		return askKey{wire.AskPoolEntries, hash.Hash{byte(walk), byte(d), byte(d >> 8), 0xb7}}
	}
	var all []askKey
	for walk := range 2 {
		for d := range depth {
			e := entryAsk{p: w, at: now.Add(-10 * time.Second), got: true}
			if d+1 < depth {
				e.below = key(walk, d+1)
			} else {
				e.at, e.got = now, false
			}
			if walk == 1 && d == depth/2 {
				e.got = false // the walk below is not this ask's
			}
			h.entryAsks[key(walk, d)] = e
			all = append(all, key(walk, d))
		}
	}
	ps := make([]*peer, others)
	for i := range ps {
		ps[i] = mk(fmt.Sprint("q", i))
		ps[i].mu.Lock()
		for _, k := range all {
			ps[i].deferLocked(k, sec, now)
		}
		ps[i].mu.Unlock()
	}

	// What a walk from scratch decides, ask by ask.
	want := map[askKey]bool{}
	for _, k := range all {
		want[k] = h.coveredBy(ps[0], k, now)
	}
	for d := range depth {
		if !want[key(0, d)] {
			t.Fatalf("ask %d of the live walk is not covered: the test sets up nothing", d)
		}
		if got := want[key(1, d)]; got != (d > depth/2) {
			t.Fatalf("ask %d of the broken walk covered %v", d, got)
		}
	}

	h.askMu.Lock()
	h.walkSteps = 0
	h.askMu.Unlock()
	start := time.Now()
	h.handOnDue(now)
	took := time.Since(start)
	h.askMu.Lock()
	steps := h.walkSteps
	h.askMu.Unlock()
	held := others * len(all)
	if bound := uint64(2 * (held + len(all))); steps > bound {
		t.Fatalf("one tick followed %d links for %d asks held back on 2 walks of %d: want at most %d", steps, held, depth, bound)
	}
	t.Logf("one tick: %d links followed, %v, for %d asks held back", steps, took, held)
	// An ask covered stays held back by every peer; one not covered goes
	// to one peer, whose ask then covers it for the rest (D292).
	for _, k := range all {
		sent := 0
		for _, p := range ps {
			p.mu.Lock()
			if _, still := p.deferred[k]; !still {
				sent++
			}
			p.mu.Unlock()
		}
		if want[k] && sent != 0 || !want[k] && sent != 1 {
			t.Fatalf("ask %x, covered %v, went to %d peers", k.h[:3], want[k], sent)
		}
	}

	// Within a tick, an ask sent anew is walked again, not read from what
	// the tick noted of it before. (A change further down shows from the
	// next tick, 125 ms on.)
	later := now.Add(h.hedge())
	memo := walkMemo{}
	top := key(0, 0)
	h.askMu.Lock()
	h.entryAsks[top] = entryAsk{p: w, at: now.Add(-10 * time.Second), got: true, below: key(0, 1)}
	h.askMu.Unlock()
	if h.coveredMemo(ps[1], top, later, memo) {
		t.Fatal("covered past the hedge of the walk's lowest ask")
	}
	h.noteEntryAsk(w, key(0, 1), later)
	if !h.coveredMemo(ps[1], top, later, memo) {
		t.Fatal("an ask on the walk sent anew within the tick did not cover the asks above it")
	}
}
