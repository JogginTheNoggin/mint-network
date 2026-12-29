package node

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// The credit-path builder (S8-02, D360): the node builds a credit entry or
// a pool entry (engine.BuildCreditEntry, BuildPoolEntry), takes it in as
// its own item through AddCreditEntry or AddPoolPage, the full checks a
// peer's item has, and tells each credit item observer, so p2p passes it
// on as a credit-path item (types 15 and 16), never as type 11. The nonce
// is ground with neither the node's lock nor the engine's held.

// CreditItem is a credit-path item the node built and took in.
type CreditItem struct {
	Series hash.Hash
	// Exactly one of Credit, Pool and Layer is set.
	Credit *credit.Entry
	Pool   *poolentry.Entry
	// Layer is a leveled layer the node ground (S8-08), on a target of
	// the pool with id PoolID.
	Layer  *layer.Leveled
	PoolID hash.Hash
	// Hash is the item's hash (a layer's layer hash).
	Hash hash.Hash
}

// ObserveCreditItems registers f to receive each credit-path item the
// node builds and takes in from now on. f must return quickly.
func (n *Node) ObserveCreditItems(f func(CreditItem)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.creditObservers = append(n.creditObservers, f)
}

func (n *Node) emitCreditItem(it CreditItem) {
	n.mu.Lock()
	obs := slices.Clone(n.creditObservers)
	n.mu.Unlock()
	for _, f := range obs {
		f(it)
	}
}

// ErrNotTaken: the node built an item its own checks did not take in
// (Missing, Deferred or Unknown). It is never sent.
var ErrNotTaken = errors.New("node: the built item was not taken in")

// BuildCreditEntry builds credit m's next credit entry of series id from
// its pending transactions, for up to maxTries nonces, takes it in and
// passes it on. A credit the build settings leave out is
// nodepolicy.ErrNotBuilding (S8-03). It returns the entry and what taking it in did.
func (n *Node) BuildCreditEntry(ctx context.Context, id hash.Hash, m series.CreditID, maxTries uint64) (*credit.Entry, PoolsAdded, error) {
	if n.isClosed() {
		return nil, PoolsAdded{}, ErrClosed
	}
	if s, ok := n.eng.Series(id); ok {
		if err := n.Running().Build.BuildsCredit(id, s.PoolOf(m.Serial), m.Serial); err != nil {
			return nil, PoolsAdded{}, err
		}
	}
	e, eh, err := n.eng.BuildCreditEntry(ctx, id, m, 0, maxTries)
	if err != nil {
		return nil, PoolsAdded{}, err
	}
	res, err := n.AddCreditEntry(id, e, creditpool.Sender{})
	if err != nil {
		return e, res, err
	}
	if !builtTaken(res) {
		return e, res, ErrNotTaken
	}
	if !res.Results[0].Pool.Known {
		n.emitCreditItem(CreditItem{Series: id, Credit: e, Hash: eh})
	}
	return e, res, nil
}

// BuildPoolEntry builds the next pool entry of the pool with id pid of
// series id from the pending credit entries that extend its selected
// tip's heads, for up to maxTries nonces, takes it in and passes it on.
// Rivals on one head are ranked by the build settings' rule, and a pool
// they leave out is nodepolicy.ErrNotBuilding (S8-03).
func (n *Node) BuildPoolEntry(ctx context.Context, id, pid hash.Hash, maxTries uint64) (*poolentry.Entry, PoolsAdded, error) {
	if n.isClosed() {
		return nil, PoolsAdded{}, ErrClosed
	}
	b := n.Running().Build
	if k, ok := n.eng.PoolIndexOf(id, pid); ok {
		if err := b.BuildsPool(id, k); err != nil {
			return nil, PoolsAdded{}, err
		}
	}
	e, ph, err := n.eng.BuildPoolEntryBy(ctx, id, pid, b.Rule(), 0, maxTries)
	if err != nil {
		return nil, PoolsAdded{}, err
	}
	res, err := n.AddPoolPage(id, []*poolentry.Entry{e}, creditpool.Sender{})
	if err != nil {
		return e, res, err
	}
	if !builtTaken(res) {
		return e, res, ErrNotTaken
	}
	if !res.Results[0].Pool.Known {
		n.emitCreditItem(CreditItem{Series: id, Pool: e, Hash: ph})
	}
	return e, res, nil
}

