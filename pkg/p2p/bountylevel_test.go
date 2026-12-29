package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// readBounty reads what r is sent until a bounty message of type ty.
func readBounty(t *testing.T, r *rawPeer, ty wire.Type) wire.Message {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no %s: %v", ty, err)
		}
		if m.Type == ty {
			return m
		}
	}
}

// S6-14 (G14.8, D315; split by the owner, R39: paying for it is the
// payments step's): a bounty on a credit entry, a target with a level, is
// posted by a node holding the entry and reaches a grinder, which takes
// it (a lease is granted) and hands in a layer; the node accepts it and
// counts the layer on the credit entry. An offer on a target the node
// does not hold is refused at posting.
func TestBountyOnALeveledTargetIsPostedAndTaken(t *testing.T) {
	book, err := bounty.Open(bounty.Config{Post: true, MaxAmount: 1000, Budget: 1000}, "")
	if err != nil {
		t.Fatal(err)
	}
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) { c.Bounty = book })
	feats := []wire.Feature{{Name: wire.FeatureBounty, Ver: 1}, {Name: wire.FeatureCreditItems, Ver: 6}}
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats)
	verified(t, f.a, r)
	f.pushHeld(t, r)

	strength := uint8(max(f.full.MinLayerStrength(), 1))
	o := bounty.Offer{Kind: bounty.KindLeveled, Series: f.id, Entry: f.ceHash, Level: uint8(layer.LevelCreditEntry),
		PoolID: f.pid, Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600, Salt: 1}
	bad := o
	bad.Entry = hash.Hash{9}
	if _, _, err := f.a.h.PostBounty(bad); err == nil {
		t.Fatal("an offer on a target not held was posted")
	}
	mine, sent, err := f.a.h.PostBounty(o)
	if err != nil || sent != 1 {
		t.Fatalf("posted to %d: %v", sent, err)
	}
	got, err := bounty.DecodeOffer(readBounty(t, r, wire.TypeBountyOffer).Body)
	if err != nil || got.Kind != bounty.KindLeveled || got.Level != o.Level || got.PoolID != f.pid || got.ID() != mine.Offer.ID() {
		t.Fatalf("offer %+v %v", got, err)
	}

	payTo := hash.Hash{7}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyTake}, Body: bounty.Take{Offer: got.ID(), Rate: 1 << 20, PayTo: payTo, MaxStrength: 255}.Encode()})
	g, err := bounty.DecodeGrant(readBounty(t, r, wire.TypeBountyGrant).Body)
	if err != nil || g.Seconds == 0 {
		t.Fatalf("not leased: %+v %v", g, err)
	}

	l, ok := layer.GrindLeveled(f.full.Hash(), layer.LevelCreditEntry, f.ceHash, 0, int(strength), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyClaim}, Body: bounty.Claim{Offer: got.ID(), Nonce: l.Nonce, PayTo: payTo}.Encode()})
	a, err := bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body)
	if err != nil || a.Outcome != bounty.Accepted {
		t.Fatalf("claim: %+v %v", a, err)
	}
	eventually(t, "the layer to be counted", func() bool {
		ns := counted(f.a, f.id, f.pid, layer.LevelCreditEntry, f.ceHash)
		return len(ns) == 1 && ns[0] == l.Nonce
	})
}
