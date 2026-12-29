// Package creditpool holds the pools of one credit series for the engine
// (Credit-series step 4c-2b; D251, D252, D254).
//
// Per followed pool it keeps the pool histories (pkg/poolhist), a credit
// chain per credit in use (pkg/creditchain) and the pending credit
// entries, all counted in the series' tally (pkg/tally). It takes credit
// entries, pool entries and leveled layers in, and says what each did.
// Steps 5 and 6 made these objects the ones the node builds and carries;
// the pool-wide path (pkg/history) went with CO-12e (D625).
//
// What it promises the caller, for Black's C6 and C7:
//
//   - A roll cost is charged before a credit entry or pool entry is
//     checked (Chain.AddPaying, Pool.AddPaying), to the Sender, whether
//     the item is then taken or refused. Over the budget the item is
//     Deferred: nothing is held, nothing is marked invalid, and the caller
//     offers it to the chase. A Sender with no Spend (local, stored, or
//     fetched after the chase checked its work) pays nothing.
//   - Missing data is never invalid. A pool entry naming a credit entry
//     not held, or either kind of orphan, comes back Missing with the
//     hashes to fetch in Want, and nothing is held. The caller fetches
//     them from the sender and other peers and gives the item again.
//     Only an item whose own form and work check comes back Missing: a
//     weak or malformed one is refused first, and a pool entry asks for
//     at most one credit entry per credit of its pool (RED-162). The
//     caller asks the sender first, and other peers once the item's work
//     is checked, within its chase budget (G15.6).
//   - A target held again after the tally forgot it (or held for the first
//     time) is in Want as a layer ask, so its leveled layers are fetched
//     before its history is judged lighter; Prune spares every pool entry
//     taken in since the last Prune, so the answers have until then.
//   - Prune never drops a history heavier after its fork than the selected
//     one (poolhist.Prune), and a credit entry is dropped only when no held
//     pool entry and no pending entry names it. What is dropped is fetched
//     again when a heavier history names it: pruning only delays.
//
// A layer is counted only while its target is held in this pool (G9.2):
// a pool entry held, a credit entry or tid that a held pool entry
// includes, or a pending credit entry or one of its tids.
//
// A Series is one batch version of a series: pool ids depend on batch_id,
// so another version's pool entries never meet this one's histories
// (Black's C4). Each rival batch version has its own Series, held in
// pkg/seriesver (step 4d, D266).
//
// A Series is safe for use by many goroutines.
package creditpool

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/state"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// ErrNotFollowed is an item of a pool the node does not follow.
var ErrNotFollowed = errors.New("creditpool: pool not followed")

// ErrOwnPoolID is a credit entry that names one of this version's pool
// ids, but not the one of its credit's pool. Pool ids follow batch_id, so
// that id means a pool only in the versions that share this one's batches
// up to it, where the entry is invalid: it is not another history
// (RED-165, D261).
var ErrOwnPoolID = errors.New("creditpool: a pool id of this version, not its credit's pool")

// wrongCreditPool is the error for credit entry e, which names a pool id
// other than its credit's pool's: ErrWeak below the minimum strength, the
// same in every version; ErrOwnPoolID when the id is another pool of this
// version; otherwise credit.ErrWrongPool, another history (RED-165).
func (c *Series) wrongCreditPool(e *credit.Entry) error {
	if credit.HashOf(c.h, e.Pool, e.Serial, e.Previous, e.TIDs(c.h), e.Nonce).Strength() < c.s.MinEntryStrength() {
		return credit.ErrWeak
	}
	if k, ok := c.ownPool(e.Pool); ok {
		return fmt.Errorf("%w: pool %d's id on credit %d of pool %d", ErrOwnPoolID, k, e.Serial, c.s.PoolOf(e.Serial))
	}
	return credit.ErrWrongPool
}

// ownPool returns the pool of this version whose pool id is id. The index
// grows to the version's pools as it grows, so each pool id is worked out
// once (from the series' pool id cache). The caller holds c.mu.
func (c *Series) ownPool(id hash.Hash) (uint64, bool) {
	if n := c.s.PoolCount(); c.indexed < n {
		if c.poolOf == nil {
			c.poolOf = make(map[hash.Hash]uint64, n)
		}
		for ; c.indexed < n; c.indexed++ {
			c.poolOf[c.s.PoolID(c.indexed)] = c.indexed
		}
	}
	k, ok := c.poolOf[id]
	return k, ok
}

// CreditEntry returns the credit entry with hash m that this series
// holds, pending or in its credit's chain, so a node can answer a peer
// that asks for it by hash (step 6b, D278). It looks in the one pool
// creditAt names, so its cost does not grow with the pools touched
// (RED-176).
func (c *Series) CreditEntry(m hash.Hash) (*credit.Entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k, ok := c.creditAt[m]
	if !ok {
		return nil, false
	}
	if p := c.pools[k]; p != nil {
		if e, ok := p.pending[m]; ok {
			return e, true
		}
		if serial, ok := p.serialOf[m]; ok {
			if ch, ok := p.chains[serial]; ok {
				if e, ok := ch.Get(m); ok {
					return e, true
				}
			}
		}
	}
	delete(c.creditAt, m) // its pool let it go
	return nil, false
}

// DropCreditEntry drops held credit entry m from its credit's chain even
// though a held pool entry names it, as if it had been pruned. Prune never
// does this: it keeps every credit entry a held pool entry names. It is
// here for tests of the path C7 guards, that anything gone is fetched
// again with what waits on it (C33.1), and changes no rule of what is
// taken or weighed. It returns false when m is not in a chain, or an entry
// held is built on it.
func (c *Series) DropCreditEntry(m hash.Hash) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	k, ok := c.creditAt[m]
	if !ok {
		return false
	}
	p := c.pools[k]
	if p == nil {
		return false
	}
	serial, ok := p.serialOf[m]
	if !ok {
		return false
	}
	ch := p.chains[serial]
	if ch == nil || !ch.Drop(m) {
		return false
	}
	if ch.Len() == 0 {
		delete(p.chains, serial)
	}
	delete(p.serialOf, m)
	delete(c.creditAt, m)
	return true
}

// PoolEntry returns the pool entry with hash ph that this series holds
// (step 6b, D278), from the one pool poolAt names (RED-176).
func (c *Series) PoolEntry(ph hash.Hash) (*poolentry.Entry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k, ok := c.poolAt[ph]
	if !ok {
		return nil, false
	}
	if p := c.pools[k]; p != nil {
		if e, ok := p.hist.Entry(ph); ok {
			return e, true
		}
	}
	delete(c.poolAt, ph) // its pool let it go
	return nil, false
}

// PoolStat returns the node's own stated entry weight of held pool entry
// ph: own(p) and Total (S6-10, D340).
func (c *Series) PoolStat(ph hash.Hash) (weight.Weight, uint32, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k, ok := c.poolAt[ph]
	if !ok {
		return weight.Zero, 0, false
	}
	if p := c.pools[k]; p != nil {
		return p.hist.Stat(ph)
	}
	return weight.Zero, 0, false
}