// BuildCredit is BuildCreditEntry for credit serial of series id, under
// the series' selected batch version (S8-15).
func (n *Node) BuildCredit(ctx context.Context, id hash.Hash, serial, maxTries uint64) (*credit.Entry, PoolsAdded, error) {
	s, ok := n.eng.SelectedSeries(id)
	if !ok {
		return nil, PoolsAdded{}, engine.ErrUnknownSeries
	}
	return n.BuildCreditEntry(ctx, id, s.Credit(serial), maxTries)
}

// BuildPool is BuildPoolEntry for pool k of series id, under the series'
// selected batch version (S8-15).
func (n *Node) BuildPool(ctx context.Context, id hash.Hash, k, maxTries uint64) (*poolentry.Entry, PoolsAdded, error) {
	s, ok := n.eng.SelectedSeries(id)
	if !ok {
		return nil, PoolsAdded{}, engine.ErrUnknownSeries
	}
	if k >= s.PoolCount() {
		return nil, PoolsAdded{}, engine.ErrNotFollowed
	}
	return n.BuildPoolEntry(ctx, id, s.PoolID(k), maxTries)
}

// WorkLeveled grinds a leveled layer on target at level v (pool entry,
// credit entry or transaction) of the pool with id pid of series id, for
// tries nonces from start (0: until ctx ends), keeping the strongest at or
// above the series' minimum layer strength (S8-08, G20.1); it takes the
// layer in through AddLayer and passes it on as type 17. A layer on a
// target the node does not hold does not count and is ErrNotTaken, never
// sent. The search holds neither the node's lock nor the engine's.
func (n *Node) WorkLeveled(ctx context.Context, id, pid hash.Hash, v layer.Level, target hash.Hash, start, tries uint64, g engine.Grind) (layer.Leveled, PoolsAdded, error) {
	if n.isClosed() {
		return layer.Leveled{}, PoolsAdded{}, ErrClosed
	}
	if v == layer.LevelBatch {
		return layer.Leveled{}, PoolsAdded{}, errors.New("node: a batch layer is ground by WorkBatchLayer")
	}
	if held, _ := n.eng.Leveled(id, pid, layer.Leveled{Level: v, Target: target}); !held {
		return layer.Leveled{}, PoolsAdded{}, ErrNotTaken
	}
	l, err := n.eng.GrindLeveled(ctx, id, v, target, start, tries, g)
	if err != nil {
		return l, PoolsAdded{}, err
	}
	res, err := n.AddLayer(id, pid, l)
	if err != nil {
		return l, res, err
	}
	if !res.Counted {
		return l, res, ErrNotTaken
	}
	s, _ := n.eng.Series(id)
	n.emitCreditItem(CreditItem{Series: id, Layer: &l, PoolID: pid, Hash: l.Hash(s.Hash())})
	return l, res, nil
}

