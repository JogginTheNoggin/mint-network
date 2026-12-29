// Package engine is the transport-independent core of a full node.
//
// The engine knows which series exist (from outside the network) and which
// pools the node follows. For every followed pool it keeps the tree of
// entries with the selected history (package history) and the pending
// transactions (package mempool), and a node-wide seen list. It takes in
// transactions, entries and layers, checks them, and says for each whether it
// was kept and must be forwarded. It also builds entries and adds layers for
// the node's own owner.
//
// The engine never touches the network. A transport (or a test, or a
// simulation) feeds it items and acts on its answers, which keeps the
// consensus-relevant logic in one place that is easy to test.
//
// The forwarding rules it applies:
//   - only items for followed pools are taken in;
//   - an item already on the seen list, or already held, is dropped;
//   - an item is listed as seen only once it has passed every check;
//   - data the node asked for (Requested) or read back from its own store
//     (Stored) is kept but never forwarded;
//   - entries and layers are forwarded whatever branch they are on.
//
// An Engine is safe for concurrent use.
package engine

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Errors returned by the engine, beyond those of the credit pools and the
// pending sets, which it passes through wrapped.
var (
	ErrUnknownSeries   = errors.New("engine: series not known")
	ErrNotFollowed     = errors.New("engine: pool not followed")
	ErrSeen            = errors.New("engine: already seen")
	ErrNoStrongerLayer = errors.New("engine: no layer found")
)

// Origin says how an item reached the node. It decides forwarding.
type Origin int

const (
	// Pushed: forwarded by a peer or sent by an unlisted node such as a
	// wallet. Kept items are forwarded.
	Pushed Origin = iota
	// Requested: received because the node asked for it. Never forwarded.
	Requested
	// Local: made by this node. Kept items are forwarded.
	Local
	// Stored: read back from this node's own store on start-up. Like
	// Requested, it skips the seen list and is never forwarded.
	Stored
)

// forwards reports whether kept items of this origin are forwarded.
func (o Origin) forwards() bool { return o == Pushed || o == Local }

// String names the origin.
func (o Origin) String() string {
	switch o {
	case Pushed:
		return "pushed"
	case Requested:
		return "requested"
	case Local:
		return "local"
	case Stored:
		return "stored"
	}
	return fmt.Sprintf("origin(%d)", int(o))
}

// PoolKey names one pool of one series.
type PoolKey struct {
	Series hash.Hash
	Index  uint64
}

// String returns "<series short>#<index>".
func (k PoolKey) String() string { return fmt.Sprintf("%s#%d", k.Series.Short(), k.Index) }

// Config holds the engine's node policy settings.
type Config struct {
	// MaxPending bounds each series' pending transactions per credit in
	// all (0: default).
	MaxPending int
	// PendingPerCredit bounds one credit's pending transactions (0:
	// mempool.DefaultPerCredit; S8-01).
	PendingPerCredit int
	// PendingTxAge is how long a pending transaction per credit is held
	// before PruneAgedCreditTx lets it go (0: creditpool.DefaultPendingAge;
	// below 0: no age bound; RED-209, D359). The node sets it from
	// credit.pending_age_seconds.
	PendingTxAge time.Duration
	// SeenSize is the size of the seen list (0: default).
	SeenSize int
	// Credit is applied to every series' credit pools (step 4c-2b).
	Credit creditpool.Config
	// Versions is applied to every explicit series' batch versions (step
	// 4d-3b-1).
	Versions seriesver.Config
}

// DefaultConfig returns the provisional defaults.
func DefaultConfig() Config {
	return Config{}
}

type follow struct {
	all   bool
	pools map[uint64]bool
	// except, with all, are the pools left out of the series (RED-050).
	except map[uint64]bool
	// batches are the batches followed by number (S7-01), each with the
	// most pools it may hold to be followed. A batch's pools are the
	// range of the batch in the series' selected batch version, read
	// each time, so after a switch to a version with other pools those
	// are followed without a restart (Black R56 D, D421).
	batches map[uint64]uint64
}

// has reports whether the rule follows pool k of a series of n pools by
// index or whole.
func (f *follow) has(k, n uint64) bool {
	return k < n && (f.pools[k] || (f.all && !f.except[k]))
}

// MaxSections is the number of separate sections a node announces as what
// it follows at most (a whole series is one, each pool of a series followed
// by pools is one): the wire's limit on a follow request. Batches followed
// by number share what the follow list's other sections leave of it
// (RED-217, D427); nodepolicy.MaxSections is this.
const MaxSections = 4096

