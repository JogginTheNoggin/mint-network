package engine

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The credit-path reads of batches, pool histories and layers (S8-10,
// G21.2, D383 to D385). Each answers from the node's checked state and
// changes nothing.

// BatchVersions returns every held version of batch k of series id, with
// their weights (D383). weighed is false for a series with one version of
// each batch: nothing selects between versions there, so the one version
// is returned as selected with no weights. A batch the series does not
// have yet has no versions.
func (e *Engine) BatchVersions(id hash.Hash, k uint64) (vs []seriesver.Version, weighed bool, err error) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil, false, err
	case hd != nil:
		return hd.Versions(k), true, nil
	}
	v, ok := oneVersion(cp.SeriesOf(), k)
	if !ok {
		return nil, false, nil
	}
	return []seriesver.Version{v}, false, nil
}

// BatchChain returns up to n batch versions of series id's selected chain
// from batch from on, oldest first, with their weights, and whether the
// chain holds more after them (D383); weighed is as for BatchVersions.
func (e *Engine) BatchChain(id hash.Hash, from uint64, n int) (vs []seriesver.Version, more, weighed bool, err error) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil, false, false, err
	case n <= 0:
		return nil, false, hd != nil, nil
	case hd != nil:
		vs, more = hd.Chain(from, n)
		return vs, more, true, nil
	}
	s := cp.SeriesOf()
	for k := from; k < s.Batches(); k++ {
		if len(vs) >= n {
			return vs, true, false, nil
		}
		v, ok := oneVersion(s, k)
		if !ok {
			break
		}
		vs = append(vs, v)
	}
	return vs, false, false, nil
}

// oneVersion is batch k of a series with one version of each batch.
func oneVersion(s *series.Series, k uint64) (seriesver.Version, bool) {
	b, ok := s.Batch(k)
	if !ok {
		return seriesver.Version{}, false
	}
	r, released := s.ReleaseOf(k)
	if !released {
		r = series.Release{Batch: b}
	}
	return seriesver.Version{ID: b.ID(s.Hash()), Release: r, Selected: true, Released: released}, true
}

// selectedPools returns the credit pools holding pool k of series id's
// selected chain: the selected version of the batch holding it, or the
// series' credit pools, with the pool's index there.
func (e *Engine) selectedPools(id hash.Hash, k uint64) (*creditpool.Series, uint64, error) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil, 0, err
	case hd == nil:
		return cp, k, nil
	}
	s := hd.Selected()
	b, ok := s.BatchOfPool(k)
	if !ok {
		return nil, 0, ErrNotFollowed
	}
	if cp, ok = hd.Pools(b.ID(s.Hash())); !ok {
		return nil, 0, ErrNotFollowed
	}
	return cp, k, nil
}

// PoolHistory returns a page of the selected history of pool k of series
// id after anchor (the pool root when zero), with up to rivals inactive
// tips and the heads of up to headsN credits from the pool's headsFrom-th
// (D384, creditpool.History). A pool not followed is ErrNotFollowed.
func (e *Engine) PoolHistory(id hash.Hash, k uint64, anchor hash.Hash, n, rivals int, headsFrom uint64, headsN int) (creditpool.History, error) {
	cp, k, err := e.selectedPools(id, k)
	if err != nil {
		return creditpool.History{}, err
	}
	x, err := cp.History(k, anchor, n, rivals, headsFrom, headsN)
	if err != nil {
		return creditpool.History{}, ErrNotFollowed
	}
	return x, nil
}

// LevelLayers is what series id counts on one target at one level (D385).
type LevelLayers struct {
	Held   bool          // the target is held: a held batch version, or an item of the pool
	Weight weight.Weight // the weight of the layers counted on it
	Count  int           // how many layers are counted on it
	Nonces []uint64      // up to n of their nonces, in the order counted, from position from
	More   bool          // more are counted after them
}

// LayersAt returns what series id counts on target at level v, with up
// to n of the layers' nonces from position from (D385). A batch layer's
// target is a batch id and pool is not read; any other level is looked
// up in the pools holding pool k of the selected chain.
func (e *Engine) LayersAt(id hash.Hash, k uint64, v layer.Level, target hash.Hash, from, n int) (LevelLayers, error) {
	var x LevelLayers
	if v == layer.LevelBatch {
		hd, _, err := e.poolsOf(id)
		if err != nil {
			return x, err
		}
		if hd == nil {
			return x, nil // one version of each batch: no batch layers are counted
		}
		x.Weight, x.Count, x.Held = hd.BatchLayerStat(target)
		x.Nonces, x.More = hd.LayersPage(hash.Zero, v, target, from, n)
		return x, nil
	}
	cp, _, err := e.selectedPools(id, k)
	if err != nil {
		return x, err
	}
	t := cp.Tally()
	x.Held = t.Holders(v, target) > 0
	x.Weight, x.Count = t.Layers(v, target), t.Count(v, target)
	x.Nonces, x.More = t.Page(v, target, from, n)
	return x, nil
}
