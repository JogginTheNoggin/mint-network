// Package seriesver holds the batch versions of one explicit series with
// their pools, routes each item to the version its pool id names, and
// selects a version by from(batch k) (Credit-series step 4d-3a; SB 7, 8;
// D263).
//
// Each held batch version keeps:
//
//   - the series under its chain (series.Version), so everything about it
//     is judged against that chain (Black's C4);
//   - a creditpool.Series over the pools of that batch alone, which
//     weighs every one of them whether or not the node follows it, since a
//     version's weight is its security and is never cut short (SB 8.1,
//     Black's C9.1).
//
// A pool id covers its batch id, so it names one batch version: items are
// routed by pool id, and after any change to a version's pools the
// version's pool weight is reported to batchver (SetPools), once per page
// (ORANGE-065 P3).
//
// What it promises its caller, for Black's C9 and C10:
//
//   - A release whose previous batch is not held is Missing, with that
//     batch to fetch. A version added or held again comes back with asks
//     for its batch layers and its pools (one WantPools ask, which the
//     caller pages with PoolIDs), so it is not judged lighter before they
//     arrive; Prune spares versions taken in since the last Prune
//     (batchver).
//   - An item whose pool id no held version has may be of a batch not yet
//     here (SB 8.2): it is Unknown, never invalid and nothing held (C10).
//     It first passes its own strength check, which needs no state and is
//     the same in every version, so a weak item is invalid wherever it
//     names (RED-168). The first such item for a pool id since the last
//     Prune asks for the batch holding it (WantBatchOf), from the sender
//     and then other peers under the chase budget; later ones wait on that
//     ask. The caller counts Unknown items per sender as junk, not as an
//     offence (D261).
//
// The pool ids of a batch are worked out lazily (RED-166, D264): at most
// Config.IndexPools of them when the release is taken, and the rest as the
// caller pages them with PoolIDs or IndexStep (RED-172, D273) or a credit
// entry names one by its serial. So one release costs bounded work under the lock whatever its
// pool count; a pool entry or layer of a pool not yet indexed waits, as
// Unknown, until its page is reached.
//   - A rival release is taken and weighed, never refused for being
//     another version (lifting Black's C1 in the library; the release path
//     moves to it in step 4d-3b).
//   - A switch (batchver.Switch) names the batch versions out and in: the
//     pools of every batch out are replaced and their transactions are void
//     (SB 7.4); the caller does that with PoolsOf.
//
// A Holder is safe for use by many goroutines.
package seriesver

