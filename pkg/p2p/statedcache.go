package p2p

import (
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// ORANGE-084: each peer's write loop wrapped every credit and pool entry
// it wrote to a peer at entry-weights 2 with its stat (S6-10, D340),
// working the stat out each time: decode the entry, work out its hash,
// then its tids again for the tally. An entry passed on to n peers cost
// that n times, 232 µs each for a credit entry of 256 transactions. The
// stated form is now kept for statedFor after it is worked out, by the
// item's body, which every peer's copy of one message shares.
//
// RED-203 (D348): the forms kept are bounded in bytes as well as in
// number, an item above statedItemMax is never kept, and every insert
// first drops, oldest first and one look each, those past statedFor and
// those over the bounds; retryExtAsks sweeps the stale ones each second,
// so an idle node holds none for long.

const (
	// statedFor is how long a stated form is used again: a stat is the
	// sender's own figure, and one this old is as good as a fresh one to
	// the cheap checks and to ordering (B1.7).
	statedFor = 250 * time.Millisecond
	// statedMax bounds the stated forms kept.
	statedMax = 4096
	// statedBytes bounds the bytes they hold: each one's original body
	// and its stated form (RED-203).
	statedBytes = 16 << 20
	// statedItemMax: an item larger than this is never kept; its stat is
	// worked out for each peer, a small cost beside writing it (RED-203).
	statedItemMax = 64 << 10
)

// statedKey names one message's body: its type, where its bytes start
// and how many. The cache holds the body itself, so while an entry is
// kept no other body can start at that address.
type statedKey struct {
	t  wire.Type
	at *byte
	n  int
}

type statedEntry struct {
	m   wire.Message // the stated form; its Body holds the original
	ok  bool
	at  time.Time
	src []byte // the original body, kept so its address is not reused
}

// size is the bytes e holds.
func (e statedEntry) size() int { return len(e.src) + len(e.m.Body) }

// statedCache is the stated forms lately worked out, with their keys in
// the order they were kept (q), so the oldest goes first in O(1).
type statedCache struct {
	mu    sync.Mutex
	m     map[statedKey]statedEntry
	q     []statedQ
	bytes int
}

// statedQ is one key in the order kept, with when it was kept.
type statedQ struct {
	k  statedKey
	at time.Time
}

// statedItemOnce is statedItem, worked out once for a message written
// to several peers within statedFor.
func (h *Host) statedItemOnce(m wire.Message) (wire.Message, bool) {
	return h.statedOnce.get(m, time.Now(), h.statedItem)
}

// get returns work(m), from the cache when m's body was worked out less
// than statedFor before now.
func (c *statedCache) get(m wire.Message, now time.Time, work func(wire.Message) (wire.Message, bool)) (wire.Message, bool) {
	if len(m.Body) == 0 || len(m.Body) > statedItemMax {
		return work(m)
	}
	k := statedKey{m.Type, &m.Body[0], len(m.Body)}
	c.mu.Lock()
	if e, ok := c.m[k]; ok && now.Sub(e.at) < statedFor {
		c.mu.Unlock()
		if !e.ok {
			return wire.Message{}, false
		}
		out := m // this copy's header: its request id may differ
		out.Type, out.Body = e.m.Type, e.m.Body
		return out, true
	}
	c.mu.Unlock()
	sm, ok := work(m)
	e := statedEntry{m: sm, ok: ok, at: now, src: m.Body}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = make(map[statedKey]statedEntry)
	}
	if old, ok := c.m[k]; ok {
		c.bytes -= old.size()
		delete(c.m, k) // its key in q is left, and skipped
	}
	c.dropLocked(now, e.size())
	c.m[k] = e
	c.bytes += e.size()
	c.q = append(c.q, statedQ{k, now})
	return sm, ok
}

// sweep drops the stated forms past statedFor at now.
func (c *statedCache) sweep(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dropLocked(now, 0)
}

// dropLocked drops, from the oldest, the forms past statedFor and those
// that leave no room for one more of size n under statedMax and
// statedBytes, under c.mu. Keys whose form went or was kept again are
// skipped. Each key is looked at once, so an insert costs O(1) amortized.
func (c *statedCache) dropLocked(now time.Time, n int) {
	for len(c.q) > 0 {
		f := c.q[0]
		e, ok := c.m[f.k]
		if ok && !e.at.Equal(f.at) {
			ok = false // kept again since: that key is further back
		}
		if ok {
			full := n > 0 && (len(c.m) >= statedMax || c.bytes+n > statedBytes)
			if now.Sub(e.at) < statedFor && !full {
				break
			}
			delete(c.m, f.k)
			c.bytes -= e.size()
		}
		c.q[0] = statedQ{}
		c.q = c.q[1:]
	}
	if len(c.q) == 0 {
		c.q = nil // let the array go
	}
}
