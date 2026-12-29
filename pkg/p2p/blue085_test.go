package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// statedReply answers versions asks to r stating b heavy, and never a
// layers ask, until f holds or d passes. It reports whether f held, and
// how many asks it answered.
func statedReply(t *testing.T, r *rawPeer, sec wire.Section, b []byte, d time.Duration, f func() bool) (bool, int) {
	t.Helper()
	end := time.Now().Add(d)
	n := 0
	for !f() {
		if time.Now().After(end) {
			return false, n
		}
		m, _, err := r.readUntil(time.Now().Add(50 * time.Millisecond))
		if err == nil && m.Type == wire.TypeBatchAsk {
			n++
			rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
		}
	}
	return true, n
}

// RED-195 (D334): a stater that leaves its layers ask stale has the
// version dropped again and is held back from it, so its next push
// cannot take it back before the growing wait (C23: only delays).
func TestBlue085AStaterThatLeftItsLayersAskStaleIsHeldBack(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for a layers ask to go stale")
	}
	defer p2p.SetRetakeWait(2 * time.Second)()
	// The layers ask goes stale after 5 s, not askTTL's 30 s: a host
	// setting for tests only (CU-13, D592); the rule is the same.
	a, r, sec, id, bid, b, _ := droppedSetupWith(t, func(c *p2p.Config) { p2p.SetLayersAskTTL(c, 5*time.Second) })
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	if ok, _ := statedReply(t, r, sec, b, 20*time.Second, func() bool { return hd.Has(bid) }); !ok {
		t.Fatalf("a did not take B again\n%s", a.log)
	}
	if ok, _ := statedReply(t, r, sec, b, 90*time.Second, func() bool { return hd.Dropped(bid) }); !ok {
		t.Fatalf("a did not drop B again\n%s", a.log)
	}
	if !p2p.HeldBack(a.h, bid) {
		t.Fatalf("the silent stater is not held back from B\n%s", a.log)
	}
}
