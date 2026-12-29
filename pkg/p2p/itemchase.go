package p2p

import (
	"context"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Step 6k (D296, C6): the chase of a Deferred credit or pool entry.
//
// A credit or pool entry whose roll cost is over its sender's revert
// budget comes back Deferred: nothing is held, it is not invalid, and its
// own form and work have passed (creditchain, creditpool). Before this
// step the node dropped it, so a heavier rival far from the selected tip
// came in only as fast as its sender's budget allowed each entry, and one
// over the whole budget waited for an empty window each time.
//
// Now it is kept here and taken in again, uncharged (C6.2), at a pace
// the node sets (p2p.chase_items_per_second), through the work loop like
// any message from its sender, so it is checked in order with the rest.
// Taken, it is a push like any other: rewarded and passed on, or, if it
// answered an ask, not (FW 8). The bytes kept are bounded
// (p2p.chase_items_mib), and one peer keeps at most a quarter of them; one
// pushed out, or kept for a peer that has gone, is taken when sent again.
// Nothing here marks an entry, its hash or its branch as bad (C6.4).

// The bounds of the entries kept for the chase and of its pace.
const (
	DefaultChaseItemBytes = 16 << 20
	MaxChaseItemBytes     = 256 << 20
	DefaultChaseItemRate  = 1024
	MaxChaseItemRate      = 100000
	// chaseItemEvery is how often the chase takes kept entries in again,
	// each time a tenth of a second's worth.
	chaseItemEvery = 100 * time.Millisecond
)

// chaseItem is one entry kept for the chase.
type chaseItem struct {
	m    wire.Message
	from string // the sender's peer id
	size int
	seq  uint64 // when it was kept, to tell it from a later copy
}

// chaseRef names an entry kept, as kept at seq: one no longer kept, or
// kept again since, no longer matches and is passed over.
type chaseRef struct {
	x   hash.Hash
	seq uint64
}

// itemChase holds the entries kept for the chase. Each sender's are a
// queue, oldest first, and the senders take turns: the chase takes one
// from each sender keeping any, in the order they began keeping, so one
// sender keeping its share full has no more of the tries than one keeping
// a single entry (RED-186, D298). Keeping, pushing out and taking cost
// the same whether a few or many are kept (ORANGE-082).
type itemChase struct {
	mu     sync.Mutex
	items  map[hash.Hash]chaseItem
	byPeer map[string]int        // bytes kept per sender
	queues map[string][]chaseRef // each sender's, oldest first
	ring   []string              // the senders keeping any, in turn order
	next   int                   // the sender in ring whose turn is next
	bytes  int
	seq    uint64
	kept   uint64 // entries ever kept, for tests
	kick   chan struct{}
}

// kicked is the channel an entry newly kept is signalled on, so the
// chase takes it in at once while its pace allows (ORANGE-082).
func (c *itemChase) kicked() chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.kick == nil {
		c.kick = make(chan struct{}, 1)
	}
	return c.kick
}

// chaseItemRate is the chase's pace setting, held to its range.
func chaseItemRate(v int) int {
	if v <= 0 {
		return DefaultChaseItemRate
	}
	return min(v, MaxChaseItemRate)
}

// live reports whether r names an entry still kept as r was.
func (c *itemChase) live(r chaseRef) (chaseItem, bool) {
	it, ok := c.items[r.x]
	return it, ok && it.seq == r.seq
}

