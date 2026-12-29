package mempool

import (
	"fmt"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// DefaultPerCredit is the provisional default for how many pending
// transactions one credit holds (S8-01; node policy
// credit.pending_tx_per_credit).
const DefaultPerCredit = 64

// Credits holds a credit series' pending transactions per credit (G13.1,
// G13.3, S8-01): each is valid at its credit's head in the selected
// history, the view the caller passes. The rules:
//
//   - First seen wins: a transaction spending a portion a pending one of
//     its credit spends, or a second claim of a credit, is refused
//     (ErrConflict).
//   - A transaction spending an output of a pending transaction is not
//     held (ErrDependsOnPending): no credit entry may hold both.
//   - Each credit holds at most PerCredit and the series at most Limit.
//     A full set never refuses this node's own payment while it holds a
//     peer's: the newest peer transaction of that credit (or, when the
//     series is full, of the credit holding the most) is let go to make
//     room (RK10.1). A peer's transaction never lets one go.
//   - With an age set (SetAge), PruneAged lets go each transaction held
//     longer than the age, so one no path ever includes still leaves
//     (RED-209, D359).
//
// Only ErrInvalid says a transaction breaks a rule; every other refusal
// is the node's own choice about what to hold, and the transaction is
// still valid by TE 3 (B3.21). A transaction let go may be sent again.
//
// Credits is not safe for concurrent use; the engine serializes access.
type Credits struct {
	perCredit int
	limit     int
	n         int
	seq       uint64
	credits   map[series.CreditID]*creditSet
	// where finds a held tid's credit, so Has and Remove need no credit.
	where map[hash.Hash]series.CreditID
	// age, above 0, is how long a transaction is held before PruneAged
	// lets it go; now is the clock arrivals are stamped from.
	age time.Duration
	now func() time.Time
}

type creditSet struct {
	byTID   map[hash.Hash]*credPending
	spentBy map[tx.Input]hash.Hash
	claim   hash.Hash
	claimed bool
	// order is oldest first; removed items are marked gone and dropped
	// at the next walk, as Pool's order is.
	order []*credPending
}

type credPending struct {
	tid  hash.Hash
	tx   *tx.Tx
	seq  uint64
	own  bool
	gone bool
	// at is when the set took it, for PruneAged.
	at time.Time
}

// NewCredits returns an empty set. perCredit 0 means DefaultPerCredit and
// limit 0 means DefaultLimit.
func NewCredits(perCredit, limit int) *Credits {
	if perCredit <= 0 {
		perCredit = DefaultPerCredit
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	return &Credits{perCredit: perCredit, limit: limit, credits: map[series.CreditID]*creditSet{}, where: map[hash.Hash]series.CreditID{}}
}

// SetAge sets how long a transaction is held before PruneAged lets it go
// (0 or below: no age bound) and the clock arrivals are read from (nil:
// time.Now). Set it before the first Add.
func (c *Credits) SetAge(age time.Duration, now func() time.Time) {
	c.age, c.now = age, now
}

func (c *Credits) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// PruneAged lets go every transaction held longer than the age, as of
// now, and returns their tids. It only drops pending transactions: a
// transaction let go is taken again when sent again, a lack of
// information, never a verdict on a history. With no age set it does
// nothing.
func (c *Credits) PruneAged(now time.Time) (dropped []hash.Hash) {
	if c.age <= 0 {
		return nil
	}
	cut := now.Add(-c.age)
	for _, cs := range c.credits {
		// order is oldest first, so the walk stops at the first young one.
		for _, e := range cs.order {
			if e.gone {
				continue
			}
			if !e.at.Before(cut) {
				break
			}
			dropped = append(dropped, e.tid)
		}
	}
	for _, tid := range dropped {
		c.Remove(tid)
	}
	return dropped
}

// Len returns how many transactions are held across every credit.
func (c *Credits) Len() int { return c.n }

// Has reports whether a tid is held.
func (c *Credits) Has(tid hash.Hash) bool { _, ok := c.where[tid]; return ok }

// Count returns how many transactions credit m holds.
func (c *Credits) Count(m series.CreditID) int {
	if cs := c.credits[m]; cs != nil {
		return len(cs.byTID)
	}
	return 0
}

// Held returns the credits that hold a pending transaction.
func (c *Credits) Held() []series.CreditID {
	out := make([]series.CreditID, 0, len(c.credits))
	for m := range c.credits {
		out = append(out, m)
	}
	return out
}

// Items returns credit m's pending transactions, oldest first: what a
// credit entry on the credit's head may hold (S8-02 builds from them).
func (c *Credits) Items(m series.CreditID) []Item {
	cs := c.credits[m]
	if cs == nil {
		return nil
	}
	live := cs.live()
	out := make([]Item, len(live))
	for i, e := range live {
		out[i] = Item{TID: e.tid, Tx: e.tx}
	}
	return out
}

func (cs *creditSet) live() []*credPending {
	keep := cs.order[:0]
	for _, e := range cs.order {
		if !e.gone {
			keep = append(keep, e)
		}
	}
	clear(cs.order[len(keep):])
	cs.order = keep
	return append([]*credPending(nil), keep...)
}

func (cs *creditSet) conflicts(t *tx.Tx) bool {
	if t.IsClaim() {
		return cs.claimed
	}
	for _, in := range t.Inputs {
		if _, ok := cs.spentBy[in]; ok {
			return true
		}
	}
	return false
}

func (cs *creditSet) dependsOnPending(t *tx.Tx) bool {
	for _, in := range t.Inputs {
		if _, ok := cs.byTID[in.TID]; ok {
			return true
		}
	}
	return false
}

// Add checks transaction t (tid its tid) at its credit's head, the state
// v, under s, the series (batch version) whose pool its credit_id names,
// and holds it if the set takes it. own marks this node's own payment
// (a local origin), which a full set makes room for. evicted is a peer
// transaction let go to make that room. tid must be t.TID of the series
// hash.
func (c *Credits) Add(s *series.Series, v tx.View, t *tx.Tx, tid hash.Hash, own bool) (evicted *hash.Hash, err error) {
	m := t.Credit
	if c.Has(tid) {
		return nil, ErrKnown
	}
	cs := c.credits[m]
	if cs != nil {
		if cs.conflicts(t) {
			return nil, ErrConflict
		}
		if cs.dependsOnPending(t) {
			return nil, ErrDependsOnPending
		}
	}
	// A peer's transaction a full set would refuse anyway is refused
	// before the check, so it costs no witness check (RED-209). This
	// node's own is checked first: the check runs before any room is
	// made, so an own transaction that is refused lets nothing go.
	full := c.Count(m) >= c.perCredit || c.n >= c.limit
	if full && !own {
		return nil, ErrFull
	}
	if err := tx.Check(s, v, t, tid); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if full {
		from := m
		if c.Count(m) < c.perCredit {
			from = c.mostPeers()
		}
		victim, ok := c.newestPeer(from)
		if !ok {
			return nil, ErrFull
		}
		c.Remove(victim)
		evicted = &victim
	}
	if cs == nil {
		cs = &creditSet{byTID: map[hash.Hash]*credPending{}, spentBy: map[tx.Input]hash.Hash{}}
		c.credits[m] = cs
	}
	c.seq++
	e := &credPending{tid: tid, tx: t, seq: c.seq, own: own}
	if c.age > 0 {
		e.at = c.clock()
	}
	cs.byTID[tid] = e
	cs.order = append(cs.order, e)
	if t.IsClaim() {
		cs.claim, cs.claimed = tid, true
	}
	for _, in := range t.Inputs {
		cs.spentBy[in] = tid
	}
	c.where[tid] = m
	c.n++
	return evicted, nil
}

// newestPeer returns credit m's newest transaction that is not this
// node's own.
func (c *Credits) newestPeer(m series.CreditID) (hash.Hash, bool) {
	cs := c.credits[m]
	if cs == nil {
		return hash.Hash{}, false
	}
	for i := len(cs.order) - 1; i >= 0; i-- {
		if e := cs.order[i]; !e.gone && !e.own {
			return e.tid, true
		}
	}
	return hash.Hash{}, false
}

// mostPeers returns the credit holding the most peer transactions, the
// fairest one to take room from when the whole series is full.
func (c *Credits) mostPeers() series.CreditID {
	var best series.CreditID
	most := -1
	for m, cs := range c.credits {
		n := 0
		for _, e := range cs.byTID {
			if !e.own {
				n++
			}
		}
		if n > most || (n == most && lessCredit(m, best)) {
			best, most = m, n
		}
	}
	return best
}

func lessCredit(a, b series.CreditID) bool {
	if a.Pool != b.Pool {
		return string(a.Pool[:]) < string(b.Pool[:])
	}
	return a.Serial < b.Serial
}

// Remove drops a held transaction.
func (c *Credits) Remove(tid hash.Hash) {
	m, ok := c.where[tid]
	if !ok {
		return
	}
	cs := c.credits[m]
	e := cs.byTID[tid]
	delete(cs.byTID, tid)
	delete(c.where, tid)
	c.n--
	e.gone = true
	if cs.claimed && cs.claim == tid {
		cs.claimed = false
	}
	for _, in := range e.tx.Inputs {
		if cs.spentBy[in] == tid {
			delete(cs.spentBy, in)
		}
	}
	if len(cs.byTID) == 0 {
		delete(c.credits, m)
	}
}

// Recheck checks credit m's pending transactions again at its head, the
// state v under s, after the head moved: a credit entry that holds them was
// included, or the selected history or batch version switched (G13.3).
// Oldest first, so the first seen of two that now conflict stays. Every
// transaction no longer valid at the head goes, those a credit entry now
// holds among them (their inputs are spent at the head), and it returns
// their tids.
func (c *Credits) Recheck(s *series.Series, m series.CreditID, v tx.View) (dropped []hash.Hash) {
	cs := c.credits[m]
	if cs == nil {
		return nil
	}
	for _, e := range cs.live() {
		if err := tx.CheckAgainst(s, v, e.tx, e.tid); err != nil {
			c.Remove(e.tid)
			dropped = append(dropped, e.tid)
		}
	}
	return dropped
}

// Where returns the credit holding pending transaction tid (S9-03, D502).
func (c *Credits) Where(tid hash.Hash) (series.CreditID, bool) {
	m, ok := c.where[tid]
	return m, ok
}
