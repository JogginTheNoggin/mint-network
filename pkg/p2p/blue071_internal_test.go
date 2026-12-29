package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// RED-179 (D285): a rival taken as an answer is passed on at the first
// push by another peer within 4×askTTL, once; not at its own sender's,
// not after the window, and the set stays within withheldMax.
func TestBlue071WithheldRivals(t *testing.T) {
	var w withheldSet
	now := time.Now()
	w.add(hash.Hash{1}, "r", now)
	if w.pushed(hash.Hash{1}, "r", now) {
		t.Fatal("the peer that sent it as an answer had it passed on")
	}
	if !w.pushed(hash.Hash{1}, "honest", now) {
		t.Fatal("another peer's push was not passed on")
	}
	if w.pushed(hash.Hash{1}, "third", now) {
		t.Fatal("passed on twice")
	}
	w.add(hash.Hash{2}, "r", now)
	if w.pushed(hash.Hash{2}, "honest", now.Add(4*askTTL)) {
		t.Fatal("passed on after 4×askTTL")
	}
	for i := 0; i < withheldMax+10; i++ {
		w.add(hash.Hash{3, byte(i), byte(i >> 8)}, "r", now)
	}
	if len(w.m) != withheldMax {
		t.Fatalf("%d rivals remembered, at most %d", len(w.m), withheldMax)
	}
	w.add(hash.Hash{4}, "r", now.Add(4*askTTL))
	if len(w.m) != 1 {
		t.Fatalf("a full set did not drop what expired: %d", len(w.m))
	}
	w.expire(now.Add(8 * askTTL))
	if len(w.m) != 0 {
		t.Fatalf("expire left %d", len(w.m))
	}
}
