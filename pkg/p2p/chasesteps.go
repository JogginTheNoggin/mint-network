package p2p

import (
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-185 (D297): the chase's re-intake is paced by the work it does,
// not only by how many entries it hands on.
//
// An entry kept for the chase is taken in again uncharged to its sender
// (C6.2), but its roll (the selected entries reverted and applied to
// reach its parent) still costs this node work, and the sender chooses
// how much: alternating new entries on two long branches of its own
// credit makes each roll as long as both branches. So the re-takes draw
// their roll steps from one node-wide budget, p2p.chase_steps_per_second.
// One over what is left comes back Deferred and is kept for the chase
// again; one larger than the whole budget passes in a second with nothing
// else spent, as tracking.Tracker.Spend lets one pass for a peer, so any
// depth gets through (C6: every entry is taken, only later; no depth
// limit).

// The bounds of the chase's roll steps a second.
const (
	DefaultChaseStepRate = 200_000
	MaxChaseStepRate     = 10_000_000
)

// chaseStepRate is the setting held to its range: 0 is the default.
func chaseStepRate(v int) int {
	if v <= 0 {
		return DefaultChaseStepRate
	}
	return min(v, MaxChaseStepRate)
}

// chaseSteps is the node-wide budget of roll steps the chase's re-takes
// spend, a second at a time.
type chaseSteps struct {
	mu    sync.Mutex
	start time.Time
	spent uint64
	took  uint64 // rolls let through, for tests
	// over is the last re-take refused for being over what was left of
	// its second, and hold the one held for the next second (C19).
	over     hash.Hash
	hold     *chaseHold
	heldTook bool // the held roll was let through, for the chase to wake
}

// chaseHold is a re-take whose roll was refused for being over what was
// left of a second: the next second is its, and no other re-take spends
// until it has been tried (Black's C19). Small re-takes kept coming
// would otherwise fill each second first, and a roll larger than what
// they leave would never be tried in an empty one.
type chaseHold struct {
	x    hash.Hash
	m    wire.Message
	from string
	size int
	sent time.Time // handed to the work loop; zero until then
}

// spend draws n roll steps from this second's rate and reports whether
// they fit: they fit when nothing was spent yet this second, however
// many, or when they stay within rate.
func (c *chaseSteps) spend(n uint64, rate int, now time.Time) bool {
	return c.spendFor(n, rate, now, hash.Hash{})
}

// spendFor is spend for the re-take of entry x. While a roll is held
// (C19), only that one may spend, and only in a second with nothing
// spent; one refused for being over what is left is noted, for holdFor.
func (c *chaseSteps) spendFor(n uint64, rate int, now time.Time, x hash.Hash) bool {
	if n == 0 {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if now.Sub(c.start) >= time.Second || now.Before(c.start) {
		c.start, c.spent = now, 0
	}
	if c.hold != nil {
		if x != c.hold.x || c.spent != 0 {
			return false
		}
		c.hold, c.heldTook = nil, true
	} else if c.spent != 0 && c.spent+n > uint64(rate) {
		c.over = x
		return false
	}
	c.spent += n
	c.took++
	return true
}

// holdFor holds entry m, x its hash, from peer from, for the next
// second, if its re-take was just refused for being over what was left
// (or it is held already and was tried too soon). It reports whether m
// is held, and so not to be kept with the rest.
func (c *chaseSteps) holdFor(x hash.Hash, m wire.Message, from string) bool {
	if x == (hash.Hash{}) {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.hold != nil && c.hold.x == x:
		c.hold.sent = time.Time{}
		return true
	case c.hold == nil && c.over == x:
		c.hold = &chaseHold{x: x, m: m, from: from, size: len(m.Body) + waitOverhead}
		c.over = hash.Hash{}
		return true
	}
	return false
}

// release lets the hold on x go: its re-take ended other than over the
// budget (taken, held already, waiting on what it builds on).
func (c *chaseSteps) release(x hash.Hash) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hold != nil && c.hold.x == x {
		c.hold = nil
		return true
	}
	return false
}

// tookHeld reports whether the last spend let the held roll through,
// clearing the note.
func (c *chaseSteps) tookHeld() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.heldTook
	c.heldTook = false
	return t
}

// held reports whether a roll is held.
func (c *chaseSteps) held() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.hold != nil
}

// due returns the held re-take once its second has come, marked as
// handed, or how long until it has. A held one handed and not tried
// within a second (its peer gone, the inbox full) is let go.
func (c *chaseSteps) due(now time.Time) (*chaseHold, time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hold == nil {
		return nil, 0
	}
	if !c.hold.sent.IsZero() {
		if d := c.hold.sent.Add(time.Second).Sub(now); d > 0 {
			return nil, d
		}
		c.hold = nil
		return nil, 0
	}
	if d := c.start.Add(time.Second).Sub(now); d > 0 && c.spent != 0 {
		return nil, d
	}
	c.hold.sent = now
	h := *c.hold
	return &h, 0
}

// unsend marks the held re-take x as not handed, to be handed again.
func (c *chaseSteps) unsend(x hash.Hash) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hold != nil && c.hold.x == x {
		c.hold.sent = time.Time{}
	}
}