// batchRef names a batch followed by number: its series and batch number.
type batchRef struct {
	series hash.Hash
	batch  uint64
}

// listedSectionsLocked counts the sections the follow rules take besides
// their batches: one for each series followed whole (all but its Except
// too), one for each pool followed by index (RED-217, D427).
func (e *Engine) listedSectionsLocked() uint64 {
	var n uint64
	for _, f := range e.follows {
		if f.all {
			n++
			continue
		}
		n += uint64(len(f.pools))
	}
	return n
}

// batchWalkLocked calls fn for every released batch followed by number,
// in the order the batches were named (FollowBatch), with its release in
// the series' selected version and whether it is followed, until fn
// returns false. A batch is followed while its pools fit: at most its
// rule's most, and at most what is left of one budget for all batch
// follows, MaxSections less the listed sections, after the batches
// before it. A batch past it is not followed; the batches after it still
// are while they fit (RED-217, D427). Only what this node follows
// changes: a version is still weighed through every one of its pools
// (C9, C13.2). sel gives each series' selected version: selectedLocked,
// or the versions a cache rebuild read (RED-218, D435).
func (e *Engine) batchWalkLocked(sel func(hash.Hash) *series.Series, fn func(ref batchRef, r series.Release, followed bool) bool) {
	if len(e.batchOrder) == 0 {
		return
	}
	var budget uint64
	if l := e.listedSectionsLocked(); l < MaxSections {
		budget = MaxSections - l
	}
	var used uint64
	for _, ref := range e.batchOrder {
		f := e.follows[ref.series]
		s := sel(ref.series)
		if f == nil || s == nil {
			continue
		}
		r, ok := s.ReleaseOf(ref.batch)
		if !ok {
			continue
		}
		c := r.Batch.PoolCount
		followed := c <= f.batches[ref.batch] && c <= budget-used
		if followed {
			used += c
		}
		if !fn(ref, r, followed) {
			return
		}
	}
}

// selSnap is one series' selected version as a batch cache was built
// from it, and how many batches that version held then.
type selSnap struct {
	id  hash.Hash
	sel *series.Series
	n   uint64
}

// poolRange is a followed batch's pools, as the selected version has it.
type poolRange struct{ start, count uint64 }

// batchCache is what batchWalkLocked gives, kept so a follow check is a
// lookup rather than a walk over every batch followed by number
// (RED-218, D435). It is built from the walk itself and is valid while
// its inputs are as they were: the follow rules (followGen, which
// followRule and AddSeries move, and the listed sections and the number
// of batches named, checked again) and, for each series a batch is
// named in, the selected version (the same series value) and the
// batches it holds (Batches, which every release taken moves). A
// change of any of them rebuilds it on the next read, so the answers
// are the walk's at that moment (C45.1, C45.2).
type batchCache struct {
	ok     bool
	gen    uint64
	listed uint64
	named  int
	sels   []selSnap
	// followed holds every released batch named by number the walk
	// reached, and whether it is followed.
	followed map[batchRef]bool
	// ranges are the followed batches' pools per series, in the order
	// named.
	ranges map[hash.Hash][]poolRange
	// notFollowed is BatchesNotFollowed's answer.
	notFollowed []BatchNotFollowed
}

// batchCacheLocked returns the batch cache, rebuilt first when any of
// its inputs changed. The holder's lock is taken under e.mu, never the
// other way (C45.4).
func (e *Engine) batchCacheLocked() *batchCache {
	c := &e.bcache
	if c.ok && c.gen == e.followGen && c.named == len(e.batchOrder) && c.listed == e.listedSectionsLocked() && e.selsSameLocked(c.sels) {
		return c
	}
	e.rebuildBatchCacheLocked()
	return c
}

// selsSameLocked reports whether every series in sels still selects the
// same version, holding the same number of batches.
func (e *Engine) selsSameLocked(sels []selSnap) bool {
	for _, x := range sels {
		s := e.selectedLocked(x.id)
		if s != x.sel {
			return false
		}
		if s != nil && s.Batches() != x.n {
			return false
		}
	}
	return true
}

