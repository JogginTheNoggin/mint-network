package p2p

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Extension requests (S6-08, G14.3, HD 5.1, 5.2, 5.6, D339; types 86
// and 87, FeatureCreditItems version 10; wire/extension.go).
//
// A node asks a peer for the pool entries of its selected history of one
// pool after the node's own leading pool entry (Extend), with the node's
// own computed weight of that history as the weight to beat. A peer whose
// selected history is heavier and holds that pool entry answers with the
// pool entries after it, oldest first, up to the ask's limit, with what
// the variant asks for, as chain answers carrying the ask's request id,
// and then the reply, which says whether it holds more. The node asks
// again from the last pool entry sent while the reply says more, so a
// history of any length is taken a page at a time (no depth limits). A
// peer heavier without that pool entry answers "heavier, not from this
// entry", and the node steps back: it asks again from the pool entry
// before it, until the peer answers with an extension or the pool root
// is reached (HD 5.2). From the pool root an ask is the full history
// request (HD 5.6).
//
// What an extension brings is requested data (G15.2, FW 8): taken
// uncharged, kept, never passed on nor rewarded, as a chain answer is
// (chainAnswer); at most extMaxItems items an ask, past which they are
// pushes. A reply to an ask this node opened is free; another is charged
// as a request. Only the stated weight decides whether a peer sends; the
// node switches only on the weight it then computes itself.

const (
	// extMaxEntries is the most pool entries one extension carries; an
	// ask's limit above it, or 0, is held to it.
	extMaxEntries = 64
	// extMaxItems bounds the items (pool entries, credit entries and
	// layers) one extension carries, and that its asker takes as
	// requested; extBytes the bytes the answerer sends in one.
	extMaxItems = 4096
	extBytes    = 4 << 20
	// maxExtAsks bounds the extension asks open to one peer.
	maxExtAsks = 64
)

// extItemCap and extByteCap are the caps an answer keeps to: extMaxItems
// and extBytes, lowered in tests. extTTL is how long an extension ask
// waits for its reply before it is asked again, at most extRetries
// times (S6-09, D340): askTTL, lowered in tests.
var (
	extItemCap = extMaxItems
	extByteCap = extBytes
)

// extTTLns is extTTL in nanoseconds, atomic as tests set it while hosts
// run.
var extTTLns atomic.Int64

func init() { extTTLns.Store(int64(askTTL)) }

// extTTL is how long an extension ask waits for its reply.
func extTTL() time.Duration { return time.Duration(extTTLns.Load()) }

// extRetries is how many times an extension ask left unanswered is asked
// again before paging that peer for the pool stops, left to the next
// check.
const extRetries = 2

// extAsk is an open extension ask to a peer.
type extAsk struct {
	series, pool hash.Hash
	variant      uint8
	limit        uint16
	anchor       hash.Hash
	at           time.Time
	claimed      bool
	// back is how many pool entries the next step back goes (1, 2, 4,
	// ..., never capped); tries how many times this ask went out.
	back  int
	tries int
	// beat0 asks with no weight to beat (the near fallback, S6-21).
	beat0 bool
	// layered marks the paging from the pool root with the layers, asked
	// once a chase brought nothing new from a peer still stated heavier
	// (D447): it is not asked again from its own end.
	layered bool
	// fresh: the answer brought a pool entry this node did not hold
	// before (set as it is taken, takeCreditItemFree). anchors are the
	// anchors asked from in this chase's paging, shared by its asks: one
	// is never asked from again in it (RED-200, D343).
	fresh   bool
	anchors map[hash.Hash]struct{}
	// seg marks a segment of a layered search (RED-221, D511,
	// layersearch.go): it started at start, span pool entries before
	// the tip the search started from, and pages up to stop (the start
	// of the segment before it; zero for the first, which pages to the
	// peer's end). goal is the stated weight it ends at (nil: the pool
	// root), stated the weight its mark was made for, marked whether one
	// was, key the mark, w0 this node's weight at the start, and
	// gotFresh whether a page of the search brought a pool entry new
	// here.
	seg         bool
	start, stop hash.Hash
	span        int
	goal        []byte
	stated      []byte
	marked      bool
	markN       uint64
	key         searchKey
	w0          weight.Weight
	gotFresh    bool
}

// extFresh notes that a pool entry of p's answer to extension ask rid was
// new here.
func (p *peer) extFresh(rid hash.Hash) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if a, ok := p.extAsks[rid]; ok {
		a.fresh = true
	}
}

