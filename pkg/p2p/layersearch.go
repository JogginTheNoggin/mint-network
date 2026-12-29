package p2p

import (
	"net"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Layered searches (RED-221, BLUE-100, D511; Black's B1 to B4).
//
// Two nodes on the same tip of a pool almost always count other layers
// on its history. D447 (a peer stated heavier, its extension from this
// node's tip brought no pool entry) and D510 (a peer weighed after a
// held push, on this node's own tip at another weight) then ask that
// peer for the history with its layers (variant 2). They asked it from
// the pool root, on every connection: ⌈L/64⌉ asks for a history of L
// pool entries, again on each reconnect.
//
// A layered search now starts near the tip and goes back a segment at
// a time. The first segment pages from extMaxEntries pool entries
// before this node's tip to the peer's end; each next one starts twice
// as far back as the one before and pages only up to where that one
// started. Layers a node lacks on a shared history are mostly on recent
// pool entries, so they come first. A segment that brings nothing new
// never ends the search (B1): it goes on back to the pool root, unless
// it was started by a stated weight (D447) and this node now counts at
// least that weight, or the peer says it is no longer heavier. D510's
// case has no weight to reach, so it always reaches the root. Every
// pool entry and layer brought is taken and checked as before (B3); the
// segments ask nothing the root paging did not, in another order.
//
// The host keeps a mark per (address range, series, pool, branch) of
// the last search: when it started, and this node's selected tip and
// weight as it left them (RED-222, D521). A skip needs that search
// finished, less than layerSearchFor ago, and this node's tip and weight
// unchanged since; then D510's branch is skipped if the search was clean,
// and the heavier branch if it did not back the stated weight down to
// the pool root, or reached it and the peer states no more now. Nothing
// the peer states holds a skip in place: D511 keyed the mark on the
// stated weight, so a peer stating a new one every 10 s (D518) got a
// search to the root each time. Any other end (the peer gone, an ask
// left unanswered, a page not followed, no room) leaves the mark open
// and the next search runs. A skip never refreshes a mark, so it lapses
// layerSearchFor after its search started: a pace and never a stop. An
// honest peer that shares a range with a liar is searched again then,
// and the regular check and the C44 sweep weigh every followed pool
// meanwhile.

// layerSearchEvery is how many check intervals a finished search's mark
// is kept; layerSearchMax bounds the marks kept (past it a search is
// not marked, so it is never skipped).
const (
	layerSearchEvery = 8
	layerSearchMax   = ccMax
)

// searchKey names a layered search's mark: the peer's address range,
// the pool, and the branch (heavier: started by a stated weight, D447;
// else D510's, with no goal), each branch with a mark of its own
// (RED-222, D521).
type searchKey struct {
	rng          string
	series, pool hash.Hash
	heavier      bool
}

// searchMark is the last layered search of a key: when it started, its
// number (so a finish is matched to it), this node's selected tip and
// weight when it started, the weight the peer stated, and, once done,
// whether it was clean (nothing new here) and whether this node counted
// its goal at the end.
type searchMark struct {
	at      time.Time
	n       uint64
	tip     hash.Hash
	own     weight.Weight
	stated  weight.Weight
	done    bool
	clean   bool
	reached bool
}

// searchMarks are the host's layered search marks.
type searchMarks struct {
	mu   sync.Mutex
	m    map[searchKey]*searchMark
	next uint64
}

// skip reports whether a search of k may be skipped (RED-222, D521;
// Black R1 to R4). Only a search that finished, less than d after it
// started, and with this node's selected tip and weight what that search
// left them, keeps a skip: a raise here (new layers from any peer) or a
// tip move always searches again. Then D510's branch is skipped when the
// last search was clean, whatever the peer states. The heavier branch is
// skipped when the last search ended without this node counting its goal
// (the stated weight was not backed down to the pool root), whatever is
// stated now; when it reached its goal, unless the peer now states more
// than it did. A stated weight can reopen a mark, never hold a skip. A
// skip changes nothing in the mark, so it lapses d after its search
// started (R4).
func (s *searchMarks) skip(k searchKey, tip hash.Hash, own, stated weight.Weight, now time.Time, d time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	x, ok := s.m[k]
	if !ok || !x.done || now.Sub(x.at) >= d || x.tip != tip || x.own.Cmp(own) != 0 {
		return false
	}
	if !k.heavier {
		return x.clean
	}
	return !x.reached || !stated.Greater(x.stated)
}

// begin marks a search of k as started, not finished, and returns its
// number; ok is false at layerSearchMax marks, after dropping those past
// d (then it is not marked, so never skipped).
func (s *searchMarks) begin(k searchKey, tip hash.Hash, own, stated weight.Weight, now time.Time, d time.Duration) (uint64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[searchKey]*searchMark{}
	}
	if _, ok := s.m[k]; !ok && len(s.m) >= layerSearchMax {
		for x, v := range s.m {
			if now.Sub(v.at) >= d {
				delete(s.m, x)
			}
		}
		if len(s.m) >= layerSearchMax {
			return 0, false
		}
	}
	s.next++
	s.m[k] = &searchMark{at: now, n: s.next, tip: tip, own: own, stated: stated}
	return s.next, true
}

// finish marks search n of k finished: clean when it brought nothing
// new, reached when this node then counted its goal; tip and own are
// this node's selected tip and weight as the search left them. A mark
// replaced since by another search is left to that one.
func (s *searchMarks) finish(k searchKey, n uint64, clean, reached bool, tip hash.Hash, own weight.Weight) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if x, ok := s.m[k]; ok && x.n == n {
		x.done, x.clean, x.reached, x.tip, x.own = true, clean, reached, tip, own
	}
}

