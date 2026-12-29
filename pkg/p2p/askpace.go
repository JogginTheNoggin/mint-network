package p2p

import "time"

// The pace of batch and layers asks (W-43, D313). A peer charges each ask
// to the request budget it keeps for this node (tracking "request", 600 a
// minute by default), shared with the chase's history requests; over it,
// it drops asks unanswered and flags this node. So the asks to one peer
// go out at most AskPace a minute (p2p.asks_per_minute), and only while
// the chase's window to that peer has room too (paced: RequestPace, or
// the pace learned from the peer), each ask counting in that window as a
// request. An ask with no room waits in its queue and goes out once the
// window has room: a fetch is slowed, never ended (no depth limits).

const (
	// DefaultAskPace is half the default request budget, so the asks and
	// the chase together stay under it.
	DefaultAskPace = 300
	// MaxAskPace is the ceiling of the setting.
	MaxAskPace = 6000
	// askRetry is how long an ask with no room waits before trying
	// again: one bucket of the window.
	askRetry = time.Second
)

// askPace is the asks setting held to its range.
func askPace(v int) int {
	if v <= 0 {
		return DefaultAskPace
	}
	return min(v, MaxAskPace)
}

// askRoom reports whether an ask to p may go out now: under AskPace, and
// under half the chase's pace to p (RequestPace, or the pace learned from
// p), so the asks never take the chase's whole window whatever AskPace is
// set to (Black's R38 D note, D316).
func (h *Host) askRoom(p *peer, now time.Time) bool {
	return p.asks.count(now, h.cfg.RequestPaceWindow) < h.askLimit(p, now) && !h.paced(p)
}

// layersRoom is askRoom for a layers ask: while an extension paging with
// p is open (an ask out, one waiting for room, or a next page waiting),
// layers asks take at most half the asks window, so the pages that bring
// a history are never held up behind the layers asks of the entries they
// brought, one a target (C43, D409). The layers asks still go, at their share; with no paging
// open they take the whole window as before. p.mu is held.
func (h *Host) layersRoom(p *peer, now time.Time) bool {
	if len(p.extAsks) == 0 && len(p.extWait) == 0 && len(p.extHeld) == 0 {
		return h.askRoom(p, now)
	}
	return p.asks.count(now, h.cfg.RequestPaceWindow) < max(h.askLimit(p, now)/2, 1) && !h.paced(p)
}

// askLimit is how many asks may go to p in the asks window: AskPace, held
// to half the chase's pace to p as askRoom says.
func (h *Host) askLimit(p *peer, now time.Time) int {
	limit := h.cfg.AskPace
	pace := h.cfg.RequestPace
	if l := p.reqs.learned(now); l > 0 && (pace <= 0 || l < pace) {
		pace = l
	}
	if pace > 0 {
		limit = min(limit, max(pace/2, 1))
	}
	return limit
}

// noteAsk counts an ask sent to p, in its asks window and in the window
// the chase reads.
func (h *Host) noteAsk(p *peer, now time.Time) {
	p.asks.add(now, h.cfg.RequestPaceWindow)
	p.reqs.add(now, h.cfg.RequestPaceWindow)
}
