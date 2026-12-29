package p2p

import (
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// BenchmarkOrange082ChaseAdd times keeping one more entry over its
// sender's roll budget when the chase is full (D296): peers senders, each
// over its share or the whole bound, so each add pushes one out.
func BenchmarkOrange082ChaseAdd(b *testing.B) {
	const limit = DefaultChaseItemBytes
	body := make([]byte, 400)
	for _, peers := range []int{1, 4, 64} {
		b.Run(fmt.Sprintf("peers=%d", peers), func(b *testing.B) {
			var c itemChase
			ids := make([]string, peers)
			for i := range ids {
				ids[i] = fmt.Sprint("p", i)
			}
			n := uint64(0)
			next := func() hash.Hash {
				n++
				var x hash.Hash
				binary.LittleEndian.PutUint64(x[:], n)
				return x
			}
			m := wire.Message{Body: body}
			for i := 0; c.bytes+len(body)+waitOverhead <= limit && i < 1<<20; i++ {
				c.add(m, next(), ids[i%peers], limit)
			}
			b.ResetTimer()
			for i := range b.N {
				c.add(m, next(), ids[i%peers], limit)
			}
			b.ReportMetric(float64(c.len()), "kept")
		})
	}
}

// refChase is the chase's list as step 6k first kept it (D296): one
// order, scanned and copied to push out an entry. ORANGE-082 must keep,
// push out and take exactly as it did, and since RED-186 (D298) take is
// by turns: the oldest of each sender, in the order they began keeping.
type refChase struct {
	items  map[hash.Hash]chaseItem
	order  []hash.Hash
	bytes  int
	byPeer map[string]int
	ring   []string
	next   int
}

func (c *refChase) add(m wire.Message, x hash.Hash, from string, limit int) bool {
	size := len(m.Body) + waitOverhead
	share := limit / 4
	if size > share {
		return false
	}
	if _, ok := c.items[x]; ok {
		return true
	}
	if c.items == nil {
		c.items, c.byPeer = map[hash.Hash]chaseItem{}, map[string]int{}
	}
	drop := func(id string) {
		for i, y := range c.order {
			if it := c.items[y]; it.from == id {
				c.order = append(c.order[:i], c.order[i+1:]...)
				c.remove(y, it)
				return
			}
		}
	}
	for c.byPeer[from]+size > share {
		drop(from)
	}
	for c.bytes+size > limit {
		most, n := "", 0
		for id, b := range c.byPeer {
			if b > n || b == n && id < most {
				most, n = id, b
			}
		}
		drop(most)
	}
	if c.byPeer[from] == 0 {
		c.ring = append(c.ring, from)
	}
	c.items[x] = chaseItem{m: m, from: from, size: size}
	c.order = append(c.order, x)
	c.bytes += size
	c.byPeer[from] += size
	return true
}

func (c *refChase) remove(x hash.Hash, it chaseItem) {
	delete(c.items, x)
	c.bytes -= it.size
	if c.byPeer[it.from] -= it.size; c.byPeer[it.from] <= 0 {
		delete(c.byPeer, it.from)
		for i, id := range c.ring {
			if id == it.from {
				c.ring = append(c.ring[:i], c.ring[i+1:]...)
				if i < c.next {
					c.next--
				}
				break
			}
		}
		if c.next >= len(c.ring) {
			c.next = 0
		}
	}
}

func (c *refChase) take(n int) []hash.Hash {
	var out []hash.Hash
	for len(c.ring) > 0 && len(out) < n {
		if c.next >= len(c.ring) {
			c.next = 0
		}
		id := c.ring[c.next]
		for i, x := range c.order {
			if c.items[x].from == id {
				c.order = append(c.order[:i], c.order[i+1:]...)
				c.remove(x, c.items[x])
				out = append(out, x)
				break
			}
		}
		if c.byPeer[id] > 0 {
			c.next++
		}
		if c.next >= len(c.ring) {
			c.next = 0
		}
	}
	return out
}

// ORANGE-082: on random keeps, repeats and takes from a few peers, the
// chase keeps, pushes out and takes exactly as step 6k's list did.
func TestOrange082TheChaseKeepsAsItDid(t *testing.T) {
	rnd := uint64(0x9e3779b97f4a7c15)
	r := func(n int) int {
		rnd ^= rnd << 13
		rnd ^= rnd >> 7
		rnd ^= rnd << 17
		return int(rnd % uint64(n))
	}
	for round := range 20 {
		var c itemChase
		var ref refChase
		limit := 4000 + r(20000)
		for step := range 5000 {
			if r(10) == 0 {
				n := 1 + r(8)
				got, want := c.take(n), ref.take(n)
				if len(got) != len(want) {
					t.Fatalf("round %d step %d: took %d, want %d", round, step, len(got), len(want))
				}
				for i := range got {
					if itemKey(got[i]) != want[i] {
						t.Fatalf("round %d step %d: took out of order", round, step)
					}
				}
				continue
			}
			var x hash.Hash
			binary.LittleEndian.PutUint64(x[:], uint64(r(400)))
			m := wire.Message{Body: make([]byte, r(800))}
			m.Header.RequestID = x
			id := fmt.Sprint("p", r(5))
			if c.add(m, x, id, limit) != ref.add(m, x, id, limit) {
				t.Fatalf("round %d step %d: kept differently", round, step)
			}
			if c.len() != len(ref.items) || c.bytes != ref.bytes || len(c.byPeer) != len(ref.byPeer) {
				t.Fatalf("round %d step %d: %d kept, %d bytes; want %d, %d", round, step, c.len(), c.bytes, len(ref.items), ref.bytes)
			}
		}
		refs := 0
		for _, q := range c.queues {
			refs += len(q)
		}
		if refs != c.len() || len(c.ring) != len(c.byPeer) {
			t.Fatalf("round %d: %d refs and %d senders in turn for %d entries of %d senders", round, refs, len(c.ring), c.len(), len(c.byPeer))
		}
	}
}

// itemKey is the hash the test keeps an entry under.
func itemKey(it chaseItem) hash.Hash { return it.m.Header.RequestID }
