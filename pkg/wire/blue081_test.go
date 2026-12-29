package wire_test

import (
	"errors"
	"runtime"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// crafted lists n peers, each with a contact and 4,096 depth-0 scopes
// (one byte each), the shape of RED-191's reply.
func crafted(n int) []wire.PeerInfo {
	ss := make([]wire.Section, 4096)
	ss5 := make([]wire.Section5, 4096)
	ps := make([]wire.PeerInfo, n)
	for i := range ps {
		ps[i] = wire.PeerInfo{Contact: wire.Contact{Addr: "a:1"}, Policies: ss, Policies5: ss5}
	}
	return ps
}

// allocated returns the bytes f allocates.
func allocated(f func()) uint64 {
	var a, b runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&a)
	f()
	runtime.ReadMemStats(&b)
	return b.TotalAlloc - a.TotalAlloc
}

// RED-191 (D321): a discovery reply decodes within the asker's budget. A
// reply listing more peers than asked fails before any is decoded (none
// for the verify ask), and a peer whose scope list does not fit what is
// left of the scopes allowed is read past and left out, not refused, so
// one body of a few MiB no longer decodes to hundreds of MiB.
func TestBlue081ADiscoveryReplyDecodesWithinItsBudget(t *testing.T) {
	ps := crafted(500) // about 2 MiB
	for _, five := range []bool{false, true} {
		body := wire.FollowReply{Peers: ps}.EncodeFor(five)
		if len(body) < 2_000_000 {
			t.Fatalf("crafted body %d bytes", len(body))
		}
		var err error
		if a := allocated(func() { _, err = wire.DecodeFollowReplyIn(body, five, &wire.ReplyBudget{}) }); a > 1<<20 {
			t.Fatalf("five %v: a reply listing peers to an ask for none allocated %d bytes", five, a)
		}
		if !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("five %v: a reply listing peers to an ask for none: %v, want malformed", five, err)
		}
		if !five {
			continue // a peer list has only the five-field form (C48 term 4, D588)
		}
		if _, err := wire.DecodePeerListChunkIn(wire.PeerListChunk{Peers: ps[:65]}.Encode(), &wire.ReplyBudget{Peers: 64, Sections: 65536}); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("five %v: 65 peers to an ask for 64: %v, want malformed", five, err)
		}

		// 64 peers asked for, as askPeerList asks: the first that fit the
		// 65,536 scopes allowed are kept, the rest read past.
		bud := &wire.ReplyBudget{Peers: 64, Sections: 65536}
		var c wire.PeerListChunk
		body = wire.PeerListChunk{Peers: ps[:64]}.Encode()
		a := allocated(func() { c, err = wire.DecodePeerListChunkIn(body, bud) })
		want := 8
		if err != nil || len(c.Peers) != want || bud.Peers != 0 || bud.Sections != 0 {
			t.Fatalf("five %v: kept %d peers (%v), budget left %+v; want %d", five, len(c.Peers), err, bud, want)
		}
		if a > 16<<20 {
			t.Fatalf("five %v: 64 peers of 4,096 scopes allocated %d bytes", five, a)
		}
		t.Logf("five %v: 64 crafted peers decode to %d peers kept, %d bytes allocated", five, len(c.Peers), a)
	}

	// Within the budget, what is decoded is unchanged.
	honest := []wire.PeerInfo{{Contact: wire.Contact{Addr: "b:2"}, Policies: []wire.Section{{Depth: 1}}}}
	f, err := wire.DecodeFollowReplyIn(wire.FollowReply{Peers: honest}.Encode(), false, &wire.ReplyBudget{Peers: 64, Sections: 4096})
	if err != nil || len(f.Peers) != 1 || f.Peers[0].Contact.Addr != "b:2" || len(f.Peers[0].Policies) != 1 {
		t.Fatalf("an honest reply decoded to %+v, %v", f, err)
	}
}
