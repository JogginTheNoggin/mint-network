package p2p

import (
	"fmt"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Weight and top K requests (S6-09, HD 5.10, 5.11, D340; types 88 and
// 89, FeatureCreditItems version 11; wire/weightask.go), and stated entry
// weights on credit items (S6-10, G14.4, D340; type 90, FeatureEntryWeights
// version 2).
//
// Weigh asks a peer for its stated weight of one pool and, with k above
// 0, the tips of up to k of its inactive histories. What the node does
// with the reply is node policy; this build:
//
//   - asks the peer for an extension from its own leading pool entry when
//     the stated weight is above its own computed weight (chasing a stated
//     weight, HD 6), which steps back to the fork if it must (S6-08);
//   - asks the peer, by hash, for each listed tip it does not hold whose
//     stated weight is above its own, heaviest first (K orders what is
//     fetched);
//   - checks, at the peer's next weight reply for the pool, the weight it
//     stated for each tip it listed before against the weight the node
//     computes for that tip's history from the entries it took: a tip
//     stated above that is counted (statedShort) and logged, never an
//     offence, as the node may lack layers the peer holds.
//
// The node selects only on the weight it computes (TE 5.3): a history the
// peer did not list, or listed lighter, is still taken by extension or
// step back and selected if heavier. Nothing a reply states is counted.

const (
	// maxWeightAsks bounds the weight asks open to one peer.
	maxWeightAsks = 16
	// maxWeighed bounds the tips kept for the next check, per peer.
	maxWeighed = wire.MaxTopK
	// maxStats bounds the stated entry weights kept per peer.
	maxStats = 4096
	// statTTL is how long a stated entry weight waits for its entry.
	statTTL = time.Minute
)

// weightAsk is an open weight ask to a peer.
type weightAsk struct {
	series, pool hash.Hash
	k            uint8
	at           time.Time
	claimed      bool
	// tip is the held pool entry the peer pushed that this ask follows
	// (D510), else zero.
	tip hash.Hash
}

// weighedTip is a tip a peer listed, with the weight it stated.
type weighedTip struct {
	series, pool hash.Hash
	stated       weight.Weight
}

// statAt is a stated entry weight a peer sent, and when.
type statAt struct {
	st wire.EntryStat
	at time.Time
}

// claimWeightAsk reports whether rid is an open weight ask to p no reply
// has claimed yet, and claims it: only the first reply is free.
func (p *peer) claimWeightAsk(rid hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.weightAsks[rid]
	if !ok || a.claimed {
		return false
	}
	a.claimed = true
	return true
}

// Weigh asks the peer with node id peerID for its stated weight of pool
// pid of series id and, with k above 0, the tips of up to k of its
// inactive histories (S6-09, D340). It reports whether the ask went out.
func (h *Host) Weigh(peerID string, id, pid hash.Hash, k uint8) bool {
	return h.weigh(h.peerByID(peerID), id, pid, k, hash.Hash{})
}

// weigh is Weigh for peer p; tip, when not zero, is the held pool entry
// p pushed that the ask follows (D510).
func (h *Host) weigh(p *peer, id, pid hash.Hash, k uint8, tip hash.Hash) bool {
	if p == nil {
		return false
	}
	iss, ok := h.issuers[id]
	if !ok {
		return false
	}
	now := time.Now()
	p.mu.Lock()
	for rid, a := range p.weightAsks {
		if now.Sub(a.at) >= askTTL {
			delete(p.weightAsks, rid)
		}
	}
	if p.gone || len(p.weightAsks) >= maxWeightAsks || !h.askRoom(p, now) {
		p.mu.Unlock()
		return false
	}
	a := wire.WeightAsk{K: k, Pool: pid}
	sec := wire.SeriesSection(iss, id)
	body := a.Encode()
	rid := wire.RequestID(wire.TypeWeightAsk, sec, body)
	if p.weightAsks == nil {
		p.weightAsks = map[hash.Hash]*weightAsk{}
	}
	p.weightAsks[rid] = &weightAsk{series: id, pool: pid, k: k, at: now, tip: tip}
	h.noteAsk(p, now)
	p.mu.Unlock()
	p.send(wire.Message{Header: wire.Header{Type: wire.TypeWeightAsk, Section: sec, RequestID: rid}, Body: body})
	return true
}

// handleWeightAsk answers a weight ask with this node's stated weight of
// the pool and, when node policy answers top K (p2p.top_k above 0), the
// tips of up to that many of its inactive histories, heaviest first.
func (h *Host) handleWeightAsk(p *peer, m wire.Message) error {
	a, err := wire.DecodeWeightAsk(m.Body)
	if err != nil {
		return err
	}
	if m.Section.Depth != 2 || m.RequestID != wire.RequestID(m.Type, m.Section, m.Body) {
		return fmt.Errorf("%w: a weight ask outside a series section, or with another id", wire.ErrMalformed)
	}
	rep := wire.WeightReply{Status: wire.WeightNotHeld, Pool: a.Pool}
	defer func() {
		p.send(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	}()
	id := m.Section.Series
	if iss, ok := h.issuers[id]; !ok || iss != m.Section.Issuer {
		return nil
	}
	// Either kind of series (C46, D445).
	at, ok := h.n.Engine().PoolsHolding(id, a.Pool)
	if !ok {
		return nil
	}
	n := min(int(a.K), h.cfg.TopK, wire.MaxTopK)
	tips, w, err := at.Pools.TopK(at.Index, n)
	if err != nil {
		return nil
	}
	rep.Status, rep.Stated = wire.WeightHeld, w.Bytes()
	for _, t := range tips {
		rep.Tips = append(rep.Tips, wire.TopTip{Tip: t.Hash, Weight: t.Weight.Bytes()})
	}
	return nil
}

// handleWeightReply follows a weight reply to this node's own ask, as
// the policy at the top of this file says. A reply to no open ask is
// ignored; one whose tips contradict themselves has its tips ignored.
func (h *Host) handleWeightReply(p *peer, m wire.Message) error {
	p.mu.Lock()
	o, ok := p.weightAsks[m.RequestID]
	delete(p.weightAsks, m.RequestID)
	p.mu.Unlock()
	if !ok {
		return nil
	}
	rep, err := wire.DecodeWeightReply(m.Body)
	if err != nil {
		return err
	}
	if rep.Pool != o.pool {
		return fmt.Errorf("%w: a weight reply naming another pool", wire.ErrMalformed)
	}
	if rep.Status != wire.WeightHeld {
		h.unplacedWeighed(p, o.series, o.pool, false, h.ccPeers) // not held there (C43)
		return nil
	}
	h.checkWeighed(p, o.series, o.pool)
	tips := rep.Tips
	if len(tips) > int(o.k) || !rep.CheckTips() {
		h.tipsBad.Add(1)
		h.log.Debug("a weight reply whose tips contradict themselves", "peer", p.short())
		tips = nil
	}
	stated, _ := weight.FromBytes(rep.Stated)
	own := h.poolWeight(o.series, o.pool)
	h.unplacedWeighed(p, o.series, o.pool, stated.Greater(own), h.ccPeers) // C43
	// The chase, kept while heavier, asks now only when new; then when due
	// (C29).
	if h.ccStated(p, o.series, o.pool, stated, own) {
		if tip, ok := h.chaseAnchor(o.series, o.pool); ok {
			h.askExtension(p, extAsk{series: o.series, pool: o.pool, variant: wire.ExtWithCredits, anchor: tip})
		}
	} else if o.tip != (hash.Hash{}) && stated.Cmp(own) != 0 {
		// Weighed for a held pool entry p pushed (D510), and lighter: if
		// p's tip is this node's own, p counts other layers on the same
		// history, ones this node lacks (two builders that each added
		// layers while the other was away). No weight ask the other way
		// shows them, as this node is heavier, so p's layers are asked
		// once from the pool root, with no weight to beat; this node then
		// holds both sets. Before, the sets met only through a regular
		// check, one or two minutes on.
		root := poolentry.Root(h.seriesHash(o.series), o.pool)
		if t, ok := h.ownTip(o.series, o.pool); ok && t == o.tip && t != root {
			// From near the tip back to the pool root, with no weight to
			// beat, and not again for the same stated weight from p's
			// range for a while once one finished clean (RED-221, D511).
			h.searchLayers(p, o.series, o.pool, true, nil, rep.Stated)
		}
	}
	home, ok := h.n.Engine().PoolHome(o.series) // either kind (C46)
	if !ok {
		return nil
	}
	var want []hash.Hash
	p.mu.Lock()
	if p.weighed == nil {
		p.weighed = map[hash.Hash]weighedTip{}
	}
	for _, t := range tips {
		w, _ := weight.FromBytes(t.Weight)
		if len(p.weighed) < maxWeighed {
			p.weighed[t.Tip] = weighedTip{series: o.series, pool: o.pool, stated: w}
		}
		if _, held := home.PoolEntry(t.Tip); !held && w.Greater(own) {
			want = append(want, t.Tip) // heaviest first, as listed
		}
	}
	p.mu.Unlock()
	if len(want) > 0 {
		h.waitOn(p, m.Section, wire.AskPoolEntries, want, time.Now())
	}
	return nil
}

// checkWeighed checks the tips p listed before for pool pid of series id
// against the weight this node computes for each one it holds now, and
// forgets them (the weight check, S6-09).
func (h *Host) checkWeighed(p *peer, id, pid hash.Hash) {
	p.mu.Lock()
	var tips []hash.Hash
	var stated []weight.Weight
	for x, t := range p.weighed {
		if t.series == id && t.pool == pid {
			tips, stated = append(tips, x), append(stated, t.stated)
			delete(p.weighed, x)
		}
	}
	p.mu.Unlock()
	at, ok := h.n.Engine().PoolsHolding(id, pid) // either kind (C46)
	if !ok {
		return
	}
	for i, x := range tips {
		w, ok := at.Pools.WeightOf(x)
		if !ok {
			continue // not taken: nothing to check
		}
		if stated[i].Greater(w) {
			h.statedShort.Add(1)
			h.log.Debug("a tip stated heavier than its entries show here", "peer", p.short(), "tip", x.Short())
		}
	}
}

// statedItem returns credit or pool entry item m as a stated item, with
// this node's own figures for the entry, when it holds it (S6-10, D340).
func (h *Host) statedItem(m wire.Message) (wire.Message, bool) {
	id := m.Section.Series
	run, ok := h.n.Engine().Series(id)
	if !ok {
		return wire.Message{}, false
	}
	pid, x, ok := itemPoolAndHash(run, m.Type, m.Body)
	if !ok {
		return wire.Message{}, false
	}
	at, ok := h.n.Engine().PoolsHolding(id, pid) // either kind (C46)
	if !ok {
		return wire.Message{}, false
	}
	cp := at.Pools
	var w weight.Weight
	var total uint32
	if m.Type == wire.TypePoolEntry {
		w, total, ok = cp.PoolStat(x)
	} else {
		w, total, ok = cp.CreditStat(x)
	}
	if !ok {
		return wire.Message{}, false
	}
	out := m
	out.Type = wire.TypeStatedItem
	out.Body = wire.StatedItem{Type: m.Type, Stat: wire.EntryStat{Weight: w, Total: total}, Body: m.Body}.Encode()
	return out, true
}

// itemPoolAndHash returns the pool id and hash of credit or pool entry
// body b of type t.
func itemPoolAndHash(run *series.Series, t wire.Type, b []byte) (pid, x hash.Hash, ok bool) {
	switch t {
	case wire.TypeCreditEntry:
		e, err := credit.Decode(b)
		if err != nil {
			return pid, x, false
		}
		return e.Pool, e.Hash(run), true
	case wire.TypePoolEntry:
		e, err := poolentry.Decode(b)
		if err != nil {
			return pid, x, false
		}
		return e.Pool, e.Hash(run.Hash()), true
	}
	return pid, x, false
}

// statKey is one stat in a peer's statQ: its entry, and when it came.
type statKey struct {
	x  hash.Hash
	at time.Time
}

// keepStatedItem keeps st, the stat p stated for credit or pool entry x
// of series run in section s, once the item was taken (takeCreditItemFree)
// for a pool this node holds, if it passes the cheap check that needs
// nothing else: no figure below Total layers at the series' minimum layer
// strength (G14.4, CH 4.2). One that fails contradicts itself and is
// counted, never an offence (node policy, HD 8). It is kept only from a
// peer verified for the item's section (RED-198, D341). At maxStats the
// oldest stat goes if it is past statTTL, else the new one is not kept:
// one look, never a scan.
func (h *Host) keepStatedItem(p *peer, s wire.Section, run *series.Series, x hash.Hash, st wire.EntryStat, now time.Time) {
	if !p.covers(s, false) {
		return
	}
	if weight.OfStrength(run.MinLayerStrength()).MulUint64(uint64(st.Total)).Greater(st.Weight) {
		h.statsBad.Add(1)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.keepStatLocked(x, st, now)
}

// keepStatLocked keeps stat st for entry x from p, under p.mu: the oldest
// stat goes first, in O(1) amortized (RED-198).
func (p *peer) keepStatLocked(x hash.Hash, st wire.EntryStat, now time.Time) {
	if p.stats == nil {
		p.stats = map[hash.Hash]statAt{}
	}
	if _, ok := p.stats[x]; !ok && len(p.stats) >= maxStats {
		p.dropStaleFrontLocked()
		if len(p.statQ) == 0 || now.Sub(p.statQ[0].at) < statTTL {
			return // full, and the oldest still waits: not kept
		}
		delete(p.stats, p.statQ[0].x)
		p.statQ = p.statQ[1:]
	}
	p.stats[x] = statAt{st, now}
	p.statQ = append(p.statQ, statKey{x, now})
	if len(p.statQ) > 2*maxStats {
		// Stats dropped or noted again leave old keys behind: compacted
		// once they are as many again as the stats.
		q := make([]statKey, 0, len(p.stats))
		for _, k := range p.statQ {
			if s, ok := p.stats[k.x]; ok && s.at.Equal(k.at) {
				q = append(q, k)
			}
		}
		p.statQ = q
	}
}

// dropStaleFrontLocked drops the keys at the front of p.statQ whose stat
// is gone or was noted again since.
func (p *peer) dropStaleFrontLocked() {
	for len(p.statQ) > 0 {
		k := p.statQ[0]
		if s, ok := p.stats[k.x]; ok && s.at.Equal(k.at) {
			return
		}
		p.statQ = p.statQ[1:]
	}
}

// checkPoolStat runs the cheap check a pool entry's stated entry weight
// needs its credit entries' for (G14.4): the pool entry's figure is at
// least the sum of its credit entries' figures that p stated. A pool
// entry whose figures fail has them all dropped and counted. It reports
// whether p's figures for e stand. Nothing here changes a verdict.
func (h *Host) checkPoolStat(p *peer, e *poolentry.Entry, x hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	st, ok := p.stats[x]
	if !ok {
		return false
	}
	var sum weight.Sum
	for _, c := range e.Credits {
		if cs, ok := p.stats[c]; ok {
			sum.Add(cs.st.Weight)
		}
	}
	if sum.Weight().Greater(st.st.Weight) {
		delete(p.stats, x)
		for _, c := range e.Credits {
			delete(p.stats, c)
		}
		h.statsBad.Add(1)
		return false
	}
	return true
}

// StatedEntryWeight returns the stated entry weight the peer with node
// id peerID sent for entry x and still stands, if any: a hint of where to
// ask, never counted (S6-10, B1.7).
func (h *Host) StatedEntryWeight(peerID string, x hash.Hash) (wire.EntryStat, bool) {
	p := h.peerByID(peerID)
	if p == nil {
		return wire.EntryStat{}, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	st, ok := p.stats[x]
	return st.st, ok
}