// rebuildBatchCacheLocked walks the batches followed by number once and
// keeps what it gives. Each series' selected version and its batch count
// are read before the walk, and the walk reads those same versions, so a
// release or switch during it shows as a change on the next read.
func (e *Engine) rebuildBatchCacheLocked() {
	c := &e.bcache
	var sels []selSnap
	at := map[hash.Hash]*series.Series{}
	for _, ref := range e.batchOrder {
		if _, ok := at[ref.series]; ok {
			continue
		}
		s := e.selectedLocked(ref.series)
		at[ref.series] = s
		x := selSnap{id: ref.series, sel: s}
		if s != nil {
			x.n = s.Batches()
		}
		sels = append(sels, x)
	}
	listed := e.listedSectionsLocked()
	followed := map[batchRef]bool{}
	ranges := map[hash.Hash][]poolRange{}
	var nf []BatchNotFollowed
	var budget uint64
	if listed < MaxSections {
		budget = MaxSections - listed
	}
	var used uint64
	e.batchWalkLocked(func(id hash.Hash) *series.Series { return at[id] }, func(ref batchRef, r series.Release, ok bool) bool {
		followed[ref] = ok
		if ok {
			used += r.Batch.PoolCount
			ranges[ref.series] = append(ranges[ref.series], poolRange{start: r.Batch.StartPool, count: r.Batch.PoolCount})
			return true
		}
		room := min(e.follows[ref.series].batches[ref.batch], budget-used)
		nf = append(nf, BatchNotFollowed{Series: ref.series, Batch: ref.batch, Pools: r.Batch.PoolCount, Room: room})
		return true
	})
	*c = batchCache{ok: true, gen: e.followGen, listed: listed, named: len(e.batchOrder), sels: sels, followed: followed, ranges: ranges, notFollowed: nf}
}

// batchHasLocked reports whether pool k is in a batch rule f follows by
// number, as the selected version has the batch, and that batch is
// followed (batchWalkLocked, through the batch cache).
func (e *Engine) batchHasLocked(k PoolKey, f *follow) bool {
	if len(f.batches) == 0 {
		return false
	}
	c := e.batchCacheLocked()
	sel := e.selectedLocked(k.Series)
	if sel == nil {
		return false
	}
	b, ok := sel.BatchOfPool(k.Index)
	if !ok {
		return false
	}
	if _, ok := f.batches[b.Serial]; !ok {
		return false
	}
	return c.followed[batchRef{series: k.Series, batch: b.Serial}]
}

// eachBatchPoolLocked calls fn for every pool of the batches rule f of
// series id follows by number and that are followed (batchWalkLocked,
// through the batch cache), as the selected version has them, skipping
// any f has (followed by index or whole, of the n pools the series was
// opened with).
func (e *Engine) eachBatchPoolLocked(id hash.Hash, f *follow, n uint64, fn func(k uint64)) {
	if len(f.batches) == 0 {
		return
	}
	for _, r := range e.batchCacheLocked().ranges[id] {
		for i := uint64(0); i < r.count; i++ {
			if k := r.start + i; !f.has(k, n) {
				fn(k)
			}
		}
	}
}

// BatchNotFollowed is a batch named by number and released that the node
// does not follow, as the selected version has it: it holds Pools pools,
// and Room is what the follow list still held for it, the less of its
// rule's most and what the budget had left (RED-217, D427).
type BatchNotFollowed struct {
	Series      hash.Hash
	Batch       uint64
	Pools, Room uint64
}

// BatchesNotFollowed returns the batches named by number, in the order
// named, that are released and not followed because their pools do not
// fit (batchWalkLocked), as the selected versions have them now. It reads
// the batch cache, so a node may ask it often (RED-218, D435).
func (e *Engine) BatchesNotFollowed() []BatchNotFollowed {
	e.mu.Lock()
	defer e.mu.Unlock()
	nf := e.batchCacheLocked().notFollowed
	if len(nf) == 0 {
		return nil
	}
	return append([]BatchNotFollowed(nil), nf...)
}

// Engine is the core of a full node.
type Engine struct {
	mu     sync.Mutex
	cfg    Config
	series map[hash.Hash]*series.Series
	// byPool remembers which followed series a pool_id belongs to, once a
	// credit_id has been routed to it, so routing does not ask every
	// followed series again (ORANGE-060). It is a hint, checked on every
	// use and emptied at byPoolLimit pools (D244).
	byPool  map[hash.Hash]*series.Series
	follows map[hash.Hash]*follow
	// batchOrder is every batch followed by number, in the order first
	// named: the order they take the batch budget in (RED-217, D427).
	batchOrder []batchRef
	// followGen moves on every change of a follow rule (followRule) and
	// every series added; bcache is the batch walk's answers, rebuilt when
	// an input changed (RED-218, D435).
	followGen uint64
	bcache    batchCache
	// credits are each known series' credit pools: pool histories, credit
	// chains, pending credit entries and tally (step 4c-2b, D254).
	credits map[hash.Hash]*creditpool.Series
	// versions are each explicit series' batch versions, built once when
	// the series is added (step 4d-3b-1, D266; ORANGE-067 P3). They hold
	// rival releases beside the series the engine runs; since step 4d-3b-2
	// items and layers are weighed in them, and the node runs the chain
	// they select (node.switchVersions).
	versions map[hash.Hash]*seriesver.Holder
	// creditTx are each series' pending transactions per credit (S8-01,
	// D357), under ctMu, never under mu (credittx.go).
	ctMu     sync.Mutex
	creditTx map[hash.Hash]*mempool.Credits
	// dropped are the pending transactions the sets per credit let go of
	// as no longer valid or too old, under ctMu, until the node takes
	// them (TakeCreditDropped, CO-12d).
	dropped []Dropped
	seen    *Seen
	// failed is set, under mu, when a panic unwound out of a method that
	// changes a pool (D174); stopped is closed then.
	failed  error
	stopped chan struct{}
}