// WeightOf returns the computed weight of the history ending at held pool
// entry ph (the weight check, S6-09, D340).
func (c *Series) WeightOf(ph hash.Hash) (weight.Weight, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k, ok := c.poolAt[ph]
	if !ok {
		return weight.Zero, false
	}
	if p := c.pools[k]; p != nil {
		return p.hist.WeightOf(ph)
	}
	return weight.Zero, false
}

// CreditStat returns the node's own stated entry weight of held credit
// entry m: own(m) and Total (S6-10, D340).
func (c *Series) CreditStat(m hash.Hash) (weight.Weight, uint32, bool) {
	e, ok := c.CreditEntry(m)
	if !ok {
		return weight.Zero, 0, false
	}
	w, total := c.t.OwnCreditStat(tally.Credit{Hash: m, TIDs: e.TIDs(c.s.Hash())})
	return w, total, true
}

// PoolIndex returns the pool of this series whose pool id is id, for a
// caller that routes items by pool id (Engine.AddLayer, C13).
func (c *Series) PoolIndex(id hash.Hash) (uint64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ownPool(id)
}

// Invalid reports whether err, from an Add method, means the item itself
// is invalid. Missing data, an unfollowed pool, a batch not yet here
// (credit.ErrWaiting) and an item of another history (OtherHistory) are
// not.
func Invalid(err error) bool {
	return err != nil && !errors.Is(err, ErrNotFollowed) && !errors.Is(err, credit.ErrWaiting) &&
		!errors.Is(err, poolentry.ErrTooLarge) && !OtherHistory(err)
}

// OtherHistory reports whether err says the item names a pool id that is
// none of this version's pools: an item of another batch version, or of
// no pool the node knows. It belongs to another history and is never
// invalid here (Black's C4, D260); the caller routes it by its pool id to
// the version that holds that pool, and drops one no held version has,
// counting it per sender as junk, not as an offence, since a version not
// yet held may make it real (RED-165, D261). An item naming one of this
// version's own pool ids is never OtherHistory: a credit entry of the
// wrong pool is ErrOwnPoolID, and a pool entry is taken in by its own
// pool. A weak item is invalid (ErrWeak) whatever pool it names, since
// the minimum strength is the same in every version.
func OtherHistory(err error) bool {
	return errors.Is(err, credit.ErrWrongPool) || errors.Is(err, poolentry.ErrWrongPool) ||
		errors.Is(err, creditchain.ErrOtherCredit)
}

// Sender is who an item came from, for its roll cost (Black's C6).
type Sender struct {
	// Spend draws n state steps from the sender's revert budget and
	// reports whether they fit. A spend larger than the whole budget must
	// pass in a window with nothing else spent (tracking.Tracker.Spend
	// does), so any depth gets through. nil: the item is not charged.
	Spend func(n uint64) bool
	// At is when the credit entry first arrived, for PendingAge: a node
	// taking its pool items log in again passes the time logged with the
	// entry, so a restart does not make every pending entry young again
	// (RED-206). Zero, or later than now: now, never past its age.
	At time.Time
}

// WantKind is what the caller is asked to fetch.
type WantKind int

// The kinds of Want.
const (
	WantPoolEntry   WantKind = iota // a pool entry, by hash
	WantCreditEntry                 // a credit entry, by hash
	WantLayers                      // the leveled layers on a target
)

// Want is data to fetch by hash, from the sender and other peers (C7).
type Want struct {
	Kind  WantKind
	Level layer.Level // for WantLayers
	Hash  hash.Hash
}

// Result is what an Add method did.
type Result struct {
	Hash  hash.Hash
	Known bool // already held; nothing changed
	// Deferred: the roll cost is over the sender's budget. Nothing is
	// held and the item is not invalid: the caller offers it to the
	// chase, which gives it again once its work is checked (C6). Its own
	// form and work have passed already (D296), so the chase gives it
	// again with no Spend.
	Deferred bool
	// Missing: the item waits for the credit or pool entries in Want.
	// Nothing is held and the item is not invalid (C7).
	Missing bool
	// Pending: a credit entry kept in the pending set.
	Pending bool
	// Evicted is the pending credit entry let go to make room for this
	// one, if any; it stays held until Prune (RED-163).
	Evicted *hash.Hash
	// PruneDue: the pool holds more credit entries that are neither
	// pending nor named by a pool entry than MaxPending since its last
	// Prune; the caller runs Prune soon (RED-163).
	PruneDue bool
	// Outcome and Switch are poolhist's, for a pool entry taken in, or for
	// a layer that changed the selected history (Switched).
	Outcome poolhist.Outcome
	Switch  *poolhist.Switch
	// Want are the data to fetch: the missing entries, or the layers on
	// the targets this item made newly held.
	Want []Want
}

// Config is node policy for the credit series' pools.
type Config struct {
	// KeepInactive is how many inactive histories each pool keeps at
	// Prune, besides any heavier than the selected one (G10.5). 0:
	// DefaultKeepInactive.
	KeepInactive int
	// MaxPending is how many pending credit entries each pool keeps
	// (G7.4); past it a new credit entry is held only while a pool entry
	// names it. 0: DefaultMaxPending.
	MaxPending int
	// PendingPerCredit is how many pending credit entries one credit
	// keeps, and PendingRivals how many that name the same previous
	// entry, so one credit's rivals cannot take the pool's other credits'
	// places (RED-163). 0: the defaults.
	PendingPerCredit int
	PendingRivals    int
	// PendingAge is how long a pending credit entry waits, unnamed by a
	// held pool entry, before Prune lets it go, oldest first (S7-04,
	// D351). One let go is taken again when sent again; one a held pool
	// entry names is in its credit's chain and never let go (C7). 0:
	// DefaultPendingAge; below 0: no age bound.
	PendingAge time.Duration
	// ProofWindow is how far below the selected tip a head proof may be
	// asked as of: the tip or one of the last ProofWindow pool entries of
	// the selected history (RED-214, BLUE-097). It bounds what a read
	// moves the head table by under the pools' lock, and limits what this
	// node serves, never what it takes or selects. 0: DefaultProofWindow;
	// below 0: the tip only.
	ProofWindow int
	// Now is the clock pending ages are read from; nil: time.Now.
	Now func() time.Time
}

// The defaults.
const (
	DefaultKeepInactive     = 8
	DefaultMaxPending       = 4096
	DefaultPendingPerCredit = 64
	DefaultPendingRivals    = 4
	// DefaultPendingAge is a day: a pending credit entry is offered to
	// builders that long before it must be sent again.
	DefaultPendingAge = 24 * time.Hour
	// DefaultProofWindow: a head proof may be asked as of the last 64
	// pool entries of the selected history.
	DefaultProofWindow = 64
)

func (c Config) proofWindow() int {
	switch {
	case c.ProofWindow == 0:
		return DefaultProofWindow
	case c.ProofWindow < 0:
		return 0
	}
	return c.ProofWindow
}

func (c Config) pendingAge() time.Duration {
	if c.PendingAge == 0 {
		return DefaultPendingAge
	}
	return c.PendingAge
}

func (c Config) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c Config) keepInactive() int {
	if c.KeepInactive <= 0 {
		return DefaultKeepInactive
	}
	return c.KeepInactive
}