// WorkBatchLayer grinds a batch layer on batch version target of series
// id, for tries nonces from start (0: until ctx ends), keeping the
// strongest at or above the series' minimum layer strength, and takes it
// in through AddBatchLayer, which passes it on to peers (S9-26, D487).
// A target the node does not hold among the series' batch versions is
// ErrNotTaken before any search, as is a layer that does not count. A
// series with no batch versions (an implied one) has no batch layers:
// ErrNotKnown. The search holds neither the node's lock nor the engine's.
func (n *Node) WorkBatchLayer(ctx context.Context, id, target hash.Hash, start, tries uint64, g engine.Grind) (layer.Leveled, BatchLayerAdded, error) {
	if n.isClosed() {
		return layer.Leveled{}, BatchLayerAdded{}, ErrClosed
	}
	hd, ok := n.eng.Versions(id)
	if !ok {
		return layer.Leveled{}, BatchLayerAdded{}, fmt.Errorf("%w: %s has no batch versions, so no batch layers", ErrNotKnown, id.Short())
	}
	if !hd.Has(target) {
		return layer.Leveled{}, BatchLayerAdded{}, ErrNotTaken
	}
	l, err := n.eng.GrindLeveled(ctx, id, layer.LevelBatch, target, start, tries, g)
	if err != nil {
		return l, BatchLayerAdded{}, err
	}
	res, err := n.AddBatchLayer(id, l)
	if err != nil {
		return l, res, err
	}
	if !res.Counted {
		return l, res, ErrNotTaken
	}
	return l, res, nil
}

// builtTaken reports whether a built item was taken in, new or known. A
// known one (built before, or a peer's alike) is not passed on again.
func builtTaken(res PoolsAdded) bool {
	if len(res.Results) != 1 {
		return false
	}
	r := res.Results[0]
	return !r.Unknown && !r.Pool.Missing && !r.Pool.Deferred
}

func (n *Node) isClosed() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.closed
}

// MaxPendingCredits bounds the credit entries one BuildPending builds:
// the credits of the pool with pending transactions, lowest serial first.
// The rest wait for the next build.
const MaxPendingCredits = 64

// PendingBuilt is what BuildPending built and took in: a credit entry for
// each credit it built, and the pool entry naming them.
type PendingBuilt struct {
	Credits    []*credit.Entry
	CreditsRes []PoolsAdded
	Pool       *poolentry.Entry
	PoolRes    PoolsAdded
}