// add keeps m, entry x from peer from, within limit bytes in all and a
// quarter of it per peer, pushing out that peer's oldest first and then
// the oldest of the peer keeping the most. It reports whether m is kept.
// A sender keeping nothing before joins the turns last.
func (c *itemChase) add(m wire.Message, x hash.Hash, from string, limit int) bool {
	size := len(m.Body) + waitOverhead
	share := limit / 4
	if size > share {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.items[x]; ok {
		return true
	}
	if c.items == nil {
		c.items = make(map[hash.Hash]chaseItem)
		c.byPeer = make(map[string]int)
		c.queues = make(map[string][]chaseRef)
	}
	for c.byPeer[from]+size > share {
		c.dropOldestLocked(from)
	}
	for c.bytes+size > limit {
		most, n := "", 0
		for id, b := range c.byPeer {
			if b > n || b == n && id < most {
				most, n = id, b
			}
		}
		c.dropOldestLocked(most)
	}
	c.seq++
	r := chaseRef{x, c.seq}
	c.items[x] = chaseItem{m: m, from: from, size: size, seq: c.seq}
	if _, ok := c.queues[from]; !ok {
		c.ring = append(c.ring, from)
	}
	c.queues[from] = append(c.queues[from], r)
	c.bytes += size
	c.byPeer[from] += size
	c.kept++
	return true
}

// popLocked lets go of and returns the oldest entry kept from peer id.
func (c *itemChase) popLocked(id string) (chaseItem, bool) {
	q := c.queues[id]
	for len(q) > 0 {
		r := q[0]
		q[0] = chaseRef{}
		q = q[1:]
		if it, ok := c.live(r); ok {
			c.queues[id] = q
			c.removeLocked(r.x, it)
			return it, true
		}
	}
	c.queues[id] = q
	c.leaveLocked(id)
	return chaseItem{}, false
}

// dropOldestLocked pushes out the oldest entry kept from peer id.
func (c *itemChase) dropOldestLocked(id string) {
	c.popLocked(id)
}

func (c *itemChase) removeLocked(x hash.Hash, it chaseItem) {
	delete(c.items, x)
	c.bytes -= it.size
	if c.byPeer[it.from] -= it.size; c.byPeer[it.from] <= 0 {
		delete(c.byPeer, it.from)
		c.leaveLocked(it.from)
	}
}

// leaveLocked takes peer id, keeping nothing now, out of the turns.
func (c *itemChase) leaveLocked(id string) {
	delete(c.queues, id)
	for i, r := range c.ring {
		if r != id {
			continue
		}
		c.ring = append(c.ring[:i], c.ring[i+1:]...)
		if i < c.next {
			c.next--
		}
		break
	}
	if c.next >= len(c.ring) {
		c.next = 0
	}
}

// after gives the next turn to the sender after peer id: its roll held
// for a second of its own has just been taken (C19), and the hold that
// second makes next is the next sender's to win, not id's again
// (RED-186). A sender keeping nothing is not in the turns: nothing moves.
func (c *itemChase) after(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, r := range c.ring {
		if r == id {
			c.next = (i + 1) % len(c.ring)
			return
		}
	}
}

// chaseTried ends the try of re-take x from peer from, other than held
// again: a hold on x goes, and if x's was the held roll and was taken,
// the next turn is the next sender's, so a sender of costly rolls does
// not win each hold (RED-186, D298). It reports whether the hold went,
// for the chase to wake.
func chaseTried(s *chaseSteps, c *itemChase, x hash.Hash, from string) bool {
	released := s.release(x)
	if s.tookHeld() {
		c.after(from)
		released = true
	}
	return released
}

// take returns up to n entries kept and lets them go: the oldest of each
// sender in turn, going on from where the last take stopped (RED-186).
func (c *itemChase) take(n int) []chaseItem {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []chaseItem
	for len(out) < n && len(c.ring) > 0 {
		if c.next >= len(c.ring) {
			c.next = 0
		}
		id := c.ring[c.next]
		it, ok := c.popLocked(id)
		if !ok {
			continue // it kept nothing live: out of the turns
		}
		out = append(out, it)
		if _, still := c.queues[id]; still {
			c.next++ // its turn is over; otherwise it left the turns
		}
		if c.next >= len(c.ring) {
			c.next = 0 // round again from the first; one joining goes last
		}
	}
	return out
}

// len is the number of entries kept.
func (c *itemChase) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// keepForChase keeps a Deferred entry m from p, x its hash, for the
// chase.
func (h *Host) keepForChase(p *peer, m wire.Message, x hash.Hash, kick bool) {
	if h.cfg.ChaseItemBytes <= 0 || x == (hash.Hash{}) {
		return
	}
	if h.chaseItems.add(m, x, p.id, h.cfg.ChaseItemBytes) {
		h.log.Debug("entry over its sender's roll budget kept for the chase", "peer", p.short(), "type", m.Type.String())
		if kick {
			h.chaseItems.wake()
		}
	}
}

// wake signals the chase loop to look at once.
func (c *itemChase) wake() {
	select {
	case c.kicked() <- struct{}{}:
	default:
	}
}

// chaseItemsLoop takes the entries kept for the chase in again, through
// the work loop as uncharged messages from their senders, at most
// p2p.chase_items_per_second, a tenth of a second's worth at once. It
// takes them as they are kept while its pace allows, not only on its
// tick: an entry of a chain that waited on one the chase took comes back
// over the budget too, and taken a tick later each, a chain came in ten
// entries a second whatever the pace (ORANGE-082). An entry whose sender
// has gone is let go; one the inbox has no room for is kept again.
func (h *Host) chaseItemsLoop(ctx context.Context) {
	defer h.wg.Done()
	t := time.NewTimer(time.Hour)
	t.Stop()
	defer t.Stop()
	rate := float64(chaseItemRate(h.cfg.ChaseItemRate))
	burst := max(1, rate*chaseItemEvery.Seconds())
	tokens, last := burst, time.Now()
	kick := h.chaseItems.kicked()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-kick:
		}
		now := time.Now()
		tokens = min(burst, tokens+now.Sub(last).Seconds()*rate)
		last = now
		if h.chaseSteps.held() {
			// A roll refused for being over what was left of a second
			// has the next second, and the others wait until it has been
			// tried (C19).
			d := h.chaseHeldDue(now)
			if d <= 0 {
				d = chaseItemEvery
			}
			t.Reset(d)
			continue
		}
		if n := int(tokens); n > 0 {
			tokens -= float64(h.chaseItemsDue(n))
		}
		// Some are kept still: look again when the pace allows one more,
		// or, if it does now (the inbox was full), a tick later. With
		// none kept, nothing wakes the loop but the next one kept.
		if h.chaseItems.len() > 0 {
			d := chaseItemEvery
			if tokens < 1 {
				d = min(d, time.Duration((1-tokens)/rate*float64(time.Second))+time.Millisecond)
			}
			t.Reset(d)
		}
	}
}