func (c Config) maxPending() int {
	if c.MaxPending <= 0 {
		return DefaultMaxPending
	}
	return c.MaxPending
}

func (c Config) perCredit() int {
	if c.PendingPerCredit <= 0 {
		return DefaultPendingPerCredit
	}
	return c.PendingPerCredit
}

func (c Config) rivals() int {
	if c.PendingRivals <= 0 {
		return DefaultPendingRivals
	}
	return c.PendingRivals
}

// Series is the pools of one credit series.
type Series struct {
	s       *series.Series
	h       hash.Func
	cfg     Config
	follows func(k uint64) bool
	t       *tally.Tally

	mu    sync.Mutex
	pools map[uint64]*pool
	// poolOf maps this version's pool ids to their pools, built on the
	// first item that names a pool id other than its own pool's, for
	// pools 0 to indexed-1 (RED-165).
	poolOf  map[hash.Hash]uint64
	indexed uint64
	// creditAt and poolAt name the pool of each credit entry and pool
	// entry held, so an ask by hash is answered from one pool rather
	// than by looking in every pool touched (RED-176). A credit entry
	// leaves with its chain's Prune; a pool entry that a Prune let go is
	// swept on that Prune, and either is dropped when asked for and no
	// longer held.
	creditAt map[hash.Hash]uint64
	poolAt   map[hash.Hash]uint64
}

type pool struct {
	k        uint64
	hist     *poolhist.Pool
	chains   map[uint64]*creditchain.Chain
	serialOf map[hash.Hash]uint64 // held credit entries
	pending  map[hash.Hash]*credit.Entry
	pendTIDs map[hash.Hash]int
	// For the pending set's shares and evictions (RED-163): pending
	// entries per credit and per previous entry, pending children of
	// each, and the order they were kept in.
	perCredit map[uint64]int
	perPrev   map[hash.Hash]int
	pendSeq   map[hash.Hash]uint64
	pendAt    map[hash.Hash]time.Time // when each was kept, for PendingAge
	// oldest is no later than every time in pendAt (ORANGE-085): the age
	// sweep looks at a pool's pending entries only once oldest is past
	// the age, so a tick or a Prune in which nothing is old enough costs
	// one comparison per pool, not a walk of every pending entry. It is
	// lowered when an older entry is kept and raised only by a sweep.
	oldest time.Time
	seq    uint64
	// The pending entries no pending entry builds on, the only ones an
	// eviction may let go: all of them, and those of each credit and
	// naming each previous entry, so an eviction looks only at those it
	// may take (ORANGE-065).
	leaves   map[hash.Hash]struct{}
	byCredit map[uint64]map[hash.Hash]struct{}
	byPrev   map[hash.Hash]map[hash.Hash]struct{}
	// loose counts credit entries held but not kept pending since the last
	// Prune.
	loose int
	// fresh are the pool entries taken in since the last Prune, which
	// that Prune spares (C7).
	fresh map[hash.Hash]struct{}
	// changed: the pool took in a credit entry, pool entry or new layer
	// since the last Prune, or that Prune spared fresh pool entries. A pool not
	// changed holds what the last Prune left, so Prune skips it rather
	// than walking everything it holds again (ORANGE-064).
	changed bool
}

// New returns the pools of series s, with follows saying which pools the
// node follows.
func New(s *series.Series, cfg Config, follows func(k uint64) bool) *Series {
	return &Series{
		s: s, h: s.Hash(), cfg: cfg, follows: follows,
		t: tally.New(s.Hash(), s.MinLayerStrength()), pools: map[uint64]*pool{},
		creditAt: map[hash.Hash]uint64{}, poolAt: map[hash.Hash]uint64{},
	}
}

// Tally returns the series' tally.
func (c *Series) Tally() *tally.Tally { return c.t }

// SeriesOf returns the series (batch version) these pools are of.
func (c *Series) SeriesOf() *series.Series { return c.s }

func (c *Series) pool(k uint64) (*pool, error) {
	// Asked every time, so a pool the node stops following takes nothing
	// more in; what it holds is bounded by Prune as before.
	if k >= c.s.PoolCount() || !c.follows(k) {
		return nil, ErrNotFollowed
	}
	if p, ok := c.pools[k]; ok {
		return p, nil
	}
	hist, err := poolhist.New(c.s, k, c.t)
	if err != nil {
		return nil, err
	}
	p := &pool{
		k: k, hist: hist, chains: map[uint64]*creditchain.Chain{},
		serialOf: map[hash.Hash]uint64{}, pending: map[hash.Hash]*credit.Entry{},
		pendTIDs: map[hash.Hash]int{}, fresh: map[hash.Hash]struct{}{},
		perCredit: map[uint64]int{}, perPrev: map[hash.Hash]int{}, pendSeq: map[hash.Hash]uint64{}, pendAt: map[hash.Hash]time.Time{},
		leaves: map[hash.Hash]struct{}{}, byCredit: map[uint64]map[hash.Hash]struct{}{}, byPrev: map[hash.Hash]map[hash.Hash]struct{}{},
	}
	c.pools[k] = p
	return p, nil
}

func (p *pool) chain(s *series.Series, serial uint64) *creditchain.Chain {
	ch := p.chains[serial]
	if ch == nil {
		ch = creditchain.New(s, serial)
		p.chains[serial] = ch
	}
	return ch
}

// AddCreditEntry takes in credit entry e: checked in full against its
// credit's state after its previous entry (TE 4.1), charged to from, held
// in its credit's chain and, under MaxPending, kept pending. Missing and
// Deferred are not errors; an error is the entry's own invalidity, or
// ErrNotFollowed.
func (c *Series) AddCreditEntry(e *credit.Entry, from Sender) (Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e.Serial >= c.s.Credits() {
		return Result{}, ErrNotFollowed
	}
	p, err := c.pool(c.s.PoolOf(e.Serial))
	if err != nil {
		return Result{}, err
	}
	if e.Pool != c.s.PoolID(p.k) {
		c.dropIfEmpty(p)
		return Result{}, c.wrongCreditPool(e)
	}
	ch := p.chain(c.s, e.Serial)
	m, known, err := ch.AddPaying(e, from.Spend)
	if err != nil {
		// Nothing taken: an orphan, one over budget or an invalid entry
		// leaves no chain and no pool behind (RED-176).
		if ch.Len() == 0 {
			delete(p.chains, e.Serial)
		}
		c.dropIfEmpty(p)
	}
	switch {
	case errors.Is(err, creditchain.ErrOrphan):
		return Result{Missing: true, Want: []Want{{Kind: WantCreditEntry, Hash: e.Previous}}}, nil
	case errors.Is(err, creditchain.ErrOverBudget):
		return Result{Hash: m, Deferred: true}, nil
	case err != nil:
		return Result{}, err
	case known:
		_, pend := p.pending[m]
		return Result{Hash: m, Known: true, Pending: pend}, nil
	}
	p.serialOf[m] = e.Serial
	c.creditAt[m] = p.k
	p.changed = true
	r := Result{Hash: m}
	if victim, keep := c.makeRoom(p, e); keep {
		if victim != nil {
			v := *victim
			c.releasePending(p, v)
			r.Evicted = &v
			p.loose++
		}
		r.Pending = true
		r.Want = c.holdPending(p, m, e, from.At)
	} else {
		p.loose++
	}
	r.PruneDue = p.loose > c.cfg.maxPending()
	return r, nil
}