import (
	"bytes"
	"errors"
	"slices"
	"sort"
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/batchver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// ErrOtherSeries is a release of another series.
var ErrOtherSeries = errors.New("seriesver: a release of another series")

// WantKind is what the caller is asked to fetch.
type WantKind int

// The kinds of Want.
const (
	// WantBatch: the release of the batch with this id.
	WantBatch WantKind = iota
	// WantBatchOf: the batch that holds the pool with this id, and the
	// sender's version chain up to it (C10).
	WantBatchOf
	// WantBatchLayers: the layers on the batch with this id (C9.3).
	WantBatchLayers
	// WantPools: the pool entries, credit entries and layers of every
	// pool of the batch with this id (C9.3), which the caller pages with
	// PoolIDs under the chase budget (G15.6): one ask per batch, whatever
	// its pool count (RED-166).
	WantPools
)

// Want is data to fetch by hash, from the sender and other peers.
type Want struct {
	Kind WantKind
	Hash hash.Hash
}

// Result is what an Add method did.
type Result struct {
	// Batch is the batch version the item went to, or the release's.
	Batch hash.Hash
	// Known: a release already held.
	Known bool
	// Missing: a release whose previous batch is not held; nothing held.
	Missing bool
	// Unknown: an item whose pool id no held version has; nothing held,
	// not invalid (C10).
	Unknown bool
	// Indexing: Unknown while a held version still has pool ids not
	// worked out (RED-172, D273). The pool may be one of them, so nothing
	// is asked of the network; the item is taken once IndexStep has
	// indexed its pool.
	Indexing bool
	// Pool is the version's creditpool result, for an item it took.
	Pool creditpool.Result
	// Outcome is batchver's, for a release taken in.
	Outcome batchver.Outcome
	// Switch is set when the selected batch chain changed.
	Switch *batchver.Switch
	// Want are the data to fetch (Pool.Want holds the pool's own asks).
	Want []Want
}

// Config is node policy.
type Config struct {
	// Pools is applied to each version's pools.
	Pools creditpool.Config
	// KeepVersions is how many inactive batch chains Prune keeps, besides
	// any heavier than the selected one and those taken in since the last
	// Prune. 0: DefaultKeepVersions; below 0: none.
	KeepVersions int
	// IndexPools is how many pool ids of a batch are worked out and
	// indexed when its release is taken, and the most one PoolIDs call
	// returns (RED-166). 0: DefaultIndexPools; held between 1 and
	// MaxIndexPools.
	IndexPools int
	// MaxAsked is how many unknown pool ids are asked about between two
	// Prunes; past it an Unknown item asks for nothing until the next
	// Prune (RED-168). 0: DefaultMaxAsked; held between 1 and
	// MaxMaxAsked.
	MaxAsked int
	// PruneAfter is how many versions taken off the selected chain since
	// the last Prune make PruneDue true, for a caller that prunes by count
	// rather than on each arrival (RED-169). 0: DefaultPruneAfter; held
	// between 1 and MaxPruneAfter.
	PruneAfter int
	// RememberDropped is how many batch ids Prune dropped are remembered
	// (Dropped), the oldest forgotten first (RED-169). 0:
	// DefaultRememberDropped; held between 1 and MaxRememberDropped.
	RememberDropped int
	// IndexRivals is how many pool ids, over all versions held, IndexStep
	// works out while a version off the selected chain still has some not
	// worked out (RED-172, D273). The selected chain's versions are
	// indexed whole whatever this is, as the running pools were before
	// D272; a rival's pools past it stay lazy (PoolIDs, a credit entry's
	// serial). 0: DefaultIndexRivals; held between 1 and MaxIndexRivals.
	IndexRivals int
}

// The defaults and bounds of Config.
const (
	DefaultKeepVersions = 4
	DefaultIndexPools   = 1024
	MaxIndexPools       = 1 << 16
	DefaultMaxAsked     = 4096
	MaxMaxAsked         = 1 << 20
	DefaultPruneAfter   = 64
	MaxPruneAfter       = 1 << 12

	DefaultRememberDropped = 4096
	MaxRememberDropped     = 1 << 20

	DefaultIndexRivals = 1 << 20
	MaxIndexRivals     = 1 << 26
)

func clamp(v, def, max int) int {
	switch {
	case v == 0:
		return def
	case v < 1:
		return 1
	case v > max:
		return max
	}
	return v
}

// Holder is the batch versions of one explicit series.
type Holder struct {
	base *series.Series
	cfg  Config
	h    hash.Func

	mu   sync.Mutex
	bv   *batchver.Versions
	vers map[hash.Hash]*ver // by batch id
	// bySerial holds the same versions by batch number, so the versions
	// of one number are found without walking every version (RED-189).
	bySerial map[uint64][]*ver
	byPool   map[hash.Hash]poolRef  // by pool id, the pools indexed
	large    map[*ver]struct{}      // versions with pools not yet indexed
	asked    map[hash.Hash]struct{} // unknown pool ids asked about since the last Prune
	// dropped are the batch ids Prune dropped, oldest first, at most
	// RememberDropped (RED-169).
	dropped   map[hash.Hash]struct{}
	dropOrder []hash.Hash
	// layers are the batch layers counted, by batch id, for a node to
	// keep with its versions (step 4d-3b-2, D270).
	layers map[hash.Hash][]layer.Leveled
	seq    uint64 // versions taken in so far
	// gen counts changes to what survives a restart (the versions held
	// and their batch layers); ltip is TipOnLayers as of ltipGen
	// (RED-171, D273).
	gen     uint64
	ltip    hash.Hash
	ltipGen uint64
	// run is the tip of the chain the caller runs, as IndexStep last
	// named it; its versions are marked onRun.
	run hash.Hash
}

type poolRef struct {
	v *ver
	k uint64
}

type ver struct {
	id     hash.Hash
	r      series.Release
	seq    uint64 // order taken in, for Prune's memory of dropped ids
	parent *ver   // nil: batch 0
	s      *series.Series
	cp     *creditpool.Series
	pids   []hash.Hash // the pool ids of this batch indexed so far
	next   uint64      // pools StartPool to StartPool+next-1 are indexed
	onRun  bool        // on the chain the caller runs (IndexStep)
}

// count returns how many pools v's batch has.
func (v *ver) count() uint64 { return v.r.Batch.EndPool - v.r.Batch.StartPool + 1 }

// New returns the versions of the explicit series base, holding the chain
// base holds as the selected one. It returns series.ErrOneVersion for a
// series whose batch fields follow: each of its batches has one version.
func New(base *series.Series, cfg Config) (*Holder, error) {
	if _, err := base.Version(nil); err != nil {
		return nil, err
	}
	hd := &Holder{
		base: base, cfg: cfg, h: base.Hash(),
		bv:   batchver.New(base, hash.Zero, tally.New(base.Hash(), base.MinLayerStrength())),
		vers: map[hash.Hash]*ver{}, bySerial: map[uint64][]*ver{}, byPool: map[hash.Hash]poolRef{},
		large: map[*ver]struct{}{}, asked: map[hash.Hash]struct{}{},
	}
	hd.cfg.IndexPools = clamp(cfg.IndexPools, DefaultIndexPools, MaxIndexPools)
	hd.cfg.MaxAsked = clamp(cfg.MaxAsked, DefaultMaxAsked, MaxMaxAsked)
	hd.cfg.PruneAfter = clamp(cfg.PruneAfter, DefaultPruneAfter, MaxPruneAfter)
	hd.cfg.RememberDropped = clamp(cfg.RememberDropped, DefaultRememberDropped, MaxRememberDropped)
	hd.cfg.IndexRivals = clamp(cfg.IndexRivals, DefaultIndexRivals, MaxIndexRivals)
	hd.dropped = map[hash.Hash]struct{}{}
	hd.layers = map[hash.Hash][]layer.Leveled{}
	for _, r := range base.Releases() {
		if _, err := hd.addRelease(r); err != nil {
			return nil, err
		}
	}
	return hd, nil
}

// AddRelease takes in a release of a batch version: checked against the
// chain it names (series.Version), held with its pools and weighed. A
// rival version is taken like any other (never ErrOtherVersion). An error
// is the release's own invalidity, or ErrOtherSeries.
func (hd *Holder) AddRelease(r series.Release) (Result, error) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.addRelease(r)
}