// claimExtAsk reports whether rid is an open extension ask to p no reply
// has claimed yet, and claims it: only the first reply is free.
func (p *peer) claimExtAsk(rid hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.extAsks[rid]
	if !ok || a.claimed {
		return false
	}
	a.claimed = true
	return true
}

// extAnswerLocked reports whether rid is an open extension ask to p, so
// what carries it is requested data. p.mu is held.
func (p *peer) extAnswerLocked(rid hash.Hash) bool {
	_, ok := p.extAsks[rid]
	return ok
}

// extOpen reports whether rid is an open extension ask to p.
func (p *peer) extOpen(rid hash.Hash) bool {
	if rid == (hash.Hash{}) {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.extAnswerLocked(rid)
}

// extAnswer is extAnswerLocked, taking p.mu, and counts one more item
// of rid's answer: past extMaxItems they are pushes.
func (p *peer) extAnswer(rid hash.Hash) bool {
	if rid == (hash.Hash{}) {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.extAnswerLocked(rid) || p.extras[rid] >= extMaxItems {
		return false
	}
	if p.extras == nil {
		p.extras = make(map[hash.Hash]int)
	}
	p.extras[rid]++
	return true
}

// Extend asks the peer with node id peerID for the pool entries of pool
// pid of series id after this node's leading pool entry, with what
// variant names, limit pool entries a reply (0: as many as the peer
// sends), and follows on through the replies (S6-08, D339). It reports
// whether the ask went out.
func (h *Host) Extend(peerID string, id, pid hash.Hash, variant uint8, limit uint16) bool {
	p := h.peerByID(peerID)
	if p == nil {
		return false
	}
	tip, ok := h.ownTip(id, pid)
	if !ok {
		return false
	}
	return h.askExtension(p, extAsk{series: id, pool: pid, variant: variant, limit: limit, anchor: tip})
}

// ownTip returns this node's leading pool entry of pool pid of series id,
// or the pool root when it holds none of it.
func (h *Host) ownTip(id, pid hash.Hash) (hash.Hash, bool) {
	at, ok := h.n.Engine().PoolsHolding(id, pid) // either kind (C46, D445)
	if !ok {
		return hash.Hash{}, false
	}
	tip, _, err := at.Pools.Selected(at.Index)
	return tip, err == nil
}

// poolWeight returns this node's computed weight of its selected history
// of pool pid of series id: 0 when it holds none.
func (h *Host) poolWeight(id, pid hash.Hash) weight.Weight {
	at, ok := h.n.Engine().PoolsHolding(id, pid) // either kind (C46, D445)
	if !ok {
		return weight.Zero
	}
	x, err := at.Pools.Extension(at.Index, poolentry.Root(h.seriesHash(id), pid), 0)
	if err != nil {
		return weight.Zero
	}
	return x.Weight
}

// seriesHash is series id's hash function.
func (h *Host) seriesHash(id hash.Hash) hash.Func {
	if run, ok := h.n.Engine().Series(id); ok {
		return run.Hash()
	}
	return nil
}

// askExtension opens o with p, from o.anchor, and sends it, under the
// ask pace (W-43): with no room it is tried again after askRetry.
func (h *Host) askExtension(p *peer, o extAsk) bool {
	iss, ok := h.issuers[o.series]
	if !ok {
		return false
	}
	var beat []byte
	if !o.beat0 {
		beat = h.poolWeight(o.series, o.pool).Bytes()
	}
	now := time.Now()
	p.mu.Lock()
	for rid, a := range p.extAsks {
		if now.Sub(a.at) >= extTTL()*(extRetries+2) {
			delete(p.extAsks, rid)
			delete(p.extras, rid)
		}
	}
	if p.gone || len(p.extAsks) >= maxExtAsks {
		p.mu.Unlock()
		return false
	}
	if !h.askRoom(p, now) {
		k := unplacedKey{o.series, o.pool}
		if p.extHeld == nil {
			p.extHeld = map[unplacedKey]int{}
		}
		p.extHeld[k]++
		p.mu.Unlock()
		time.AfterFunc(askRetry, func() {
			p.mu.Lock()
			if p.extHeld[k]--; p.extHeld[k] <= 0 {
				delete(p.extHeld, k)
			}
			p.mu.Unlock()
			h.askExtension(p, o)
		})
		return true
	}
	a := wire.ExtensionAsk{Variant: o.variant, Pool: o.pool, Anchor: o.anchor, Limit: o.limit, Beat: beat}
	sec := wire.SeriesSection(iss, o.series)
	body := a.Encode()
	rid := wire.RequestID(wire.TypeExtensionAsk, sec, body)
	if p.extAsks == nil {
		p.extAsks = map[hash.Hash]*extAsk{}
	}
	o.at, o.claimed, o.tries, o.fresh = now, false, 1, false
	p.extAsks[rid] = &o
	h.noteAsk(p, now)
	p.mu.Unlock()
	h.extAsked.Add(1)
	p.send(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: sec, RequestID: rid}, Body: body})
	return true
}

