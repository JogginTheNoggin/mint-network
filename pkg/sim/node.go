package sim

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
)

type timeT = time.Time

// epoch is virtual time zero.
var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func durationOf(t Time) time.Duration { return time.Duration(t) * time.Millisecond }

// Node is one simulated full node.
type Node struct {
	ID  int
	Eng *engine.Engine

	sim   *Sim
	nbrs  []int
	nonce uint64
	// cr is the credit path's state (credit.go), made on first use.
	cr *creditNode
}

// forward sends m to every neighbour but skip, when ok.
func (n *Node) forward(skip int, m msg, ok bool) {
	if !ok {
		return
	}
	for _, b := range n.nbrs {
		if b != skip {
			n.sim.send(n.ID, b, m)
		}
	}
}

// receive handles one message from a neighbour.
func (n *Node) receive(from int, m msg) { n.receiveCredit(from, m) }
