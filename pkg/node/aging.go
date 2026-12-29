package node

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// RED-206 (D352): the pending age bound (credit.pending_age_seconds,
// S7-04) runs on a timer, not only inside a Prune: every agingEvery the
// node lets go, in each held batch version's pools, the pending credit
// entries past their age, then the credit chain entries nothing pending
// and no held pool entry names (creditpool.Series.PruneAged). It is the
// age drop alone: no pool history and no version is pruned, so a pool
// entry or version taken since the last Prune keeps its spare round until
// the next real one (C9.3, C23, Black C35). The pool items logs of the
// versions it changed are written again without what they let go.
//
// A credit entry is logged with the time it arrived (store
// KindCreditEntryAt), and taken in again at start with that time, so a
// restart does not make every pending entry young again; an entry logged
// without a time, or with one that cannot be read or lies ahead, counts
// as arriving now (C35.3).

// agingEvery is how often the age drop runs. The age's floor is ten
// minutes (BoundCreditPendingAge), so an entry goes at most a minute
// late.
var agingEvery = time.Minute

// creditNow is the clock pending ages are read from: the batch versions'
// pools clock where a test sets one.
func creditNow() time.Time {
	if f := versionsConfig.Pools.Now; f != nil {
		return f()
	}
	return time.Now()
}

func (n *Node) startAging() {
	n.agingStop = make(chan struct{})
	n.agingDone = make(chan struct{})
	go func() {
		defer close(n.agingDone)
		t := time.NewTicker(agingEvery)
		defer t.Stop()
		for {
			select {
			case <-n.agingStop:
				return
			case <-t.C:
				n.pruneAged()
			}
		}
	}()
}

// stopAging stops the timer and waits for a tick in progress. It must be
// called with n.mu not held: a tick takes n.mu (emitDropped), so waiting
// for it under n.mu never ends (Black's R104 D note, D627). It runs once,
// so a second Close returns at once.
func (n *Node) stopAging() {
	n.agingOnce.Do(func() {
		if n.agingStop == nil {
			return
		}
		close(n.agingStop)
		<-n.agingDone
	})
}

// pruneAged runs the age drop on every series with batch versions and
// writes again the logs of the versions it changed. It also lets go the
// pending transactions per credit past the same age (RED-209, D359):
// they are only in memory, so no log changes.
func (n *Node) pruneAged() {
	n.eng.PruneAgedCreditTx()
	n.emitDropped()
	// A selection moved on pool weight alone is caught here too (RED-218).
	n.noteBatchesNotFollowed()
	for _, id := range n.verIDs {
		hd, ok := n.eng.Versions(id)
		if !ok {
			continue
		}
		if changed := hd.PruneAgedPools(); len(changed) > 0 {
			n.compactPoolItems(id, hd, changed)
		}
	}
	// An implied series' credit pools, and their log (D448).
	for _, id := range n.eng.FollowedSeries() {
		if _, ok := n.eng.Versions(id); ok {
			continue
		}
		if cp, ok := n.eng.CreditPools(id); ok {
			if pr := cp.PruneAged(); pr.Pending+pr.CreditEntries > 0 {
				n.compactPoolItems(id, nil, []hash.Hash{impliedBatch})
			}
		}
	}
}
