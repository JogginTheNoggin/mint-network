package p2p

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Step 6i (D292, ORANGE-079 P2): an entry this node lacks is asked of one
// peer at a time. When an item from another peer waits on the same entry
// while that ask is live, its ask is noted, not sent (deferred), and it
// waits uncharged; when the entry is taken, from whichever peer, the
// items every peer kept waiting on it are taken in again. So a node
// behind on a chain held by several peers walks it with one, and fetches
// it once, not once a peer. Node policy only.

// entryAsk is the peer an entry ask was last sent to, and when; whether
// any of its answer has come, so only the first is timed (ORANGE-080);
// whether that peer sent the entry asked for (got); and the ask that
// entry, or the answer it ends, made of the same peer for what is older
// (below). Past hedge the ask is live only while the walk below it with
// that peer is: each ask down to the lowest was answered with its entry,
// and the lowest was sent within hedge (RED-183, D293).
type entryAsk struct {
	p        *peer
	at       time.Time
	answered bool
	got      bool
	below    askKey
}

// hedgeMin and hedgeFactor set hedge: hedgeFactor times the quickest
// first answer to an entry ask lately seen from any peer
// (Host.quickest), at least hedgeMin and at most askHandoff. An entry
// ask holds back the same ask to other peers for hedge, or while its
// peer answered something within hedge, and never while its peer's
// answers take longer than hedge on average: a peer that stops
// answering, or answers far slower than another did, hands the walk on
// (ORANGE-080).
const (
	hedgeMin    = 250 * time.Millisecond
	hedgeFactor = 4
)

// hedge is how long an entry ask with no answer yet is live (ORANGE-080).
func (h *Host) hedge() time.Duration {
	d := time.Duration(h.quickest.Load()) * hedgeFactor
	return min(max(d, hedgeMin), askHandoff)
}

// sampleAnswer notes, as an entry from p answers the ask for rid, how
// long the first of that answer took: into p's running answer time
// (peer.answerLat, half the old and half the new), and into
// Host.quickest, which a quicker answer lowers at once and which is
// otherwise kept for askTTL (ORANGE-080).
func (h *Host) sampleAnswer(p *peer, rid hash.Hash, now time.Time) {
	if h == nil || rid == (hash.Hash{}) {
		return
	}
	h.askMu.Lock()
	defer h.askMu.Unlock()
	var lat time.Duration
	for _, kind := range []uint8{wire.AskPoolEntries, wire.AskCreditEntries} {
		k := askKey{kind, rid}
		if e, ok := h.entryAsks[k]; ok && e.p == p {
			if !e.answered {
				e.answered = true
				h.entryAsks[k] = e
				lat = now.Sub(e.at)
			}
			break
		}
	}
	if lat <= 0 {
		return
	}
	if old := p.answerLat.Load(); old == 0 {
		p.answerLat.Store(int64(lat))
	} else {
		p.answerLat.Store((old + int64(lat)) / 2)
	}
	if q := h.quickest.Load(); q == 0 || int64(lat) < q || now.Sub(h.quickestAt) >= askTTL {
		h.quickest.Store(int64(lat))
		h.quickestAt = now
	}
}

// askHandoff is how long an entry ask to one peer holds back the same
// ask to others, from when it was sent or from that peer's last answer:
// a peer that stops answering hands the ask on to the next within it.
const askHandoff = 2 * resumeIdle

// isEntryAsk reports whether k asks for a credit or pool entry.
func isEntryAsk(k askKey) bool {
	return k.kind == wire.AskCreditEntries || k.kind == wire.AskPoolEntries
}

// noteEntryAsk records that entry ask k was sent to p. Taken with p.mu
// held or not: askMu is only ever taken inside a peer's lock, never the
// other way round.
func (h *Host) noteEntryAsk(p *peer, k askKey, now time.Time) {
	if h == nil || !isEntryAsk(k) {
		return
	}
	h.askMu.Lock()
	if h.entryAsks == nil {
		h.entryAsks = make(map[askKey]entryAsk)
	}
	h.entryAsks[k] = entryAsk{p: p, at: now}
	h.askMu.Unlock()
}

// gotEntry notes that p sent the entry entry ask k asked of it, if that
// ask is p's: the entry is here, waiting on what is older, so asking
// another peer for it brings nothing new (RED-183, D293).
func (h *Host) gotEntry(p *peer, k askKey) {
	if h == nil || !isEntryAsk(k) {
		return
	}
	h.askMu.Lock()
	if e, ok := h.entryAsks[k]; ok && e.p == p {
		e.got = true
		h.entryAsks[k] = e
	}
	h.askMu.Unlock()
}

