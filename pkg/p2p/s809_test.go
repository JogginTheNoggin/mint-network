package p2p_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S8-09 (G20.2, D386, D387): an offer for a layer at each of the four
// levels (batch, pool entry, credit entry, transaction) is posted, taken
// by a grinder that states its maximum strength, claimed with a layer at
// that level on that target, counted there, and paid: the grinder is told
// with the payment's tids. This is the S6-14 bounty test's "paid" half.
func TestS809OfferAtEachLevelIsPostedTakenAndPaid(t *testing.T) {
	book, err := bounty.Open(bounty.Config{Post: true, MaxAmount: 1000, Budget: 1000}, "")
	if err != nil {
		t.Fatal(err)
	}
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) { c.Bounty = book })
	feats := []wire.Feature{{Name: wire.FeatureBounty, Ver: 1}, {Name: wire.FeatureCreditItems, Ver: 6}}
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats)
	verified(t, f.a, r)
	f.pushHeld(t, r)

	h := f.full.Hash()
	strength := uint8(max(f.full.MinLayerStrength(), 1))
	cases := []struct {
		level  layer.Level
		target hash.Hash
		pid    hash.Hash
	}{
		{layer.LevelBatch, f.newest.Batch.ID(h), hash.Hash{}},
		{layer.LevelPoolEntry, f.pe.Hash(h), f.pid},
		{layer.LevelCreditEntry, f.ceHash, f.pid},
		{layer.LevelTx, f.ce.TIDs(h)[0], f.pid},
	}
	for i, c := range cases {
		o := bounty.Offer{Kind: bounty.KindLeveled, Series: f.id, Entry: c.target, Level: uint8(c.level), PoolID: c.pid,
			Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600}
		mine, sent, err := f.a.h.PostBounty(o)
		if err != nil || sent != 1 {
			t.Fatalf("%s: posted to %d: %v", c.level, sent, err)
		}
		got, err := bounty.DecodeOffer(readBounty(t, r, wire.TypeBountyOffer).Body)
		if err != nil || got.Level != uint8(c.level) || got.Entry != c.target || got.ID() != mine.ID {
			t.Fatalf("%s: offer %+v %v", c.level, got, err)
		}
		payTo := hash.Hash{7, byte(i)}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyTake}, Body: bounty.Take{Offer: mine.ID, Rate: 1 << 20, PayTo: payTo, MaxStrength: strength}.Encode()})
		g, err := bounty.DecodeGrant(readBounty(t, r, wire.TypeBountyGrant).Body)
		if err != nil || g.Seconds == 0 {
			t.Fatalf("%s: not leased: %+v %v", c.level, g, err)
		}
		l, ok := layer.GrindLeveled(h, c.level, c.target, uint64(i)<<32, int(strength), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyClaim}, Body: bounty.Claim{Offer: mine.ID, Nonce: l.Nonce, PayTo: payTo}.Encode()})
		a, err := bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body)
		if err != nil || a.Outcome != bounty.Accepted {
			t.Fatalf("%s: claim: %+v %v", c.level, a, err)
		}
		eventually(t, c.level.String()+" layer to be counted", func() bool {
			for _, n := range counted(f.a, f.id, f.pid, c.level, c.target) {
				if n == l.Nonce {
					return true
				}
			}
			return false
		})
		tid := hash.Hash{0xaa, byte(i)}
		told, err := f.a.h.PaidBounty(mine.ID, l.Nonce, []hash.Hash{tid})
		if err != nil || !told {
			t.Fatalf("%s: paid: told %v, %v", c.level, told, err)
		}
		a, err = bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body)
		if err != nil || a.Outcome != bounty.Paid || a.Offer != mine.ID || len(a.TIDs) != 1 || a.TIDs[0] != tid {
			t.Fatalf("%s: paid ack %+v %v", c.level, a, err)
		}
	}
}

