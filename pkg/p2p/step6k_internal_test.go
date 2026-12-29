package p2p

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Step 6k (D296): the entries kept for the chase are bounded in bytes, one
// peer keeping at most a quarter; a peer over its share pushes out its own
// oldest, and a full chase pushes out the oldest of the peer keeping the
// most. They are taken by turns, the oldest of each sender in the order
// they began keeping (RED-186, D298), and one kept twice is kept once.
func TestStep6kTheChaseKeepsEntriesWithinItsBounds(t *testing.T) {
	var c itemChase
	body := make([]byte, 1000-waitOverhead) // 1,000 bytes kept each
	msg := wire.Message{Body: body}
	limit := 8000 // 8 entries in all, 2 a peer
	x := func(i int) hash.Hash { return hash.Hash{byte(i), 0x6c} }
	if c.add(wire.Message{Body: make([]byte, 2001)}, x(99), "p", limit) {
		t.Fatal("an entry larger than a peer's share was kept")
	}
	for i := range 3 {
		c.add(msg, x(i), "p", limit)
	}
	if !c.add(msg, x(2), "p", limit) || c.len() != 2 {
		t.Fatalf("a peer keeps %d, want its share of 2, and one kept twice once", c.len())
	}
	for i, id := range []string{"q", "q", "r", "r", "s", "s"} {
		c.add(msg, x(10+i), id, limit)
	}
	if c.len() != 8 || c.bytes != limit {
		t.Fatalf("%d kept, %d bytes, want 8 and %d", c.len(), c.bytes, limit)
	}
	c.add(msg, x(20), "t", limit) // full: the oldest of the peer keeping the most ("p", by name on a tie) goes
	got := c.take(100)
	if len(got) != 8 || c.len() != 0 || c.bytes != 0 || len(c.byPeer) != 0 {
		t.Fatalf("took %d, %d left, %d bytes, %d peers", len(got), c.len(), c.bytes, len(c.byPeer))
	}
	var order string
	for _, it := range got {
		order += it.from
	}
	if order != "pqrstqrs" {
		t.Fatalf("taken from %s, want each sender in turn, pqrstqrs", order)
	}
	if n := 0; true {
		for _, it := range got {
			if it.from == "p" {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("p keeps %d after the chase filled, want 1", n)
		}
	}
	if chaseItemRate(0) != DefaultChaseItemRate || chaseItemRate(1<<30) != MaxChaseItemRate || chaseItemRate(5) != 5 {
		t.Fatal("the chase's pace is not held to its range")
	}
}