// dropEntryAsk forgets that entry ask k is open with p, if it is p's.
func (h *Host) dropEntryAsk(p *peer, k askKey) {
	if h == nil || !isEntryAsk(k) {
		return
	}
	h.askMu.Lock()
	if e, ok := h.entryAsks[k]; ok && e.p == p {
		delete(h.entryAsks, k)
	}
	h.askMu.Unlock()
}

// coveredBy reports whether entry ask k is live with a peer other than
// q: sent within hedge, or, within askTTL, while that peer walks the
// chain below it (entryAsk); and never while that peer's answers take
// longer than hedge on average. A peer that answers other asks, or sends
// parts of an answer, but not the entry asked for, holds it back at most
// hedge; one that sent it and then stops answering, at most hedge after
// its last ask down the walk (RED-183, D293); one far slower than the
// quickest, not at all (ORANGE-080).
func (h *Host) coveredBy(q *peer, k askKey, now time.Time) bool {
	return h.coveredMemo(q, k, now, nil)
}

// walkMemo holds, for one tick of the hand-on timer, the latest send
// time down the walk below each ask looked at (walkFreshLocked), so the
// tick walks each chain once, not once per ask held back on it
// (RED-184, D295). Each is kept with its own ask's send time, so an ask
// sent anew since is walked again; a change further down shows from the
// next tick, a handOnEvery later.
type walkMemo map[askKey]walkSeen

type walkSeen struct {
	at, fresh time.Time
}

// coveredMemo is coveredBy, reading and filling memo when it is not nil.
func (h *Host) coveredMemo(q *peer, k askKey, now time.Time, memo walkMemo) bool {
	if h == nil || !isEntryAsk(k) {
		return false
	}
	h.askMu.Lock()
	defer h.askMu.Unlock()
	e, ok := h.entryAsks[k]
	if !ok || e.p == q || now.Sub(e.at) >= askTTL {
		return false
	}
	// That peer answers far slower than the quickest lately: the walk is
	// handed on (ORANGE-080).
	hd := h.hedge()
	if l := e.p.answerLat.Load(); l > int64(hd) {
		return false
	}
	if now.Sub(e.at) < hd {
		return true
	}
	if now.Sub(h.walkFreshLocked(k, e, memo)) < hd {
		return true
	}
	// That peer sent the entry, but the walk below it is held up by this
	// node's own wait bounds and goes on by asks made again (C18.2),
	// which the links below it do not follow, at this node's pace, not
	// the peer's: it holds for askHandoff from when that walk was last
	// held up or went on. Handed on, the next peer's walk meets the same
	// bounds, and the chain is fetched again (ORANGE-081).
	return e.got && now.Sub(time.Unix(0, e.p.stallAt.Load())) < askHandoff
}

// walkFreshLocked returns the latest send time of ask k (whose entry is
// e) and of the asks down the walk below it with the same peer: k, then,
// while an ask's entry was got, the ask linked below it (D293). With
// askMu held. With memo, every ask on the way is noted with the latest
// send time at or below it, and a walk meeting one noted already stops
// there, so one tick costs one step per ask held, however many asks are
// held back on the chain (RED-184, D295). At most one step per ask held,
// so a cycle of links cannot loop.
func (h *Host) walkFreshLocked(k askKey, e entryAsk, memo walkMemo) time.Time {
	type step struct {
		k  askKey
		at time.Time
	}
	path := []step{{k, e.at}}
	var seed time.Time
	for range maxAsked {
		if !e.got || e.below == (askKey{}) {
			break
		}
		n, ok := h.entryAsks[e.below]
		if !ok || n.p != e.p {
			break
		}
		if m, ok := memo[e.below]; ok && m.at.Equal(n.at) {
			seed = m.fresh
			break
		}
		path = append(path, step{e.below, n.at})
		e = n
		h.walkSteps++
	}
	fresh := seed
	for i := len(path) - 1; i >= 0; i-- {
		if path[i].at.After(fresh) {
			fresh = path[i].at
		}
		if memo != nil {
			memo[path[i].k] = walkSeen{path[i].at, fresh}
		}
	}
	return fresh
}