// worth ranks a credit entry for the pending set: one that carries
// transactions over an empty one, which pays nobody (RED-163).
func worth(e *credit.Entry) int {
	if len(e.Txs) > 0 {
		return 1
	}
	return 0
}

// makeRoom says whether credit entry e is kept pending, and which pending
// entry, if any, is let go for it (RED-163). The pending set keeps at most
// MaxPending entries in the pool, PendingPerCredit of one credit and
// PendingRivals naming the same previous entry. Over a share of e's own
// credit or previous, e takes the place of a pending entry there that is
// worth less (an empty one, for one that pays); over the pool's limit, a
// credit with fewer pending entries than the most crowded one takes a
// place there from one worth no more, so a credit's rivals never lock the
// pool's other credits out, and an empty entry never puts out one that
// pays. Only an entry no pending entry builds on is let go, the
// newest of the least worth. The pending set is node policy (G7.4): it
// never changes what is valid or heavier.
func (c *Series) makeRoom(p *pool, e *credit.Entry) (*hash.Hash, bool) {
	var among map[hash.Hash]struct{}
	strict := true // the victim must be worth less than e; else no more
	switch {
	case p.perPrev[e.Previous] >= c.cfg.rivals():
		among = p.byPrev[e.Previous]
	case p.perCredit[e.Serial] >= c.cfg.perCredit():
		among = p.byCredit[e.Serial]
	case len(p.pending) >= c.cfg.maxPending():
		crowded, most := uint64(0), 0
		for serial, n := range p.perCredit {
			if n > most || (n == most && serial < crowded) {
				crowded, most = serial, n
			}
		}
		if most > p.perCredit[e.Serial]+1 {
			strict = false
			among = p.byCredit[crowded]
		} else {
			among = p.leaves
		}
	default:
		return nil, true
	}
	var victim *hash.Hash
	var vw int
	var vseq uint64
	for m := range among { // only entries no pending entry builds on
		w := worth(p.pending[m])
		if victim == nil || w < vw || (w == vw && p.pendSeq[m] > vseq) {
			mm := m
			victim, vw, vseq = &mm, w, p.pendSeq[m]
		}
	}
	if victim == nil || vw > worth(e) || (strict && vw == worth(e)) {
		return nil, false
	}
	return victim, true
}

// holdPending keeps m pending and holds it and its tids in the tally,
// returning layer asks for the targets it made newly held.
func (c *Series) holdPending(p *pool, m hash.Hash, e *credit.Entry, at time.Time) []Want {
	var want []Want
	hold := func(v layer.Level, target hash.Hash) {
		if c.t.Holders(v, target) == 0 {
			want = append(want, Want{Kind: WantLayers, Level: v, Hash: target})
		}
		c.t.Hold(v, target)
	}
	p.pending[m] = e
	p.perCredit[e.Serial]++
	if p.perPrev[e.Previous]++; p.perPrev[e.Previous] == 1 {
		if pe, ok := p.pending[e.Previous]; ok {
			p.unleaf(e.Previous, pe)
		}
	}
	if p.perPrev[m] == 0 {
		p.leaf(m, e)
	}
	p.seq++
	p.pendSeq[m] = p.seq
	now := c.cfg.now()
	if at.IsZero() || at.After(now) {
		at = now
	}
	p.pendAt[m] = at
	if p.oldest.IsZero() || at.Before(p.oldest) {
		p.oldest = at
	}
	hold(layer.LevelCreditEntry, m)
	for _, tid := range e.TIDs(c.h) {
		p.pendTIDs[tid]++
		hold(layer.LevelTx, tid)
	}
	return want
}

// releasePending drops m from the pending set and releases its holds.
func (c *Series) releasePending(p *pool, m hash.Hash) {
	e := p.pending[m]
	delete(p.pending, m)
	delete(p.pendSeq, m)
	delete(p.pendAt, m)
	if p.perCredit[e.Serial]--; p.perCredit[e.Serial] <= 0 {
		delete(p.perCredit, e.Serial)
	}
	p.unleaf(m, e)
	if p.perPrev[e.Previous]--; p.perPrev[e.Previous] <= 0 {
		delete(p.perPrev, e.Previous)
		if pe, ok := p.pending[e.Previous]; ok {
			p.leaf(e.Previous, pe)
		}
	}
	c.t.Release(layer.LevelCreditEntry, m)
	for _, tid := range e.TIDs(c.h) {
		if p.pendTIDs[tid]--; p.pendTIDs[tid] <= 0 {
			delete(p.pendTIDs, tid)
		}
		c.t.Release(layer.LevelTx, tid)
	}
}

// AddPoolEntry takes in pool entry e of pool k: its credit entries must
// be held (AddCreditEntry first), else it is Missing with them in Want.
// It is charged to from, checked against the head table after its
// previous (TE 4.2) and held, and its history selected if strictly
// heavier after the fork.
func (c *Series) AddPoolEntry(k uint64, e *poolentry.Entry, from Sender) (Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.pool(k)
	if err != nil {
		return Result{}, err
	}
	defer c.dropIfEmpty(p)
	return c.addPoolEntry(p, e, from)
}

