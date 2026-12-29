package p2p

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-191 (D321): p2p.discovery_sections is held to its range, and a
// reply budget asks for no more peers than the request did.
func TestBlue081TheDiscoveryBudgetIsHeldToItsRange(t *testing.T) {
	if discoverySections(0) != DefaultDiscoverySections || discoverySections(1) != MinDiscoverySections ||
		discoverySections(1<<30) != MaxDiscoverySections || discoverySections(10000) != 10000 {
		t.Fatal("p2p.discovery_sections is not held to its range")
	}
	h := waitHost(Config{DiscoverySections: 9000})
	if b := h.replyBudget(0); b.Peers != 0 || b.Sections != 9000 {
		t.Fatalf("the verify ask's budget is %+v", b)
	}
	if b := h.replyBudget(ownPeerListLimit); b.Peers != ownPeerListLimit {
		t.Fatalf("a peer list ask's budget is %+v", b)
	}
}

// W-48 (D322): at the floor of p2p.discovery_sections, one listed peer's
// whole five-field list of 4,096 scopes is kept: each counts twice.
func TestTheDiscoveryFloorHoldsOneFiveFieldList(t *testing.T) {
	ss := make([]wire.Section, 4096)
	s5 := make([]wire.Section5, 4096)
	for i := range ss {
		ss[i] = wire.Section{Depth: 4, Serial: uint64(i)}
		s5[i] = ss[i].To5(ss[i].Pool)
	}
	rep := wire.FollowReply{Peers: []wire.PeerInfo{{Contact: wire.Contact{Addr: "127.0.0.1:7733"}, Policies: ss, Policies5: s5}}}
	got, err := wire.DecodeFollowReplyIn(rep.EncodeFor(true), true, &wire.ReplyBudget{Peers: 1, Sections: discoverySections(1)})
	if err != nil || len(got.Peers) != 1 || len(got.Peers[0].Policies5) != 4096 || len(got.Peers[0].Policies) != 4096 {
		t.Fatalf("at the floor, a listed peer's five-field list of 4,096 is not kept: %v", err)
	}
}
