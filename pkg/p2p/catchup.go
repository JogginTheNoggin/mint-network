package p2p

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// History catch-up (S6-20, G15.5, D318). A peer that connects is sent the
// releases of each followed series (sendReleases); once it is verified
// for a series, it is also sent the selected tip of every pool this node
// holds in every version it holds, as a pushed pool entry. A peer missing
// the history behind a tip fetches it with the asks it already makes for
// a pushed item: the pool entries before it as one chain answer (D288),
// then the credit entries they include, then the layers on each target a
// fetched entry makes held (D312). So pool entries come first, layers as
// each target is held, and credit entries in chain order; the receiver's
// pools rebuild their heads as each entry is taken. A tip goes behind its
// batch's release where that still waits in the peer's background queue
// (D317), and only to a peer that lists FeatureCreditItems and whose scope
// list, if any, covers the pool (D314). A peer that holds a tip already
// takes it as a repeat, which the item budget allows (ORANGE-072).

// tipDelay is how long after a peer is verified the tips go out: once
// the connect's own traffic (releases, follow requests, pings) is out, so
// the peer times its first chain answers on a quiet link and does not
// hand a walk to another peer for answers slowed by that traffic (D294).
// A peer connected to several nodes otherwise walks the same chain with
// more than one of them at once.
var tipDelay = time.Second

// maxTips bounds the tips sent to one peer on connect; a node holding
// more sends the first, by version and pool index, and the peer learns
// the rest from the next item pushed in each pool, or from the regular
// check's sweep of its followed pools (C44, D417), so it only paces. A
// test lowers it for one host with SetTipsMax (Config.tipsMax, D592).
const maxTips = 4096

// tipsBound is the bound above for this host: Config.tipsMax when a test
// set it, maxTips otherwise.
func (h *Host) tipsBound() int {
	if h.cfg.tipsMax > 0 {
		return h.cfg.tipsMax
	}
	return maxTips
}

// noteTold notes that a pool entry of pool pid was passed to p while its
// tips are due, so no tip of that pool is sent it (D325; pool entries
// only since D327).
func (p *peer) noteTold(pid hash.Hash) {
	if pid == (hash.Hash{}) {
		return
	}
	p.tipMu.Lock()
	defer p.tipMu.Unlock()
	if p.told == nil {
		p.told = make(map[hash.Hash]bool)
	}
	if len(p.told) < p.h.tipsBound() {
		p.told[pid] = true
	}
}

// tipWeighAgain is how long after this node weighed a peer for a pool,
// on a held pool entry the peer pushed, another such push weighs it
// again: a peer re-sends its tip after a catch-up raised the pool's
// weight (D518), and this node would else miss it until its regular
// check. Once per pool per connection before (D510).
const tipWeighAgain = 10 * time.Second

// weighedTip reports whether this node weighed p for pool pid of series
// id after p pushed a pool entry of it held here (D510), within
// tipWeighAgain.
func (p *peer) weighedTip(id, pid hash.Hash) bool {
	p.tipMu.Lock()
	defer p.tipMu.Unlock()
	at, ok := p.tipWeighed[[2]hash.Hash{id, pid}]
	return ok && time.Since(at) < tipWeighAgain
}

// noteWeighedTip notes that p was weighed for pool pid of series id after
// a held push (D510); at maxTips pools, the rest are weighed again on
// their next held push, no more often than a push.
func (p *peer) noteWeighedTip(id, pid hash.Hash) {
	p.tipMu.Lock()
	defer p.tipMu.Unlock()
	if p.tipWeighed == nil {
		p.tipWeighed = make(map[[2]hash.Hash]time.Time)
	}
	k := [2]hash.Hash{id, pid}
	if _, ok := p.tipWeighed[k]; ok || len(p.tipWeighed) < p.h.tipsBound() {
		p.tipWeighed[k] = time.Now()
	}
}

// sendTips sends p the tip of each pool held, as described above, but
// for pools an item of which was passed to p since it was verified.
func (h *Host) sendTips(p *peer) {
	defer func() {
		p.tipsDue.Store(false)
		p.tipMu.Lock()
		p.told = nil
		p.tipMu.Unlock()
	}()
	sent := 0
	for id := range h.issuers {
		// Either kind of series: batch versions, or an implied series'
		// credit pools (C46, D445).
		home, ok := h.n.Engine().PoolHome(id)
		if !ok {
			continue
		}
		sec := wire.SeriesSection(h.issuers[id], id)
		if !p.covers(sec, false) {
			continue
		}
		for _, g := range home.Groups() {
			ps := g.Pools
			for _, tip := range ps.Tips() {
				if sent >= h.tipsBound() {
					return
				}
				pe, ok := ps.PoolEntry(tip)
				if !ok {
					continue
				}
				pid := pe.Pool
				bid := g.Batch
				if bid == (hash.Hash{}) {
					// An implied series: the batch holding the pool.
					at, ok := home.Holding(pid)
					if !ok {
						continue
					}
					bid = at.Batch
				}
				if p.scoped && !p.wantsPool(sec, bid, pid) {
					continue
				}
				p.tipMu.Lock()
				walking := p.told[pid]
				p.tipMu.Unlock()
				if walking {
					continue // the peer is on that pool's chain already
				}
				b := bid
				h.sendItem(p, h.creditItemMsg(wire.TypePoolEntry, id, pe.Encode()), func() (hash.Hash, bool) { return b, true })
				sent++
			}
		}
	}
}