func (c *Series) addPoolEntry(p *pool, e *poolentry.Entry, from Sender) (Result, error) {
	ph := e.Hash(c.h)
	if e.Pool != c.s.PoolID(p.k) {
		// Its work first: a weak pool entry is invalid in every version.
		if ph.Strength() < c.s.MinEntryStrength() {
			return Result{}, poolentry.ErrWeak
		}
		// One of this version's other pools takes it in, so it is never
		// sent back here as another history (RED-165).
		k, ok := c.ownPool(e.Pool)
		if !ok {
			return Result{}, poolentry.ErrWrongPool
		}
		q, err := c.pool(k)
		if err != nil {
			return Result{}, err
		}
		defer c.dropIfEmpty(q)
		p = q
	}
	if p.hist.Has(ph) {
		return Result{Hash: ph, Known: true, Outcome: poolhist.Known}, nil
	}
	// Its own form and work first, which need neither its previous nor
	// its credit entries: a weak or malformed pool entry is refused, not
	// fetched for, and one that passes names at most one credit entry per
	// credit of the pool (RED-162).
	first, last := c.s.PoolRange(p.k)
	size := last - first + 1
	if n := c.s.Credits(); last >= n {
		size = n - first
	}
	if _, err := poolentry.CheckForm(c.s, c.s.PoolID(p.k), size, e); err != nil {
		return Result{}, err
	}
	r := Result{Hash: ph}
	if e.Previous != poolentry.Root(c.h, c.s.PoolID(p.k)) && !p.hist.Has(e.Previous) {
		r.Missing = true
		r.Want = append(r.Want, Want{Kind: WantPoolEntry, Hash: e.Previous})
	}
	entries := make([]*credit.Entry, len(e.Credits))
	for i, m := range e.Credits {
		serial, ok := p.serialOf[m]
		if ok {
			entries[i], ok = p.chains[serial].Get(m)
		}
		if !ok {
			r.Missing = true
			r.Want = append(r.Want, Want{Kind: WantCreditEntry, Hash: m})
		}
	}
	if r.Missing {
		return r, nil
	}
	// The targets this pool entry makes newly held: their layers are
	// asked for, since the tally may have forgotten them (C7.3).
	var want []Want
	ask := func(v layer.Level, target hash.Hash) {
		if c.t.Holders(v, target) == 0 {
			want = append(want, Want{Kind: WantLayers, Level: v, Hash: target})
		}
	}
	ask(layer.LevelPoolEntry, ph)
	for i, ce := range entries {
		ask(layer.LevelCreditEntry, e.Credits[i])
		for _, tid := range ce.TIDs(c.h) {
			ask(layer.LevelTx, tid)
		}
	}
	out, sw, err := p.hist.AddPaying(e, entries, from.Spend)
	switch {
	case errors.Is(err, poolhist.ErrOverBudget):
		r.Deferred = true
		return r, nil
	case errors.Is(err, poolhist.ErrOrphan):
		// Checked above; kept for safety.
		r.Missing = true
		r.Want = []Want{{Kind: WantPoolEntry, Hash: e.Previous}}
		return r, nil
	case err != nil:
		return Result{}, err
	}
	p.fresh[ph] = struct{}{}
	c.poolAt[ph] = p.k
	p.changed = true
	switch out {
	case poolhist.Extended:
		c.releaseIncluded(p, e)
	case poolhist.Switched:
		c.afterSwitch(p, sw)
	}
	r.Outcome, r.Switch, r.Want = out, sw, dedup(want)
	return r, nil
}

// releaseIncluded lets go from the pending set the credit entries that
// pool entry e, now in the selected history, names (D415). They no longer
// build on their credit's head there, so a builder has nothing more to do
// with them, and Prune would let them go anyway; held this way they would
// take the places of their credit's next entries until then, and a node
// building more than PendingPerCredit entries of one credit before a
// Prune would turn its own next entry away and stall. Each stays in its
// credit's chain, named by a held pool entry (C7), and the pool history
// holds its targets in the tally itself, so nothing taken, counted or
// selected changes: the pending set is node policy (G7.4).
func (c *Series) releaseIncluded(p *pool, e *poolentry.Entry) {
	for _, m := range e.Credits {
		if _, pend := p.pending[m]; pend {
			c.releasePending(p, m)
		}
	}
}

// afterSwitch keeps the pending set to the newly selected history (D415):
// the credit entries the pool entries newly selected name leave it, as
// releaseIncluded, and the credit entries of the pool entries no longer
// selected that the new history does not include (sw.Displaced) are kept
// pending again, oldest first, where the pending set has room (makeRoom).
// A displaced entry was let go when its pool entry was selected; before
// D415 it stayed pending until a Prune, so this puts back what the
// pending set held then: a builder names it again on the new history
// where it builds on its credit's head there, a settlement read still
// finds it (Settlement.Pending), and the next Prune lets go one that no
// longer builds on its head (prunePending), as before. One with no room
// stays held, named by its pool entry (C7), and is taken again when a
// pool entry names it or when sent again.
func (c *Series) afterSwitch(p *pool, sw *poolhist.Switch) {
	if sw == nil {
		return
	}
	for _, ph := range sw.In {
		if e, ok := p.hist.Entry(ph); ok {
			c.releaseIncluded(p, e)
		}
	}
	if len(sw.Displaced) == 0 {
		return
	}
	now := c.cfg.now()
	for _, e := range sw.Displaced {
		m := e.Hash(c.s)
		_, pend := p.pending[m]
		if _, held := p.serialOf[m]; pend || !held {
			continue
		}
		if victim, keep := c.makeRoom(p, e); keep {
			if victim != nil {
				c.releasePending(p, *victim)
				p.loose++
			}
			c.holdPending(p, m, e, now)
		}
	}
}

// dedup drops repeated asks, keeping the first of each.
func dedup(ws []Want) []Want {
	if len(ws) < 2 {
		return ws
	}
	seen := make(map[Want]bool, len(ws))
	out := ws[:0]
	for _, w := range ws {
		if !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

// AddPoolPage takes in a run of pool entries of pool k, oldest first, as
// one: each is added before the head table is asked for anything else, so
// a rival page crosses the fork once (ORANGE-062 P4). It stops at the
// first entry not taken in (Missing, Deferred or an error) and returns the
// results so far, that one included.
func (c *Series) AddPoolPage(k uint64, page []*poolentry.Entry, from Sender) ([]Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.pool(k)
	if err != nil {
		return nil, err
	}
	defer c.dropIfEmpty(p)
	out := make([]Result, 0, len(page))
	for _, e := range page {
		r, err := c.addPoolEntry(p, e, from)
		if err != nil {
			return out, err
		}
		out = append(out, r)
		if r.Missing || r.Deferred {
			break
		}
	}
	return out, nil
}

// AddLayer takes in leveled layer l on a target of pool k. It counts only
// while its target is held in that pool (G9.2): otherwise it is dropped
// and Known stays false with no Outcome. A batch layer is left to step 4d.
// The result's Known is true for a layer counted before; a new layer may
// switch the selected history (Outcome Switched).
func (c *Series) AddLayer(k uint64, l layer.Leveled) (Result, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.pool(k)
	if err != nil {
		return Result{}, false, err
	}
	if !p.holds(l.Level, l.Target) {
		c.dropIfEmpty(p)
		return Result{Hash: l.Target}, false, nil
	}
	isNew, err := c.t.Add(l)
	if err != nil {
		return Result{}, false, err
	}
	r := Result{Hash: l.Target, Known: !isNew}
	if isNew {
		// A new layer can switch the selected history or reorder the
		// inactive ones, so the next Prune walks this pool again.
		p.changed = true
		p.hist.Touch(l.Level, l.Target)
		if sw := p.hist.Reselect(); sw != nil {
			r.Outcome, r.Switch = poolhist.Switched, sw
			c.afterSwitch(p, sw)
		}
	}
	return r, true, nil
}

// holds reports whether target at level v is held in p.
func (p *pool) holds(v layer.Level, target hash.Hash) bool {
	switch v {
	case layer.LevelPoolEntry:
		return p.hist.Has(target)
	case layer.LevelCreditEntry:
		_, pend := p.pending[target]
		return pend || p.hist.Holds(v, target)
	case layer.LevelTx:
		return p.pendTIDs[target] > 0 || p.hist.Holds(v, target)
	}
	return false
}

// Weight returns the sum of the selected histories' weights of every pool
// this Series holds: a batch version's pool weight, for batchver.SetPools
// (SB 7.2). A pool it holds nothing of weighs 0.
func (c *Series) Weight() weight.Weight {
	c.mu.Lock()
	defer c.mu.Unlock()
	var sum weight.Sum
	for _, p := range c.pools {
		sum.Add(p.hist.Weight())
	}
	return sum.Weight()
}

// Selected returns pool k's selected tip and its height.
func (c *Series) Selected(k uint64) (hash.Hash, uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.pool(k)
	if err != nil {
		return hash.Hash{}, 0, err
	}
	defer c.dropIfEmpty(p)
	return p.hist.Tip(), p.hist.Height(), nil
}

// Tips returns the selected tip of every pool that has one, by pool
// index: what a node sends a peer that connects, so the peer can fetch
// each pool's history behind it (S6-20, D318).
func (c *Series) Tips() []hash.Hash {
	c.mu.Lock()
	defer c.mu.Unlock()
	ks := make([]uint64, 0, len(c.pools))
	for k, p := range c.pools {
		if p.hist.Height() > 0 {
			ks = append(ks, k)
		}
	}
	slices.Sort(ks)
	out := make([]hash.Hash, len(ks))
	for i, k := range ks {
		out[i] = c.pools[k].hist.Tip()
	}
	return out
}

// HoldsCredit reports whether credit entry m is held in pool k.
func (c *Series) HoldsCredit(k uint64, m hash.Hash) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.pools[k]
	if !ok {
		return false
	}
	_, held := p.serialOf[m]
	return held
}

// HoldsPool reports whether pool entry ph is held in pool k.
func (c *Series) HoldsPool(k uint64, ph hash.Hash) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.pools[k]
	return ok && p.hist.Has(ph)
}

