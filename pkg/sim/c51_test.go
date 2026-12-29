package sim_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/sim"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// C51 (Black R93 D; CO-10, D623): the P0 scenario on the credit path, in
// place of the older model's TestPartitionScenario and
// TestLongPartitionLargerNetwork (D79). Two sides of a network grow
// separately, rejoin, and every node ends on the heavier side, at the
// default settings and at the tightest a node can run with (every
// bounded setting at its floor), on the default network and on a larger
// one split for longer. At the default settings no uncontested payment is
// lost either. At the tightest the set per credit holds 16 pending
// transactions in all (max_pending's floor), so payments past that wait
// for their payer and some are still out when the run ends: a node's
// capacity, not a verdict, so only the heavier side is checked there.
func TestC51PartitionEndsOnTheHeavierSide(t *testing.T) {
	tight := nodepolicy.Tightest().EngineConfig(seriesver.Config{})
	larger := sim.DefaultNet()
	larger.Nodes, larger.Builders = 24, 6
	for _, c := range []struct {
		name  string
		net   sim.Net
		split sim.Time
		seeds int64
		tight bool
	}{
		{"default", sim.DefaultNet(), 30 * sim.Second, 3, false},
		{"tightest", withEngine(sim.DefaultNet(), &tight), 30 * sim.Second, 3, true},
		{"larger", larger, 60 * sim.Second, 1, false},
		{"larger tightest", withEngine(larger, &tight), 60 * sim.Second, 1, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel() // each run is its own network (CU-13, D593)
			for seed := int64(0); seed < c.seeds; seed++ {
				r, err := sim.Partition(seed, c.net, testutil.ExampleSeries(), c.split)
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("seed %d: %+v", seed, r)
				if !r.SidesDiffered || !r.Agree || !r.Conserve || r.HeavierSide < 0 || r.Winner != r.HeavierSide {
					t.Fatalf("seed %d: not every node on the heavier side: %+v", seed, r)
				}
				if !c.tight && r.Lost != 0 {
					t.Fatalf("seed %d: payments lost at the default settings: %+v", seed, r)
				}
			}
		})
	}
}

func withEngine(n sim.Net, e *engine.Config) sim.Net {
	n.Engine = e
	return n
}
