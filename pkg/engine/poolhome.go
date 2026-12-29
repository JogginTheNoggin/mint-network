package engine

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
)

// PoolHome is the one home of a series' pools (C13, D272) as the
// credit-path pulls and answers read it, for either kind of series
// (Black's C46, D445): the batch versions of a series that has them, or
// the credit pools of an implied series (one version of each batch: the
// default, testnet and quick testnet series among them, D254). Before,
// every pull and answer in pkg/p2p read Versions only, so an implied
// series' credit path moved only by pushes. Reads only: what is taken in
// still goes through AddCreditEntry, AddPoolPage and AddLayer, so nothing
// valid, weighed or selected changes (C46.5).
type PoolHome struct {
	hd *seriesver.Holder
	cp *creditpool.Series
}

// PoolAt is where a series keeps one pool: the credit pools holding it,
// the pool's index there, and the id of the batch holding it.
type PoolAt struct {
	Pools *creditpool.Series
	Index uint64
	Batch hash.Hash
}

// PoolGroup is one set of credit pools of a series: a held batch
// version's own, with its batch id, or an implied series' credit pools,
// whose pools are of many batches, with Batch zero.
type PoolGroup struct {
	Batch hash.Hash
	Pools *creditpool.Series
}

// PoolRange is a run of pools a series keeps a home for, by index:
// Count pools from Start. A held batch version's pools have its Batch;
// an implied series is one run of all its pools, with Batch zero.
type PoolRange struct {
	Batch        hash.Hash
	Start, Count uint64
}

// PoolHome returns the home of series id's pools, for a known series of
// either kind. Call it without holding anything of the engine's.
func (e *Engine) PoolHome(id hash.Hash) (PoolHome, bool) {
	hd, cp, err := e.poolsOf(id)
	if err != nil {
		return PoolHome{}, false
	}
	return PoolHome{hd: hd, cp: cp}, true
}

// PoolsHolding returns the credit pools holding pool pid of series id,
// for either kind of series (C46, D445): what a credit-path pull or
// answer about one pool reads.
func (e *Engine) PoolsHolding(id, pid hash.Hash) (PoolAt, bool) {
	ph, ok := e.PoolHome(id)
	if !ok {
		return PoolAt{}, false
	}
	return ph.Holding(pid)
}

// Versions returns the batch versions, for a series that has them. What
// is only about rival versions (the rival cursor, releases, batch asks)
// reads them; an implied series has none.
func (ph PoolHome) Versions() (*seriesver.Holder, bool) {
	return ph.hd, ph.hd != nil
}

// Holding returns where pool pid is kept: for a series with batch
// versions, in the held version whose pools index it; for an implied
// series, in its credit pools, with the id of the batch of the running
// series that holds it.
func (ph PoolHome) Holding(pid hash.Hash) (PoolAt, bool) {
	if ph.hd != nil {
		bid, ok := ph.hd.BatchOf(pid)
		if !ok {
			return PoolAt{}, false
		}
		cp, ok := ph.hd.Pools(bid)
		if !ok {
			return PoolAt{}, false
		}
		k, ok := cp.PoolIndex(pid)
		if !ok {
			return PoolAt{}, false
		}
		return PoolAt{Pools: cp, Index: k, Batch: bid}, true
	}
	if ph.cp == nil {
		return PoolAt{}, false
	}
	k, ok := ph.cp.PoolIndex(pid)
	if !ok {
		return PoolAt{}, false
	}
	bid, ok := impliedBatchID(ph.cp.SeriesOf(), k)
	if !ok {
		return PoolAt{}, false
	}
	return PoolAt{Pools: ph.cp, Index: k, Batch: bid}, true
}

// impliedBatchID returns the id of the batch of s holding pool k.
func impliedBatchID(s *series.Series, k uint64) (hash.Hash, bool) {
	b, ok := s.BatchOfPool(k)
	if !ok {
		return hash.Hash{}, false
	}
	return s.BatchID(b.Serial)
}

// Groups returns every set of credit pools of the series: each held
// batch version's, parents before children and then in the order taken
// (seriesver's Held); or the implied series' credit pools, once.
func (ph PoolHome) Groups() []PoolGroup {
	if ph.hd == nil {
		if ph.cp == nil {
			return nil
		}
		return []PoolGroup{{Pools: ph.cp}}
	}
	held := ph.hd.Held()
	out := make([]PoolGroup, 0, len(held))
	for _, bid := range held {
		if cp, ok := ph.hd.Pools(bid); ok {
			out = append(out, PoolGroup{Batch: bid, Pools: cp})
		}
	}
	return out
}

// Ranges returns the runs of pools the series keeps a home for: each
// held batch version's pools, in Held's order; or every pool of an
// implied series, as one run, so the cost of a list does not grow with
// its batches.
func (ph PoolHome) Ranges() []PoolRange {
	if ph.hd == nil {
		if ph.cp == nil {
			return nil
		}
		return []PoolRange{{Count: ph.cp.SeriesOf().PoolCount()}}
	}
	held := ph.hd.Held()
	out := make([]PoolRange, 0, len(held))
	for _, bid := range held {
		if r, ok := ph.hd.Release(bid); ok {
			out = append(out, PoolRange{Batch: bid, Start: r.Batch.StartPool, Count: r.Batch.EndPool - r.Batch.StartPool + 1})
		}
	}
	return out
}

// PoolID returns the id of pool k of run r (k counted from r.Start), as
// Ranges listed it. For a held version it indexes the pool, so its items
// are routed (seriesver's PoolIDs).
func (ph PoolHome) PoolID(r PoolRange, k uint64) (hash.Hash, bool) {
	if k >= r.Count {
		return hash.Hash{}, false
	}
	if ph.hd != nil {
		ids := ph.hd.PoolIDs(r.Batch, k, 1)
		if len(ids) != 1 {
			return hash.Hash{}, false
		}
		return ids[0], true
	}
	if ph.cp == nil {
		return hash.Hash{}, false
	}
	id := ph.cp.SeriesOf().PoolID(r.Start + k)
	return id, id != hash.Zero
}

// PoolEntry returns the pool entry with hash x held in any of the
// series' pools.
func (ph PoolHome) PoolEntry(x hash.Hash) (*poolentry.Entry, bool) {
	switch {
	case ph.hd != nil:
		return ph.hd.PoolEntry(x)
	case ph.cp != nil:
		return ph.cp.PoolEntry(x)
	}
	return nil, false
}

// CreditEntry returns the credit entry with hash m held in any of the
// series' pools.
func (ph PoolHome) CreditEntry(m hash.Hash) (*credit.Entry, bool) {
	switch {
	case ph.hd != nil:
		return ph.hd.CreditEntry(m)
	case ph.cp != nil:
		return ph.cp.CreditEntry(m)
	}
	return nil, false
}