// AtHead calls fn once with the state of credit serial at its head in the
// selected history, so a page of pending transactions of that credit is
// checked against one view rather than one move per transaction
// (ORANGE-063 P3). The view is valid only inside fn.
func (c *Series) AtHead(serial uint64, fn func(v tx.View)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if serial >= c.s.Credits() {
		return ErrNotFollowed
	}
	k := c.s.PoolOf(serial)
	if _, held := c.pools[k]; !held {
		// Nothing held in the pool: every credit's head is its credit
		// root. No pool history is made for a read (D357: a pool of
		// 2^20 credits cost milliseconds a transaction to make and drop).
		if k >= c.s.PoolCount() || !c.follows(k) {
			return ErrNotFollowed
		}
		v, err := creditchain.New(c.s, serial).View(credit.Root(c.h, c.s.PoolID(k), serial))
		if err != nil {
			return err
		}
		fn(v)
		return nil
	}
	p, err := c.pool(k)
	if err != nil {
		return err
	}
	ch := p.chain(c.s, serial)
	defer func() {
		// A read leaves nothing behind (RED-176).
		if ch.Len() == 0 {
			delete(p.chains, serial)
		}
		c.dropIfEmpty(p)
	}()
	head, _ := p.hist.Heads().Head(serial)
	v, err := ch.View(head)
	if err != nil {
		return err
	}
	fn(v)
	return nil
}

// Head returns credit serial's head in its pool's selected history: the
// credit entry a credit entry built for it must extend (S8-02), or its
// credit_root while the pool holds nothing of it. Like AtHead it makes no
// pool history for a read.
func (c *Series) Head(serial uint64) (hash.Hash, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if serial >= c.s.Credits() {
		return hash.Hash{}, ErrNotFollowed
	}
	k := c.s.PoolOf(serial)
	if k >= c.s.PoolCount() || !c.follows(k) {
		return hash.Hash{}, ErrNotFollowed
	}
	p, held := c.pools[k]
	if !held {
		return credit.Root(c.h, c.s.PoolID(k), serial), nil
	}
	head, ok := p.hist.Heads().Head(serial)
	if !ok {
		return hash.Hash{}, ErrNotFollowed
	}
	return head, nil
}

// HeldCredits returns the serials, from serial from on, of the credits
// with a credit entry held in a followed pool, in no order: the credits
// whose holdings may differ from their credit roots' (the address read by
// credit, D390). It costs one look per held chain.
func (c *Series) HeldCredits(from uint64) []uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []uint64
	for _, p := range c.pools {
		for serial, ch := range p.chains {
			if serial >= from && ch.Len() > 0 {
				out = append(out, serial)
			}
		}
	}
	return out
}

// Holdings returns credit serial's unspent portions at its head in its
// pool's selected history, sorted by tid then index (S8-04, G19.1): what a
// wallet may spend on the credit path. A credit with no entry has none.
func (c *Series) Holdings(serial uint64) ([]state.Holding, error) {
	var out []state.Holding
	err := c.AtHead(serial, func(v tx.View) {
		if st, ok := v.(interface{ Portions(uint64) []state.Holding }); ok {
			out = st.Portions(serial)
		}
	})
	return out, err
}

// ErrNothingToBuild: there is nothing pending to build an entry from.
var ErrNothingToBuild = errors.New("creditpool: nothing pending to build from")

// PlanPoolEntry plans pool k's next pool entry on its selected tip
// (S8-02, TE 4.5): from the pending credit entries that extend their
// credit's head there, one per credit. It is PlanPoolEntryHeld with no
// pending transactions held: rivals on one head are ranked by their
// transaction count, then the one kept first.
func (c *Series) PlanPoolEntry(k uint64) (*poolentry.Entry, []*credit.Entry, error) {
	return c.PlanPoolEntryHeld(k, nil)
}

// PlanPoolEntryHeld plans pool k's next pool entry on its selected tip
// (S8-02, TE 4.5): from the pending credit entries that extend their
// credit's head there, one per credit. Where rivals extend the same
// head it names the one that includes the most of held, the tids of the
// pending transactions this node holds for those credits (RED-211,
// D366), then the one with the most transactions (RED-210, D363), then
// the one kept first. So an entry that leaves out a payment the node
// holds loses to one that includes it, however many other transactions
// it carries, and an empty entry never keeps a paying one out. Whose
// credit entries they are plays no part: the node's own win only by
// including more of what is held (Black R63 D amendment 3). S8-03 sets
// the rule a node may choose instead, and must keep this. The pool
// entry's head root is worked out, and its nonce is left for
// poolentry.Grind, which needs no lock. It returns the planned entry and
// the credit entries it names, in its order.
func (c *Series) PlanPoolEntryHeld(k uint64, held map[hash.Hash]struct{}) (*poolentry.Entry, []*credit.Entry, error) {
	return c.PlanPoolEntryBy(k, held, RuleTransactions)
}

// Rule is how a builder ranks rival pending credit entries on one credit
// head once each has been counted for the held transactions it includes
// (S8-03, NP 10, D367). Every rule ranks by held first (RED-211, D366),
// so no rule lets an entry that leaves out a payment the node holds keep
// it out, then a paying entry over an empty one (C40, D369), so no rule
// lets an empty entry, which needs no key, keep a payment out; and every
// rule ends on the entry kept first, so the choice never follows map
// order. A rule chooses only what this node names in
// its own pool entry: nothing is taken, refused, kept or selected by it.
type Rule string

const (
	// RuleTransactions: held, paying, then the most transactions (RED-210,
	// D363), then kept first. The default.
	RuleTransactions Rule = "transactions"
	// RuleWeight: held, paying, then the most weight the node counts on the
	// entry from layers it holds and checked (own(m), the entry's and its
	// transactions' layers), then the most transactions, then kept
	// first. A weight a peer states but has not proven is never read
	// (RK6.3).
	RuleWeight Rule = "weight"
	// RuleFirstSeen: held, paying, then kept first.
	RuleFirstSeen Rule = "first-seen"
)