// ErrFailed is returned by every method that changes a pool once one of
// them panicked part way: the pool may be half changed, so the engine
// takes nothing more and the node must stop and rebuild from its stores,
// as it did when such a panic ended the process (Black's Round 28
// condition, D174).
var ErrFailed = errors.New("engine: stopped after an internal error while changing a pool; restart the node to rebuild it from its stores")

// New returns an engine that knows no series and follows nothing.
func New(cfg Config) *Engine {
	return &Engine{
		cfg:      cfg,
		series:   map[hash.Hash]*series.Series{},
		follows:  map[hash.Hash]*follow{},
		credits:  map[hash.Hash]*creditpool.Series{},
		versions: map[hash.Hash]*seriesver.Holder{},
		creditTx: map[hash.Hash]*mempool.Credits{},
		seen:     NewSeen(cfg.SeenSize),
		stopped:  make(chan struct{}),
	}
}

// Failed is closed once a method that changes a pool panicked part way
// (ErrFailed), or a read under the lock panicked (RED-085, D177). A node
// stops then, without compacting its stores.
func (e *Engine) Failed() <-chan struct{} { return e.stopped }

// failLocked fails the engine with panic value v, once. e.mu is held.
func (e *Engine) failLocked(v any) {
	if e.failed == nil {
		e.failed = fmt.Errorf("%w (%v)", ErrFailed, v)
		close(e.stopped)
	}
}

// under runs fn holding e.mu, and always releases it. A panic in fn fails
// the engine, releases the lock, and goes on up, so no caller that recovers it, such
// as the p2p work loop or the HTTP server, leaves the engine locked with
// Failed still open (RED-085, D177). With the engine failed, fn does not
// run and under returns false.
func (e *Engine) under(fn func()) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.failed != nil {
		return false
	}
	defer func() {
		if v := recover(); v != nil {
			e.failLocked(v)
			panic(v)
		}
	}()
	fn()
	return true
}

// Err returns ErrFailed, with the panic, once the engine has failed.
func (e *Engine) Err() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.failed
}

// AddSeries makes a series known. Series information comes from outside
// the network, never from peers.
func (e *Engine) AddSeries(s *series.Series) {
	e.mu.Lock()
	defer e.mu.Unlock()
	id := s.ID()
	e.series[id] = s
	e.followGen++
	if _, ok := e.versions[id]; !ok {
		// An implied series has one version of each batch: no holder.
		if hd, err := seriesver.New(s, e.cfg.Versions); err == nil {
			e.versions[id] = hd
		}
	}
	// A series with batch versions keeps its pools in them, the running
	// chain's included, so selection weighs every pool it holds; it has
	// no second copy here (Black's C13, D272).
	if _, ok := e.versions[id]; ok {
		return
	}
	if _, ok := e.credits[id]; !ok {
		e.credits[id] = creditpool.New(s, e.cfg.Credit, func(k uint64) bool {
			return e.Follows(PoolKey{Series: id, Index: k})
		})
	}
}

// Versions returns the batch versions of a known explicit series (step
// 4d-3b-1, D266). Call it without holding anything of the engine's; the
// holder takes no engine lock.
func (e *Engine) Versions(id hash.Hash) (*seriesver.Holder, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	hd, ok := e.versions[id]
	return hd, ok
}

// CreditPools returns the credit pools of a known series that has one
// version of each batch (an implied series): what the engine holds of its
// pool entries, credit entries and leveled layers (step 4c-2b, D254). They
// follow the pools the engine follows. A series with batch versions has
// none: its pools are in Versions, each version's own, and items go in
// through AddCreditEntry, AddPoolPage and AddLayer, which route to the one
// home of either kind (C13, D272). Call them without holding anything of
// the engine's; they take the engine's lock only to ask what it follows.
func (e *Engine) CreditPools(id hash.Hash) (*creditpool.Series, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	c, ok := e.credits[id]
	return c, ok
}