// chaseHeldDue hands the held re-take to the work loop once its second
// has come, and returns how long until the loop should look again.
func (h *Host) chaseHeldDue(now time.Time) time.Duration {
	hd, d := h.chaseSteps.due(now)
	if hd == nil {
		return d
	}
	p := h.peerByID(hd.from)
	if p == nil || p.closed() {
		h.chaseSteps.release(hd.x) // its peer has gone (C19)
		return 0
	}
	if !h.inbox.put(p.catFor(hd.m.Section), job{p: p, m: hd.m, size: hd.size, free: true}) {
		h.chaseSteps.unsend(hd.x) // no room now: handed again a tick later
		return chaseItemEvery
	}
	return time.Second
}

// chaseItemsDue hands up to n kept entries to the work loop and reports
// how many it took.
func (h *Host) chaseItemsDue(n int) int {
	got := h.chaseItems.take(n)
	for _, it := range got {
		p := h.peerByID(it.from)
		if p == nil || p.closed() {
			continue
		}
		if !h.inbox.put(p.catFor(it.m.Section), job{p: p, m: it.m, size: it.size, free: true}) {
			// No room in the inbox now: kept for the next tick.
			if run, ok := h.n.Engine().Series(it.m.Section.Series); ok {
				h.chaseItems.add(it.m, itemHash(it.m, run), it.from, h.cfg.ChaseItemBytes)
			}
		}
	}
	return len(got)
}
