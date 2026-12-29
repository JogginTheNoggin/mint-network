package p2p

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Step 6b (D278): asks for what a pushed pool item waits on, under Black's
// C15. An item that waits (Unknown: a pool id no held version has;
// Missing: entries it builds on) is dropped, never kept as seen, and its
// sender is asked for what it waits on with a credit ask (wire type 18):
// the batch holding the pool id, or the missing credit or pool entries by
// hash. The item spends its sender's budget only once that sender was
// asked for the same thing more than askTTL ago and it is still not here:
// so a node that pushes items of a batch the receiver does not hold yet,
// past the budget, is asked for the batch, sends it, sends the items
// again, and is charged nothing (C15.1, C15.2, C15.4). Indexing and
// Deferred items never spend; a Deferred entry is kept for the chase and
// taken in again uncharged (C6, D296, itemchase.go).
//
// What a peer sends in answer is requested, not pushed: a credit or pool
// entry this node asked the peer for is taken without a first delivery,
// passed on as new (ORANGE-072 P4), and never spends; releases sent while a batch-of ask
// to the peer is fresh spend no entry budget (up to askReleases for each
// ask) and none of them is a repeat (C15.3).

const (
	// askTTL is how long an ask waits for its answer. An item that waits
	// on what was asked longer ago spends its sender's budget.
	askTTL = 30 * time.Second
	// maxAsked bounds the asks remembered per peer. With that many, an
	// item waiting on something new is dropped unasked, and charged only
	// when one of them is stale. An entry of a chain answer that waits
	// notes an ask too (D288), so this bounds how far behind a peer this
	// node catches up on one push: 256 stalled a late host about 250 pool
	// entries behind for good (ORANGE-078). 4,096 asks hold about 0.5 MB.
	maxAsked = 4096
	// askReleases is how many releases one batch-of ask lets the peer send
	// outside its entry budget; answerCap bounds what asks add up to.
	askReleases = 64
	answerCap   = 4 * askReleases
	// answerBytes bounds the releases one ask is answered with, by their
	// bytes: a 35-byte ask is answered with at most this much
	// (ORANGE-073 P5, D280). The rest is asked for again.
	answerBytes = 1 << 20
)

// The bytes of the items kept waiting on asks (RED-177, D281): per peer
// and in all, each a Config setting held to its ceiling. Past either, an
// item that waits is dropped as before ORANGE-073, and its sender sends
// it again (C8).
const (
	DefaultWaitBytes      = 4 << 20
	MaxWaitBytes          = 64 << 20
	DefaultWaitBytesTotal = 64 << 20
	MaxWaitBytesTotal     = 1 << 30
)

// waitBudget returns a waiting-bytes setting: the default for 0, none
// below 0, and at most ceil.
func waitBudget(v, def, ceil int) int {
	switch {
	case v == 0:
		return def
	case v < 0:
		return 0
	}
	return min(v, ceil)
}

// askKey names one thing asked of a peer.
type askKey struct {
	kind uint8
	h    hash.Hash
}

// waitOn is called for an item from p that waits on hs (of one ask
// kind). It asks p for those not asked yet and reports whether the item
// spends p's budget: only when p was asked for one of them at least
// askTTL ago (C15.2). A peer that does not answer asks is held to the
// budget as before step 6b.
func (h *Host) waitOn(p *peer, sec wire.Section, kind uint8, hs []hash.Hash, now time.Time) bool {
	return h.waitAsk(p, sec, kind, hs, hash.Hash{}, now)
}

// waitAsk is waitOn for an item that is, when rid is set, part of p's
// answer to the ask for rid: its asks go to p even when another peer has
// them, so the peer walking the chain with this node walks it on, and
// each is linked below rid's ask, which stays live while it does
// (RED-183, D293).
func (h *Host) waitAsk(p *peer, sec wire.Section, kind uint8, hs []hash.Hash, rid hash.Hash, now time.Time) bool {
	return h.waitAskFor(p, sec, kind, hs, rid, false, now)
}

// waitAskFor is waitAsk; prev says hs is the Previous of a credit entry
// from p, whose earlier credit entries a pool walk with p brings
// (ORANGE-084).
func (h *Host) waitAskFor(p *peer, sec wire.Section, kind uint8, hs []hash.Hash, rid hash.Hash, prev bool, now time.Time) bool {
	answer := rid != (hash.Hash{})
	if len(hs) == 0 {
		return false
	}
	spend := false
	var ask []hash.Hash
	p.mu.Lock()
	if p.gone {
		// A job handled after p's disconnect asks nothing: nothing would
		// ever expire the ask (RED-178).
		p.mu.Unlock()
		return false
	}
	if p.asked == nil {
		p.asked = make(map[askKey]time.Time)
	}
	// While this node walks a version back with the peer, the items of
	// its pools are not charged (C16.2).
	walking := kind == wire.AskBatchOf && p.walkingLocked(now)
	// Nor, while a walk of entries is held up by this node's own wait
	// bounds and resumed (C18.2), the items waiting on that walk's asks:
	// only those, so an ask the peer leaves unanswered is still charged
	// however the peer brought the stall about (RED-182, D291).
	stalled := kind != wire.AskBatchOf && p.stalledLocked(now)
	for _, x := range hs {
		k := askKey{kind, x}
		if at, ok := p.asked[k]; ok {
			if _, sent := p.chainSeen[x]; isNoted(p.walkNoted, k) && !prev && !sent && len(ask) < wire.MaxAskHashes {
				// Noted for a credit entry's Previous, and wanted now by
				// a pool entry that lists it, sent without it (at the
				// end of an answer cut short) and not waiting itself:
				// it will not come with an older page, so it is asked
				// for after all (ORANGE-084).
				delete(p.walkNoted, k)
				p.asked[k] = now
				h.noteEntryAsk(p, k, now)
				ask = append(ask, x)
				continue
			}
			if _, d := p.deferred[k]; d {
				continue // another peer has it: waits uncharged (D292)
			}
			if p.redoSet[k] && len(ask) < wire.MaxAskHashes {
				// Its answer was pushed out by this node's bounds, and
				// what waits on it is above it: it is asked for again
				// now, ahead of those above (C18.2).
				p.unredoLocked(k)
				p.asked[k] = now
				h.noteEntryAsk(p, k, now)
				delete(p.extras, x)
				delete(p.extraLast, x)
				ask = append(ask, x)
				continue
			}
			if now.Sub(at) >= askTTL && !walking && !(stalled && p.walkAskLocked(k)) {
				spend = true
			}
			continue
		}
		if len(p.asked) >= maxAsked {
			stale := false
			p.expireLocked(now)
			for k2, at := range p.asked {
				if now.Sub(at) >= askTTL && !(stalled && p.walkAskLocked(k2)) {
					stale = true
					break
				}
			}
			if len(p.asked) >= maxAsked {
				// Dropped, unasked. Charged only when the peer left an
				// ask of this node's unanswered past askTTL.
				spend = spend || (stale && !walking)
				continue
			}
		}
		if _, sent := p.chainSeen[x]; sent && kind != wire.AskBatchOf {
			// An earlier entry of the same chain answer, itself waiting:
			// the ask is noted, so this item waits on it, but not sent,
			// as only the oldest's ask brings anything new (D288).
			p.asked[k] = now
			p.askedN[kind]++
			continue
		}
		if prev && answer && !stalled && kind == wire.AskCreditEntries && p.poolWalkLocked(rid) {
			// The credit entry before one that came in an answer to a
			// pool ask, which sends a chain newest page first: it is
			// listed in an older pool entry of the same history, which
			// the walk brings with its credit entries. Asked for on its
			// own, its answer was the credit's chain back as far as an
			// answer goes, sent again by each older page: noted, so the
			// entry waits on it, but not sent (ORANGE-084). Not while
			// the walk is held up by this node's bounds (resumeChains).
			p.asked[k] = now
			p.askedN[kind]++
			if p.walkNoted == nil {
				p.walkNoted = make(map[askKey]notedAsk)
			}
			p.walkNoted[k] = notedAsk{walk: rid, sec: sec}
			continue
		}
		if kind != wire.AskBatchOf && !answer && h.coveredBy(p, k, now) {
			// Asked of another peer, live: noted, not sent, so the
			// entry is fetched once (D292).
			p.deferLocked(k, sec, now)
			continue
		}
		if len(ask) == wire.MaxAskHashes {
			continue // dropped: neither asked nor charged
		}
		p.asked[k] = now
		p.askedN[kind]++
		h.noteEntryAsk(p, k, now)
		ask = append(ask, x)
	}
	if answer {
		for _, x := range hs {
			h.linkBelow(p, rid, askKey{kind, x})
		}
	}
	if len(ask) > 0 && kind == wire.AskBatchOf {
		p.answerCredit = min(p.answerCredit+askReleases, answerCap)
		p.lastBatchAsk = now
	}
	p.mu.Unlock()
	if len(ask) > 0 {
		m := wire.Message{Body: wire.CreditAsk{Kind: kind, Hashes: ask}.Encode()}
		m.Type, m.Section = wire.TypeCreditAsk, sec
		p.send(m)
	}
	return spend
}

