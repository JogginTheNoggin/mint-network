package sim_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/sim"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

func newSim(t *testing.T, seed int64, nodes int) *sim.Sim {
	t.Helper()
	s, err := sim.New(sim.Config{Seed: seed, Nodes: nodes, Degree: 2, MinLatency: 20, MaxLatency: 200, Series: testutil.ExampleSeries()})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestConfigErrors(t *testing.T) {
	if _, err := sim.New(sim.Config{}); err == nil {
		t.Fatal("no nodes accepted")
	}
	if _, err := sim.New(sim.Config{Nodes: 2, Series: testutil.ExampleSeries(), MinLatency: 10, MaxLatency: 5}); err == nil {
		t.Fatal("inverted latency accepted")
	}
}
