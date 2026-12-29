package p2p

import (
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// heldWalks sets up h for the hand-on timer (ORANGE-081): a walking peer
// w holds roots walks, each of depth asks linked below one another (D293),
// the top sent long ago and only the bottom within the hedge, so every
// held-back ask is covered only through the whole walk; peers others each
// hold back the top ask of every walk.
func heldWalks(h *Host, others, roots, depth int, now time.Time) {
	mk := func(id string) *peer {
		p := &peer{h: h, id: id, sendq: make(chan wire.Message, 64), done: make(chan struct{})}
		h.peers[id] = p
		return p
	}
	w := mk("w")
	h.entryAsks = make(map[askKey]entryAsk, roots*depth)
	sec := wire.Section{Depth: 2, Series: hash.Hash{0x5e}}
	var tops []askKey
	for r := range roots {
		for d := range depth {
			k := askKey{wire.AskPoolEntries, hash.Hash{byte(r), byte(r >> 8), byte(d), byte(d >> 8), 0xa5}}
			e := entryAsk{p: w, at: now.Add(-10 * time.Second), got: true}
			if d+1 < depth {
				e.below = askKey{wire.AskPoolEntries, hash.Hash{byte(r), byte(r >> 8), byte(d + 1), byte((d + 1) >> 8), 0xa5}}
			} else {
				e.at, e.got = now, false
			}
			h.entryAsks[k] = e
			if d == 0 {
				tops = append(tops, k)
			}
		}
	}
	for i := range others {
		p := mk(fmt.Sprint("q", i))
		p.asked = map[askKey]time.Time{}
		p.mu.Lock()
		for _, k := range tops {
			p.deferLocked(k, sec, now)
		}
		p.mu.Unlock()
	}
}

// BenchmarkOrange081HandOn times one tick of the hand-on timer (D294,
// every 125 ms while any ask is held back) when nothing is to be sent,
// (each tick starts from nothing known: the walk memo lasts one tick,
// BLUE-076).
func BenchmarkOrange081HandOn(b *testing.B) {
	for _, c := range []struct{ others, roots, depth int }{
		{2, 1, 16}, {2, 1, 256}, {2, 1, 4096},
		{63, 1, 16}, {63, 1, 256}, {63, 1, 4096},
		{63, 64, 16}, {63, 64, 256},
	} {
		b.Run(fmt.Sprintf("peers=%d/walks=%d/depth=%d", c.others+1, c.roots, c.depth), func(b *testing.B) {
			h := waitHost(Config{})
			now := time.Now()
			heldWalks(h, c.others, c.roots, c.depth, now)
			b.ResetTimer()
			for range b.N {
				h.handOnDue(now)
			}
		})
	}
}

// ORANGE-081: what is known of a walk below an ask lasts only until the
// asks change (with BLUE-076's memo, only within one tick). Covered through a walk of 300, an ask is handed on once
// the walk's last ask is forgotten, and covered again once it is sent
// anew.
func TestOrange081AWalkIsKnownOnlyUntilTheAsksChange(t *testing.T) {
	h := waitHost(Config{})
	now := time.Now()
	heldWalks(h, 2, 1, 300, now)
	w, q := h.peers["w"], h.peers["q0"]
	top := askKey{wire.AskPoolEntries, hash.Hash{0, 0, 0, 0, 0xa5}}
	bottom := askKey{wire.AskPoolEntries, hash.Hash{0, 0, 299 & 0xff, 299 >> 8, 0xa5}}
	if !h.coveredBy(q, top, now) {
		t.Fatal("an ask whose walk below goes on is not covered")
	}
	if !h.coveredBy(h.peers["q1"], top, now) {
		t.Fatal("not covered when asked again")
	}
	h.dropEntryAsk(w, bottom)
	if h.coveredBy(q, top, now) {
		t.Fatal("covered still after the walk's last ask was forgotten")
	}
	h.noteEntryAsk(w, bottom, now)
	if !h.coveredBy(q, top, now) {
		t.Fatal("not covered once the walk's last ask was sent again")
	}
	if h.coveredBy(q, top, now.Add(h.hedge())) {
		t.Fatal("covered past the hedge of the walk's last ask")
	}
}
