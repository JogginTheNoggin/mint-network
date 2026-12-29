package p2p

import (
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// CU-11 (Black's C48, terms 1 and 2): the D515 gates go only while the
// floor still refuses a hello without the gated features and our own
// hello lists every floor feature. So wire.Floors changes only by a
// recorded wire decision (layers-by-arrival left it in W-74, D604), and
// Host.features(), our hello's list, holds every Floors feature at its
// version under every setting that changes it: the bounty market on and
// off, p2p.no_entry_weights on and off. If a setting ever drops a floor
// feature, the removed gates would be a wire change (White).
func TestCU11OwnHelloListsEveryFloorUnderEverySetting(t *testing.T) {
	want := []wire.Feature{
		{Name: wire.FeatureCreditItems, Ver: wire.CreditItemsFloor},
		{Name: wire.FeatureDiscovery5, Ver: 1},
		{Name: wire.FeatureScopeLists, Ver: 1},
		{Name: wire.FeatureScope5, Ver: 1},
	}
	if !slices.Equal(wire.Floors, want) {
		t.Fatalf("wire.Floors changed: %v", wire.Floors)
	}
	for _, withBounty := range []bool{false, true} {
		for _, noWeights := range []bool{false, true} {
			h := &Host{cfg: Config{NoEntryWeights: noWeights}}
			if withBounty {
				h.cfg.Bounty = &bounty.Book{}
			}
			fs := h.features()
			for _, f := range wire.Floors {
				if !wire.Has(fs, f.Name, f.Ver) {
					t.Errorf("bounty %v, no_entry_weights %v: our hello lacks %s %d: %v", withBounty, noWeights, f.Name, f.Ver, fs)
				}
			}
			if f, below := wire.BelowFloor(fs); below {
				t.Errorf("bounty %v, no_entry_weights %v: our hello is below %s %d", withBounty, noWeights, f.Name, f.Ver)
			}
			// The settings still do what they did: bounty adds its
			// feature, no_entry_weights drops only entry-weights.
			if wire.Has(fs, wire.FeatureBounty, 1) != withBounty || wire.Has(fs, wire.FeatureEntryWeights, wire.CreditStatVersion) == noWeights {
				t.Errorf("bounty %v, no_entry_weights %v: features %v", withBounty, noWeights, fs)
			}
		}
	}
}
