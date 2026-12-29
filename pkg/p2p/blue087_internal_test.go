package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C27 (1), (2), C27.1 (D338): an answer to this node's open ask never
// counts against the push bounds; a pushed join past its share takes its
// range's over-share slot if its peer is verified, and no other from that
// range may while it is held; another range's may; a join from a peer not
// verified never does. At the reserve the range holding the most disk
// goes first; since C27.2 (D339), the slowest join on disk.
func TestBlue087AnswersAreOutsideThePushBoundsAndOneJoinPerRangeIsOverShare(t *testing.T) {
	defer func(n int) { joinInMemory = n }(joinInMemory)
	joinInMemory = 40 // share: 80
	var h Host
	h.cfg.PartsPushed, h.cfg.PartsMemory = 300, 1<<20
	var rid hash.Hash
	rid[0] = 3
	p := &peer{asked: map[askKey]time.Time{{wire.AskPoolEntries, rid}: time.Now()}}
	if !p.partAnswers(wire.TypePoolEntry, rid) || p.partAnswers(wire.TypeCreditEntry, rid) || p.partAnswers(wire.TypePoolEntry, hash.Hash{}) {
		t.Fatal("a part answers only an open ask of its kind, by its request id")
	}
	ans := &partJoin{rng: "a", answer: true}
	if err := h.takeJoin(ans, 1000, false); err != nil || ans.big {
		t.Fatalf("an answer of 1000 bytes past PartsPushed 300: %v, over-share %v", err, ans.big)
	}
	unv := &partJoin{rng: "b"}
	if err := h.takeJoin(unv, 200, false); err != errPartsBound {
		t.Fatalf("an unverified join past its share: %v", err)
	}
	big := &partJoin{rng: "c", verified: true}
	if err := h.takeJoin(big, 200, false); err != nil || !big.big {
		t.Fatalf("a verified join past its share: %v, over-share %v", err, big.big)
	}
	if err := h.takeJoin(big, 1<<30, false); err != nil {
		t.Fatalf("the over-share join refused for its size: %v", err)
	}
	same := &partJoin{rng: "c", verified: true}
	if err := h.takeJoin(same, 200, false); err != errPartsBound {
		t.Fatalf("a second over-share join from the range holding its slot: %v", err)
	}
	other := &partJoin{rng: "d", verified: true}
	if err := h.takeJoin(other, 200, false); err != nil || !other.big {
		t.Fatalf("another range's over-share join: %v, over-share %v", err, other.big)
	}
	if h.joins.all != 0 {
		t.Fatalf("answers and over-share joins count %d against PartsPushed", h.joins.all)
	}
	now := time.Now()
	h.joins.mu.Lock()
	big.start, big.seen = now.Add(-time.Second), 1<<20 // fast, holding the most disk
	other.start, other.seen = now.Add(-time.Second), 200
	ans.start, ans.seen = now.Add(-time.Second), 200 // as slow, holding more disk
	h.joins.mu.Unlock()
	if v := h.slowest(now, nil, 0); v != ans {
		t.Fatal("the slowest join (ties to the most disk) is not the one let go first")
	}
	h.endJoin(big)
	if err := h.takeJoin(same, 200, false); err != nil || !same.big {
		t.Fatalf("the range's slot freed, its next over-share join: %v, over-share %v", err, same.big)
	}
}

// C27.2 (D344): the reserve compares joins on their recent rate. A liar
// that filled the disk in a burst and then trickles is, two windows on,
// slower than an honest join sent at speed; and the time a join spends
// waiting for room is this node's, never counted against it.
func TestTheReserveComparesRecentRates(t *testing.T) {
	defer func(d time.Duration) { rateWindow = d }(rateWindow)
	rateWindow = 100 * time.Millisecond
	var h Host
	h.cfg.PartsPushed, h.cfg.PartsMemory = 1<<20, 1<<20
	liar := &partJoin{rng: "a", answer: true, start: time.Now()}
	if err := h.takeJoin(liar, 3650, false); err != nil {
		t.Fatal(err)
	}
	for range 5 { // trickles 50 bytes every 50 ms, past two windows
		time.Sleep(50 * time.Millisecond)
		if err := h.takeJoin(liar, 50, false); err != nil {
			t.Fatal(err)
		}
	}
	honest := &partJoin{rng: "b", answer: true, start: time.Now().Add(-20 * time.Millisecond)}
	if err := h.takeJoin(honest, 80, false); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	h.joins.mu.Lock()
	lr, hr := joinRate(liar, now), joinRate(honest, now)
	whole := float64(liar.seen) / now.Sub(liar.start).Seconds()
	h.joins.mu.Unlock()
	if lr >= hr || lr >= whole/2 {
		t.Fatalf("liar's recent rate %.0f B/s (whole %.0f), honest %.0f B/s", lr, whole, hr)
	}
	if v := h.slowest(now, honest, 0); v != liar {
		t.Fatal("the honest join was judged slower than the trickling liar")
	}
	// Waiting a second for room the liar is slow to free, the honest join
	// is still not the slowest.
	later := now.Add(time.Second)
	if v := h.slowest(later, honest, time.Second); v != liar {
		t.Fatal("the time the honest join waited for room was counted against it")
	}
	if v := h.slowest(later, honest, 0); v != honest {
		t.Fatal("the test does not show the wait: without it the honest join is slower")
	}
}