// handleExtensionAsk answers an extension ask from this node's selected
// history of the pool, as chain answers carrying the ask's request id,
// and the reply last (HD 5.1). A series or pool this node does not serve
// is answered "not held".
func (h *Host) handleExtensionAsk(p *peer, m wire.Message) error {
	a, err := wire.DecodeExtensionAsk(m.Body)
	if err != nil {
		return err
	}
	if m.Section.Depth != 2 || m.RequestID != wire.RequestID(m.Type, m.Section, m.Body) {
		return fmt.Errorf("%w: an extension ask outside a series section, or with another id", wire.ErrMalformed)
	}
	id := m.Section.Series
	rep := wire.ExtensionReply{Status: wire.ExtNotHeld, Pool: a.Pool, Anchor: a.Anchor}
	reply := func(ms []wire.Message) error {
		ms = append(ms, wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		h.sendRoomy(p, ms)
		return nil
	}
	iss, ok := h.issuers[id]
	run, okr := h.n.Engine().Series(id)
	// A variant this build does not know: not held, no offence (W-55).
	if !ok || iss != m.Section.Issuer || !okr || a.Variant > wire.ExtWithLayers {
		return reply(nil)
	}
	// Either kind of series (C46, D445).
	at, ok := h.n.Engine().PoolsHolding(id, a.Pool)
	if !ok {
		return reply(nil)
	}
	cp, k := at.Pools, at.Index
	x, err := cp.Extension(k, a.Anchor, extLimit(a.Limit))
	if err != nil {
		return reply(nil)
	}
	beat, err := weight.FromBytes(a.Beat)
	if err != nil {
		return fmt.Errorf("%w: extension ask's weight: %v", wire.ErrMalformed, err)
	}
	rep.Stated = x.Weight.Bytes()
	switch {
	case !x.Weight.Greater(beat):
		rep.Status = wire.ExtNotHeavier
		return reply(nil)
	case !x.OnPath:
		rep.Status = wire.ExtNotFrom
		return reply(nil)
	}
	rep.Status, rep.More = wire.ExtFollows, x.More
	hf := run.Hash()
	var ms []wire.Message
	bytes := 0
	// add puts one item on the answer, if it has room; a forced one goes
	// whatever the room (C28).
	add := func(t wire.Type, body []byte, force bool) bool {
		if !force && (len(ms) >= extItemCap-1 || (bytes+len(body) > extByteCap && len(ms) > 0)) {
			return false
		}
		bytes += len(body)
		msg := h.creditItemMsg(t, id, body)
		msg.RequestID = m.RequestID
		ms = append(ms, msg)
		return true
	}
	// layers puts the layers held on one target on the answer, up to
	// one layers reply's worth (more by a layers ask, S6-06).
	layers := func(v layer.Level, target hash.Hash) bool {
		ns, _ := h.n.Engine().LayersPage(id, a.Pool, v, target, 0, wire.MaxLayersReply)
		for _, nonce := range ns {
			if !add(wire.TypeLeveled, wire.EncodeLeveled(a.Pool, layer.Leveled{Level: v, Target: target, Nonce: nonce}), false) {
				return false
			}
		}
		return true
	}
	for i, e := range x.Entries {
		// A page's first pool entry and its credit entries always go,
		// whatever the caps, as one item over them goes alone (D117), so
		// the reply never names a pool entry it did not send; only its
		// layers may stop short, and those can be asked for (C28, D340).
		first := i == 0
		mark := len(ms)
		markBytes := bytes
		ok := true
		if a.Variant >= wire.ExtWithCredits {
			for _, ce := range x.Credits[i] {
				if ok = add(wire.TypeCreditEntry, ce.Encode(), first); !ok {
					break
				}
			}
		}
		eh := e.Hash(hf)
		if ok = ok && add(wire.TypePoolEntry, e.Encode(), first); !ok {
			// Out of room: this pool entry and what came with it wait
			// for the next ask.
			ms, bytes = ms[:mark], markBytes
			rep.More = true
			break
		}
		rep.Last = eh // only a pool entry sent
		if a.Variant == wire.ExtWithLayers {
			ok = layers(layer.LevelPoolEntry, eh)
			for _, ce := range x.Credits[i] {
				if !ok {
					break
				}
				ok = layers(layer.LevelCreditEntry, ce.Hash(run))
				for _, t := range ce.Txs {
					if !ok {
						break
					}
					ok = layers(layer.LevelTx, t.TID(hf))
				}
			}
		}
		if !ok {
			// Out of room in its layers: the pool entry went, and the
			// rest of its layers can be asked for (S6-06); the next
			// pool entry waits for the next ask.
			if !first {
				ms, bytes = ms[:mark], markBytes
				rep.Last = x.Entries[i-1].Hash(hf)
			}
			rep.More = true
			break
		}
	}
	return reply(ms)
}

// handleExtensionReply follows an extension reply: on with the next page
// while the peer holds more, a step back after "heavier, not from this
// entry", and done otherwise. A reply to no open ask is ignored.
func (h *Host) handleExtensionReply(p *peer, m wire.Message) error {
	p.mu.Lock()
	o, ok := p.extAsks[m.RequestID]
	last, sent := p.extraLast[m.RequestID] // the last pool entry this answer brought so far
	fresh := ok && o.fresh                 // and one of them was new here
	if ok {
		cp := *o
		o = &cp
	}
	p.mu.Unlock()
	if !ok {
		return nil
	}
	// The ask closes here, unless the next page waits on the items it
	// brought (C32): then it stays open, so they are still taken as its
	// answer, until pageWaiting closes it.
	waiting := false
	defer func() {
		if !waiting {
			p.closeExtAsk(m.RequestID)
		}
	}()
	rep, err := wire.DecodeExtensionReply(m.Body)
	if err != nil {
		return err
	}
	if rep.Pool != o.pool || rep.Anchor != o.anchor {
		return fmt.Errorf("%w: an extension reply naming another pool or anchor", wire.ErrMalformed)
	}
	next := *o
	next.gotFresh = o.gotFresh || fresh
	if next.anchors == nil {
		next.anchors = map[hash.Hash]struct{}{}
	}
	next.anchors[o.anchor] = struct{}{}
	switch rep.Status {
	case wire.ExtFollows:
		brought := sent && rep.Last != (hash.Hash{}) && last == rep.Last
		if brought && fresh {
			// Progress only for a page that brought something new: a
			// page of entries held already leaves the chase's doubling
			// wait as it is (RED-200, D343).
			h.ccProgress(p, o.series, o.pool)
		}
		if !rep.More || rep.Last == (hash.Hash{}) || rep.Last == o.anchor {
			// No pool entry after this node's own tip, and the peer still
			// states heavier: the history is the same, and what this node
			// lacks is layers on what it holds (a tip it took before the
			// peer counted more on it). No entry is new to it, so none
			// asks for them; the history is asked again from the pool root
			// with its layers, once (D447). Before, the node stayed on the
			// same tip, lighter. Only an answer from its own tip (not the
			// pool root) that sent no pool entry says that.
			// The layers are searched from near the tip back, segment by
			// segment, until this node counts the stated weight (RED-221,
			// D511, layersearch.go).
			if o.seg {
				h.segmentDone(p, next)
				return nil
			}
			root := poolentry.Root(h.seriesHash(o.series), o.pool)
			if own, ok := h.ownTip(o.series, o.pool); ok && own == o.anchor && own != root && rep.Last == (hash.Hash{}) && !o.layered && o.variant < wire.ExtWithLayers {
				if stated, err := weight.FromBytes(rep.Stated); err == nil && stated.Greater(h.poolWeight(o.series, o.pool)) {
					h.searchLayers(p, o.series, o.pool, false, rep.Stated, rep.Stated)
				}
			}
			return nil
		}
		// On from Last, a hash the same peer sent (HD 3), only once it
		// is held: else the next page would build on a gap, and paging
		// that peer for the pool stops here, left to the next check
		// (C28, D340).
		// Last must also be the last pool entry this answer brought, on
		// a chain from the anchor (chainAnswer): a peer naming any other
		// held pool entry, to keep this node paging to and fro, is not
		// followed (RED-199, C29). Either way the regular check asks
		// again later while the peer states heavier (creditcheck.go).
		hd, ok := h.n.Engine().PoolHome(o.series) // either kind (C46)
		if !ok {
			return nil
		}
		// And Last must not be an anchor this paging asked from already:
		// a peer that answers "not from" at the tip, then re-sends the
		// held tip from the entry before, would else keep it paging
		// forever (RED-200, D343). An honest page goes on from an entry
		// further on each time, held or new, so a heavier history is
		// still reached in the same paging.
		_, again := next.anchors[rep.Last]
		if again {
			h.extStopped.Add(1)
			return nil
		}
		next.anchor, next.back = rep.Last, 0
		if _, held := hd.PoolEntry(rep.Last); !brought || !held {
			// Not yet brought, or brought and not yet taken: an item of
			// the page can wait here (behind its batch, or for its credit
			// entries) and be taken after the reply, which waits for
			// nothing (D346, C32). The next page waits, the ask kept
			// open so the page's items are still taken as its answer,
			// up to extTTL; it is asked once Last is both the last pool
			// entry this answer brought and held (pageWaiting), and a
			// Last never brought or never held stops the paging then,
			// left to the next check (C28, RED-199).
			p.mu.Lock()
			waiting = !p.gone && len(p.extWait) < maxExtAsks
			if waiting {
				p.extWait = append(p.extWait, extWaitPage{rid: m.RequestID, from: o.anchor, last: rep.Last, next: next, until: time.Now().Add(extTTL())})
			}
			p.mu.Unlock()
			if !waiting {
				h.extStopped.Add(1)
			}
			return nil
		}
	case wire.ExtNotFrom:
		// Step back (HD 5.2): back pool entries before the anchor, which
		// this node holds, to the pool root at most; each step back goes
		// twice as far as the one before, never capped, so the fork is
		// found in about log2 of its depth round trips, and an answer
		// from before it resends at most as many pool entries as the
		// fork is deep, which are known here and cost nothing (S6-09,
		// D340).
		hd, ok := h.n.Engine().PoolHome(o.series) // either kind (C46)
		if !ok {
			return nil
		}
		root := poolentry.Root(h.seriesHash(o.series), o.pool)
		back := max(o.back, 1)
		x := o.anchor
		for i := 0; i < back && x != root; i++ {
			e, ok := hd.PoolEntry(x)
			if !ok {
				return nil
			}
			x = e.Previous
		}
		if x == o.anchor {
			return nil // at the pool root: nothing before it
		}
		next.anchor, next.back = x, back*2
		if o.seg && o.anchor == o.start {
			// A segment the peer could not page from its start starts
			// further back (D511).
			next.start = x
		}
	case wire.ExtNotHeavier:
		// The near fallback (Black's R50 note, HD 5.1): a peer compares
		// whole histories, so with a stated weight near this node's own
		// its part after the fork may still be heavier, the two holding
		// other layers on the shared prefix. Asked once a check with no
		// weight to beat, it sends that part, and this node weighs it.
		if !o.beat0 && h.ccNear(p, o.series, o.pool, rep.Stated) {
			next.beat0, next.back = true, 0
			break
		}
		if o.seg {
			// Not heavier than this node: a layered search's goal is met
			// (D511).
			h.finishSearch(next, h.poolWeight(o.series, o.pool))
		}
		return nil
	default:
		return nil // not held, or a status not known
	}
	if rep.Status == wire.ExtFollows {
		h.pageOn(p, next)
		return nil
	}
	h.askExtension(p, next)
	return nil
}

// retryExtAsks asks again, from the same anchor, each extension ask open
// to a peer whose reply has not come within extTTL: a reply dropped on
// the way, or never sent, leaves the ask to time out and be asked again,
// up to extRetries times; after that it is forgotten, and paging that
// peer for the pool is left to the next check (S6-09, D340).
func (h *Host) retryExtAsks(now time.Time) {
	h.statedOnce.sweep(now) // stale stated forms go, idle or not (RED-203)
	h.mu.Lock()
	ps := make([]*peer, 0, len(h.peers))
	for _, p := range h.peers {
		ps = append(ps, p)
	}
	h.mu.Unlock()
	for _, p := range ps {
		h.pageWaiting(p, now)
		var due []extAsk
		p.mu.Lock()
		for rid, a := range p.extAsks {
			if a.claimed || now.Sub(a.at) < extTTL() {
				continue
			}
			delete(p.extAsks, rid)
			delete(p.extras, rid)
			if a.tries <= extRetries && !p.gone {
				due = append(due, *a)
			}
		}
		p.mu.Unlock()
		for _, a := range due {
			iss, ok := h.issuers[a.series]
			if !ok {
				continue
			}
			var beat []byte
			if !a.beat0 {
				beat = h.poolWeight(a.series, a.pool).Bytes()
			}
			sec := wire.SeriesSection(iss, a.series)
			body := wire.ExtensionAsk{Variant: a.variant, Pool: a.pool, Anchor: a.anchor, Limit: a.limit, Beat: beat}.Encode()
			rid := wire.RequestID(wire.TypeExtensionAsk, sec, body)
			a.at, a.tries, a.fresh = now, a.tries+1, false
			p.mu.Lock()
			if p.gone || len(p.extAsks) >= maxExtAsks {
				p.mu.Unlock()
				continue
			}
			p.extAsks[rid] = &a
			p.mu.Unlock()
			h.extAsked.Add(1)
			h.extRetried.Add(1)
			p.send(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: sec, RequestID: rid}, Body: body})
		}
	}
}

