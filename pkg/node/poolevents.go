package node

import (
	"slices"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// PoolEvent is one thing the credit path did that a watcher sees (S8-11,
// G21.4, D374): a credit entry or pool entry taken in, from the node's
// own builder or any peer, a pool's selected history switching, or the
// batch versions selecting another chain. Each is told once, after the
// node took the item in.
type PoolEvent struct {
	Series hash.Hash
	// Batch is the batch version the item went to.
	Batch  hash.Hash
	PoolID hash.Hash
	// At most one of Credit and Pool is set: the item taken in, with its
	// hash. A layer that switched a history sets neither.
	Credit *credit.Entry
	Pool   *poolentry.Entry
	Hash   hash.Hash
	// Pending: a credit entry kept in the pending set.
	Pending bool
	// Outcome is poolhist's, for a pool entry.
	Outcome poolhist.Outcome
	// Switch: the pool's selected history switched.
	Switch *poolhist.Switch
	// BatchSwitch: the versions now select another chain.
	BatchSwitch bool
	// Release: a batch release taken in (S8-11, D380), on the chain the
	// node runs or, with Rival, as another version of it. Batch is its
	// batch id; no pool is named.
	Release *series.Release
	Rival   bool
	// Void: pending transactions a switch to another chain of batch
	// versions let go of, as their credits' pools are void on the chain
	// switched to (S8-11, D414), credit by credit, oldest first. No pool
	// is named; each transaction names its credit.
	Void []*tx.Tx
	// Dropped: pending transactions the set per credit let go of, by
	// tid, as no longer valid at their credit's head or past their age
	// (CO-12d, shared list S18). No pool is named.
	Dropped []hash.Hash
}

// ObservePools registers f to receive each PoolEvent from now on. f runs
// with no lock of the node held and must return quickly.
func (n *Node) ObservePools(f func(PoolEvent)) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.poolObservers = append(n.poolObservers, f)
}

// emitPools tells the pool observers what taking in items (credit entries
// or pool entries, in rs' order; none for a layer) did. A result the node
// did not take (known, deferred, missing, unknown) is told only when it
// switched something.
func (n *Node) emitPools(id, pid hash.Hash, credits []*credit.Entry, pools []*poolentry.Entry, rs []seriesver.Result, out PoolsAdded) {
	n.mu.Lock()
	obs := slices.Clone(n.poolObservers)
	n.mu.Unlock()
	if len(obs) == 0 {
		return
	}
	var evs []PoolEvent
	for i, r := range rs {
		ev := PoolEvent{Series: id, Batch: r.Batch, PoolID: pid, Hash: r.Pool.Hash, Switch: r.Pool.Switch, BatchSwitch: r.Switch != nil}
		taken := !r.Known && !r.Missing && !r.Unknown && !r.Pool.Known && !r.Pool.Missing && !r.Pool.Deferred
		switch {
		case taken && i < len(credits):
			ev.Credit, ev.PoolID, ev.Pending = credits[i], credits[i].Pool, r.Pool.Pending
		case taken && i < len(pools):
			ev.Pool, ev.PoolID, ev.Outcome = pools[i], pools[i].Pool, r.Pool.Outcome
		case ev.Switch == nil && !ev.BatchSwitch:
			continue
		}
		evs = append(evs, ev)
	}
	if out.Switched && !slices.ContainsFunc(evs, func(e PoolEvent) bool { return e.BatchSwitch }) {
		evs = append(evs, PoolEvent{Series: id, PoolID: pid, BatchSwitch: true})
	}
	for _, ev := range evs {
		for _, f := range obs {
			f(ev)
		}
	}
}

// emitRelease tells the pool observers that the node took in batch
// release r, once: TakeReleaseContext and TakeRival call it only for a
// release they took, whichever of several peers sent it first.
func (n *Node) emitRelease(r series.Release, rival bool) {
	n.mu.Lock()
	obs := slices.Clone(n.poolObservers)
	n.mu.Unlock()
	if len(obs) == 0 {
		return
	}
	s, ok := n.eng.Series(r.Batch.Series)
	if !ok {
		return
	}
	ev := PoolEvent{Series: r.Batch.Series, Batch: r.Batch.ID(s.Hash()), Release: &r, Rival: rival}
	for _, f := range obs {
		f(ev)
	}
}

// emitVoid tells the pool observers the pending transactions txs that a
// switch to another chain of batch versions of series id let go of
// (S8-11, D414), before the node reloads and the watch stream closes.
func (n *Node) emitVoid(id hash.Hash, txs []*tx.Tx) {
	n.mu.Lock()
	obs := slices.Clone(n.poolObservers)
	n.mu.Unlock()
	if len(obs) == 0 || len(txs) == 0 {
		return
	}
	ev := PoolEvent{Series: id, Void: txs}
	for _, f := range obs {
		f(ev)
	}
}

// emitDropped tells the pool observers the pending transactions the sets
// per credit let go of since the last call, a series at a time (CO-12d,
// shared list S18). One a recheck dropped that a selected or pending
// credit entry now holds was included, not dropped, and is not told. It
// runs with no lock of the node held. The engine forgets them whether or
// not anyone listens.
func (n *Node) emitDropped() {
	ds := n.eng.TakeCreditDropped()
	n.mu.Lock()
	obs := slices.Clone(n.poolObservers)
	n.mu.Unlock()
	if len(obs) == 0 || len(ds) == 0 {
		return
	}
	var evs []PoolEvent
	for _, d := range ds {
		if d.Recheck {
			if st, err := n.eng.Settlement(d.Series, d.Credit, d.TID); err == nil && (st.Selected || st.Pending != nil) {
				continue
			}
		}
		if len(evs) == 0 || evs[len(evs)-1].Series != d.Series {
			evs = append(evs, PoolEvent{Series: d.Series})
		}
		ev := &evs[len(evs)-1]
		ev.Dropped = append(ev.Dropped, d.TID)
	}
	for _, ev := range evs {
		for _, f := range obs {
			f(ev)
		}
	}
}