// linkBelow notes that p was asked for k for an entry of its answer to
// the ask for rid (either kind), which waits on k: that ask stays live
// while k's does (RED-183, D293). With p.mu held or not. Only an ask
// sent to p links: an entry of a chain answer waiting on the one before
// it in the same answer notes that ask without sending it (D288), and
// linking to it broke the walk below, so a healthy walk was handed on
// to another peer whenever an answer took longer than the hedge to
// stream (D294).
func (h *Host) linkBelow(p *peer, rid hash.Hash, k askKey) {
	if h == nil || rid == (hash.Hash{}) || !isEntryAsk(k) {
		return
	}
	h.askMu.Lock()
	defer h.askMu.Unlock()
	if n, ok := h.entryAsks[k]; !ok || n.p != p {
		return
	}
	for _, kind := range []uint8{wire.AskPoolEntries, wire.AskCreditEntries} {
		r := askKey{kind, rid}
		if r == k {
			continue
		}
		if e, ok := h.entryAsks[r]; ok && e.p == p {
			e.below = k
			h.entryAsks[r] = e
			return
		}
	}
}

// deferLocked notes entry ask k of p without sending it, with p.mu held:
// another peer has it (coveredBy). Items from p wait on it uncharged.
func (p *peer) deferLocked(k askKey, sec wire.Section, now time.Time) {
	p.asked[k] = now
	p.askedN[k.kind]++
	if p.deferred == nil {
		p.deferred = make(map[askKey]wire.Section)
	}
	if _, ok := p.deferred[k]; !ok && p.h != nil {
		p.h.deferredN.Add(1)
	}
	p.deferred[k] = sec
}

// sendDeferred sends p the asks it holds deferred that no other peer
// covers any longer: that peer left, stopped answering, or was answered
// and the entry is still not here. From the ask timer.
func (h *Host) sendDeferred(p *peer, now time.Time) {
	h.sendDeferredMemo(p, now, nil)
}

// sendDeferredMemo is sendDeferred with a walkMemo shared by one tick.
func (h *Host) sendDeferredMemo(p *peer, now time.Time, memo walkMemo) {
	p.mu.Lock()
	if p.gone || len(p.deferred) == 0 {
		p.mu.Unlock()
		return
	}
	type group struct {
		kind uint8
		sec  wire.Section
	}
	send := make(map[group][]hash.Hash)
	for k, sec := range p.deferred {
		if h.coveredMemo(p, k, now, memo) {
			continue
		}
		delete(p.deferred, k)
		h.deferredN.Add(-1)
		p.asked[k] = now
		h.noteEntryAsk(p, k, now)
		g := group{k.kind, sec}
		send[g] = append(send[g], k.h)
	}
	p.mu.Unlock()
	for g, hs := range send {
		for len(hs) > 0 {
			n := min(len(hs), wire.MaxAskHashes)
			m := wire.Message{Body: wire.CreditAsk{Kind: g.kind, Hashes: hs[:n]}.Encode()}
			m.Type, m.Section = wire.TypeCreditAsk, g.sec
			p.send(m)
			hs = hs[n:]
		}
	}
}

// othersWaiting reports whether any peer but p keeps items waiting.
func (h *Host) othersWaiting(p *peer) bool {
	p.mu.Lock()
	own := p.waitBytes
	p.mu.Unlock()
	return h.waitTotal.Load() > int64(own)
}

// takeOthersWaiting takes in again, now entry x of kind is taken from p,
// the items every other peer kept waiting on it, and forgets their asks
// for it: those asks were deferred to p's, or asked in parallel, and the
// entry is here (D292).
func (h *Host) takeOthersWaiting(p *peer, kind uint8, x hash.Hash) error {
	h.mu.Lock()
	ps := make([]*peer, 0, len(h.peers))
	for _, q := range h.peers {
		if q != p {
			ps = append(ps, q)
		}
	}
	h.mu.Unlock()
	for _, q := range ps {
		ws := q.takeWaiting(kind, x)
		q.forgetLate(kind, x, time.Now())
		if err := h.retake(q, ws); err != nil {
			return err
		}
	}
	return nil
}

// handOn sends every peer the deferred asks no other peer covers now:
// as a peer leaves, its asks go to the next at once (ORANGE-080).
func (h *Host) handOn(now time.Time) {
	h.mu.Lock()
	ps := make([]*peer, 0, len(h.peers))
	for _, p := range h.peers {
		ps = append(ps, p)
	}
	h.mu.Unlock()
	memo := walkMemo{} // one tick: each chain walked once (RED-184)
	for _, p := range ps {
		h.sendDeferredMemo(p, now, memo)
	}
}

// handOnEvery is how often the asks held back for other peers are
// looked at, so each goes out within this of its hedge passing, not on
// the 1 s ask timer: half the least hedge (ORANGE-080 P2, D294).
const handOnEvery = hedgeMin / 2

// handOnDue sends the held-back asks whose hedge has passed, on the
// handOnEvery timer; it looks at no peer while none is held back.
func (h *Host) handOnDue(now time.Time) {
	if h.deferredN.Load() <= 0 {
		return
	}
	h.handOn(now)
}