// extWaitPage is the next page of a paging whose reply came before the
// node took the last pool entry it names (D346, C32): rid is the reply's
// ask, kept open meanwhile, from its anchor, last the pool entry it
// names, and until when it stops waiting.
type extWaitPage struct {
	rid   hash.Hash
	from  hash.Hash
	last  hash.Hash
	next  extAsk
	until time.Time
}

// extLimit is how many pool entries an extension ask with limit l
// carries at most: l, or extMaxEntries for 0 or above it.
func extLimit(l uint16) int {
	if l == 0 || int(l) > extMaxEntries {
		return extMaxEntries
	}
	return int(l)
}

// chainedFrom reports whether pool entry last is held and reaches anchor
// by its Previous links in at most n steps.
func chainedFrom(hd interface {
	PoolEntry(hash.Hash) (*poolentry.Entry, bool)
}, anchor, last hash.Hash, n int) bool {
	x := last
	for i := 0; i < max(n, 1); i++ {
		e, ok := hd.PoolEntry(x)
		if !ok {
			return false
		}
		if x = e.Previous; x == anchor {
			return true
		}
	}
	return false
}

// closeExtAsk forgets extension ask rid to p and what its answer brought.
func (p *peer) closeExtAsk(rid hash.Hash) {
	p.mu.Lock()
	delete(p.extAsks, rid)
	delete(p.extras, rid)
	delete(p.extraLast, rid)
	p.mu.Unlock()
}

