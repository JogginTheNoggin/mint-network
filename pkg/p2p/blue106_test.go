package p2p_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-228 (BLUE-106, D608): a kind 1 bounty offer, a pool-wide layer on
// an entry, does not travel. Since CO-05b (D615) kind 1 is an unknown
// kind: a node keeps none from a peer (types 70 and 72) and posts none of
// its own, so it lists none (type 72); a take (type 73) or claim (type
// 75) naming one is answered as one on an offer it does not have, taking
// no layer and counting no offence: the peer stays and a leveled offer to
// it is still listed, taken and claimed.
func TestBlue106PoolWideOffersDoNotTravel(t *testing.T) {
	book, err := bounty.Open(bounty.Config{Post: true, Take: true, MaxAmount: 1000, Budget: 1000}, "")
	if err != nil {
		t.Fatal(err)
	}
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) { c.Bounty = book })
	feats := []wire.Feature{{Name: wire.FeatureBounty, Ver: 1}, {Name: wire.FeatureCreditItems, Ver: 6}}
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats)
	verified(t, f.a, r)
	f.pushHeld(t, r)
	strength := uint8(max(f.full.MinLayerStrength(), 1))
	send := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty}, Body: body})
	}

	// A peer's kind 1 offer, alone (type 70) and in a list with a
	// leveled one (type 72): only the leveled one is kept.
	peerWide := bounty.Offer{Kind: 1, Series: f.id, Entry: hash.Hash{3}, Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600, Salt: 3}
	peerWide2 := peerWide
	peerWide2.Salt = 5
	peerLev := bounty.Offer{Kind: bounty.KindLeveled, Series: f.id, Entry: hash.Hash{4}, Level: uint8(layer.LevelCreditEntry), PoolID: f.pid, Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600, Salt: 7}
	send(wire.TypeBountyOffer, peerWide.Encode())
	send(wire.TypeBountyList, bounty.EncodeList([]bounty.Offer{peerWide2, peerLev}))
	eventually(t, "the peer's leveled offer to be kept", func() bool { _, ok := book.HeldOffer(peerLev.ID()); return ok })
	for _, o := range []bounty.Offer{peerWide, peerWide2} {
		if _, ok := book.HeldOffer(o.ID()); ok {
			t.Fatalf("a peer's pool-wide offer (salt %d) was kept", o.Salt)
		}
	}

	// This node posts no kind 1 offer; a leveled one is posted.
	wideOffer := bounty.Offer{Kind: 1, Series: f.id, Entry: hash.Hash{5}, Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600, Salt: 9}
	if _, err := book.Post(wideOffer); err == nil {
		t.Fatal("a kind 1 offer was posted")
	}
	wide := bounty.Mine{ID: wideOffer.ID()}
	lev, _, err := f.a.h.PostBounty(bounty.Offer{Kind: bounty.KindLeveled, Series: f.id, Entry: f.ceHash, Level: uint8(layer.LevelCreditEntry),
		PoolID: f.pid, Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600, Salt: 1})
	if err != nil {
		t.Fatal(err)
	}
	send(wire.TypeBountyListReq, bounty.ListReq{Series: f.id}.Encode())
	os, err := bounty.DecodeList(readBounty(t, r, wire.TypeBountyList).Body)
	if err != nil || len(os) != 1 || os[0].ID() != lev.Offer.ID() {
		t.Fatalf("listed %+v %v, want only the leveled offer", os, err)
	}

	// A take and a claim on the kind 1 offer: no lease, no claim, no layer.
	payTo := hash.Hash{7}
	send(wire.TypeBountyTake, bounty.Take{Offer: wide.ID, Rate: 1 << 20, PayTo: payTo, MaxStrength: 255}.Encode())
	if g, err := bounty.DecodeGrant(readBounty(t, r, wire.TypeBountyGrant).Body); err != nil || g.Seconds != 0 || g.Offer != wide.ID {
		t.Fatalf("a lease on a pool-wide offer: %+v %v", g, err)
	}
	send(wire.TypeBountyClaim, bounty.Claim{Offer: wide.ID, Nonce: 1, PayTo: payTo}.Encode())
	if a, err := bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body); err != nil || a.Outcome != bounty.Closed {
		t.Fatalf("a claim on a pool-wide offer: %+v %v", a, err)
	}
	for _, m := range book.Mine() {
		if m.ID == wide.ID && (len(m.Claims) != 0 || len(m.Leases) != 0) {
			t.Fatalf("the pool-wide offer took a lease or claim: %+v", m)
		}
	}

	// The peer is still connected, and the leveled offer still works.
	send(wire.TypeBountyTake, bounty.Take{Offer: lev.Offer.ID(), Rate: 1 << 20, PayTo: payTo, MaxStrength: 255}.Encode())
	if g, err := bounty.DecodeGrant(readBounty(t, r, wire.TypeBountyGrant).Body); err != nil || g.Seconds == 0 {
		t.Fatalf("no lease on the leveled offer: %+v %v", g, err)
	}
	l, ok := layer.GrindLeveled(f.full.Hash(), layer.LevelCreditEntry, f.ceHash, 0, int(strength), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	send(wire.TypeBountyClaim, bounty.Claim{Offer: lev.Offer.ID(), Nonce: l.Nonce, PayTo: payTo}.Encode())
	if a, err := bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body); err != nil || a.Outcome != bounty.Accepted {
		t.Fatalf("claim on the leveled offer: %+v %v", a, err)
	}
	eventually(t, "the leveled layer to be counted", func() bool {
		ns := counted(f.a, f.id, f.pid, layer.LevelCreditEntry, f.ceHash)
		return len(ns) == 1 && ns[0] == l.Nonce
	})
}