// maxWaiting bounds the items a peer sent that wait on asks to it, kept
// to be taken in again when what they wait on arrives (ORANGE-073); their
// bytes are bounded too, per peer and in all (WaitBytes, WaitBytesTotal,
// RED-177), each counted with waitOverhead, so the bytes bound what they
// hold in memory and this is only a backstop (ORANGE-078).
const maxWaiting = 4 * maxAsked

// waitOverhead is what keeping one item costs beyond its body: the
// message and its place under its ask.
const waitOverhead = 256

// waitSize is what keeping m counts against the wait bytes.
func waitSize(m wire.Message) int { return len(m.Body) + waitOverhead }

// expireLocked drops the asks to p older than 4×askTTL, with the items
// that wait on them, and the releases kept for a walk whose last ask is
// that old (RED-177). With p.mu held.
func (p *peer) expireLocked(now time.Time) {
	for k, at := range p.asked {
		if now.Sub(at) >= 4*askTTL {
			if isNoted(p.walkNoted, k) {
				// A credit ask noted for a pool walk lasts as long as its
				// walk: flushNoted sends it, or lets it go, once the walk
				// ends, and it expires from then. Noted just after its
				// walk's ask, it would else expire in the same sweep,
				// with what waits on it, before flushNoted could send it
				// (C33.1). The walk's own ask still expires here.
				continue
			}
			p.unask(k)
		}
	}
	if !p.lastWalk.IsZero() && now.Sub(p.lastWalk) >= 4*askTTL {
		p.walk, p.walkIDs, p.walkBytes, p.walkStopped = nil, nil, 0, false
	}
	for b, at := range p.answers {
		if now.Sub(at) >= 4*askTTL {
			delete(p.answers, b)
		}
	}
	for x, c := range p.chainSeen {
		if now.Sub(c.at) >= 4*askTTL {
			delete(p.chainSeen, x)
		}
	}
	if p.lastBatchAsk.IsZero() || now.Sub(p.lastBatchAsk) >= askTTL {
		p.answerMarks = 0 // marks counted in the window, unread
	}
}

// expireAsks runs expireLocked on every peer, so asks a peer leaves
// unanswered, and what waits on them, go after 4×askTTL even when the
// peer sends nothing more (RED-177).
func (h *Host) expireAsks(now time.Time) {
	h.mu.Lock()
	ps := make([]*peer, 0, len(h.peers))
	for _, p := range h.peers {
		ps = append(ps, p)
	}
	h.mu.Unlock()
	for _, p := range ps {
		p.mu.Lock()
		p.expireLocked(now)
		p.mu.Unlock()
	}
}

// askLoop expires the asks to every peer once each askTTL, and resumes
// the walks of entries this node's wait bounds held up (C18.2).
func (h *Host) askLoop(ctx context.Context) {
	defer h.wg.Done()
	t := time.NewTicker(askTTL)
	defer t.Stop()
	r := time.NewTicker(time.Second)
	defer r.Stop()
	d := time.NewTicker(handOnEvery)
	defer d.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			h.expireAsks(now)
			h.withheld.expire(now)
			h.withheldItems.expire(now)
		case now := <-r.C:
			// Walks of entries this node's bounds held up go on (C18.2).
			h.resumeAll(now)
			// Extension asks left unanswered are asked again (S6-09).
			h.retryExtAsks(now)
		case now := <-d.C:
			// Asks held back for another peer go once its hedge passes
			// (ORANGE-080 P2, D294).
			h.handOnDue(now)
		}
	}
}

