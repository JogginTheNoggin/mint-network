package p2p

import (
	"net"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// rangeConn is a connection that reports only its remote address.
type rangeConn struct {
	net.Conn
	addr net.Addr
}

func (c rangeConn) RemoteAddr() net.Addr { return c.addr }

func ccPeer(h *Host, id, ip string) *peer {
	return &peer{h: h, id: id, c: rangeConn{addr: &net.TCPAddr{IP: net.ParseIP(ip), Port: 7733}}}
}

// C30 (RED-201, D343): one peer stating heavier on every pool keeps at
// most its range's share of the chase table, so an honest heavier peer's
// chase is still kept; with the table full of other ranges, a new range's
// chase takes the place of one of the range holding the most; and the
// chases due are taken a peer at a time, so the honest chase gets a slot
// in the first round it is due.
func TestBlue089ChasesAreSharedByRangeAndDueInTurn(t *testing.T) {
	h := &Host{}
	h.cfg.CheckEvery = time.Second
	liar, honest := ccPeer(h, "liar", "203.0.113.5"), ccPeer(h, "honest", "198.51.100.7")
	id := hash.Hash{1}
	own, big := weight.OfStrength(10), weight.OfStrength(200)
	for i := 0; i < ccMax; i++ {
		h.ccStated(liar, id, hash.Hash{2, byte(i), byte(i >> 8)}, big, own)
	}
	if n := h.cc.per[remoteRange(liar)]; n != ccMax/ccRangeShare {
		t.Fatalf("the liar's range keeps %d chases, want its share %d", n, ccMax/ccRangeShare)
	}
	hp := hash.Hash{3}
	h.ccStated(honest, id, hp, weight.OfStrength(20), own)
	if _, ok := h.cc.m[ccKey{"honest", id, hp}]; !ok {
		t.Fatal("the honest peer's chase was not kept")
	}
	// Every chase due now: the honest one is among the first round's.
	now := time.Now().Add(2 * time.Second)
	ds := h.ccDue([]*peer{liar, honest}, now)
	if len(ds) != ccPerRound {
		t.Fatalf("%d due, want %d", len(ds), ccPerRound)
	}
	got := false
	for _, d := range ds {
		got = got || d.p == honest
	}
	if !got {
		t.Fatal("the honest chase got no due slot in the round")
	}
	// The table full of other ranges: a new range's chase is kept in
	// place of one of the range holding the most.
	h2 := &Host{}
	h2.cfg.CheckEvery = time.Second
	for r := 0; r < ccRangeShare; r++ {
		p := ccPeer(h2, string(rune('a'+r)), net.IPv4(100, byte(r+1), 0, 1).String())
		n := ccMax / ccRangeShare
		if r == 0 {
			n-- // range a one short, range b..: full shares
		}
		for i := 0; i < n; i++ {
			h2.ccStated(p, id, hash.Hash{4, byte(r), byte(i), byte(i >> 8)}, big, own)
		}
	}
	a := ccPeer(h2, "a", net.IPv4(100, 1, 0, 1).String())
	h2.ccStated(a, id, hash.Hash{5}, big, own) // fills the table
	if len(h2.cc.m) != ccMax {
		t.Fatalf("%d chases, want the table full at %d", len(h2.cc.m), ccMax)
	}
	late := ccPeer(h2, "late", "192.0.2.9")
	h2.ccStated(late, id, hash.Hash{6}, big, own)
	if _, ok := h2.cc.m[ccKey{"late", id, hash.Hash{6}}]; !ok {
		t.Fatal("a new range's chase was not kept with the table full of others")
	}
	if len(h2.cc.m) != ccMax {
		t.Fatalf("%d chases, want %d", len(h2.cc.m), ccMax)
	}
	// It keeps taking places while another range holds more than it
	// would, and the counts stay those of the chases kept.
	for i := 0; i < 3; i++ {
		h2.ccStated(late, id, hash.Hash{7, byte(i)}, big, own)
	}
	if n := h2.cc.per[remoteRange(late)]; n != 4 {
		t.Fatalf("the late range keeps %d chases, want 4", n)
	}
	total := 0
	for _, n := range h2.cc.per {
		total += n
	}
	if total != len(h2.cc.m) {
		t.Fatalf("range counts sum to %d, want %d", total, len(h2.cc.m))
	}
}