// Series returns a known series.
func (e *Engine) Series(id hash.Hash) (*series.Series, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	s, ok := e.series[id]
	return s, ok
}

// FollowSeries follows every pool of a known series.
func (e *Engine) FollowSeries(id hash.Hash) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.series[id]; !ok {
		return ErrUnknownSeries
	}
	f := e.followRule(id)
	f.all, f.except = true, nil
	return nil
}

// FollowsWhole reports whether a series is followed whole, perhaps but
// for some pools (FollowSeriesExcept).
func (e *Engine) FollowsWhole(id hash.Hash) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	f, ok := e.follows[id]
	return ok && f.all
}

// FollowSeriesExcept follows every pool of a known series but those in
// except. Followed with the rest, a pool is followed if any rule follows
// it: a whole follow without exceptions keeps every pool, and a pool
// followed by its index stays followed (RED-050, D154).
func (e *Engine) FollowSeriesExcept(id hash.Hash, except []uint64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	s, ok := e.series[id]
	if !ok {
		return ErrUnknownSeries
	}
	f := e.followRule(id)
	ex := map[uint64]bool{}
	for _, k := range except {
		if k >= s.PoolCount() {
			return fmt.Errorf("engine: pool %d out of range", k)
		}
		if !f.pools[k] && (!f.all || f.except[k]) {
			ex[k] = true
		}
	}
	f.all, f.except = true, ex
	return nil
}

// FollowPool follows one pool of a known series.
func (e *Engine) FollowPool(id hash.Hash, index uint64) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	s, ok := e.series[id]
	if !ok {
		return ErrUnknownSeries
	}
	if index >= s.PoolCount() {
		return fmt.Errorf("engine: pool %d out of range", index)
	}
	f := e.followRule(id)
	f.pools[index] = true
	delete(f.except, index)
	return nil
}

// FollowCredit follows one credit, which means following its whole pool, since
// the credit cannot be checked without it.
func (e *Engine) FollowCredit(id hash.Hash, serial uint64) error {
	e.mu.Lock()
	s, ok := e.series[id]
	e.mu.Unlock()
	if !ok {
		return ErrUnknownSeries
	}
	if serial >= s.Credits() {
		return fmt.Errorf("engine: serial %d out of range", serial)
	}
	return e.FollowPool(id, s.PoolOf(serial))
}

// followRule returns series id's follow rule, made when it has none. Every
// change of a rule goes through here, so it moves followGen and the batch
// cache is rebuilt on its next read (RED-218, D435).
func (e *Engine) followRule(id hash.Hash) *follow {
	e.followGen++
	f, ok := e.follows[id]
	if !ok {
		f = &follow{pools: map[uint64]bool{}}
		e.follows[id] = f
	}
	return f
}

// Follows reports whether the node follows a pool.
func (e *Engine) Follows(k PoolKey) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.followsLocked(k)
}

func (e *Engine) followsLocked(k PoolKey) bool {
	f, ok := e.follows[k.Series]
	if !ok {
		return false
	}
	return f.has(k.Index, e.series[k.Series].PoolCount()) || e.batchHasLocked(k, f)
}

// selectedLocked returns the series a batch follow resolves against: the
// selected batch version's series when the series has versions, else
// the series. The holder takes no engine lock, so this holds e.mu then
// the holder's, never the other way.
func (e *Engine) selectedLocked(id hash.Hash) *series.Series {
	if hd, ok := e.versions[id]; ok {
		return hd.Selected()
	}
	return e.series[id]
}

