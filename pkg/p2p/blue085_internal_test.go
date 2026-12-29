package p2p

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// RED-195 (D334), keyed as RED-196 (D336) has it: one address range holds
// at most retakeProbePeer versions on probation whatever node ids its
// peers give, a slot freed is its own again, and a range held back from
// a version cannot put it on probation until its wait has passed, while
// another range can (C25).
func TestBlue085WhatOneStaterHoldsOnProbationIsBounded(t *testing.T) {
	var h Host
	var sid hash.Hash
	sid[0] = 9
	rp := &h.retakes
	// No weighing timer in this test: the series counts as armed (set
	// with the map, which probeRetake makes only when there is none).
	rp.m = map[hash.Hash]*probe{}
	rp.armed = map[hash.Hash]bool{sid: true}
	bid := func(i int) hash.Hash {
		var b hash.Hash
		b[0] = 1
		binary.BigEndian.PutUint32(b[1:], uint32(i))
		return b
	}
	r := series.Release{Batch: series.Batch{Series: sid}}
	const rngA, rngB = "10.1", "10.2"
	now := time.Now()
	for i := 0; i < retakeProbePeer; i++ {
		// A new node id each time, from one range (RED-196).
		p := &peer{id: string(rune('a'+i%26)) + string(rune(i))}
		if !rp.room(bid(i), rngA, now) {
			t.Fatalf("no room for range A's version %d of %d", i, retakeProbePeer)
		}
		h.probeRetake(bid(i), r, p, rngA, now)
	}
	next := bid(retakeProbePeer)
	if rp.room(next, rngA, now) {
		t.Fatal("new node ids from one range hold more than its share")
	}
	if !rp.room(next, rngB, now) {
		t.Fatal("range A's share took range B's room")
	}
	rp.mu.Lock()
	rp.drop(bid(0))
	rp.mu.Unlock()
	if !rp.room(next, rngA, now) {
		t.Fatal("a freed slot is not range A's again")
	}

	// Held back: no stated weight from range A, under any node id, takes
	// next again until its wait is over, and the wait left is reported,
	// so the peer is asked again then (C24); range B is not held back
	// (C25).
	rp.mu.Lock()
	rp.holdBack(next, rngA, now, time.Minute)
	rp.mu.Unlock()
	if ok, held, left := rp.roomOr(next, rngA, now.Add(20*time.Second)); ok || !held || left != 40*time.Second {
		t.Fatalf("held-back range: ok %v held %v left %v", ok, held, left)
	}
	if ok, held, _ := rp.roomOr(next, rngB, now.Add(20*time.Second)); !ok || held {
		t.Fatalf("another range held back: ok %v held %v", ok, held)
	}
	if !rp.room(next, rngA, now.Add(time.Minute)) {
		t.Fatal("the wait did not end")
	}
	if len(rp.until) != 0 {
		t.Fatalf("a passed wait is kept: %d", len(rp.until))
	}

	// The waits are bounded: past retakeProbeMax only passed ones make room.
	rp.mu.Lock()
	for i := 0; i < retakeProbeMax+10; i++ {
		rp.holdBack(bid(i), rngA, now, time.Minute)
	}
	n := len(rp.until)
	rp.holdBack(bid(1<<20), rngA, now.Add(2*time.Minute), time.Minute)
	m := len(rp.until)
	rp.mu.Unlock()
	if n != retakeProbeMax || m != 1 {
		t.Fatalf("waits held: %d, then %d after all passed", n, m)
	}
}

// C25.1 (D336): the other staters of a probation are noted one per
// address range and none in the stater's own, so ids from one range
// cannot fill them; every one that states it heavier, noted or not, is
// told to ask again once the probation is judged, at least askRetry on.
func TestBlue086OtherStatersAreOnePerRangeAndAllAskedAgain(t *testing.T) {
	var rp retakeProbe
	var bid hash.Hash
	bid[0] = 7
	now := time.Now()
	rp.m = map[hash.Hash]*probe{bid: {from: "l", rng: "10.0", due: now.Add(5 * time.Second)}}
	for i, c := range []struct{ id, rng string }{
		{"l2", "10.0"},                 // the stater's range
		{"x1", "10.1"}, {"x2", "10.1"}, // one range, two ids
		{"y", "10.2"}, {"z", "10.3"}, {"w", "10.4"}, {"v", "10.5"}, // the fifth range is past the bound
	} {
		if d := rp.other(bid, c.id, c.rng, now); d < 4*time.Second || d > 5*time.Second {
			t.Fatalf("staters %d (%s) told to ask again after %v, want the 5 s left", i, c.id, d)
		}
	}
	if got := rp.m[bid].others; len(got) != retakeOthersMax || got[0] != "x1" || got[1] != "y" {
		t.Fatalf("others noted %v, want one per range, none in the stater's", got)
	}
	rp.m[bid].due = now.Add(-time.Second)
	if d := rp.other(bid, "u", "10.6", now); d != askRetry {
		t.Fatalf("a probation past due tells its staters to ask again after %v, want askRetry", d)
	}
	if d := rp.other(hash.Zero, "u", "10.6", now); d != 0 {
		t.Fatalf("no probation, yet told to ask again after %v", d)
	}
}
