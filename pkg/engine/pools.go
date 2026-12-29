package engine

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
)

// The one home of a series' pools (Black's C13, D272). Every pool entry,
// credit entry and leveled layer of a series goes in through these
// methods. For a series with batch versions they go to its
// seriesver.Holder, routed by pool id to the version that holds the pool,
// the running chain's included, so the weight batchver selects on is
// every pool the node holds (SB 7.2, SB 8.1). A series with one version
// of each batch has no selection between versions, and they go to its
// CreditPools. The results are the Holder's in both cases: for a series
// without versions only Pool (and Batch zero) is set, or Unknown for an
// item naming a pool id none of the series' batches held here has: an
// item of a batch not here yet, whose sender is asked for it (S6-30,
// D304), as for a series with versions.

// AddCreditEntry takes in credit entry e of series id.
func (e *Engine) AddCreditEntry(id hash.Hash, ce *credit.Entry, from creditpool.Sender) (seriesver.Result, error) {
	hd, cp, err := e.poolsOf(id)
	if err != nil {
		return seriesver.Result{}, err
	}
	if hd != nil {
		return hd.AddCreditEntry(ce, from)
	}
	if _, ok := cp.PoolIndex(ce.Pool); !ok {
		return seriesver.Result{Unknown: true}, nil
	}
	r, err := cp.AddCreditEntry(ce, from)
	return seriesver.Result{Pool: r}, err
}

// AddPoolPage takes in a page of pool entries of one pool of series id,
// oldest first. A batch switch, if any, is on the last result. The
// pending transactions per credit whose heads it moved are checked
// again (S8-01).
func (e *Engine) AddPoolPage(id hash.Hash, page []*poolentry.Entry, from creditpool.Sender) ([]seriesver.Result, error) {
	if len(page) == 0 {
		return nil, nil
	}
	rs, err := e.addPoolPage(id, page, from)
	pids := make([]hash.Hash, len(rs))
	for i := range pids {
		pids[i] = page[0].Pool
	}
	e.afterPoolResults(id, pids, rs)
	return rs, err
}

func (e *Engine) addPoolPage(id hash.Hash, page []*poolentry.Entry, from creditpool.Sender) ([]seriesver.Result, error) {
	hd, cp, err := e.poolsOf(id)
	if err != nil {
		return nil, err
	}
	if hd != nil {
		return hd.AddPoolPage(page, from)
	}
	k, ok := cp.PoolIndex(page[0].Pool)
	if !ok {
		return []seriesver.Result{{Unknown: true}}, nil
	}
	prs, err := cp.AddPoolPage(k, page, from)
	out := make([]seriesver.Result, len(prs))
	for i, r := range prs {
		out[i] = seriesver.Result{Pool: r}
	}
	return out, err
}

// AddLayer takes in leveled layer l on a target of the pool with id pid of
// series id, and reports whether it counted. A batch layer goes to the
// node's AddBatchLayer, which keeps it. A layer that switched a pool's
// selected history has the pending transactions per credit of that pool
// checked again (S8-01).
func (e *Engine) AddLayer(id, pid hash.Hash, l layer.Leveled) (seriesver.Result, bool, error) {
	r, counted, err := e.addLayer(id, pid, l)
	if r.Pool.Switch != nil || r.Switch != nil {
		e.afterPoolResults(id, []hash.Hash{pid}, []seriesver.Result{r})
	}
	return r, counted, err
}

func (e *Engine) addLayer(id, pid hash.Hash, l layer.Leveled) (seriesver.Result, bool, error) {
	hd, cp, err := e.poolsOf(id)
	if err != nil {
		return seriesver.Result{}, false, err
	}
	if hd != nil {
		return hd.AddLayer(pid, l)
	}
	k, ok := cp.PoolIndex(pid)
	if !ok {
		return seriesver.Result{Unknown: true}, false, nil
	}
	r, counted, err := cp.AddLayer(k, l)
	return seriesver.Result{Pool: r}, counted, err
}

// Leveled reports whether series id holds the target of l (in the pool
// with id pid, for a level below the batch) and whether l is counted
// already (D315).
func (e *Engine) Leveled(id, pid hash.Hash, l layer.Leveled) (held, counted bool) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return false, false
	case hd != nil:
		return hd.Leveled(pid, l)
	case l.Level == layer.LevelBatch:
		return false, false
	}
	if _, ok := cp.PoolIndex(pid); !ok {
		return false, false
	}
	t := cp.Tally()
	return t.Holders(l.Level, l.Target) > 0, t.Counted(l)
}

// LayersPage returns up to n nonces of the layers series id counted on
// target at level v, in the order counted, from position from, and
// whether more follow: what a layers ask is answered with (S6-06,
// S6-07, D312). pid names the pool the target is of; a batch layer's
// target is a batch id. What is not held has none.
func (e *Engine) LayersPage(id, pid hash.Hash, v layer.Level, target hash.Hash, from, n int) ([]uint64, bool) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil, false
	case hd != nil:
		return hd.LayersPage(pid, v, target, from, n)
	case v == layer.LevelBatch:
		return nil, false
	}
	if _, ok := cp.PoolIndex(pid); !ok {
		return nil, false
	}
	return cp.Tally().Page(v, target, from, n)
}

// poolsOf returns the one home of series id's pools: its batch versions,
// or else its credit pools.
func (e *Engine) poolsOf(id hash.Hash) (*seriesver.Holder, *creditpool.Series, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if hd, ok := e.versions[id]; ok {
		return hd, nil, nil
	}
	if cp, ok := e.credits[id]; ok {
		return nil, cp, nil
	}
	return nil, nil, ErrUnknownSeries
}

// HoldsPoolID reports whether series id's pools route pool id pid: a
// held batch version has it, or the series' credit pools index it. An
// item of a pool it does not route is Unknown (S6-24, D308).
func (e *Engine) HoldsPoolID(id, pid hash.Hash) bool {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return false
	case hd != nil:
		_, ok := hd.BatchOf(pid)
		return ok
	default:
		_, ok := cp.PoolIndex(pid)
		return ok
	}
}