// FollowBatch follows batch b of a known series by number (S7-01): the
// pools of the batch in the series' selected version, read whenever the
// node asks what it follows, so a switch to a version with other pools
// follows those without a restart (D421). A version whose batch holds
// more than most pools is not followed through this rule (RED-205), and
// the batches followed by number share one budget, taken in the order
// they were first named here: MaxSections less the follow list's other
// sections. A batch past what is left of it is not followed, so what the
// node follows stays within what it announces whatever versions it
// selects (RED-217, D427). most must be at least 1.
func (e *Engine) FollowBatch(id hash.Hash, b, most uint64) error {
	if most == 0 {
		return fmt.Errorf("engine: batch %d: most is 0", b)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.series[id]; !ok {
		return ErrUnknownSeries
	}
	f := e.followRule(id)
	if f.batches == nil {
		f.batches = map[uint64]uint64{}
	}
	if _, ok := f.batches[b]; !ok {
		e.batchOrder = append(e.batchOrder, batchRef{series: id, batch: b})
	}
	f.batches[b] = most
	return nil
}

// FollowedPools returns every pool the node follows, by series id and then
// pool index.
func (e *Engine) FollowedPools() []PoolKey {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []PoolKey
	for id, f := range e.follows {
		s := e.series[id]
		for k := uint64(0); k < s.PoolCount(); k++ {
			if f.has(k, s.PoolCount()) {
				out = append(out, PoolKey{Series: id, Index: k})
			}
		}
		e.eachBatchPoolLocked(id, f, s.PoolCount(), func(k uint64) { out = append(out, PoolKey{Series: id, Index: k}) })
	}
	sortKeys(out)
	return out
}

// ListAll is the number of pools below which a series followed whole has
// every pool listed by ListedPools; from it on, only the pools followed by
// index or by batch, and the pools in use on the credit path, are
// (RED-046, D152; the pools in use read from the credit path since
// RED-236, D624). It limits nothing the node follows or accepts: a pool
// not listed is still followed.
const ListAll = 1 << 16

// ListedPools returns the pools to list, query, report or grind: every
// pool followed by its index, every pool of a series followed whole with
// fewer than ListAll pools, the pools of every batch followed, and, of a
// series of ListAll pools or more followed whole, the pools in use
// (PoolsInUse). So a series of very many pools followed whole is not
// listed pool by pool, and its grind jobs still find the pools they can
// work on. Sorted by series id and then pool index, each once.
func (e *Engine) ListedPools() []PoolKey {
	e.mu.Lock()
	var out []PoolKey
	var big []hash.Hash
	for id, f := range e.follows {
		s := e.series[id]
		switch {
		case f.all && s.PoolCount() < ListAll:
			for k := uint64(0); k < s.PoolCount(); k++ {
				if f.has(k, s.PoolCount()) {
					out = append(out, PoolKey{Series: id, Index: k})
				}
			}
		default:
			if f.all {
				big = append(big, id)
			}
			for k := range f.pools {
				if k < s.PoolCount() {
					out = append(out, PoolKey{Series: id, Index: k})
				}
			}
		}
		e.eachBatchPoolLocked(id, f, s.PoolCount(), func(k uint64) { out = append(out, PoolKey{Series: id, Index: k}) })
	}
	e.mu.Unlock()
	// The credit pools take the engine's lock to ask what it follows, so
	// they are read with it let go.
	for _, id := range big {
		ks := e.PoolsInUse(id)
		e.mu.Lock()
		if f, s := e.follows[id], e.series[id]; f != nil && s != nil {
			for _, k := range ks {
				if k < s.PoolCount() && f.has(k, s.PoolCount()) {
					out = append(out, PoolKey{Series: id, Index: k})
				}
			}
		}
		e.mu.Unlock()
	}
	sortKeys(out)
	return slices.Compact(out)
}

// PoolsInUse returns the pools of series id in use on the credit path, in
// no order and each once: those whose credit pools, under any held batch
// version of the selected chain, hold a pool entry, a credit entry or a
// pending credit entry, and those holding a pending transaction per
// credit (RED-236, D624).
func (e *Engine) PoolsInUse(id hash.Hash) []uint64 {
	seen := map[uint64]bool{}
	var out []uint64
	add := func(k uint64) {
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	hd, cp, err := e.poolsOf(id)
	if err != nil {
		return nil
	}
	var s *series.Series
	if hd != nil {
		s = hd.Selected()
		h := s.Hash()
		for _, r := range s.Releases() {
			if p, ok := hd.Pools(r.Batch.ID(h)); ok {
				for _, k := range p.TouchedPools() {
					add(k)
				}
			}
		}
	} else {
		s = cp.SeriesOf()
		for _, k := range cp.TouchedPools() {
			add(k)
		}
	}
	e.ctMu.Lock()
	if c, ok := e.creditTx[id]; ok {
		for _, m := range c.Held() {
			add(s.PoolOf(m.Serial))
		}
	}
	e.ctMu.Unlock()
	return out
}

// EachFollowedPoolOf calls fn for every pool of series id the node
// follows, in no set order, without listing them first. fn must not call
// the engine.
func (e *Engine) EachFollowedPoolOf(id hash.Hash, fn func(PoolKey)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	f, ok := e.follows[id]
	if !ok {
		return
	}
	s := e.series[id]
	e.eachBatchPoolLocked(id, f, s.PoolCount(), func(k uint64) { fn(PoolKey{Series: id, Index: k}) })
	if f.all {
		for k := uint64(0); k < s.PoolCount(); k++ {
			if f.has(k, s.PoolCount()) {
				fn(PoolKey{Series: id, Index: k})
			}
		}
		return
	}
	for k := range f.pools {
		if k < s.PoolCount() {
			fn(PoolKey{Series: id, Index: k})
		}
	}
}

// FollowedCount returns how many pools the node follows, without listing
// them.
func (e *Engine) FollowedCount() uint64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	var n uint64
	for id, f := range e.follows {
		s := e.series[id]
		e.eachBatchPoolLocked(id, f, s.PoolCount(), func(uint64) { n++ })
		if f.all {
			n += s.PoolCount() - uint64(len(f.except))
			continue
		}
		for k := range f.pools {
			if k < s.PoolCount() {
				n++
			}
		}
	}
	return n
}

// FollowedSeries returns the ids of the series the node follows a pool
// of, sorted.
func (e *Engine) FollowedSeries() []hash.Hash {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []hash.Hash
	for id, f := range e.follows {
		if f.all || len(f.pools) > 0 || len(f.batches) > 0 {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Compare(out[j]) < 0 })
	return out
}

func sortKeys(out []PoolKey) {
	sort.Slice(out, func(i, j int) bool {
		if c := out[i].Series.Compare(out[j].Series); c != 0 {
			return c < 0
		}
		return out[i].Index < out[j].Index
	})
}

// KeyOf returns the pool key of a transaction. It works out pool ids
// without the engine's lock, which a series far along an implied chain
// takes up to a stride of hashes for (RED-158, D242); the lock is held
// only to list the series.
func (e *Engine) KeyOf(t *tx.Tx) (PoolKey, error) {
	s, err := e.route(t.Credit)
	if err != nil {
		return PoolKey{}, err
	}
	return PoolKey{Series: s.ID(), Index: s.PoolOf(t.Credit.Serial)}, nil
}

// byPoolLimit bounds the pool-to-series index (ORANGE-060, D244): a peer
// can name any real pool of a followed series, so the index is emptied when
// it reaches this many pools instead of growing with the series.
const byPoolLimit = 1 << 16

// route returns the series of a credit_id (D241). Under the lock it reads
// the pool-to-series index and lists the series; it then asks, without the
// lock, the indexed series first and every series after a miss (RED-158,
// ORANGE-060, D244). The index is only a hint: CheckCredit runs on a hit,
// and a series no longer followed is never answered from it.
func (e *Engine) route(m series.CreditID) (*series.Series, error) {
	e.mu.Lock()
	hint := e.byPool[m.Pool]
	if hint != nil && e.series[hint.ID()] != hint {
		hint = nil
	}
	e.mu.Unlock()
	if hint != nil && tx.CheckCredit(hint, m) == nil {
		return hint, nil
	}
	// The series are listed only on a miss, so a hit costs the same at
	// any number of followed series (ORANGE-061).
	e.mu.Lock()
	ss := make([]*series.Series, 0, len(e.series))
	for _, s := range e.series {
		ss = append(ss, s)
	}
	e.mu.Unlock()
	s, err := seriesOf(ss, m)
	if err == nil {
		e.mu.Lock()
		if e.byPool == nil || len(e.byPool) >= byPoolLimit {
			e.byPool = map[hash.Hash]*series.Series{}
		}
		e.byPool[m.Pool] = s
		e.mu.Unlock()
	}
	return s, err
}

// seriesOf returns the series of ss whose pool of m's serial is m's pool
// (step 4a, D241). A credit_id names its pool, not its series, so each
// series is asked. When none holds it but one could, once the batch of
// that serial arrives, the transaction waits (tx.ErrWaiting): a batch
// this node does not have yet is never a reason to refuse. A serial no
// series can hold, or a pool none of them has, is ErrUnknownSeries.
// Neither is kept on the seen list, which TakeTx adds to only once a
// transaction is taken. It needs no lock: a series is safe to ask from
// many goroutines, so the caller lists them under e.mu (known) and asks
// here without it (RED-158).
func seriesOf(ss []*series.Series, m series.CreditID) (*series.Series, error) {
	waiting := false
	for _, s := range ss {
		switch err := tx.CheckCredit(s, m); {
		case err == nil:
			return s, nil
		case errors.Is(err, tx.ErrWaiting):
			waiting = true
		}
	}
	if waiting {
		return nil, fmt.Errorf("%w: no followed series holds pool %s yet", tx.ErrWaiting, m.Pool.Short())
	}
	return nil, ErrUnknownSeries
}

// PreverifyTx verifies the witness signatures of t ahead of TakeTx,
// holding the credit set's lock only to find, at the credit's head, the
// address each witness must satisfy (CO-12b, D617; it read the pool-wide
// pending pool before). A claim's are its outputs' addresses, verified
// whether or not its credit is claimed at the head (RED-233, D618). A caller that serializes items under its own lock
// calls it first, so items from several peers are checked on several
// cores and the checks under the lock find them remembered (ORANGE-004).
// A transaction whose owners it cannot find there (a pending input, a
// credit not held, a bad form) is left to TakeTx's full check: it is
// never refused here (C52.4). It changes no result (RED-009, D107).
func (e *Engine) PreverifyTx(t *tx.Tx) {
	k, err := e.KeyOf(t)
	if err != nil {
		return
	}
	cp, s, ok := e.creditHome(k.Series, t.Credit)
	if !ok {
		return
	}
	tid := t.TID(s.Hash())
	var owners []hash.Hash
	e.ctMu.Lock()
	switch {
	case e.creditSet(k.Series).Has(tid) || tx.CheckForm(s, t) != nil:
	case t.IsClaim():
		// TakeTx checks a claim's witnesses before any state rule, so it
		// verifies them even on a credit already claimed: verify them
		// here, off the lock, whatever the head says (RED-233, D618).
		owners = tx.ClaimOwners(t)
	default:
		_ = cp.AtHead(t.Credit.Serial, func(v tx.View) {
			if o, err := tx.Owners(v, t); err == nil {
				owners = o
			}
		})
	}
	e.ctMu.Unlock()
	if owners != nil {
		tx.Preverify(s, t, tid, owners)
	}
}

// MaxWarm is the most witnesses WarmStored checks in one call, well under
// the series' list of verified witnesses (policy.DefaultVerifiedSize), so
// what it remembers is still there when the records are taken in.
const MaxWarm = policy.DefaultVerifiedSize / 2

// WarmStored checks the witnesses of transactions read back from this
// node's own store, on every core, and remembers each that passes, so
// replaying them in order (TakeTx with Stored) finds them verified. It
// needs no owners, so it works ahead of the state the records build; each
// witness's address is still checked when the record is replayed, and a
// witness that fails is simply not remembered, so a tampered store is
// refused as before. It checks at most MaxWarm witnesses and never changes
// what any check returns (ORANGE-021).
func (e *Engine) WarmStored(txs []*tx.Tx) {
	type job struct {
		s   *series.Series
		w   policy.Witness
		tid hash.Hash
	}
	var jobs []job
	seen := map[hash.Hash]bool{} // a stored transaction and the entry holding it
	of := make([]*series.Series, len(txs))
	for i, t := range txs {
		of[i], _ = e.route(t.Credit) // without the lock (RED-158)
	}
	e.mu.Lock()
	for i, t := range txs {
		s := of[i]
		if s == nil {
			continue
		}
		if !e.followsLocked(PoolKey{Series: s.ID(), Index: s.PoolOf(t.Credit.Serial)}) {
			continue
		}
		tid := t.TID(s.Hash())
		if seen[tid] {
			continue
		}
		seen[tid] = true
		for _, w := range t.Witnesses {
			if len(jobs) == MaxWarm {
				break
			}
			jobs = append(jobs, job{s, w, tid})
		}
	}
	e.mu.Unlock()
	workers := min(runtime.GOMAXPROCS(0), len(jobs))
	if workers < 2 {
		return // on one core, replaying checks them anyway
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= len(jobs) {
					return
				}
				jobs[i].s.WarmWitness(jobs[i].w, jobs[i].tid)
			}
		}()
	}
	wg.Wait()
}

// TxResult reports what TakeTx did.
type TxResult struct {
	Key     PoolKey
	TID     hash.Hash
	Forward bool
}

// Grind says how a build or a layer searches: with which hasher, on how
// many goroutines, counting tries where. Package grind fills it from a
// device and the pool's hash (decision D109); the zero value is the CPU
// grinder for the series' hash on one goroutine.
type Grind struct {
	New     hash.NewHasher
	Workers int
	Tried   *atomic.Uint64
}

func (g Grind) hasher(s *series.Series) hash.NewHasher {
	if g.New != nil {
		return g.New
	}
	return hash.GrinderFor(s.Params().HashID)
}