// searchRange is p's address range for a search mark: remoteRange, but
// a loopback address without its port, so a peer that reconnects from
// another port of the same host meets its mark.
func searchRange(p *peer) string {
	addr := p.c.RemoteAddr().String()
	if host, _, err := net.SplitHostPort(addr); err == nil {
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return "loopback:" + host
		}
	}
	return remoteRange(p)
}

// layerSearchFor is how long a clean search's mark is kept.
func (h *Host) layerSearchFor() time.Duration {
	return layerSearchEvery * h.ccEvery()
}

// searchLayers starts a layered search of pool pid of series id with p,
// as the top of this file says: from a step back near this node's tip,
// with no weight to beat (beat0, D510) or with this node's own (D447),
// until this node counts goal (the peer's stated weight, D447) or, with
// no goal, to the pool root. stated is the weight p stated; it keys only
// the heavier branch's mark (RED-222, D521). It reports whether a search
// went out.
func (h *Host) searchLayers(p *peer, id, pid hash.Hash, beat0 bool, goal, stated []byte) bool {
	k := searchKey{rng: searchRange(p), series: id, pool: pid, heavier: goal != nil}
	now := time.Now()
	d := h.layerSearchFor()
	tip, ok := h.ownTip(id, pid)
	if !ok {
		return false
	}
	own := h.poolWeight(id, pid)
	sw, _ := weight.FromBytes(stated)
	if h.searches.skip(k, tip, own, sw, now, d) {
		h.searchSkipped.Add(1)
		return false
	}
	start, n := h.stepBack(id, pid, tip, extMaxEntries)
	num, marked := h.searches.begin(k, tip, own, sw, now, d)
	o := extAsk{series: id, pool: pid, variant: wire.ExtWithLayers, anchor: start, layered: true, beat0: beat0,
		seg: true, start: start, span: max(n, 1), goal: goal, stated: stated, marked: marked, markN: num, key: k, w0: own}
	return h.askExtension(p, o)
}

// stepBack returns the pool entry n pool entries before x on this node's
// chain of pool pid of series id, or the pool root, and how many it went
// back. A pool entry not held on the way gives the pool root, so the
// search is the whole history, as before.
func (h *Host) stepBack(id, pid, x hash.Hash, n int) (hash.Hash, int) {
	root := poolentry.Root(h.seriesHash(id), pid)
	hd, ok := h.n.Engine().PoolHome(id) // either kind (C46)
	if !ok {
		return root, 0
	}
	i := 0
	for ; i < n && x != root; i++ {
		e, ok := hd.PoolEntry(x)
		if !ok {
			return root, i
		}
		x = e.Previous
	}
	return x, i
}

// pageOn asks p for the next page of o's paging, unless o is a segment
// of a layered search whose page reached the pool entry it stops at:
// then the segment is done (segmentDone).
func (h *Host) pageOn(p *peer, o extAsk) {
	if o.seg && o.stop != (hash.Hash{}) {
		if hd, ok := h.n.Engine().PoolHome(o.series); ok && (o.anchor == o.stop || chainedFrom(hd, o.stop, o.anchor, extLimit(o.limit))) {
			h.segmentDone(p, o)
			return
		}
	}
	h.askExtension(p, o)
}

// segmentDone follows the end of one segment of layered search o: the
// search finishes when this node counts its goal, or when the segment
// started at the pool root; else the next segment starts twice as far
// back and pages up to where this one started (B1).
func (h *Host) segmentDone(p *peer, o extAsk) {
	own := h.poolWeight(o.series, o.pool)
	if o.goal != nil {
		if g, err := weight.FromBytes(o.goal); err == nil && !g.Greater(own) {
			h.finishSearch(o, own)
			return
		}
	}
	root := poolentry.Root(h.seriesHash(o.series), o.pool)
	if o.start == root {
		h.finishSearch(o, own)
		return
	}
	start, n := h.stepBack(o.series, o.pool, o.start, o.span)
	h.searchSegments.Add(1)
	next := extAsk{series: o.series, pool: o.pool, variant: o.variant, limit: o.limit, anchor: start, layered: true, beat0: o.beat0,
		seg: true, start: start, stop: o.start, span: o.span + max(n, 1), goal: o.goal, stated: o.stated, marked: o.marked, markN: o.markN, key: o.key, w0: o.w0, gotFresh: o.gotFresh}
	h.askExtension(p, next)
}

// finishSearch marks layered search o finished: clean when no page
// brought a pool entry new here and this node's weight is what it was
// when the search started; reached when this node counts its goal (D510's
// search has none, so it always reaches it).
func (h *Host) finishSearch(o extAsk, own weight.Weight) {
	h.searchDone.Add(1)
	if o.marked {
		reached := true
		if o.goal != nil {
			g, err := weight.FromBytes(o.goal)
			reached = err == nil && !g.Greater(own)
		}
		tip, _ := h.ownTip(o.series, o.pool)
		h.searches.finish(o.key, o.markN, !o.gotFresh && own.Cmp(o.w0) == 0, reached, tip, own)
	}
	h.caughtUp(o.series, o.pool, o.w0) // the tip again, if heavier (D518)
}