func (hd *Holder) addRelease(r series.Release) (Result, error) {
	b := r.Batch
	if b.Series != hd.base.ID() {
		return Result{}, ErrOtherSeries
	}
	id := b.ID(hd.h)
	if _, ok := hd.vers[id]; ok {
		return Result{Batch: id, Known: true, Outcome: batchver.Known}, nil
	}
	var parent *ver
	if b.Serial > 0 {
		var ok bool
		if parent, ok = hd.vers[b.Previous]; !ok {
			return Result{Batch: id, Missing: true, Want: []Want{{Kind: WantBatch, Hash: b.Previous}}}, nil
		}
	}
	hd.seq++
	v := &ver{id: id, r: r, parent: parent, seq: hd.seq}
	// The parent's series is the chain up to b's previous, so b's series
	// extends it: checked against it as series.Version would, without
	// building the chain again (ORANGE-067).
	var s *series.Series
	var err error
	if parent == nil {
		s, err = hd.base.Version([]series.Release{r})
	} else {
		s, err = parent.s.Extend(r)
	}
	if err != nil {
		return Result{}, err
	}
	v.s = s
	first, last := b.StartPool, b.EndPool
	// Every pool of the batch is weighed, followed or not (SB 8.1, C9.1).
	v.cp = creditpool.New(s, hd.cfg.Pools, func(k uint64) bool { return k >= first && k <= last })
	out, sw, err := hd.bv.Add(b)
	if err != nil {
		return Result{}, err
	}
	hd.vers[id] = v
	hd.bySerial[v.r.Batch.Serial] = append(hd.bySerial[v.r.Batch.Serial], v)
	hd.gen++
	delete(hd.dropped, id) // held again; its place in dropOrder is skipped
	// At most IndexPools pool ids now; the rest as they are paged or
	// named (RED-166).
	hd.indexTo(v, uint64(hd.cfg.IndexPools))
	if v.next < v.count() {
		hd.large[v] = struct{}{}
	}
	return Result{Batch: id, Outcome: out, Switch: sw, Want: []Want{
		{Kind: WantBatchLayers, Hash: id}, {Kind: WantPools, Hash: id}}}, nil
}

// index adds pool k of v (an index from v's StartPool) to byPool.
func (hd *Holder) index(v *ver, i uint64) hash.Hash {
	k := v.r.Batch.StartPool + i
	pid := v.s.PoolID(k)
	if _, ok := hd.byPool[pid]; !ok {
		hd.byPool[pid] = poolRef{v, k}
		v.pids = append(v.pids, pid)
		delete(hd.asked, pid)
	}
	return pid
}

// indexTo indexes v's pools up to index n (at most its count).
func (hd *Holder) indexTo(v *ver, n uint64) {
	n = min(n, v.count())
	for ; v.next < n; v.next++ {
		hd.index(v, v.next)
	}
	if v.next == v.count() {
		delete(hd.large, v)
	}
}

// PoolIDs returns the pool ids of pools from to from+n-1 (indexes from
// the batch's StartPool) of batch version id, at most Config.IndexPools
// of them, and indexes them, so items of those pools are routed. The
// caller pages a WantPools ask with it (RED-166). It returns nil when id
// is not held or from is past the batch's pools.
func (hd *Holder) PoolIDs(id hash.Hash, from, n uint64) []hash.Hash {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, ok := hd.vers[id]
	if !ok || from >= v.count() {
		return nil
	}
	n = min(n, uint64(hd.cfg.IndexPools), v.count()-from)
	out := make([]hash.Hash, 0, n)
	for i := from; i < from+n; i++ {
		out = append(out, hd.index(v, i))
	}
	if from <= v.next {
		hd.indexTo(v, from+n)
	}
	return out
}

// route returns the version holding pool id pid and the pool's number,
// or nil when no held version has it indexed.
func (hd *Holder) route(pid hash.Hash) (*ver, uint64, bool) {
	ref, ok := hd.byPool[pid]
	return ref.v, ref.k, ok
}

// routeSerial is route for an item that also names a credit serial: a
// pool not yet indexed of a version with many pools is found from the
// serial, by the versions whose batch holds that pool (RED-166).
func (hd *Holder) routeSerial(pid hash.Hash, serial uint64) (*ver, uint64, bool) {
	if v, k, ok := hd.route(pid); ok {
		return v, k, true
	}
	k := hd.base.PoolOf(serial)
	for v := range hd.large {
		if b := v.r.Batch; k >= b.StartPool && k <= b.EndPool && v.s.PoolID(k) == pid {
			hd.index(v, k-b.StartPool)
			return v, k, true
		}
	}
	return nil, 0, false
}

// unknown is the result for an item whose pool id no held version has
// indexed (C10): it asks for the batch holding pid only the first time
// since the last Prune, and only while fewer than MaxAsked are asked
// (RED-168). The caller has checked the item's own strength.
func (hd *Holder) unknown(pid hash.Hash) Result {
	r := Result{Unknown: true}
	if hd.nextToIndex() != nil {
		// The pool may be one not yet indexed of a batch held, maybe
		// one the node runs: no batch is asked for while IndexStep has
		// more to do (RED-172, D273).
		r.Indexing = true
		return r
	}
	if _, ok := hd.asked[pid]; !ok && len(hd.asked) < hd.cfg.MaxAsked {
		hd.asked[pid] = struct{}{}
		r.Want = []Want{{Kind: WantBatchOf, Hash: pid}}
	}
	return r
}

// reweigh reports v's pool weight to batchver.
func (hd *Holder) reweigh(v *ver) *batchver.Switch {
	_, sw := hd.bv.SetPools(v.id, v.cp.Weight())
	return sw
}

// AddCreditEntry routes credit entry e by its pool id to the version that
// holds that pool and takes it in there (creditpool.AddCreditEntry).
func (hd *Holder) AddCreditEntry(e *credit.Entry, from creditpool.Sender) (Result, error) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, _, ok := hd.routeSerial(e.Pool, e.Serial)
	if !ok {
		// Its own work first: weak, it is invalid in every version.
		if credit.HashOf(hd.h, e.Pool, e.Serial, e.Previous, e.TIDs(hd.h), e.Nonce).Strength() < hd.base.MinEntryStrength() {
			return Result{}, credit.ErrWeak
		}
		return hd.unknown(e.Pool), nil
	}
	r, err := v.cp.AddCreditEntry(e, from)
	return Result{Batch: v.id, Pool: r}, err
}

// AddPoolEntry routes pool entry e by its pool id and takes it in there,
// then reweighs that version.
func (hd *Holder) AddPoolEntry(e *poolentry.Entry, from creditpool.Sender) (Result, error) {
	rs, err := hd.AddPoolPage([]*poolentry.Entry{e}, from)
	if len(rs) == 0 {
		return Result{}, err
	}
	return rs[0], err
}