// keepWaiting keeps item m from p, which res says is Missing entries,
// under each entry asked of p, so its answer takes m in again: a node
// that joins late then takes a chain of entries back to what it holds,
// one ask a step, where each answer that waited was dropped and nothing
// sent it again. An item of pool pid that res says is Unknown is kept
// under the batch-of ask for pid, and taken in again once a rival
// release from p is (ORANGE-074 P2). Kept only while the ask is held
// (askTTL to 4×askTTL), at most maxWaiting a peer and within the bytes
// WaitBytes and WaitBytesTotal allow, counted under each ask it waits on
// (RED-177); not kept as seen, so m sent again is taken as before (C8).
//
// An entry p sent as asked, w naming its ask (its RequestID, or itself),
// pushes out, when the bytes or maxWaiting leave it no room, the items
// of the chain answers kept before it, oldest first, whose asks are made
// again once it is taken (resumeChains): a walk down a chain longer than
// the bounds then goes on, never stalling at them, as what is pushed out
// is above what this node still lacks. If its own answer alone leaves it
// no room, that answer is asked for again (C18.2, D290).
func (p *peer) keepWaiting(m wire.Message, res node.PoolsAdded, pid, w hash.Hash, sec wire.Section, now time.Time) bool {
	if len(res.Results) == 0 {
		return false
	}
	r := res.Results[len(res.Results)-1]
	if r.Unknown {
		p.mu.Lock()
		defer p.mu.Unlock()
		n, k := p.waitN, askKey{wire.AskBatchOf, pid}
		if !p.waitsOnLocked(k, m) {
			p.keepLocked(k, m)
		}
		return p.waitN > n
	}
	if !r.Pool.Missing {
		return false
	}
	// A pushed pool entry dropped for want of room is asked for again by
	// its own hash once the walk in progress leaves room: nothing else
	// names it, so it would be lost until the next push in its pool. A
	// peer sent each pool's tip on connect (S6-20) is walking down that
	// chain as the pool's next entry is pushed (D318).
	var self hash.Hash
	if w == (hash.Hash{}) && m.Type == wire.TypePoolEntry && p.h != nil {
		if e, err := poolentry.Decode(m.Body); err == nil {
			if s, ok := p.h.n.Engine().Series(sec.Series); ok {
				self = e.Hash(s.Hash())
			}
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var ks []askKey
	for _, x := range r.Pool.Want {
		var k askKey
		switch x.Kind {
		case creditpool.WantCreditEntry:
			k = askKey{wire.AskCreditEntries, x.Hash}
		case creditpool.WantPoolEntry:
			k = askKey{wire.AskPoolEntries, x.Hash}
		default:
			continue
		}
		// Not again where m waits already: an entry waiting on several
		// is kept under each, and taken in again when one of them comes
		// it waits again on the rest, where it still waits (ORANGE-083).
		if _, ok := p.asked[k]; ok && !p.waitsOnLocked(k, m) {
			ks = append(ks, k)
		}
	}
	if w != (hash.Hash{}) {
		p.lastChain = now
	}
	if w != (hash.Hash{}) && len(ks) > 0 && !p.gone {
		need := len(ks) * waitSize(m)
		for !p.roomLocked(len(ks), need) && p.evictLocked(w, now) {
		}
		if !p.roomLocked(len(ks), need) {
			p.redoLocked(w, now)
			p.stallSec = sec
			return false
		}
	}
	n := p.waitN
	for _, k := range ks {
		if !p.keepLocked(k, m) {
			if w != (hash.Hash{}) {
				p.redoLocked(w, now)
				p.stallSec = sec
			}
			if self != (hash.Hash{}) {
				p.redoKindLocked(askKey{wire.AskPoolEntries, self}, now)
			}
			return false // over the bytes: dropped, sent again (C8)
		}
	}
	if p.stalledLocked(now) && p.waitN > n {
		p.stallSec = sec
	}
	return p.waitN > n
}

// waitsOnLocked reports, with p.mu held, whether m waits under ask k
// already. Kept again under each ask it still waits on whenever one it
// waited on came, a pool entry missing n credit entries was kept twice
// as often with each that came, up to the bounds of what may wait, and
// each copy was checked again as the next came (ORANGE-083).
//
// It looks m up in waitSet by its type and bytes, a hash of m's own
// bytes, so its cost does not grow with what waits under k: a scan of
// every body kept let a peer filling its wait bytes under one ask make
// each resend read them all (RED-187, D300).
func (p *peer) waitsOnLocked(k askKey, m wire.Message) bool {
	if len(p.waitSet[k]) == 0 {
		return false
	}
	return p.waitSet[k][retookKey(m)] > 0
}

// unsetWaitLocked takes m, no longer waiting under k, out of waitSet,
// with p.mu held.
func (p *peer) unsetWaitLocked(k askKey, m wire.Message) {
	set := p.waitSet[k]
	if set == nil {
		return
	}
	x := retookKey(m)
	if set[x]--; set[x] <= 0 {
		delete(set, x)
	}
	if len(set) == 0 {
		delete(p.waitSet, k)
	}
}

// keepLocked keeps m under ask k while k is held, with p.mu held. It
// reports false only when the bytes allowed are spent.
func (p *peer) keepLocked(k askKey, m wire.Message) bool {
	if p.gone {
		// p disconnected while the job was handled: nothing would give
		// the bytes back (RED-178).
		return true
	}
	if _, ok := p.asked[k]; !ok || p.waitN >= maxWaiting {
		return true
	}
	if !p.reserveWait(waitSize(m)) {
		return false
	}
	if p.waits == nil {
		p.waits = make(map[askKey][]wire.Message)
	}
	p.waits[k] = append(p.waits[k], m)
	p.waitN++
	if p.waitSet == nil {
		p.waitSet = make(map[askKey]map[[32]byte]int)
	}
	if p.waitSet[k] == nil {
		p.waitSet[k] = make(map[[32]byte]int)
	}
	p.waitSet[k][retookKey(m)]++
	if rid := m.RequestID; rid != (hash.Hash{}) {
		// Kept as part of the chain answer to the ask for rid (C18.2).
		if p.wins == nil {
			p.wins = make(map[hash.Hash]win)
		}
		c, ok := p.wins[rid]
		if !ok {
			c.kind = wire.AskCreditEntries
			if _, pe := p.asked[askKey{wire.AskPoolEntries, rid}]; pe {
				c.kind = wire.AskPoolEntries
			}
			p.winOrder = append(p.winOrder, rid)
		}
		c.n++
		p.wins[rid] = c
	}
	return true
}

// roomLocked reports, with p.mu held, whether n more items of the given
// bytes fit within maxWaiting and the bytes p and the node allow.
func (p *peer) roomLocked(n, bytes int) bool {
	if p.waitN+n > maxWaiting {
		return false
	}
	if p.h == nil {
		return true
	}
	return p.waitBytes+bytes <= p.h.cfg.WaitBytes && p.h.waitTotal.Load()+int64(bytes) <= int64(p.h.cfg.WaitBytesTotal)
}

// evictLocked pushes out, with p.mu held, the items of the oldest chain
// answer kept from p other than the one to ask w, giving their bytes
// back, and notes its ask to be made again (redoLocked). It reports
// false when there is none (C18.2, D290).
func (p *peer) evictLocked(w hash.Hash, now time.Time) bool {
	for _, rid := range p.winOrder {
		if rid == w {
			continue
		}
		c := p.wins[rid]
		for k, ws := range p.waits {
			keep := ws[:0]
			n := 0
			for _, m := range ws {
				if m.RequestID == rid {
					n += waitSize(m)
					p.unsetWaitLocked(k, m)
					continue
				}
				keep = append(keep, m)
			}
			if d := len(ws) - len(keep); d > 0 {
				clear(ws[len(keep):])
				p.waitN -= d
				p.waitBytes -= n
				if p.h != nil {
					p.h.waitTotal.Add(-int64(n))
				}
				if len(keep) == 0 {
					delete(p.waits, k)
				} else {
					p.waits[k] = keep
				}
			}
		}
		for x, c := range p.chainSeen {
			if c.rid == rid {
				// No longer kept: an entry waiting on it asks (D288).
				delete(p.chainSeen, x)
			}
		}
		p.unwinLocked(rid)
		p.redoKindLocked(askKey{c.kind, rid}, now)
		return true
	}
	return false
}

// unwinLocked forgets the chain answer to the ask for rid as kept.
func (p *peer) unwinLocked(rid hash.Hash) {
	delete(p.wins, rid)
	if i := slices.Index(p.winOrder, rid); i >= 0 {
		p.winOrder = slices.Delete(p.winOrder, i, i+1)
	}
}

// redoMax bounds the asks remembered to be made again for a peer, one
// hash each, standing for a chain answer of up to askReleases entries,
// as maxWaiting bounds the items kept: past it the highest is forgotten,
// and that part of the chain is asked for again when the peer next
// pushes what builds on it. The walk below goes on whatever the depth
// (C18.2).
const redoMax = maxWaiting

// redoLocked notes, with p.mu held, that the answer to the ask w could
// not be kept whole, so it is asked for again (C18.2).
func (p *peer) redoLocked(w hash.Hash, now time.Time) {
	kind := uint8(wire.AskCreditEntries)
	if c, ok := p.wins[w]; ok {
		kind = c.kind
	} else if _, pe := p.asked[askKey{wire.AskPoolEntries, w}]; pe {
		kind = wire.AskPoolEntries
	}
	p.redoKindLocked(askKey{kind, w}, now)
}

// redoKindLocked puts ask k on top of p's asks to be made again, and
// notes the walk held up by this node's bounds, with p.mu held. There is
// no cap on how often one ask goes there: when the wait bytes are smaller
// than one chain answer, an honest walk puts the same ask there many
// times before its lowest part is taken, and a cap would stop it (a depth
// limit, C18.2; Black R23, D292). RED-182 stays closed without one: a
// held-up walk exempts only items waiting on its own asks (D291).
func (p *peer) redoKindLocked(k askKey, now time.Time) {
	p.stallAt.Store(now.UnixNano()) // ORANGE-081
	p.stalled = now
	if p.redoSet[k] {
		return
	}
	if len(p.redo) >= redoMax {
		delete(p.redoSet, p.redo[0])
		p.redo = slices.Delete(p.redo, 0, 1)
	}
	if p.redoSet == nil {
		p.redoSet = make(map[askKey]bool)
	}
	p.redoSet[k] = true
	p.redo = append(p.redo, k)
}

// unredoLocked takes ask k off p's asks to be made again, with p.mu held.
func (p *peer) unredoLocked(k askKey) {
	delete(p.redoSet, k)
	if i := slices.Index(p.redo, k); i >= 0 {
		p.redo = slices.Delete(p.redo, i, i+1)
	}
}

// walkAskLocked reports, with p.mu held, whether ask k is part of a walk
// of entries with p: one whose answer this node's bounds pushed out
// (redo), whose answer is kept waiting (wins), or for an entry of a chain
// answer kept waiting (chainSeen). Only items waiting on these go
// uncharged while the walk is held up (RED-182, D291).
func (p *peer) walkAskLocked(k askKey) bool {
	if p.redoSet[k] {
		return true
	}
	if _, ok := p.wins[k.h]; ok {
		return true
	}
	_, ok := p.chainSeen[k.h]
	return ok
}

// stalledLocked reports, with p.mu held, whether a walk of entries with
// p is held up by this node's wait bounds: asks it pushed out wait to be
// made again, or it pushed one out within 4×askTTL (C18.2).
func (p *peer) stalledLocked(now time.Time) bool {
	return len(p.redo) > 0 || (!p.stalled.IsZero() && now.Sub(p.stalled) < 4*askTTL)
}

// resumeIdle is how long no answer from a peer has come, nor ask been
// made again, before the ask timer makes again an ask this node's bounds
// pushed out.
const resumeIdle = 2 * time.Second

// resumeWindow bounds the asks made again from redo that are open at
// once: their answers, up to askReleases entries each, then stay well
// within a peer's inbox (QueueLimit, 1,024 by default) (ORANGE-079).
var resumeWindow = 8

// resumeChains makes again, once no chain answer from p is kept waiting,
// the last ask whose answer this node's wait bounds pushed out: the
// lowest part of the chain still missing, whose entries now find what
// they build on held and are taken (C18.2, D290). Called as an entry
// asked of p is taken, and on the ask timer (timer) once no answer has
// come for resumeIdle, as an ask may have gone unanswered. The ask is
// requested data: not charged, and its answer's extras counted afresh.
func (h *Host) resumeChains(p *peer, now time.Time, timer bool) {
	p.mu.Lock()
	if !timer {
		p.lastChain = now // an answer came
		if p.stallSec != (wire.Section{}) {
			p.stallAt.Store(now.UnixNano()) // ORANGE-081
		}
	}
	if p.gone || p.stallSec == (wire.Section{}) || (timer && now.Sub(p.lastChain) < resumeIdle) {
		p.mu.Unlock()
		return
	}
	// At most resumeWindow asks made again are open at once
	// (ORANGE-079). An entry of an answer that an ask still names is
	// taken as asked and calls this too, so with no bound each popped the
	// next, every ask on redo went at once, and their answers overflowed
	// the inbox, leaving gaps nothing asked for again. Answers come in the
	// order asked, lowest first, so those in flight never wait on each
	// other. On the timer, an ask whose answer has not come is sent once
	// more, and after that given up for the next.
	open := p.resumed[:0]
	var send []askKey
	for _, r := range p.resumed {
		if _, ok := p.asked[r.k]; !ok {
			continue // answered
		}
		if timer {
			if r.again {
				continue // given up: it expires with the asks
			}
			r.again = true
			send = append(send, r.k)
		}
		open = append(open, r)
	}
	clear(p.resumed[len(open):])
	p.resumed = open
	for len(p.winOrder) == 0 && len(p.resumed) < resumeWindow && len(p.redo) > 0 {
		k := p.redo[len(p.redo)-1]
		p.redo = p.redo[:len(p.redo)-1]
		delete(p.redoSet, k)
		p.resumed = append(p.resumed, resumeAsk{k: k})
		send = append(send, k)
	}
	// The credit asks noted for a walk are made now that it is held up:
	// what waits on them may hold up the asks made again (ORANGE-084).
	for k := range p.walkNoted {
		if _, ok := p.asked[k]; ok && len(p.waits[k]) > 0 {
			send = append(send, k)
		}
	}
	clear(p.walkNoted)
	if len(send) == 0 {
		p.mu.Unlock()
		return
	}
	p.lastChain = now
	p.stallAt.Store(now.UnixNano()) // ORANGE-081
	if p.asked == nil {
		p.asked = make(map[askKey]time.Time)
	}
	for _, k := range send {
		if _, ok := p.asked[k]; !ok {
			p.askedN[k.kind]++
		}
		p.asked[k] = now
		h.noteEntryAsk(p, k, now)
		delete(p.extras, k.h)
		delete(p.extraLast, k.h)
	}
	sec := p.stallSec
	p.mu.Unlock()
	for _, k := range send {
		m := wire.Message{Body: wire.CreditAsk{Kind: k.kind, Hashes: []hash.Hash{k.h}}.Encode()}
		m.Type, m.Section = wire.TypeCreditAsk, sec
		p.send(m)
	}
}

// resumeAll runs resumeChains, from the ask timer, on every peer.
func (h *Host) resumeAll(now time.Time) {
	h.mu.Lock()
	ps := make([]*peer, 0, len(h.peers))
	for _, p := range h.peers {
		ps = append(ps, p)
	}
	h.mu.Unlock()
	for _, p := range ps {
		h.resumeChains(p, now, true)
		h.flushNoted(p, now) // C33
	}
}

// reserveWait counts n more bytes of waiting items against p's budget
// and the node's, if both have room, with p.mu held.
func (p *peer) reserveWait(n int) bool {
	if p.h == nil {
		return true
	}
	if p.waitBytes+n > p.h.cfg.WaitBytes {
		return false
	}
	if p.h.waitTotal.Add(int64(n)) > int64(p.h.cfg.WaitBytesTotal) {
		p.h.waitTotal.Add(-int64(n))
		return false
	}
	p.waitBytes += n
	return true
}

// takeBatchWaits returns, and forgets, the items from p that wait on a
// batch-of ask (ORANGE-074 P2).
func (p *peer) takeBatchWaits() []wire.Message {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []wire.Message
	for k, ws := range p.waits {
		if k.kind == wire.AskBatchOf {
			out = append(out, ws...)
			p.dropWaiting(k)
		}
	}
	return out
}

// takeKnownBatchWaits returns, and forgets, the items from p that wait
// on a batch-of ask for a pool id that known says is held now (S6-24,
// D308). known is called without p's lock.
func (p *peer) takeKnownBatchWaits(known func(pid hash.Hash) bool) []wire.Message {
	p.mu.Lock()
	var pids []hash.Hash
	if p.waitN > 0 {
		for k := range p.waits {
			if k.kind == wire.AskBatchOf {
				pids = append(pids, k.h)
			}
		}
	}
	p.mu.Unlock()
	var out []wire.Message
	for _, pid := range pids {
		if !known(pid) {
			continue
		}
		k := askKey{wire.AskBatchOf, pid}
		p.mu.Lock()
		if ws, ok := p.waits[k]; ok {
			out = append(out, ws...)
			p.dropWaiting(k)
		}
		p.mu.Unlock()
	}
	return out
}

// retakeOthers takes in again, for every peer but p, the items it kept
// waiting on a batch-of ask for a pool of series id that is indexed now
// (S6-24, G15.9, D308). A batch taken from p, the peer that sent it,
// frees the items of a pool in it that other peers sent too: before, they
// waited until their senders sent them again (C8), and were forwarded
// only then. An item whose pool is not indexed yet keeps waiting, and is
// taken when sent again (a delay only).
func (h *Host) retakeOthers(id hash.Hash, p *peer) {
	eng := h.n.Engine()
	h.mu.Lock()
	others := make([]*peer, 0, len(h.peers))
	for _, o := range h.peers {
		if o != p {
			others = append(others, o)
		}
	}
	h.mu.Unlock()
	known := func(pid hash.Hash) bool { return eng.HoldsPoolID(id, pid) }
	for _, o := range others {
		if err := h.retake(o, o.takeKnownBatchWaits(known)); err != nil {
			h.misbehave(o, err)
		}
	}
}

// retake takes in again the items ws from p that waited on an ask, never
// charged, and notes each, so the copy p sends again (C8) is not charged
// as a repeat (ORANGE-075).
func (h *Host) retake(p *peer, ws []wire.Message) error {
	if len(ws) == 0 {
		return nil
	}
	now := time.Now()
	p.mu.Lock()
	for _, w := range ws {
		p.noteRetookLocked(retookKey(w), now)
	}
	p.mu.Unlock()
	for _, w := range ws {
		if _, err := h.takeCreditItem(p, w); err != nil {
			return err
		}
	}
	return nil
}

// retookKey names a pushed item by its type and bytes.
func retookKey(m wire.Message) [32]byte {
	d := sha256.New()
	d.Write([]byte{byte(m.Type)})
	d.Write(m.Body)
	var k [32]byte
	d.Sum(k[:0])
	return k
}

// noteRetookLocked notes an item taken in again from p's waits, for
// askTTL, at most maxAsked at once, with p.mu held.
func (p *peer) noteRetookLocked(k [32]byte, now time.Time) {
	if p.retook == nil {
		p.retook = make(map[[32]byte]time.Time)
	}
	if len(p.retook) >= maxAsked {
		for x, at := range p.retook {
			if now.Sub(at) >= askTTL {
				delete(p.retook, x)
			}
		}
		if len(p.retook) >= maxAsked {
			return
		}
	}
	p.retook[k] = now
}

// retookLately reports whether m is an item from p taken in again from its
// waits within askTTL.
func (p *peer) retookLately(m wire.Message, now time.Time) bool {
	p.mu.Lock()
	n := len(p.retook)
	p.mu.Unlock()
	if n == 0 {
		return false
	}
	k := retookKey(m)
	p.mu.Lock()
	defer p.mu.Unlock()
	at, ok := p.retook[k]
	if ok && now.Sub(at) >= askTTL {
		delete(p.retook, k)
		ok = false
	}
	return ok
}

// waiting reports whether any item from p waits on an ask.
func (p *peer) waiting() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.waitN > 0
}

// takeWaiting returns, and forgets, the items from p that waited on the
// entry of kind and hash x.
func (p *peer) takeWaiting(kind uint8, x hash.Hash) []wire.Message {
	p.mu.Lock()
	defer p.mu.Unlock()
	k := askKey{kind, x}
	ws := p.waits[k]
	p.dropWaiting(k)
	return ws
}

// dropWaiting forgets the items waiting on k, and their bytes, with p.mu
// held.
func (p *peer) dropWaiting(k askKey) {
	ws := p.waits[k]
	if len(ws) == 0 {
		return
	}
	n := 0
	for _, m := range ws {
		n += waitSize(m)
		if rid := m.RequestID; rid != (hash.Hash{}) {
			if c, ok := p.wins[rid]; ok {
				if c.n--; c.n <= 0 {
					p.unwinLocked(rid)
				} else {
					p.wins[rid] = c
				}
			}
		}
	}
	p.waitN -= len(ws)
	p.waitBytes -= n
	if p.h != nil {
		p.h.waitTotal.Add(-int64(n))
	}
	delete(p.waits, k)
	delete(p.waitSet, k)
}

// dropAllWaiting forgets every item waiting from p, as it disconnects,
// with p.mu held.
func (p *peer) dropAllWaiting() {
	for k := range p.waits {
		p.dropWaiting(k)
	}
}

// leaveLocked marks p gone, as it disconnects, with p.mu held: its
// waiting items and their bytes go back to the node, its asks and walk
// are forgotten, and a job still being handled for it keeps and asks
// nothing more, so no bytes are counted that nothing would give back
// (RED-178).
func (p *peer) leaveLocked() {
	p.gone = true
	p.dropAllWaiting()
	for k := range p.asked {
		p.h.dropEntryAsk(p, k) // handed on to the next peer (D292)
	}
	if p.h != nil {
		p.h.deferredN.Add(-int64(len(p.deferred)))
	}
	p.asked, p.askedN, p.deferred = nil, [len(p.askedN)]int{}, nil
	p.walk, p.walkIDs, p.walkBytes = nil, nil, 0
	p.answers, p.answerMarks = nil, 0
	p.extras, p.extraLast, p.chainSeen, p.late, p.extWait = nil, nil, nil, nil, nil
	p.wins, p.winOrder, p.redo, p.redoSet, p.resumed, p.walkNoted = nil, nil, nil, nil, nil, nil
	p.walkEnded = nil
	p.stalled, p.stallSec = time.Time{}, wire.Section{}
}

// unask drops ask k, held, and the items waiting on it, with p.mu held:
// only takeWaiting hands them on, and it runs before the ask is dropped
// (RED-177).
func (p *peer) unask(k askKey) {
	delete(p.asked, k)
	delete(p.walkNoted, k)
	if _, ok := p.deferred[k]; ok {
		delete(p.deferred, k)
		if p.h != nil {
			p.h.deferredN.Add(-1)
		}
	}
	p.h.dropEntryAsk(p, k)
	if k.kind == wire.AskCreditEntries || k.kind == wire.AskPoolEntries {
		delete(p.extras, k.h)
		delete(p.extraLast, k.h)
	}
	p.askedN[k.kind]--
	p.dropWaiting(k)
}

// chainAnswer reports whether an entry from p that names rid as its
// RequestID is part of p's answer to this node's ask for entry rid (kind
// 2 or 3, open): the entries before the one asked for, sent with it,
// oldest first (D288). At most askReleases are taken so for one ask; past
// that, or with no such ask, the entry is a push. An entry of the asked
// kind must build on the one taken before it in the same answer (its
// Previous), as the chain before the asked entry does, or it is a push,
// charged as any (RED-181): so a peer cannot send repeats of whatever it
// likes as uncharged extras. A pool ask's answer carries credit entries
// too, before the pool entry that names them; those stay bounded by
// askReleases only. typ is the entry's type, x works out its hash, and
// prev is its Previous.
func (p *peer) chainAnswer(rid hash.Hash, typ wire.Type, x func() hash.Hash, prev hash.Hash) bool {
	if rid == (hash.Hash{}) {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_, c := p.asked[askKey{wire.AskCreditEntries, rid}]
	_, pe := p.asked[askKey{wire.AskPoolEntries, rid}]
	ext := p.extAnswerLocked(rid) // an extension: a pool ask's answer, oldest first (D339)
	pe = pe || ext
	if !c && !pe {
		return false
	}
	if (!ext && p.extras[rid] >= askReleases) || p.extras[rid] >= extMaxItems {
		return false
	}
	switch {
	case (c && typ == wire.TypeCreditEntry) || (pe && typ == wire.TypePoolEntry):
		if last, ok := p.extraLast[rid]; ok && prev != last {
			return false // not on the chain the answer is sending
		} else if !ok && ext && typ == wire.TypePoolEntry && prev != p.extAsks[rid].anchor {
			return false // an extension starts right after its anchor (RED-199)
		}
		if p.extraLast == nil {
			p.extraLast = make(map[hash.Hash]hash.Hash)
		}
		p.extraLast[rid] = x()
	case pe && typ == wire.TypeCreditEntry:
	default:
		return false
	}
	if p.extras == nil {
		p.extras = make(map[hash.Hash]int)
	}
	p.extras[rid]++
	return true
}

// poolWalkLocked reports, with p.mu held, whether rid is this node's
// open pool ask to p, or extension ask, whose answer is a chain of pool
// entries with their credit entries.
func (p *peer) poolWalkLocked(rid hash.Hash) bool {
	_, ok := p.asked[askKey{wire.AskPoolEntries, rid}]
	return ok || p.extAnswerLocked(rid)
}

// walkNotedOf reports whether the credit ask for x is one noted for a
// pool walk, not sent (ORANGE-084).
func (p *peer) walkNotedOf(x hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return isNoted(p.walkNoted, askKey{wire.AskCreditEntries, x})
}

// notedAsk is a credit ask noted for a pool walk, not sent: the walk's
// request id, and the section to ask in (ORANGE-084, C33).
type notedAsk struct {
	walk hash.Hash
	sec  wire.Section
}

func isNoted(m map[askKey]notedAsk, k askKey) bool {
	_, ok := m[k]
	return ok
}

// endWalk notes that pool walk rid with p reached history held here
// (D576), and reports whether that is new: only an open pool walk or
// extension paging of p is noted, so the notes are bounded by its open
// asks, and a peer that sends the same last page again notes nothing
// new.
func (p *peer) endWalk(rid hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.gone || rid == (hash.Hash{}) || !p.poolWalkLocked(rid) || p.walkEnded[rid] {
		return false
	}
	if p.walkEnded == nil {
		p.walkEnded = make(map[hash.Hash]bool)
	}
	p.walkEnded[rid] = true
	return true
}

// flushNoted makes each credit ask noted for a walk of p that has ended,
// answered in full, cut short or gone stale, without bringing what it
// asked for, while an item still waits on it; one nothing waits on is
// let go. Else, with the Previous's pool entry held but its credit
// entries pruned (C7), the walk stops at that entry and never brings it,
// the noted ask expires with what waits on it, and the chase fetches the
// same history again without end (C33). Called each second from
// resumeAll.
func (h *Host) flushNoted(p *peer, now time.Time) {
	p.mu.Lock()
	for rid := range p.walkEnded {
		if !p.poolWalkLocked(rid) {
			delete(p.walkEnded, rid) // its walk's ask closed
		}
	}
	if p.gone || len(p.walkNoted) == 0 {
		p.mu.Unlock()
		return
	}
	type due struct {
		k   askKey
		sec wire.Section
	}
	var send []due
	for k, n := range p.walkNoted {
		if p.poolWalkLocked(n.walk) && !p.walkEnded[n.walk] {
			continue // its walk may still bring it
		}
		delete(p.walkNoted, k)
		if _, ok := p.asked[k]; ok && len(p.waits[k]) > 0 {
			p.asked[k] = now
			h.noteEntryAsk(p, k, now)
			send = append(send, due{k, n.sec})
		}
	}
	p.mu.Unlock()
	for _, d := range send {
		m := wire.Message{Body: wire.CreditAsk{Kind: d.k.kind, Hashes: []hash.Hash{d.k.h}}.Encode()}
		m.Type, m.Section = wire.TypeCreditAsk, d.sec
		p.send(m)
	}
}

// sawChainEntry notes x, an entry p sent in a chain answer, so an entry
// of the same answer that waits on it does not ask for it again (D288).
func (p *peer) sawChainEntry(x, rid hash.Hash, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.gone {
		return
	}
	if p.chainSeen == nil {
		p.chainSeen = make(map[hash.Hash]seenAt)
	}
	if len(p.chainSeen) < maxAsked {
		p.chainSeen[x] = seenAt{now, rid}
	}
}

// asking reports whether this node has asks of kind open with p, so a
// pushed entry's hash is worked out to match them only then: a credit
// entry's costs 0.8 µs with one transaction and 104 µs with 256
// (ORANGE-073).
func (p *peer) asking(kind uint8) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.askedN[kind] > 0
}

// answered reports whether this node asked p for entry x (kind 2 or 3):
// x is p's answer. The ask is forgotten once x is taken (forget): an
// answer that itself waits keeps it, so the items that wait on x do not
// ask for it again while it waits (ORANGE-073).
func (p *peer) answered(kind uint8, x hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.asked[askKey{kind, x}]
	return ok
}

// forget drops the ask for k, if any: what it asked for is here.
func (p *peer) forget(kind uint8, x hash.Hash) {
	p.mu.Lock()
	k := askKey{kind, x}
	if _, ok := p.asked[k]; ok {
		p.unask(k)
	}
	p.mu.Unlock()
}

// lateAsk is an ask of a peer dropped as another peer sent what it asked
// for: when, and how many items it has taken as late answers since.
type lateAsk struct {
	at time.Time
	n  int
}

// forgetLate drops the ask for k, if any, as forget does, as another
// peer sent what it asked for: what p sends after under it, within
// askTTL, is a late answer (lateAnswer, D342).
func (p *peer) forgetLate(kind uint8, x hash.Hash, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	k := askKey{kind, x}
	if _, ok := p.asked[k]; !ok || p.gone {
		return
	}
	p.unask(k)
	if p.late == nil {
		p.late = make(map[hash.Hash]lateAsk)
	}
	if len(p.late) >= maxAsked {
		for y, l := range p.late {
			if now.Sub(l.at) >= askTTL {
				delete(p.late, y)
			}
		}
	}
	if len(p.late) < maxAsked {
		p.late[x] = lateAsk{at: now}
	}
}

// lateAnswer reports whether an item from p naming rid is a late answer
// to an ask of p dropped within askTTL as another peer sent what it
// asked for: a slow peer's answer to an ask handed on (ORANGE-080). It
// is not requested data, but not a push either: never charged, and
// never passed on as a push of an item taken as requested (C18.1, D342).
// At most askReleases items an ask are so, as many as a chain answer
// takes; past that they are pushes, charged as any.
func (p *peer) lateAnswer(rid hash.Hash, now time.Time) bool {
	if rid == (hash.Hash{}) {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	l, ok := p.late[rid]
	if !ok {
		return false
	}
	if now.Sub(l.at) >= askTTL || l.n >= askReleases {
		delete(p.late, rid)
		return false
	}
	l.n++
	p.late[rid] = l
	return true
}

// answering reports whether a batch-of ask to p is fresh: releases from
// p may be its answer.
func (p *peer) answering(now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.lastBatchAsk.IsZero() && now.Sub(p.lastBatchAsk) < askTTL
}

// takeAnswerCredit spends one release of the answers p may send outside
// its entry budget, if a batch-of ask to it is fresh. A release p marked
// as an answer (mark) is counted, for markAnswer to read (C17, D284).
func (p *peer) takeAnswerCredit(now time.Time, mark bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.answerCredit <= 0 || p.lastBatchAsk.IsZero() || now.Sub(p.lastBatchAsk) >= askTTL {
		return false
	}
	p.answerCredit--
	if mark {
		p.answerMarks = min(p.answerMarks+1, answerCap)
	}
	return true
}

// takeMark spends one marked answer counted against answerCredit, and
// reports whether there was one: a marked release past that credit is a
// push (C17). Every marked release spends one, whatever becomes of it,
// so marks counted in a window are not left for later releases.
func (p *peer) takeMark() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.answerMarks <= 0 || p.gone {
		return false
	}
	p.answerMarks--
	return true
}

// markAnswer notes batch bid as released in answer to this node's ask, for
// takeRivalOne to read. It is called only for a marked release that goes
// to the batch versions, so no note is left by a release this node holds
// or takes on its running chain (ORANGE-076).
func (p *peer) markAnswer(bid hash.Hash, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.gone {
		return
	}
	if p.answers == nil {
		p.answers = make(map[hash.Hash]time.Time)
	}
	if len(p.answers) < answerCap {
		p.answers[bid] = now
	}
}

// takeAnswer reports, and forgets, whether batch bid was noted as a marked
// answer from p within 4×askTTL. takeRivalOne reads it for every rival
// release, whether taken, kept by a walk or held already, so a note is
// never left behind (ORANGE-076).
func (p *peer) takeAnswer(bid hash.Hash, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	at, ok := p.answers[bid]
	if ok {
		delete(p.answers, bid)
	}
	return ok && now.Sub(at) < 4*askTTL
}

// answersAsk reports, and forgets, whether batch bid's release from p
// answers an ask of this node's (C17, D284): it is the batch a walk asked
// for by id, or one p marked as an answer within 4×askTTL. Any other
// release is a push, whether or not an ask to p is fresh. (Finding the
// answers of a peer that could not mark, by the pools asked, D303, went
// with the retire plan's step 3: every kept peer marks, D516.)
func (p *peer) answersAsk(bid hash.Hash, now time.Time) bool {
	p.mu.Lock()
	at, marked := p.answers[bid]
	delete(p.answers, bid)
	_, walked := p.asked[askKey{wire.AskReleases, bid}]
	p.mu.Unlock()
	return walked || (marked && now.Sub(at) < 4*askTTL)
}

// entryHolder is what entryChains reads of a series' batch versions.
type entryHolder interface {
	CreditEntry(hash.Hash) (*credit.Entry, bool)
	PoolEntry(hash.Hash) (*poolentry.Entry, bool)
}

// entryChains answers an ask for credit entries (kind 2) or pool entries
// (kind 3) by hash with each entry and those before it, oldest first, so
// a node behind on a chain takes it in one round trip, not one a step
// (ORANGE-075 P2, D288): a credit entry's earlier entries of its credit;
// a pool entry's earlier pool entries, each after the credit entries it
// names. Each message names the hash asked for as its RequestID, so the
// asker takes the extras as requested data. An answer is held to
// askReleases messages and answerBytes, keeping the newest.
func (h *Host) entryChains(hd entryHolder, id hash.Hash, kind uint8, hs []hash.Hash) []wire.Message {
	var out []wire.Message
	seen := make(map[hash.Hash]bool)
	bytes := 0
	// add puts a message for an entry on back, if the answer has room.
	add := func(back *[]wire.Message, t wire.Type, x, ask hash.Hash, body []byte) bool {
		if seen[x] {
			return true
		}
		if len(out)+len(*back) >= askReleases || (bytes+len(body) > answerBytes && len(out)+len(*back) > 0) {
			return false
		}
		seen[x] = true
		bytes += len(body)
		m := h.creditItemMsg(t, id, body)
		m.RequestID = ask
		*back = append(*back, m)
		return true
	}
	for _, ask := range hs {
		var back []wire.Message // newest first
		x := ask
		for x != (hash.Hash{}) && !seen[x] {
			if kind == wire.AskCreditEntries {
				e, ok := hd.CreditEntry(x)
				if !ok || !add(&back, wire.TypeCreditEntry, x, ask, e.Encode()) {
					break
				}
				x = e.Previous
				continue
			}
			e, ok := hd.PoolEntry(x)
			if !ok || !add(&back, wire.TypePoolEntry, x, ask, e.Encode()) {
				break
			}
			// Its credit entries go before it, so it finds them held.
			for i := len(e.Credits) - 1; i >= 0; i-- {
				if ce, ok := hd.CreditEntry(e.Credits[i]); ok && !add(&back, wire.TypeCreditEntry, e.Credits[i], ask, ce.Encode()) {
					break
				}
			}
			x = e.Previous
		}
		slices.Reverse(back)
		out = append(out, back...)
	}
	return out
}

// handleCreditAsk answers a credit ask from p with what this node holds
// of it, as pushes. It was charged to p's request budget in dispatch.
func (h *Host) handleCreditAsk(p *peer, m wire.Message) error {
	if m.Section.Depth != 2 {
		return fmt.Errorf("%w: a credit ask outside a series section", wire.ErrMalformed)
	}
	a, err := wire.DecodeCreditAsk(m.Body)
	if err != nil {
		return err
	}
	id := m.Section.Series
	if iss, ok := h.issuers[id]; !ok || iss != m.Section.Issuer {
		return nil // not a series this node follows
	}
	home, ok := h.n.Engine().PoolHome(id)
	if !ok {
		return nil
	}
	hd, okv := home.Versions()
	if !okv {
		// An implied series: its newest release answers a batch-of ask;
		// credit and pool entries are answered from its credit pools as
		// for a series with versions (C46, D445). It has no other
		// releases to send.
		switch a.Kind {
		case wire.AskBatchOf:
			h.answerImpliedBatchOf(p, id, a.Hashes)
			return nil
		case wire.AskCreditEntries, wire.AskPoolEntries:
		default:
			return nil
		}
	}
	var out []wire.Message
	switch a.Kind {
	case wire.AskBatchOf, wire.AskReleases:
		// The release of the batch holding each pool id (kind 1), or of
		// each batch id (kind 4, C16), and those before it back to one on
		// this node's running chain, which the asker was sent on connect:
		// oldest first, so each finds the one before it held (askReleases
		// at most).
		run := h.followedGrowing(id)
		seen := make(map[hash.Hash]bool)
		bytes := 0
		// The pools asked by id, named by number with the batch holding
		// them, to a peer that takes that form (S6-11, D329).
		var refsBy map[hash.Hash][]wire.PoolRef
		if a.Kind == wire.AskBatchOf {
			refsBy = h.poolRefsOf(hd, a.Hashes)
		}
		for _, x := range a.Hashes {
			b, ok := x, true
			if a.Kind == wire.AskBatchOf {
				b, ok = hd.BatchOf(x)
			}
			if !ok {
				continue
			}
			var back []wire.Message
			for len(out)+len(back) < askReleases && !seen[b] {
				r, ok := hd.Release(b)
				if !ok {
					break
				}
				// Encoded once, for its size and to send (ORANGE-074 P4).
				msg := h.answerMsg(p, r)
				if refs, ok := refsBy[b]; ok {
					msg.Type, msg.Body = wire.TypeBatch, wire.EncodeBatchPools(refs, r.Encode())
					delete(refsBy, b)
				}
				if bytes += len(msg.Body); bytes > answerBytes && len(out)+len(back) > 0 {
					break
				}
				seen[b] = true
				back = append(back, msg)
				if run != nil && run.Holds(r) {
					break
				}
				b = r.Batch.Previous
			}
			slices.Reverse(back)
			out = append(out, back...)
		}
	case wire.AskCreditEntries, wire.AskPoolEntries:
		// Requested data spends none of the asker's budget, so the chain
		// goes at the pace p's send queue takes (D288; every kept peer
		// takes chain answers, D516).
		h.sendRoomy(p, h.entryChains(home, id, a.Kind, a.Hashes))
		return nil
	}
	h.sendPaced(p, out)
	return nil
}

// answerImpliedBatchOf answers a batch-of ask about a growing series
// whose batches' fields follow (one version of each batch, no batch
// versions): its newest release, which proves every batch before it, so
// one message answers every pool id asked that this node holds (S6-30,
// D304). An ask naming no pool held here gets nothing, as for a series
// with versions.
func (h *Host) answerImpliedBatchOf(p *peer, id hash.Hash, pids []hash.Hash) {
	s := h.followedGrowing(id)
	if s == nil {
		return
	}
	cp, ok := h.n.Engine().CreditPools(id)
	if !ok {
		return
	}
	for _, pid := range pids {
		if _, ok := cp.PoolIndex(pid); ok {
			if r, ok := s.NewestRelease(); ok {
				h.sendPaced(p, []wire.Message{h.answerMsg(p, r)})
			}
			return
		}
	}
}
