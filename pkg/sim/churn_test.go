package sim_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/sim"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// D223, on the credit path (CO-10, D623): nodes leave, rejoin and restart
// with no data while the network pays and builds; every node ends on the
// same tip and weight of every pool, supply is conserved on every credit
// chain, payments were included, and a run is repeatable.
func TestChurn(t *testing.T) {
	c := sim.ChurnConfig{Net: sim.DefaultNet(), PayEvery: 300, Duration: 40 * sim.Second, Every: 3 * sim.Second, Down: 4 * sim.Second, Restart: 0.5}
	c.Net.Nodes = 10
	for seed := int64(1); seed <= 3; seed++ {
		r, err := sim.Churn(seed, c, testutil.ExampleSeries())
		if err != nil {
			t.Fatal(err)
		}
		if !r.Agree || !r.Conserve || r.Leaves == 0 || r.Restarts == 0 || r.Rejoins == 0 || r.Vacuous {
			t.Fatalf("seed %d: %+v", seed, r)
		}
		again, _ := sim.Churn(seed, c, testutil.ExampleSeries())
		if again != r {
			t.Fatalf("seed %d not repeatable: %+v vs %+v", seed, again, r)
		}
	}
}

// D223: Net.Credits limits a run to the first pools of a large series: the
// quick testnet series (1,024 pools) runs on 2 of them.
func TestFewPoolsOfALargeSeries(t *testing.T) {
	p := series.QuickTestnet()
	p.MinEntryStrength, p.MinLayerStrength = 0, 0 // a test copy, so the run is fast
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	n := sim.DefaultNet()
	n.Nodes, n.Credits = 6, 2*p.PoolSize
	r, err := sim.Load(1, n, s, 300, 10*sim.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Agree || !r.Conserve || r.Vacuous || r.Claims < int(n.Credits) || r.Sent == 0 {
		t.Fatalf("%+v", r)
	}
	sm, _ := sim.New(sim.Config{Nodes: 1, Series: s, Credits: 33})
	if sm.Pools() != 2 || sm.Credits() != 64 {
		t.Fatalf("33 credits: %d pools, %d credits", sm.Pools(), sm.Credits())
	}
}
