package rpc_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// CU-18: an offer's level name is the name poon bounty post -level takes
// for that level, for every level; a pool-wide offer is "pool-wide", and
// a kind or level this release does not know has no name.
func TestCU18OfferLevelNamesMatchThePostNames(t *testing.T) {
	for _, name := range []string{"batch", "pool-entry", "credit-entry", "transaction"} {
		v, err := rpc.BountyLevel(name)
		if err != nil {
			t.Fatal(err)
		}
		o := bounty.Offer{Kind: bounty.KindLeveled, Level: uint8(v)}
		if got := bounty.LevelName(o); got != name {
			t.Errorf("level %d (%s): named %q", v, name, got)
		}
		if n := o.Named(); n.LevelName != name || o.LevelName != "" {
			t.Errorf("Named: %q, original %q", n.LevelName, o.LevelName)
		}
	}
	// Kind 1, the pool-wide offer, is an unknown kind since CO-05b (D615):
	// it has no name, as kind 9 has none.
	for _, o := range []bounty.Offer{{Kind: bounty.KindLeveled, Level: 4}, {Kind: 1}, {Kind: 9}} {
		if got := bounty.LevelName(o); got != "" {
			t.Errorf("%+v named %q", o, got)
		}
	}
	// The offer's bytes do not hold the name.
	o := bounty.Offer{Kind: bounty.KindLeveled, Level: 2, Strength: 8, Amount: 1, Count: 1}
	if string(o.Encode()) != string(o.Named().Encode()) {
		t.Error("the name changed the offer's bytes")
	}
}