// AddPoolPage routes a page of pool entries of one pool, oldest first, and
// takes them in together (creditpool.AddPoolPage), reweighing the version
// once for the page (ORANGE-065 P3). The batch switch, if any, is on the
// last result.
func (hd *Holder) AddPoolPage(page []*poolentry.Entry, from creditpool.Sender) ([]Result, error) {
	if len(page) == 0 {
		return nil, nil
	}
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, k, ok := hd.route(page[0].Pool)
	if !ok {
		if page[0].Hash(hd.h).Strength() < hd.base.MinEntryStrength() {
			return nil, poolentry.ErrWeak
		}
		return []Result{hd.unknown(page[0].Pool)}, nil
	}
	prs, err := v.cp.AddPoolPage(k, page, from)
	out := make([]Result, len(prs))
	for i, r := range prs {
		out[i] = Result{Batch: v.id, Pool: r}
	}
	if len(out) > 0 {
		out[len(out)-1].Switch = hd.reweigh(v)
	}
	return out, err
}

// AddLayer routes leveled layer l on a target of the pool with id pid and
// takes it in there, then reweighs that version. A batch layer goes to
// AddBatchLayer.
func (hd *Holder) AddLayer(pid hash.Hash, l layer.Leveled) (Result, bool, error) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, k, ok := hd.route(pid)
	if !ok {
		if l.Strength(hd.h) < hd.base.MinLayerStrength() {
			return Result{}, false, tally.ErrWeak
		}
		return hd.unknown(pid), false, nil
	}
	r, counted, err := v.cp.AddLayer(k, l)
	res := Result{Batch: v.id, Pool: r}
	if counted && err == nil && !r.Known {
		res.Switch = hd.reweigh(v)
	}
	return res, counted, err
}

// AddBatchLayer counts batch layer l when its batch is held (G9.2); a
// layer on a batch not held is dropped, never kept as seen (C9.3).
func (hd *Holder) AddBatchLayer(l layer.Leveled) (bool, *batchver.Switch, error) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	counted, sw, err := hd.bv.AddLayer(l)
	if counted && err == nil {
		hd.layers[l.Target] = append(hd.layers[l.Target], l)
		hd.gen++
	}
	return counted, sw, err
}

// TipOnLayers returns the tip of the chain the versions select on what a
// node keeps over a restart, the versions held and their batch layers,
// with no pool weight, as a start that runs the selected chain would
// select (RED-171, D273). Pool items are held in memory only until they
// are kept in the node's stores (G12.1), so a switch the pools decide
// would be undone by the reload it needs: a node switches only when this
// tip and Tip agree. The versions are added with the selected chain
// first, so ties keep it, as on a start where node.json runs it. It is
// worked out again only after a version or a batch layer is added or a
// Prune, at a cost of the versions held and their batch layers.
func (hd *Holder) TipOnLayers() hash.Hash {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	if hd.ltipGen == hd.gen+1 {
		return hd.ltip
	}
	bv := batchver.New(hd.base, hash.Zero, tally.New(hd.h, hd.base.MinLayerStrength()))
	added := make(map[*ver]bool, len(hd.vers))
	for k := uint64(0); ; k++ {
		_, id, ok := hd.bv.Selected(k)
		if !ok {
			break
		}
		v, ok := hd.vers[id]
		if !ok {
			break
		}
		if _, _, err := bv.Add(v.r.Batch); err != nil {
			break
		}
		added[v] = true
	}
	rest := make([]*ver, 0, len(hd.vers)-len(added))
	for _, v := range hd.vers {
		if !added[v] {
			rest = append(rest, v)
		}
	}
	// Parents before children, then in the order taken.
	sort.Slice(rest, func(i, j int) bool {
		a, b := rest[i].r.Batch.Serial, rest[j].r.Batch.Serial
		if a != b {
			return a < b
		}
		return rest[i].seq < rest[j].seq
	})
	for _, v := range rest {
		_, _, _ = bv.Add(v.r.Batch)
	}
	ids := make([]hash.Hash, 0, len(hd.layers))
	for id := range hd.layers {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Compare(ids[j]) < 0 })
	for _, id := range ids {
		for _, l := range hd.layers[id] {
			_, _, _ = bv.AddLayer(l)
		}
	}
	hd.ltip, hd.ltipGen = bv.Tip(), hd.gen+1
	return hd.ltip
}

// IndexStep works out the pool ids of the next IndexPools pools of a held
// version that has some not yet worked out, and reports whether it has
// more to do (RED-172, D273). run is the tip of the chain the caller
// runs, which may not be the selected one (RED-171): the versions of that
// chain and of the selected one come first and are indexed whole, then
// the rivals' while fewer than IndexRivals pool ids are indexed. The
// caller calls it again, outside any lock of its own, until it reports
// false; each call holds the Holder's lock for bounded work (RED-166).
func (hd *Holder) IndexStep(run hash.Hash) bool {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	if run != hd.run {
		for v := hd.vers[hd.run]; v != nil; v = v.parent {
			v.onRun = false
		}
		for v := hd.vers[run]; v != nil; v = v.parent {
			v.onRun = true
		}
		hd.run = run
	}
	v := hd.nextToIndex()
	if v == nil {
		return false
	}
	n := uint64(hd.cfg.IndexPools)
	if !hd.whole(v) {
		n = min(n, uint64(hd.cfg.IndexRivals-len(hd.byPool)))
	}
	hd.indexTo(v, v.next+n)
	return hd.nextToIndex() != nil
}

// whole reports whether v is indexed whole: on the chain run or the
// selected chain.
func (hd *Holder) whole(v *ver) bool { return v.onRun || hd.bv.IsSelected(v.id) }