// BuildPending is the default build of pool k of series id on the credit
// path (S9-27, D503), from the pool's pending transactions. It builds the next credit
// entry of each credit of the pool that holds pending transactions (at
// most MaxPendingCredits), then the pool's next pool entry from the
// pending credit entries that extend its selected tip's heads, each for
// up to maxTries nonces, through BuildCreditEntry and BuildPoolEntry. A
// credit with nothing to build or one the build settings leave out is
// passed over; a pool entry with nothing to name, or one the settings
// leave out, is an error only when no credit entry was built either.
func (n *Node) BuildPending(ctx context.Context, id hash.Hash, k, maxTries uint64) (PendingBuilt, error) {
	var out PendingBuilt
	s, ok := n.eng.SelectedSeries(id)
	if !ok {
		return out, engine.ErrUnknownSeries
	}
	if k >= s.PoolCount() {
		return out, engine.ErrNotFollowed
	}
	pid := s.PoolID(k)
	pend := n.eng.CreditPoolPending(id, pid)
	if len(pend) > MaxPendingCredits {
		pend = pend[:MaxPendingCredits]
	}
	var firstErr error
	for _, cp := range pend {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		e, res, err := n.BuildCreditEntry(ctx, id, s.Credit(cp.Serial), maxTries)
		switch {
		case err == nil:
			out.Credits = append(out.Credits, e)
			out.CreditsRes = append(out.CreditsRes, res)
		case errors.Is(err, engine.ErrNothingToBuild), errors.Is(err, nodepolicy.ErrNotBuilding):
		default:
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	pe, res, err := n.BuildPoolEntry(ctx, id, pid, maxTries)
	switch {
	case err == nil:
		out.Pool, out.PoolRes = pe, res
	case len(out.Credits) > 0 && (errors.Is(err, engine.ErrNothingToBuild) || errors.Is(err, nodepolicy.ErrNotBuilding)):
		// The credit entries stand; the pool entry waits for the next build.
	case errors.Is(err, engine.ErrNothingToBuild) && firstErr != nil:
		return out, firstErr
	default:
		return out, err
	}
	return out, nil
}

// WorkTip is the default work on pool k of series id on the credit path
// (S9-27, D504): a layer at the pool-entry level on the selected tip of
// the pool's credit-path history, through WorkLeveled. A pool with no
// pool entry yet is engine.ErrNothingToBuild. It returns the target too.
func (n *Node) WorkTip(ctx context.Context, id hash.Hash, k, start, tries uint64, g engine.Grind) (hash.Hash, layer.Leveled, PoolsAdded, error) {
	pid, tip, err := n.eng.SelectedPoolTip(id, k)
	if err != nil {
		return tip, layer.Leveled{}, PoolsAdded{}, err
	}
	l, res, err := n.WorkLeveled(ctx, id, pid, layer.LevelPoolEntry, tip, start, tries, g)
	return tip, l, res, err
}

// OnBuilt is what BuildCreditOn built and took in: the credit entry on the
// credit's head at the parent, and the pool entry on the parent naming it.
type OnBuilt struct {
	Credit    *credit.Entry
	CreditRes PoolsAdded
	Pool      *poolentry.Entry
	PoolRes   PoolsAdded
}

// BuildCreditOn builds a rival on the credit path (S9-28, D522): a credit entry
// of credit serial of series id holding txs, on the credit's head after
// held pool entry parent of its pool (or the pool root), then a pool entry
// on parent naming it, each for up to maxTries nonces. With a claim as
// txs and parent before the selected claim (engine.BeforeClaim) or the
// pool root, it is a rival claim. Each item is taken in through
// AddCreditEntry and AddPoolPage, the full checks a peer's item has, and
// passed on as a credit-path item (types 15 and 16) as BuildCreditEntry's
// and BuildPoolEntry's are, so a node at the default pushes it and its
// peers pass it on (C9). It is kept as any rival and selected only once
// heavier: the node gives its own rival no weight. A credit or pool the
// build settings leave out is nodepolicy.ErrNotBuilding (S8-03).
func (n *Node) BuildCreditOn(ctx context.Context, id hash.Hash, serial uint64, parent hash.Hash, txs []*tx.Tx, maxTries uint64) (OnBuilt, error) {
	var out OnBuilt
	if n.isClosed() {
		return out, ErrClosed
	}
	s, ok := n.eng.SelectedSeries(id)
	if !ok {
		return out, engine.ErrUnknownSeries
	}
	if serial >= s.Credits() {
		return out, engine.ErrNotFollowed
	}
	k := s.PoolOf(serial)
	b := n.Running().Build
	if err := b.BuildsCredit(id, k, serial); err != nil {
		return out, err
	}
	if err := b.BuildsPool(id, k); err != nil {
		return out, err
	}
	e, eh, err := n.eng.BuildCreditEntryOn(ctx, id, s.Credit(serial), parent, txs, 0, maxTries)
	if err != nil {
		return out, err
	}
	res, err := n.AddCreditEntry(id, e, creditpool.Sender{})
	out.Credit, out.CreditRes = e, res
	if err != nil {
		return out, err
	}
	if !builtTaken(res) {
		return out, ErrNotTaken
	}
	if !res.Results[0].Pool.Known {
		n.emitCreditItem(CreditItem{Series: id, Credit: e, Hash: eh})
	}
	pe, ph, err := n.eng.BuildPoolEntryOn(ctx, id, s.PoolID(k), parent, []*credit.Entry{e}, 0, maxTries)
	if err != nil {
		return out, err
	}
	pres, err := n.AddPoolPage(id, []*poolentry.Entry{pe}, creditpool.Sender{})
	out.Pool, out.PoolRes = pe, pres
	if err != nil {
		return out, err
	}
	if !builtTaken(pres) {
		return out, ErrNotTaken
	}
	if !pres.Results[0].Pool.Known {
		n.emitCreditItem(CreditItem{Series: id, Pool: pe, Hash: ph})
	}
	return out, nil
}
