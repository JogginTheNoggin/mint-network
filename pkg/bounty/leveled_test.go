package bounty_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// D315: an offer of kind 2 carries its level and pool id after the salt
// and round-trips; a kind 1 offer's bytes are as before; a level past 3
// does not check.
func TestLeveledOfferForm(t *testing.T) {
	o := bounty.Offer{Kind: bounty.KindLeveled, Series: hash.Hash{1}, Entry: hash.Hash{2}, Level: 2, PoolID: hash.Hash{3},
		Strength: 8, Amount: 5, Count: 1, OpenSeconds: 60, Salt: 4}
	b := o.Encode()
	got, err := bounty.DecodeOffer(b)
	if err != nil || got.Level != 2 || got.PoolID != o.PoolID || got.ID() != o.ID() || got.Check() != nil {
		t.Fatalf("%+v %v", got, err)
	}
	old := o
	old.Kind = 1
	if old.Check() == nil {
		t.Fatal("kind 1 checks")
	}
	o.Level = 4
	if o.Check() == nil {
		t.Fatal("level 4 checks")
	}
}