// nextToIndex returns the version IndexStep works on next: one on the
// chain run or the selected chain with pools not yet indexed, else the
// oldest such rival while fewer than IndexRivals pool ids are indexed,
// else nil.
func (hd *Holder) nextToIndex() *ver {
	var rival *ver
	for v := range hd.large {
		if hd.whole(v) {
			return v
		}
		if rival == nil || v.seq < rival.seq {
			rival = v
		}
	}
	if rival == nil || len(hd.byPool) >= hd.cfg.IndexRivals {
		return nil
	}
	return rival
}

// Indexing reports whether IndexStep has more to do.
func (hd *Holder) Indexing() bool {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.nextToIndex() != nil
}

// BatchLayers returns the batch layers counted on the versions held, by
// batch id and then as counted: what a node keeps with its versions, so
// it selects the same chain after a restart (D270).
func (hd *Holder) BatchLayers() []layer.Leveled {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	ids := make([]hash.Hash, 0, len(hd.layers))
	for id := range hd.layers {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Compare(ids[j]) < 0 })
	var out []layer.Leveled
	for _, id := range ids {
		out = append(out, hd.layers[id]...)
	}
	return out
}

// Selected returns the series under the selected chain, or the base when
// nothing is held.
func (hd *Holder) Selected() *series.Series {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	if v, ok := hd.vers[hd.bv.Tip()]; ok {
		return v.s
	}
	return hd.base
}

// Tip returns the selected chain's newest batch id.
func (hd *Holder) Tip() hash.Hash {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.bv.Tip()
}

// Has reports whether batch version id is held.
func (hd *Holder) Has(id hash.Hash) bool {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	_, ok := hd.vers[id]
	return ok
}

// PoolsOf returns every pool id of batch version id, for replacing them
// and voiding their transactions after a switch (SB 7.4). They are
// worked out without the Holder's lock (RED-166); for a batch of many
// pools, PoolIDs pages them.
func (hd *Holder) PoolsOf(id hash.Hash) []hash.Hash {
	hd.mu.Lock()
	v, ok := hd.vers[id]
	hd.mu.Unlock()
	if !ok {
		return nil
	}
	// By count, not k <= EndPool: a batch that ends at the last pool id,
	// 2^64 − 1, would never end the loop (Blue R56 C).
	n := v.count()
	out := make([]hash.Hash, 0, n)
	for i := uint64(0); i < n; i++ {
		out = append(out, v.s.PoolID(v.r.Batch.StartPool+i))
	}
	return out
}

// PoolCount returns the number of pools of held batch version id
// (C22, D325).
func (hd *Holder) PoolCount(id hash.Hash) (uint64, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, ok := hd.vers[id]
	if !ok {
		return 0, false
	}
	return v.count(), true
}

// PoolIDsAt returns the pool ids of pools from to from+n-1 (indexes from
// the batch's StartPool) of batch version id, working out only those,
// and indexing none: a caller pages a batch of any size within its own
// budget (C22, D325). It returns nil when id is not held or from is past
// the batch's pools.
func (hd *Holder) PoolIDsAt(id hash.Hash, from, n uint64) []hash.Hash {
	hd.mu.Lock()
	v, ok := hd.vers[id]
	hd.mu.Unlock()
	if !ok || from >= v.count() {
		return nil
	}
	n = min(n, v.count()-from)
	start := v.r.Batch.StartPool + from
	out := make([]hash.Hash, 0, n)
	for k := start; k < start+n; k++ {
		out = append(out, v.s.PoolID(k))
	}
	return out
}

// Release returns the release of held batch version id, checked when it
// was taken (RED-170).
func (hd *Holder) Release(id hash.Hash) (series.Release, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, ok := hd.vers[id]
	if !ok {
		return series.Release{}, false
	}
	return v.r, true
}

// unindexSerial drops v from bySerial.
func (hd *Holder) unindexSerial(v *ver) {
	k := v.r.Batch.Serial
	vs := slices.DeleteFunc(hd.bySerial[k], func(o *ver) bool { return o == v })
	if len(vs) == 0 {
		delete(hd.bySerial, k)
	} else {
		hd.bySerial[k] = vs
	}
}

// VersionsOf returns the releases of every held version of batch k, by
// id, so a peer that asks for them a page at a time gets each once while
// the versions do not change (S6-05, D309).
func (hd *Holder) VersionsOf(k uint64) []series.Release {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	vs := slices.Clone(hd.bySerial[k])
	sort.Slice(vs, func(i, j int) bool { return vs[i].id.Compare(vs[j].id) < 0 })
	out := make([]series.Release, len(vs))
	for i, v := range vs {
		out[i] = v.r
	}
	return out
}