// RK13.5 (G20.2, G14.8, D387): an offer at one level and target cannot be
// replayed at another. Its level, target and pool id are in its bytes, so
// an offer changed to name another level or target is another offer,
// which the payer never posted: a take on it is refused and a claim on it
// is closed. A lease on one offer is no lease on the payer's offer at
// another level. And a layer of another level, or on another target, is
// not a layer the offer pays for, however strong it is there.
func TestS809OfferCannotBeReplayedAtAnotherLevelOrTarget(t *testing.T) {
	book, err := bounty.Open(bounty.Config{Post: true, MaxAmount: 1000, Budget: 1000}, "")
	if err != nil {
		t.Fatal(err)
	}
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) { c.Bounty = book })
	feats := []wire.Feature{{Name: wire.FeatureBounty, Ver: 1}, {Name: wire.FeatureCreditItems, Ver: 6}}
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats)
	verified(t, f.a, r)
	f.pushHeld(t, r)

	h := f.full.Hash()
	strength := uint8(max(f.full.MinLayerStrength(), 1))
	peHash := f.pe.Hash(h)
	o := bounty.Offer{Kind: bounty.KindLeveled, Series: f.id, Entry: f.ceHash, Level: uint8(layer.LevelCreditEntry), PoolID: f.pid,
		Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600}
	mine, _, err := f.a.h.PostBounty(o)
	if err != nil {
		t.Fatal(err)
	}
	readBounty(t, r, wire.TypeBountyOffer)
	other, _, err := f.a.h.PostBounty(bounty.Offer{Kind: bounty.KindLeveled, Series: f.id, Entry: peHash, Level: uint8(layer.LevelPoolEntry), PoolID: f.pid,
		Strength: strength, Amount: 10, Count: 1, OpenSeconds: 600})
	if err != nil {
		t.Fatal(err)
	}
	readBounty(t, r, wire.TypeBountyOffer)

	// The offer as posted, changed to another level, target or pool.
	for _, edit := range []func(*bounty.Offer){
		func(x *bounty.Offer) { x.Level = uint8(layer.LevelPoolEntry) },
		func(x *bounty.Offer) { x.Entry = peHash },
		func(x *bounty.Offer) { x.PoolID = hash.Hash{9} },
		func(x *bounty.Offer) { x.Kind = 1 }, // an unknown kind since CO-05b (D615)
	} {
		forged := mine.Offer
		forged.Raw = nil
		edit(&forged)
		fid := forged.ID()
		if fid == mine.ID {
			t.Fatalf("a changed offer %+v kept the offer's id", forged)
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyTake}, Body: bounty.Take{Offer: fid, Rate: 1 << 20, PayTo: hash.Hash{7}, MaxStrength: 255}.Encode()})
		if g, err := bounty.DecodeGrant(readBounty(t, r, wire.TypeBountyGrant).Body); err != nil || g.Seconds != 0 {
			t.Fatalf("a take on a changed offer was granted: %+v %v", g, err)
		}
		l, _ := layer.GrindLeveled(h, layer.Level(forged.Level), forged.Entry, 0, int(strength), 1<<26)
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyClaim}, Body: bounty.Claim{Offer: fid, Nonce: l.Nonce, PayTo: hash.Hash{7}}.Encode()})
		if a, err := bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body); err != nil || a.Outcome != bounty.Closed {
			t.Fatalf("a claim on a changed offer: %+v %v", a, err)
		}
	}

	// A lease on the credit entry's offer is no lease on the pool entry's.
	payTo := hash.Hash{7}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyTake}, Body: bounty.Take{Offer: mine.ID, Rate: 1 << 20, PayTo: payTo, MaxStrength: 255}.Encode()})
	if g, err := bounty.DecodeGrant(readBounty(t, r, wire.TypeBountyGrant).Body); err != nil || g.Seconds == 0 {
		t.Fatalf("not leased: %+v %v", g, err)
	}
	pl, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, peHash, 0, int(strength), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyClaim}, Body: bounty.Claim{Offer: other.ID, Nonce: pl.Nonce, PayTo: payTo}.Encode()})
	if a, err := bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body); err != nil || a.Outcome != bounty.NoLease {
		t.Fatalf("a claim on an offer not leased: %+v %v", a, err)
	}

	// A layer strong at another level, or on another target, but not at
	// the offer's level on its target, is not paid for. Each nonce is
	// one that is weak where the offer asks.
	weakHere := func(v layer.Level, target hash.Hash) uint64 {
		for start := uint64(0); ; {
			l, ok := layer.GrindLeveled(h, v, target, start, int(strength), 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			if (layer.Leveled{Level: layer.LevelCreditEntry, Target: f.ceHash, Nonce: l.Nonce}).Strength(h) < int(strength) {
				return l.Nonce
			}
			start = l.Nonce + 1
		}
	}
	// The other level last: a layer under the series' floor at the
	// offer's level is an offence, after which the payer may hang up.
	for _, n := range []uint64{weakHere(layer.LevelCreditEntry, peHash), weakHere(layer.LevelPoolEntry, f.ceHash)} {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBountyClaim}, Body: bounty.Claim{Offer: mine.ID, Nonce: n, PayTo: payTo}.Encode()})
		a, err := bounty.DecodeAck(readBounty(t, r, wire.TypeBountyAck).Body)
		if err != nil || a.Outcome != bounty.TooWeak {
			t.Fatalf("a layer replayed from another level or target: %+v %v", a, err)
		}
		if f.full.MinLayerStrength() > 0 {
			break
		}
	}
	if m, _ := book.Get(mine.ID); len(m.Claims) != 0 {
		t.Fatalf("a replayed layer was recorded as a claim: %+v", m.Claims)
	}
}
