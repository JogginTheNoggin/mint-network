package p2p

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C47 (D496, D497): the batch layer asks of S9-26 (D487, D488) never end.
// Each trigger there fires once: a dropped push, a layers ask gone stale,
// or one with no room would leave a node on the lighter version while a
// peer serves the heavier one. Two things keep it asking, as the sweep
// does for pools (C44):
//
//   - the versions check (C47.1): each round of the weight check, every
//     peer that follows a series is asked for the versions of one batch
//     number of which this node holds two or more, in rotation, under the
//     ask pace (askDropped: one open per peer and batch number). Its
//     reply's stated weights start D488's layers asks again
//     (handleBatchReply). It is a pace, never an end: it goes on while
//     the batch has two versions here.
//   - the batch layers retry (C47.2): a batch layers ask that goes stale
//     after askTTL, is refused, or finds the wants queue full is asked
//     again after a wait that doubles from batchRetryFirst to
//     batchRetryMost, then stays there, while the version is held and the
//     peer is connected. An answer starts the wait again. It is never
//     dropped.
//
// Asks only: what an ask brings is checked and counted as any other, so
// nothing valid, weighed or selected changes (C47.4).

// batchRetryFirst and batchRetryMost bound the batch layers retry wait.
const (
	batchRetryFirst = askRetry
	batchRetryMost  = 16 * askTTL
)

// versionsCheck is one round of the versions check (C47.1). It also
// pumps each peer's layers asks, so one gone stale is found and tried
// again (C47.2) though nothing else pumps it.
func (h *Host) versionsCheck() {
	for id, iss := range h.issuers {
		if h.followedGrowing(id) == nil {
			continue
		}
		hd, ok := h.n.Engine().Versions(id)
		if !ok {
			continue // an implied series: one version of each batch
		}
		forked := hd.Forked()
		for _, p := range h.verifiedFor(wire.SeriesSection(iss, id)) {
			h.pumpLayers(p)
			if len(forked) == 0 {
				continue
			}
			h.askDropped(p, id, p.nextForked(id, forked))
		}
	}
}

// nextForked returns the batch number of forked (lowest first) after the
// one last asked of p for series id, from the first again after the last,
// and notes it.
func (p *peer) nextForked(id hash.Hash, forked []uint64) uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.versionsRot == nil {
		p.versionsRot = map[hash.Hash]uint64{}
	}
	last, ok := p.versionsRot[id]
	k := forked[0]
	if ok {
		for _, f := range forked {
			if f > last {
				k = f
				break
			}
		}
	}
	p.versionsRot[id] = k
	return k
}

// retryBatchLayers sets k's batch layers ask to p to be made again after
// its wait, doubled from the last (C47.2). Once the wait ends it is asked
// again while p is connected and the version held; otherwise its wait is
// forgotten.
func (h *Host) retryBatchLayers(p *peer, k layerKey) {
	p.mu.Lock()
	if p.gone || p.batchDue[k] {
		p.mu.Unlock()
		return
	}
	if p.batchWait == nil {
		p.batchWait, p.batchDue = map[layerKey]time.Duration{}, map[layerKey]bool{}
	}
	w := p.batchWait[k]
	switch {
	case w == 0:
		w = batchRetryFirst
	case w < batchRetryMost:
		w = min(2*w, batchRetryMost)
	}
	p.batchWait[k], p.batchDue[k] = w, true
	p.mu.Unlock()
	time.AfterFunc(w, func() {
		p.mu.Lock()
		delete(p.batchDue, k)
		gone := p.gone
		p.mu.Unlock()
		if gone || h.hostContext().Err() != nil || !h.versionHeld(k.series, k.target) {
			p.batchLayersAnswered(k)
			return
		}
		h.wantBatchLayers(p, k.series, k.target)
	})
}

// batchLayersAnswered forgets k's retry wait: p answered its batch
// layers ask, or the retry is no longer due.
func (p *peer) batchLayersAnswered(k layerKey) {
	p.mu.Lock()
	delete(p.batchWait, k)
	p.mu.Unlock()
}
