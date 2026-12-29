package node

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
)

// Step 5a (D272, Black's C13): pool entries, credit entries and leveled
// layers of a series go in through the engine's one home of its pools
// (Engine.AddCreditEntry, AddPoolPage, AddLayer), so the batch versions
// weigh the pools of every version, the running chain's included. When an
// item makes the versions select another chain, the node switches to it
// as it does on a batch layer (switchVersions), on the full weight the
// versions hold (C13.3). Since step 5b each item a version takes is kept
// in that version's pool item log and taken in again on start (G12.1,
// Black's C14, D274), so the switch is not undone by the reload.

// PoolsAdded is what AddCreditEntry, AddPoolPage or AddLayer did.
type PoolsAdded struct {
	// Results are the engine's, one per item (one for a layer).
	Results []seriesver.Result
	// Counted: a layer counted.
	Counted bool
	// Switched: the versions now select another chain, written to
	// node.json; the node must be reloaded to run it.
	Switched bool
	// SwitchErr: the switch the item led to could not be written. It is
	// the node's own failure, never the item's (RED-175, D277): the item
	// was taken, and the error is not returned as the call's.
	SwitchErr error
}

// AddCreditEntry takes in credit entry e of series id.
func (n *Node) AddCreditEntry(id hash.Hash, e *credit.Entry, from creditpool.Sender) (PoolsAdded, error) {
	n.syncVersions(id)
	if from.At.IsZero() {
		from.At = creditNow()
	}
	r, err := n.eng.AddCreditEntry(id, e, from)
	n.keepResults(id, []seriesver.Result{r}, []store.Record{creditRecord(e, from.At)}, err)
	n.prunePoolsDue(id, []seriesver.Result{r})
	out, err := n.poolsAdded(id, []seriesver.Result{r}, false, err)
	if err == nil {
		n.emitPools(id, e.Pool, []*credit.Entry{e}, nil, []seriesver.Result{r}, out)
	}
	return out, err
}

// AddPoolPage takes in a page of pool entries of one pool of series id,
// oldest first.
func (n *Node) AddPoolPage(id hash.Hash, page []*poolentry.Entry, from creditpool.Sender) (PoolsAdded, error) {
	n.syncVersions(id)
	rs, err := n.eng.AddPoolPage(id, page, from)
	recs := make([]store.Record, len(page))
	for i, e := range page {
		recs[i] = poolRecord(e)
	}
	n.keepResults(id, rs, recs, err)
	n.prunePoolsDue(id, rs)
	out, err := n.poolsAdded(id, rs, false, err)
	var pid hash.Hash
	if len(page) > 0 {
		pid = page[0].Pool
	}
	n.emitPools(id, pid, nil, page, rs, out)
	return out, err
}

// AddLayer takes in leveled layer l on a target of the pool with id pid of
// series id. A batch layer goes to AddBatchLayer.
func (n *Node) AddLayer(id, pid hash.Hash, l layer.Leveled) (PoolsAdded, error) {
	if l.Level == layer.LevelBatch {
		res, err := n.AddBatchLayer(id, l)
		return PoolsAdded{Counted: res.Counted, Switched: res.Switched}, err
	}
	n.syncVersions(id)
	r, counted, err := n.eng.AddLayer(id, pid, l)
	if counted && err == nil {
		n.keepResults(id, []seriesver.Result{r}, []store.Record{leveledRecord(pid, l)}, nil)
	}
	out, err := n.poolsAdded(id, []seriesver.Result{r}, counted, err)
	// A layer is told only when it switched something, so a plain layer
	// costs the observers nothing.
	if counted && err == nil && (r.Pool.Switch != nil || r.Switch != nil || out.Switched) {
		n.emitPools(id, pid, nil, nil, []seriesver.Result{r}, out)
	}
	return out, err
}

func (n *Node) poolsAdded(id hash.Hash, rs []seriesver.Result, counted bool, err error) (PoolsAdded, error) {
	// A head the items moved may have let pending transactions go.
	defer n.emitDropped()
	out := PoolsAdded{Results: rs, Counted: counted}
	switched := false
	for _, r := range rs {
		if r.Switch != nil {
			switched = true
		}
	}
	if !switched && !n.retrySwitch(id) {
		return out, err
	}
	sw, serr := n.switchVersions(id)
	out.Switched, out.SwitchErr = sw, serr
	if serr != nil {
		n.logger().Warn("batch versions not switched; tried again on the next item or layer", "series", id.Short(), "err", serr)
	}
	return out, err
}