// Rules lists the rules, the default first.
var Rules = []Rule{RuleTransactions, RuleWeight, RuleFirstSeen}

// ParseRule returns the rule named s; "" is the default.
func ParseRule(s string) (Rule, error) {
	if s == "" {
		return RuleTransactions, nil
	}
	for _, r := range Rules {
		if string(r) == s {
			return r, nil
		}
	}
	return "", fmt.Errorf("creditpool: rival rule %q: it takes transactions, weight or first-seen", s)
}

// PlanPoolEntryBy is PlanPoolEntryHeld ranking rivals on one head by rule
// (S8-03, D367): held first under every rule.
func (c *Series) PlanPoolEntryBy(k uint64, held map[hash.Hash]struct{}, rule Rule) (*poolentry.Entry, []*credit.Entry, error) {
	if _, err := ParseRule(string(rule)); err != nil {
		return nil, nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if k >= c.s.PoolCount() || !c.follows(k) {
		return nil, nil, ErrNotFollowed
	}
	p, ok := c.pools[k]
	if !ok || len(p.pending) == 0 {
		return nil, nil, ErrNothingToBuild
	}
	heads := p.hist.Heads()
	sh := c.s.Hash()
	best := map[uint64]rank{}
	for m, e := range p.pending {
		head, ok := heads.Head(e.Serial)
		if !ok || e.Previous != head {
			continue
		}
		r := rank{m: m, held: includes(sh, e, held), paying: len(e.Txs) > 0, txs: len(e.Txs), seq: p.pendSeq[m]}
		switch rule {
		case RuleWeight:
			r.weight, _ = c.t.OwnCreditStat(tally.Credit{Hash: m, TIDs: e.TIDs(sh)})
		case RuleFirstSeen:
			r.txs = 0
		}
		if b, ok := best[e.Serial]; !ok || r.better(b) {
			best[e.Serial] = r
		}
	}
	if len(best) == 0 {
		return nil, nil, ErrNothingToBuild
	}
	entries := make([]*credit.Entry, 0, len(best))
	for _, r := range best {
		entries = append(entries, p.pending[r.m])
	}
	slices.SortFunc(entries, func(a, b *credit.Entry) int { return cmp.Compare(a.Serial, b.Serial) })
	return poolentry.Plan(c.s, heads, p.hist.Tip(), entries), entries, nil
}

// rank is how a pending credit entry m stands among rivals on one head.
type rank struct {
	m      hash.Hash
	held   int           // transactions it includes that the node holds pending
	paying bool          // it holds a transaction: never beaten by an empty one (C40)
	weight weight.Weight // own(m), under RuleWeight only; zero otherwise
	txs    int           // transactions it holds; 0 under RuleFirstSeen
	seq    uint64        // when it was kept (pendSeq, unique per entry)
}

// better says whether r is the one to build on over b: more of the held
// transactions, then a paying entry over an empty one under every rule
// (C40, C38), then (RuleWeight) more counted weight, then more
// transactions, then kept first (RED-211, RED-210, D367, D369). It chooses only what this node names in its own pool entry,
// and the last key is unique, so the choice never follows map order.
func (r rank) better(b rank) bool {
	if r.held != b.held {
		return r.held > b.held
	}
	if r.paying != b.paying {
		return r.paying
	}
	if c := r.weight.Cmp(b.weight); c != 0 {
		return c > 0
	}
	if r.txs != b.txs {
		return r.txs > b.txs
	}
	return r.seq < b.seq
}

// includes counts e's transactions whose tids (under the series hash sh) are
// in held.
func includes(sh hash.Func, e *credit.Entry, held map[hash.Hash]struct{}) int {
	if len(held) == 0 {
		return 0
	}
	n := 0
	for _, t := range e.Txs {
		if _, ok := held[t.TID(sh)]; ok {
			n++
		}
	}
	return n
}

// Pruned is what Prune dropped.
type Pruned struct {
	PoolEntries   int
	CreditEntries int
	Pending       int
}

// Prune bounds what each pool holds (D252): its histories to the selected
// one, KeepInactive inactive ones, any heavier than the selected one and
// every pool entry taken in since the last Prune (C7); its pending set to
// the credit entries that build, through pending entries only, on their
// credit's head in the selected history; and each credit chain to the
// entries a held pool entry or a pending entry names. Run it after the
// layers asked for since the last Prune have had time to arrive.
func (c *Series) Prune() Pruned {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out Pruned
	now := c.cfg.now()
	for _, p := range c.pools {
		// Pending entries past their age go first, in a quiet pool too.
		if aged := c.dropAged(p, now); aged > 0 {
			out.Pending += aged
			p.changed = true
		}
		if !p.changed {
			continue
		}
		fresh := p.fresh
		p.fresh = map[hash.Hash]struct{}{}
		p.loose = 0
		// The pool entries spared now are judged at the next Prune.
		p.changed = len(fresh) > 0
		out.PoolEntries += p.hist.PruneSparing(c.cfg.keepInactive(), func(ph hash.Hash) bool {
			_, ok := fresh[ph]
			return ok
		})
		out.Pending += c.prunePending(p)
		out.CreditEntries += c.dropChains(p)
	}
	if out.PoolEntries > 0 {
		for ph, k := range c.poolAt {
			if p := c.pools[k]; p == nil || !p.hist.Has(ph) {
				delete(c.poolAt, ph)
			}
		}
	}
	return out
}

// dropChains drops from each credit chain of p the entries no pending
// entry and no held pool entry names (C7), and forgets the chains left
// empty. It returns how many entries it dropped.
func (c *Series) dropChains(p *pool) int {
	n := 0
	for serial, ch := range p.chains {
		n += ch.Prune(func(m hash.Hash) bool {
			_, pend := p.pending[m]
			return pend || p.hist.Holds(layer.LevelCreditEntry, m)
		})
		if ch.Len() == 0 {
			delete(p.chains, serial)
		}
	}
	for m, serial := range p.serialOf {
		if ch := p.chains[serial]; ch == nil || !ch.Has(m) {
			delete(p.serialOf, m)
			delete(c.creditAt, m)
		}
	}
	return n
}

// PruneAged lets go the pending entries past PendingAge in every pool,
// then drops from the credit chains what nothing pending and no held pool
// entry names (C7). It is the age bound alone, for a node's timer
// (RED-206): it touches no pool history, spares the pool entries taken
// since the last Prune as before (it leaves the fresh set, the turned-away
// count and Prune's own work to Prune; C9.3, C23), and a pool it changes
// is judged in full at the next Prune. Pools with nothing pending past
// their age are only looked at.
func (c *Series) PruneAged() Pruned {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out Pruned
	now := c.cfg.now()
	for _, p := range c.pools {
		aged := c.dropAged(p, now)
		if aged == 0 {
			continue
		}
		out.Pending += aged
		p.changed = true
		out.CreditEntries += c.dropChains(p)
		c.dropIfEmpty(p)
	}
	return out
}

// dropIfEmpty forgets pool p if it holds nothing: no credit chain, no
// pool entry, nothing pending. A pool is made on the first item that
// names it, before that item's checks, so an item not taken (an orphan
// waiting on an ask, one over budget, an invalid one, a layer on a target
// not held) would otherwise leave a pool behind for good, and every pool
// kept is one more for Prune and the node's maps (RED-176). The pool is
// made again, the same, on the next item that names it.
func (c *Series) dropIfEmpty(p *pool) {
	if len(p.chains) == 0 && len(p.pending) == 0 && p.hist.Len() == 0 && len(p.fresh) == 0 {
		delete(c.pools, p.k)
	}
}

// TouchedPools returns the pools this series keeps a struct for: those
// holding a pool entry, a credit entry or a pending credit entry, in no
// order (RED-236, D624).
func (c *Series) TouchedPools() []uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]uint64, 0, len(c.pools))
	for k := range c.pools {
		out = append(out, k)
	}
	return out
}