// paging reports whether an extension paging of pool pid of series id
// with p is open: an ask out, unanswered and younger than extTTL, an ask
// waiting for room in the asks window, or a next page waiting on its
// reply's items. The regular check starts no
// second paging of the pool with p while one runs, so pagings of the
// same history do not share the ask pace (C43, D409); one that stops is
// asked again when the chase is next due.
func (p *peer) paging(id, pid hash.Hash, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.extHeld[unplacedKey{id, pid}] > 0 {
		return true
	}
	for _, a := range p.extAsks {
		if a.series == id && a.pool == pid && now.Sub(a.at) < extTTL() {
			return true
		}
	}
	for _, w := range p.extWait {
		if w.next.series == id && w.next.pool == pid {
			return true
		}
	}
	return false
}

// hasExtWait reports whether a next page waits on p's items.
func (p *peer) hasExtWait() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.extWait) > 0
}

// pageWaiting asks p for each next page that waited on its reply's items,
// once its Last is held and on a chain from the ask's anchor at most a
// page long: an entry that page could have brought, further on than the
// anchor (RED-199, C28 as at the reply). Which of the page's items the
// node took as its answer is not asked: an item kept waiting here (for
// its batch, its credit entries or the chase's steps) is taken later and
// out of order, and then not as the answer's, though it is the page's
// (C32). One past its wait stops that paging, left to the next check.
// Either way its ask closes. Called each second from retryExtAsks, and
// as soon as an item from p is taken.
func (h *Host) pageWaiting(p *peer, now time.Time) {
	p.mu.Lock()
	ws := p.extWait
	p.extWait = nil
	p.mu.Unlock()
	var keep []extWaitPage
	for _, w := range ws {
		p.mu.Lock()
		o, open := p.extAsks[w.rid]
		fresh := open && o.fresh
		p.mu.Unlock()
		held := false
		if hd, ok := h.n.Engine().PoolHome(w.next.series); ok && open { // either kind (C46)
			// A page of at most what the peer may send for that limit:
			// limit 0 (the regular check's) is extMaxEntries, as the
			// peer answers it (RED-204, D348).
			held = chainedFrom(hd, w.from, w.last, extLimit(w.next.limit))
		}
		switch {
		case held:
			p.closeExtAsk(w.rid)
			if fresh {
				h.ccProgress(p, w.next.series, w.next.pool) // as at the reply (RED-200)
			}
			w.next.gotFresh = w.next.gotFresh || fresh
			h.pageOn(p, w.next)
		case !open || now.After(w.until):
			p.closeExtAsk(w.rid)
			h.extStopped.Add(1)
		default:
			keep = append(keep, w)
		}
	}
	if len(keep) == 0 {
		return
	}
	p.mu.Lock()
	if !p.gone {
		p.extWait = append(keep, p.extWait...)
	}
	p.mu.Unlock()
}