// Forked returns the batch numbers of which two or more versions are
// held, lowest first.
func (hd *Holder) Forked() []uint64 {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	var out []uint64
	for k, vs := range hd.bySerial {
		if len(vs) >= 2 {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// CountAt returns how many versions of batch number k are held.
func (hd *Holder) CountAt(k uint64) int {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return len(hd.bySerial[k])
}

// BatchOf returns the batch version holding the pool with id pid, among
// the pool ids indexed so far, so a node can answer a peer that asks
// which batch a pool id is of (WantBatchOf, step 6b, D278).
func (hd *Holder) BatchOf(pid hash.Hash) (hash.Hash, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, _, ok := hd.route(pid)
	if !ok {
		return hash.Hash{}, false
	}
	return v.id, true
}

// Stated returns this node's weight of held batch version id, from
// batch k on (batchver's from(batch k)), for a versions reply to state
// (S6-11, D329). A stated weight orders what a peer fetches first; it
// never decides a selection.
func (hd *Holder) Stated(id hash.Hash) (weight.Weight, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.bv.From(id)
}

// PoolNumber returns the pool number (the series' pool index) of the pool
// with id pid, among the pool ids indexed so far, so a batch-of answer
// can name it (S6-11, D329).
func (hd *Holder) PoolNumber(pid hash.Hash) (uint64, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	_, k, ok := hd.route(pid)
	return k, ok
}

// IndexPoolAt indexes the pool with id pid as pool number k of a held
// batch version, when one holding pool k has that id: one pool id worked
// out for each version whose pools include k, the rest of the batch left
// as it is (S6-11, D329). A peer's batch-of answer names k, so an item of
// a pool far into a large batch not yet indexed is routed at once,
// without paging the pool ids before it. It reports whether pid is
// indexed now; a k no held version has with that id indexes nothing.
func (hd *Holder) IndexPoolAt(pid hash.Hash, k uint64) bool {
	// The versions holding pool k are found under the lock; their pool
	// ids are worked out outside it (Black's R44 D note), and the one
	// that matches is indexed if it is still held.
	hd.mu.Lock()
	if _, ok := hd.byPool[pid]; ok {
		hd.mu.Unlock()
		return true
	}
	var cands []*ver
	for _, v := range hd.vers {
		start := v.r.Batch.StartPool
		if k >= start && k-start < v.count() {
			cands = append(cands, v)
		}
	}
	hd.mu.Unlock()
	for _, v := range cands {
		if v.s.PoolID(k) != pid {
			continue
		}
		hd.mu.Lock()
		defer hd.mu.Unlock()
		if _, ok := hd.byPool[pid]; ok {
			return true
		}
		if hd.vers[v.id] != v {
			return false // dropped meanwhile: nothing to index
		}
		hd.index(v, k-v.r.Batch.StartPool)
		return true
	}
	return false
}

// Leveled reports whether the target of l is held (a held batch, or a
// target with holders in the pool with id pid) and whether l is counted
// already (D315: what a bounty on a leveled target checks).
func (hd *Holder) Leveled(pid hash.Hash, l layer.Leveled) (held, counted bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	if l.Level == layer.LevelBatch {
		_, held = hd.bv.Get(l.Target)
		for _, x := range hd.layers[l.Target] {
			if x.Nonce == l.Nonce {
				return held, true
			}
		}
		return held, false
	}
	ver, _, ok := hd.route(pid)
	if !ok {
		return false, false
	}
	t := ver.cp.Tally()
	return t.Holders(l.Level, l.Target) > 0, t.Counted(l)
}

// LayersPage returns up to n nonces of the layers counted on target at
// level v, in the order they were counted, from position from, and
// whether more follow (S6-06, S6-07, D312). A batch layer's target is a
// batch id and pid is not read; any other level is looked up in the
// tally of the version whose pool has id pid. A pool or batch not held
// has none.
func (hd *Holder) LayersPage(pid hash.Hash, v layer.Level, target hash.Hash, from, n int) ([]uint64, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	if v == layer.LevelBatch {
		ls := hd.layers[target]
		if from < 0 || from >= len(ls) || n <= 0 {
			return nil, false
		}
		end := min(from+n, len(ls))
		out := make([]uint64, 0, end-from)
		for _, l := range ls[from:end] {
			out = append(out, l.Nonce)
		}
		return out, end < len(ls)
	}
	ver, _, ok := hd.route(pid)
	if !ok {
		return nil, false
	}
	return ver.cp.Tally().Page(v, target, from, n)
}

// CreditEntry returns the credit entry with hash m held in any version's
// pools (step 6b, D278).
func (hd *Holder) CreditEntry(m hash.Hash) (*credit.Entry, bool) {
	hd.mu.Lock()
	vs := make([]*ver, 0, len(hd.vers))
	for _, v := range hd.vers {
		vs = append(vs, v)
	}
	hd.mu.Unlock()
	for _, v := range vs {
		if e, ok := v.cp.CreditEntry(m); ok {
			return e, true
		}
	}
	return nil, false
}

// PoolEntry returns the pool entry with hash ph held in any version's
// pools (step 6b, D278).
func (hd *Holder) PoolEntry(ph hash.Hash) (*poolentry.Entry, bool) {
	hd.mu.Lock()
	vs := make([]*ver, 0, len(hd.vers))
	for _, v := range hd.vers {
		vs = append(vs, v)
	}
	hd.mu.Unlock()
	for _, v := range vs {
		if e, ok := v.cp.PoolEntry(ph); ok {
			return e, true
		}
	}
	return nil, false
}

// AllPools returns the creditpools of every batch version held, in no
// order (the address read by credit, D390, asks each which credits it
// holds).
func (hd *Holder) AllPools() []*creditpool.Series {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	out := make([]*creditpool.Series, 0, len(hd.vers))
	for _, v := range hd.vers {
		out = append(out, v.cp)
	}
	return out
}

// Pools returns the creditpool of batch version id.
func (hd *Holder) Pools(id hash.Hash) (*creditpool.Series, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, ok := hd.vers[id]
	if !ok {
		return nil, false
	}
	return v.cp, true
}

// Pruned is what Prune dropped.
type Pruned struct {
	Versions int
	Pools    creditpool.Pruned
	// Layers are the batch layers of the versions dropped (D272).
	Layers int
	// Dropped are the batch ids of the versions dropped, in the order they
	// were taken (D274).
	Dropped []hash.Hash
}

// Prune keeps the selected chain, KeepVersions inactive chains, any
// heavier than the selected one and every version taken in since the last
// Prune (batchver.Prune), drops the rest with their pools, and prunes the
// pools of the versions kept. A dropped version is fetched again when it
// is stated heavier (SB 8.3): pruning only delays.
func (hd *Holder) Prune() Pruned {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	out := Pruned{Versions: hd.bv.Prune(hd.keepVersions())}
	var gone []*ver
	for id, v := range hd.vers {
		if hd.bv.Has(id) {
			pr := v.cp.Prune()
			out.Pools.PoolEntries += pr.PoolEntries
			out.Pools.CreditEntries += pr.CreditEntries
			out.Pools.Pending += pr.Pending
			continue
		}
		gone = append(gone, v)
	}
	hd.dropGoneLocked(gone, &out)
	// An ask not answered by now may be asked again (pruning only
	// delays).
	clear(hd.asked)
	hd.gen++
	return out
}

// KeepVersions is how many inactive batch chains Prune keeps besides
// the selected chain, those heavier than it and those taken since the
// last Prune (S7-03).
func (hd *Holder) KeepVersions() int { return hd.keepVersions() }

// PoolsConfig is the configuration each version's pools take (S7-04).
func (hd *Holder) PoolsConfig() creditpool.Config { return hd.cfg.Pools }

// keepVersions is Config.KeepVersions as Prune reads it.
func (hd *Holder) keepVersions() int {
	switch keep := hd.cfg.KeepVersions; {
	case keep == 0:
		return DefaultKeepVersions
	case keep < 0:
		return 0
	default:
		return keep
	}
}

// PruneSome judges only the held versions ids by Prune's keep rules and
// drops those of them Prune would drop (batchver.PruneSome), with their
// pools, as Prune does; it starts no new Prune count and prunes no other
// version's pools, so the versions taken just before keep their grace
// (C9.3). A caller weighs versions taken again on a stated weight with it
// once their time to gain weight here is over (RED-194, D332, C23). A
// version of ids taken just now is not judged unless it was aged (Age).
func (hd *Holder) PruneSome(ids []hash.Hash) Pruned {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	out := Pruned{Versions: hd.bv.PruneSome(ids, hd.keepVersions())}
	if out.Versions == 0 {
		return out
	}
	var gone []*ver
	for _, id := range ids {
		if v, ok := hd.vers[id]; ok && !hd.bv.Has(id) {
			gone = append(gone, v)
		}
	}
	hd.dropGoneLocked(gone, &out)
	hd.gen++
	return out
}

// dropGoneLocked forgets the versions gone, which the batch versions no
// longer hold, and their pools and layers, remembering each as dropped,
// and adds them to out. hd.mu is held.
func (hd *Holder) dropGoneLocked(gone []*ver, out *Pruned) {
	// Remembered in the order they were taken, so the newest dropped are
	// the ones kept past RememberDropped, whatever the map's order.
	sort.Slice(gone, func(i, j int) bool { return gone[i].seq < gone[j].seq })
	for _, v := range gone {
		id := v.id
		delete(hd.vers, id)
		hd.unindexSerial(v)
		delete(hd.large, v)
		out.Layers += len(hd.layers[id])
		out.Dropped = append(out.Dropped, id)
		delete(hd.layers, id)
		hd.remember(id)
		for _, pid := range v.pids {
			if hd.byPool[pid].v == v {
				delete(hd.byPool, pid)
			}
		}
	}
}

// PrunePools prunes the pools of batch version id alone
// (creditpool.Prune), as Prune does for every version kept, for a caller
// that prunes a version when its pools report PruneDue, or after taking
// its kept items in again on start (RED-173, D275). It reports false when
// id is not held.
func (hd *Holder) PrunePools(id hash.Hash) (creditpool.Pruned, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	v, ok := hd.vers[id]
	if !ok {
		return creditpool.Pruned{}, false
	}
	return v.cp.Prune(), true
}

// PruneAgedPools runs the pending age bound alone (creditpool's
// PruneAged) on every held version's pools, for a node's timer (RED-206),
// and returns the versions whose pools let something go. It drops no
// version and no pool history (C9.3, C23).
func (hd *Holder) PruneAgedPools() []hash.Hash {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	var out []hash.Hash
	for id, v := range hd.vers {
		if pr := v.cp.PruneAged(); pr.Pending+pr.CreditEntries > 0 {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return bytes.Compare(out[i][:], out[j][:]) < 0 })
	return out
}

// remember adds batch id to the dropped set, forgetting the oldest past
// RememberDropped.
func (hd *Holder) remember(id hash.Hash) {
	if _, ok := hd.dropped[id]; ok {
		return
	}
	hd.dropped[id] = struct{}{}
	hd.dropOrder = append(hd.dropOrder, id)
	for len(hd.dropped) > hd.cfg.RememberDropped && len(hd.dropOrder) > 0 {
		delete(hd.dropped, hd.dropOrder[0])
		hd.dropOrder = hd.dropOrder[1:]
	}
	if len(hd.dropOrder) > 2*hd.cfg.RememberDropped {
		// Ids held again leave stale places; compact them away.
		live := hd.dropOrder[:0]
		for _, x := range hd.dropOrder {
			if _, ok := hd.dropped[x]; ok {
				live = append(live, x)
			}
		}
		hd.dropOrder = live
	}
}

// Dropped reports whether Prune dropped batch version id and it is not
// held again, among the last RememberDropped dropped (RED-169). A caller
// takes a release sent again that is Dropped as already seen, not as new;
// it still takes the version through AddRelease when it is stated heavier
// (SB 8.3), so this only delays.
func (hd *Holder) Dropped(id hash.Hash) bool {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	_, ok := hd.dropped[id]
	return ok
}

// Undrop forgets that Prune dropped batch version id, so a release of it
// is taken through AddRelease again, not answered Dropped (C12.1, D330).
// A caller does it when a peer states the version heavier than the
// heaviest version of its batch held here: selection still reads no
// stated weight, and a later Prune drops the version again if it is not
// heavier by what the node holds. It reports whether id was dropped.
func (hd *Holder) Undrop(id hash.Hash) bool {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	_, ok := hd.dropped[id]
	delete(hd.dropped, id)
	return ok
}

// From returns from(batch k) of held version id: its weight plus that of
// every later batch on the heaviest held chain built on it (SB 7.2).
func (hd *Holder) From(id hash.Hash) (weight.Weight, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.bv.From(id)
}

// Age makes each held version of ids one the next Prune judges by its
// weight, not spared as just taken (batchver.Versions.Age, RED-194,
// D332). It returns how many of ids are held.
func (hd *Holder) Age(ids []hash.Hash) int {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	n := 0
	for _, id := range ids {
		if hd.bv.Age(id) {
			n++
		}
	}
	return n
}

// HeaviestAt returns the greatest weight from batch k on (Stated) among
// the held versions of batch number k, or zero with none (C12.1, D330).
func (hd *Holder) HeaviestAt(k uint64) weight.Weight {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	best := weight.Zero
	for id, v := range hd.vers {
		if v.r.Batch.Serial != k {
			continue
		}
		if w, ok := hd.bv.From(id); ok && w.Greater(best) {
			best = w
		}
	}
	return best
}

// PruneDue reports whether more versions were taken off the selected
// chain since the last Prune than Config.PruneAfter (RED-169).
func (hd *Holder) PruneDue() bool {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.bv.Loose() >= hd.cfg.PruneAfter
}

// Held returns the batch ids of every version held, parents before
// children and then in the order taken: the order a node takes their
// kept pool items in again on start (D274).
func (hd *Holder) Held() []hash.Hash {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	vs := make([]*ver, 0, len(hd.vers))
	for _, v := range hd.vers {
		vs = append(vs, v)
	}
	sort.Slice(vs, func(i, j int) bool {
		a, b := vs[i].r.Batch.Serial, vs[j].r.Batch.Serial
		if a != b {
			return a < b
		}
		return vs[i].seq < vs[j].seq
	})
	out := make([]hash.Hash, len(vs))
	for i, v := range vs {
		out[i] = v.id
	}
	return out
}

// Rivals returns the releases of the versions held off the selected
// chain, by batch number and then id, so each comes after the release it
// names as previous: what a node stores to take them in again on start
// (step 4d-3b-1, D266).
func (hd *Holder) Rivals() []series.Release {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.rivalsOf(hd.bv.Tip())
}

// RivalsOf is Rivals for the chain whose newest batch is tip, which may
// not be the selected one: a node runs the chain node.json names, and the
// versions select another on pool weight it does not keep over a restart
// without switching to it (RED-171, D273), so its rivals are the versions
// off the chain it runs.
func (hd *Holder) RivalsOf(tip hash.Hash) []series.Release {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	return hd.rivalsOf(tip)
}

func (hd *Holder) rivalsOf(tip hash.Hash) []series.Release {
	on := map[*ver]bool{}
	for v := hd.vers[tip]; v != nil; v = v.parent {
		on[v] = true
	}
	var vs []*ver
	for _, v := range hd.vers {
		if !on[v] {
			vs = append(vs, v)
		}
	}
	sort.Slice(vs, func(i, j int) bool {
		if a, b := vs[i].r.Batch.Serial, vs[j].r.Batch.Serial; a != b {
			return a < b
		}
		return vs[i].id.Compare(vs[j].id) < 0
	})
	out := make([]series.Release, len(vs))
	for i, v := range vs {
		out[i] = v.r
	}
	return out
}

// BatchFrom returns from(batch) of batch version id along the heaviest
// chain built on it (batchver.Versions.From) and whether it is on the
// selected chain, for a settlement read at the batch level (S8-06).
func (hd *Holder) BatchFrom(id hash.Hash) (from weight.Weight, selected, ok bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	from, ok = hd.bv.From(id)
	return from, ok && hd.bv.IsSelected(id), ok
}

// Version is one held batch version as the node's reads show it (S8-10,
// G21.2, D383): its release, whether it is on the selected chain, and its
// weights. Weight is weight(batch k), Layers plus Pools; From is
// from(batch k) along the heaviest held chain built on it, the weight
// batchver selects on (SB 7.2).
type Version struct {
	ID       hash.Hash
	Release  series.Release
	Selected bool
	Weight   weight.Weight
	Layers   weight.Weight
	Pools    weight.Weight
	From     weight.Weight
	// LayerCount is how many batch layers are counted on it.
	LayerCount int
	// Released: Release carries a checked witness. Every held version
	// has one; a batch implied by its series has none.
	Released bool
}

// version fills in held version v. The caller holds hd.mu.
func (hd *Holder) version(v *ver) Version {
	x := Version{ID: v.id, Release: v.r, Selected: hd.bv.IsSelected(v.id), LayerCount: len(hd.layers[v.id]), Released: true}
	x.Weight, _ = hd.bv.Weight(v.id)
	x.Layers, x.Pools, _ = hd.bv.Parts(v.id)
	x.From, _ = hd.bv.From(v.id)
	return x
}

// Versions returns every held version of batch k with its weights, by
// id: the selected one and its rivals (S8-10, S8-13, D383). It costs the
// versions of batch k plus, for each one off the selected chain, the
// versions built on it.
func (hd *Holder) Versions(k uint64) []Version {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	vs := slices.Clone(hd.bySerial[k])
	sort.Slice(vs, func(i, j int) bool { return vs[i].id.Compare(vs[j].id) < 0 })
	out := make([]Version, len(vs))
	for i, v := range vs {
		out[i] = hd.version(v)
	}
	return out
}

// Chain returns up to n versions of the selected chain from batch from
// on, oldest first, with their weights, and whether the chain holds more
// after them (S8-10, D383).
func (hd *Holder) Chain(from uint64, n int) ([]Version, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	var out []Version
	for k := from; ; k++ {
		_, id, ok := hd.bv.Selected(k)
		if !ok {
			return out, false
		}
		if len(out) >= n {
			return out, true
		}
		v, held := hd.vers[id]
		if !held {
			return out, false
		}
		out = append(out, hd.version(v))
	}
}

// BatchLayerStat returns the weight and the count of the batch layers
// counted on held version id (S8-10, D385).
func (hd *Holder) BatchLayerStat(id hash.Hash) (weight.Weight, int, bool) {
	hd.mu.Lock()
	defer hd.mu.Unlock()
	l, _, ok := hd.bv.Parts(id)
	return l, len(hd.layers[id]), ok
}