// Touched returns the number of pools this series keeps a struct for
// (RED-176).
func (c *Series) Touched() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.pools)
}

// prunePending keeps the pending entries that build, through pending
// entries only, on their credit's head in the selected history. One the
// selected history includes no longer builds on its head, so it leaves the
// set too.
func (c *Series) prunePending(p *pool) int {
	if len(p.pending) == 0 {
		return 0
	}
	heads := p.hist.Heads()
	ok := make(map[hash.Hash]bool, len(p.pending))
	var builds func(m hash.Hash, e *credit.Entry) bool
	builds = func(m hash.Hash, e *credit.Entry) bool {
		if v, done := ok[m]; done {
			return v
		}
		ok[m] = false // a loop is impossible; this only guards the walk
		head, _ := heads.Head(e.Serial)
		v := e.Previous == head
		if !v {
			if prev, pend := p.pending[e.Previous]; pend {
				v = builds(e.Previous, prev)
			}
		}
		ok[m] = v
		return v
	}
	var drop []hash.Hash
	for m, e := range p.pending {
		if !builds(m, e) {
			drop = append(drop, m)
		}
	}
	for _, m := range drop {
		c.releasePending(p, m)
	}
	return len(drop)
}

// dropAged lets go the pending entries of p kept longer than PendingAge
// ago. Only an entry no pending entry builds on goes, so none is left
// without its previous one: they are taken newest first, so an aged
// chain goes from its tip back in one pass, and an aged entry under a
// younger child stays until that child goes (by age, Prune or eviction).
// It does not touch the credit chains: Prune then drops from them only
// what no held pool entry or pending entry names, so a credit entry a
// held pool entry names is kept (C7), and one let go is taken again when
// sent again. It returns how many it let go.
func (c *Series) dropAged(p *pool, now time.Time) int {
	age := c.cfg.pendingAge()
	if age < 0 || len(p.pending) == 0 {
		return 0
	}
	if now.Sub(p.oldest) < age {
		return 0 // nothing pending is old enough (ORANGE-085)
	}
	var aged []hash.Hash
	var oldest time.Time
	for m, t := range p.pendAt {
		if now.Sub(t) >= age {
			aged = append(aged, m)
		} else if oldest.IsZero() || t.Before(oldest) {
			oldest = t
		}
	}
	sort.Slice(aged, func(i, j int) bool { return p.pendSeq[aged[i]] > p.pendSeq[aged[j]] })
	dropped := 0
	for _, m := range aged {
		if _, leaf := p.leaves[m]; leaf {
			c.releasePending(p, m)
			dropped++
		} else if t := p.pendAt[m]; oldest.IsZero() || t.Before(oldest) {
			oldest = t // aged but kept under a younger child
		}
	}
	p.oldest = oldest
	return dropped
}

// leaf and unleaf add and remove pending entry m, of credit entry e, to
// and from the sets of entries no pending entry builds on.
func (p *pool) leaf(m hash.Hash, e *credit.Entry) {
	p.leaves[m] = struct{}{}
	addTo(p.byCredit, e.Serial, m)
	addTo(p.byPrev, e.Previous, m)
}

func (p *pool) unleaf(m hash.Hash, e *credit.Entry) {
	delete(p.leaves, m)
	dropFrom(p.byCredit, e.Serial, m)
	dropFrom(p.byPrev, e.Previous, m)
}

// addTo and dropFrom keep a set of pending entries per key.
func addTo[K comparable](sets map[K]map[hash.Hash]struct{}, k K, m hash.Hash) {
	set := sets[k]
	if set == nil {
		set = map[hash.Hash]struct{}{}
		sets[k] = set
	}
	set[m] = struct{}{}
}

func dropFrom[K comparable](sets map[K]map[hash.Hash]struct{}, k K, m hash.Hash) {
	if set := sets[k]; set != nil {
		if delete(set, m); len(set) == 0 {
			delete(sets, k)
		}
	}
}

// Extension is a page of a pool's selected history after an anchor
// (S6-08, D339).
type Extension struct {
	Entries []*poolentry.Entry
	Credits [][]*credit.Entry // the credit entries each lists
	More    bool              // the selected history holds more after them
	OnPath  bool              // the anchor is the root or on the selected history
	Weight  weight.Weight     // the selected history's weight
}

// TopK returns up to n of pool k's inactive histories' tips, heaviest
// first, and the selected history's weight: what a weight or top K
// request is answered with (S6-09, HD 5.10, 5.11, D340).
func (c *Series) TopK(k uint64, n int) ([]poolhist.Tip, weight.Weight, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.pool(k)
	if err != nil {
		return nil, weight.Zero, err
	}
	defer c.dropIfEmpty(p)
	return p.hist.TopK(n), p.hist.Weight(), nil
}

// Extension returns up to n pool entries of pool k's selected history
// after anchor (the pool root, or a pool entry), with what each lists,
// and the history's weight: what an extension request is answered with
// (HD 5.1). A pool this series holds nothing of has an empty history.
func (c *Series) Extension(k uint64, anchor hash.Hash, n int) (Extension, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, err := c.pool(k)
	if err != nil {
		return Extension{}, err
	}
	defer c.dropIfEmpty(p)
	var x Extension
	x.Entries, x.Credits, x.More, x.OnPath = p.hist.After(anchor, n)
	x.Weight = p.hist.Weight()
	return x, nil
}

// FindTx returns transaction tid when a pool of this Series holds it, in
// a pending credit entry or a held pool entry (S9-03, D502). It costs one
// lookup per held pool in the indexes kept for layers (pendTIDs and the
// pool history's targets), then a read of one pool's pending credit
// entries or of the credit entries of the pool entries holding tid.
func (c *Series) FindTx(tid hash.Hash) (*tx.Tx, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, p := range c.pools {
		if t, ok := p.hist.Tx(tid); ok {
			return t, true
		}
		if p.pendTIDs[tid] == 0 {
			continue
		}
		for _, e := range p.pending {
			for _, t := range e.Txs {
				if t.TID(c.h) == tid {
					return t, true
				}
			}
		}
	}
	return nil, false
}
