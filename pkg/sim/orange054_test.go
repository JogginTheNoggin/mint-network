package sim_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/sim"
)

// A node that rejoins does not bring back its link to a neighbour that is
// still down (ORANGE-054 finding 9, D225).
func TestRejoinLeavesDownNeighboursCut(t *testing.T) {
	sm := newSim(t, 1, 3)
	sm.Link(0, 1)
	sm.Isolate(0)
	sm.Isolate(1)
	sm.Rejoin(0)
	if sm.Linked(0, 1) {
		t.Fatal("rejoin brought back a link to a node that is still down")
	}
	if !sm.Down(1) || sm.Down(0) {
		t.Fatalf("down: 0=%v 1=%v", sm.Down(0), sm.Down(1))
	}
	if err := sm.Restart(2); err != nil {
		t.Fatal(err)
	}
	if sm.Linked(1, 2) {
		t.Fatal("restart brought back a link to a node that is still down")
	}
	sm.Rejoin(1)
	if !sm.Linked(0, 1) {
		t.Fatal("link not restored once both ends are back")
	}
}

// Claims are counted apart from payments (ORANGE-054 finding 7, D225).
func TestClaimsCountedApart(t *testing.T) {
	t.Parallel() // its own network and series; the longest sim tests (CU-13, D593)
	n := sim.DefaultNet()
	n.Nodes = 4
	r, err := sim.Load(2, n, floorSeries(t), 1000, 5*sim.Second)
	if err != nil {
		t.Fatal(err)
	}
	if r.Claims == 0 || r.Sent == 0 || r.Included > r.Sent {
		t.Fatalf("%+v", r)
	}
}

// On a series with a floor the partition still includes every payment
// of the losing side, and the winner is the side heavier after the heal
// (ORANGE-054 findings 5 and 6, D225; on the credit path, C51, D623).
func TestPartitionOnAFloorSeries(t *testing.T) {
	t.Parallel() // its own network and series; the longest sim tests (CU-13, D593)
	n := sim.DefaultNet()
	n.Nodes = 6
	r, err := sim.Partition(3, n, floorSeries(t), 10*sim.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%+v", r)
	if !r.Agree || r.Lost != 0 || r.Winner < 0 || r.Winner != r.HeavierSide {
		t.Fatalf("partition: %+v", r)
	}
}

// floorSeries is a small test-marked series with low floors.
func floorSeries(t *testing.T) *series.Series {
	t.Helper()
	p := series.QuickTestnet()
	p.MinEntryStrength, p.MinLayerStrength = 1, 3
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
