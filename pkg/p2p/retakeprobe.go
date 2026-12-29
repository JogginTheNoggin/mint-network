package p2p

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Versions taken again on a peer's stated weight (C12.1, D330) are on
// probation (RED-194, D332). A stated weight is only a claim: selection
// never reads it, so the version's own weight here must follow. Until it
// does, the version is not passed on to other peers. Once retakeWait has
// passed it is weighed: if its weight here grew since the last look, it
// is given another retakeWait, so layers that are still arriving are
// never cut short; otherwise it is aged and the versions are pruned, so
// it is dropped again unless the weight the node holds keeps it, as any
// version is (heavier after its fork than the selected chain, or among
// the KeepVersions heaviest). One that stays and is the heaviest held of
// its batch is passed on then. A dropped one is taken again on a later
// stated weight, as before: probation paces a retake, never ends it.
//
// A slow layers fetch never ends probation (C23, D333). While the
// version's batch layers ask to the stater is still queued under the ask
// pace or open (not yet stale), its wait is extended, doubling each time
// up to retakeWaitMax. If the ask went stale with no answer, the version
// is judged, and the stater is asked for that batch's versions again
// after a wait that doubles with each such drop (up to retakeWaitMax), so
// its stated weight can take the version again: only delays. The
// versions are judged alone (node.PruneRetaken): no new Prune count, so
// versions taken just before keep their grace.
//
// What one stater can hold is bounded (RED-195, D334). That growing wait
// binds the stater's address range, not only the node's own re-ask:
// until it has passed, no stated weight from that range takes the
// version again on any path (a push or walk answer still starts the
// versions ask, but its reply cannot retake it). It is kept per version
// and range, not node id, which a stater picks (RED-196, D336), and not
// per version alone, so one liar cannot hold back peers in other ranges
// (C25). A peer refused by it is asked for the versions again once it
// ends (C24), so a heavier version is delayed, never lost. A stater that
// leaves before answering its layers ask leaves the version held back
// for its range the same way. The stater's range holds at most
// retakeProbePeer of the versions on probation, until each is judged.
// While a version is on probation, other peers whose replies state it
// heavier are noted, and when the stater brings no weight (slow, stale
// or gone) its batch layers are asked of one of them before it is
// judged or waits longer, so a liar that answers first cannot end a
// probation while an honest peer has the layers (C25). A layers ask
// still queued under the pace stays slow (C23): its proof cannot have
// come yet. These pace a silent or lying stater; a stater that sends the
// layers is never slowed.

// retakeWait (set by tests) is how long a version taken again on a stated weight has to
// gain weight here before it is weighed: four times the ask life, so its
// layers ask can be answered and retried.
var retakeWaitNs atomic.Int64

func init() { retakeWaitNs.Store(int64(4 * askTTL)) }

// retakeWait returns the wait (C23: read atomically, as a test sets it).
func retakeWait() time.Duration { return time.Duration(retakeWaitNs.Load()) }

// retakeWaitMax is the longest a wait grows to, as a number of
// retakeWait: a pace on a slow peer, never an end.
const retakeWaitMax = 64

// retakeProbeMax bounds the versions on probation at once; past it a
// stated weight takes no dropped version again until one is weighed (a
// pace, like retakeRoom).
const retakeProbeMax = 4096

// retakePeerShare is the share of retakeProbeMax one stater may hold
// (RED-195, D334): retakeProbeMax/retakePeerShare versions.
const retakePeerShare = 8

// retakeProbePeer is the most versions on probation on the stated weights
// of peers in one address range (RED-196, D336); past it their stated
// weights wait for a slot.
const retakeProbePeer = retakeProbeMax / retakePeerShare

// backKey names one version and the address range of a stater held back
// from taking it again (RED-196, D336; C25).
type backKey struct {
	bid hash.Hash
	rng string
}

// retakeOthersMax bounds the other staters remembered per probation.
const retakeOthersMax = 4

type probe struct {
	series hash.Hash
	r      series.Release
	from   string        // the peer whose stated weight took it again
	rng    string        // that peer's address range, for its share (RED-196)
	short  string        // that peer, for the log
	due    time.Time     // when it is weighed next
	seen   weight.Weight // its weight here at the last look
	wait   time.Duration // the wait it was last given
	answer bool          // a layers reply on it came from the stater
	// others are other peers whose versions replies stated it heavier
	// while it was on probation, at most retakeOthersMax; tried counts
	// those already asked for its batch layers (C25, D336).
	others   []string
	otherRng []string // the address range of each of others
	tried    int
}

type retakeProbe struct {
	mu    sync.Mutex
	m     map[hash.Hash]*probe
	armed map[hash.Hash]bool // series with a weighing timer set
	// back counts, per version, the drops after a layers ask the stater
	// left stale, for the growing wait before its versions are asked
	// again; bounded by retakeProbeMax, forgotten once one survives.
	back map[hash.Hash]int
	// until is, per version and the address range of the stater that
	// left its layers ask stale (or left), the end of that growing wait;
	// before it no stated weight from that range takes the version again
	// on any path (RED-195, D334). Keyed by range, not node id, which a
	// stater picks (RED-196, D336), and not by version alone, so one
	// liar cannot hold back peers in other ranges (C25). A peer refused
	// by it is asked again once it ends (C24). Bounded by retakeProbeMax.
	until map[backKey]time.Time
	// per counts the versions on probation by the stater's address range
	// (RED-195, D334; by range, not node id, RED-196, D336), until each
	// is judged, whether or not the stater is still connected.
	per map[string]int
}

// drop takes bid off probation, under rp.mu.
func (rp *retakeProbe) drop(bid hash.Hash) {
	if pr := rp.m[bid]; pr != nil {
		if rp.per[pr.rng]--; rp.per[pr.rng] <= 0 {
			delete(rp.per, pr.rng)
		}
		delete(rp.m, bid)
	}
}

// answered notes a layers reply from the stater on batch version bid.
func (rp *retakeProbe) answered(bid hash.Hash, from string) {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	if pr := rp.m[bid]; pr != nil && pr.from == from {
		pr.answer = true
	}
}

// room reports whether batch version bid may go on probation on the
// stated weight of a peer in address range rng at now: there is a slot,
// rng holds fewer than retakeProbePeer, and rng's growing wait on bid
// has passed (RED-195, D334; RED-196 and C25, D336).
func (rp *retakeProbe) room(bid hash.Hash, rng string, now time.Time) bool {
	ok, _, _ := rp.roomOr(bid, rng, now)
	return ok
}

// roomOr is room, and when there is no room, whether that is because rng
// is held back from bid (a stater in it left its layers ask stale,
// RED-195), with how long that wait has left, rather than because the
// slots are full.
// Either way the version is asked for again later (C24, D335): once the
// wait ends, or once a slot may have freed.
func (rp *retakeProbe) roomOr(bid hash.Hash, rng string, now time.Time) (ok, held bool, left time.Duration) {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	k := backKey{bid, rng}
	if t, ok := rp.until[k]; ok {
		if now.Before(t) {
			return false, true, t.Sub(now)
		}
		delete(rp.until, k)
	}
	slots, per := retakeProbeMax, retakeProbePeer
	if n := retakeSlotsTest.Load(); n > 0 {
		slots, per = int(n), max(int(n)/retakePeerShare, 1)
	}
	if len(rp.m) >= slots || rp.per[rng] >= per {
		return false, false, 0
	}
	return true, false, 0
}

// retakeSlotsTest, when set (tests only), stands in for retakeProbeMax.
var retakeSlotsTest atomic.Int64

// holdBack keeps stated weights from address range rng from taking bid
// again until now+d, under rp.mu; past retakeProbeMax waits, the passed
// ones are forgotten first, and a new one is not kept if none has passed.
func (rp *retakeProbe) holdBack(bid hash.Hash, rng string, now time.Time, d time.Duration) {
	if rp.until == nil {
		rp.until = map[backKey]time.Time{}
	}
	k := backKey{bid, rng}
	if _, ok := rp.until[k]; !ok && len(rp.until) >= retakeProbeMax {
		for o, t := range rp.until {
			if !now.Before(t) {
				delete(rp.until, o)
			}
		}
		if len(rp.until) >= retakeProbeMax {
			return
		}
	}
	rp.until[k] = now.Add(d)
}

// other notes that peer id, in address range rng, another than the
// stater, stated batch version bid heavier while it is on probation, so
// its batch layers can be asked of that peer if the stater brings none
// (C25, D336). One peer per range is noted, none in the stater's range.
// It returns how long until the probation is judged, at least askRetry,
// for the peer's versions to be asked again then (C25.1).
func (rp *retakeProbe) other(bid hash.Hash, id, rng string, now time.Time) time.Duration {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	pr := rp.m[bid]
	if pr == nil {
		return 0
	}
	// Whether noted or not, the peer is asked again once the probation
	// is judged, so a drop leaves it a later ask (C25.1, D336).
	left := max(pr.due.Sub(now), askRetry)
	if pr.from == id || rng == pr.rng || len(pr.others) >= retakeOthersMax {
		return left
	}
	for i, o := range pr.others {
		if o == id || pr.otherRng[i] == rng {
			return left // one per range, so ids from one range can't fill it
		}
	}
	pr.others = append(pr.others, id)
	pr.otherRng = append(pr.otherRng, rng)
	return left
}

// on reports whether batch version bid is on probation.
func (rp *retakeProbe) on(bid hash.Hash) bool {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	_, ok := rp.m[bid]
	return ok
}

// see notes w as bid's weight here when it was taken again, so only
// weight that comes after counts as growth.
func (rp *retakeProbe) see(bid hash.Hash, w weight.Weight) {
	rp.mu.Lock()
	defer rp.mu.Unlock()
	if pr := rp.m[bid]; pr != nil {
		pr.seen = w
	}
}

// probeRetake puts batch version bid, released as r and taken again on
// the stated weight of peer p, in address range rng, on probation, and
// sets its series' weighing timer unless one is set.
func (h *Host) probeRetake(bid hash.Hash, r series.Release, p *peer, rng string, now time.Time) {
	rp := &h.retakes
	rp.mu.Lock()
	if rp.m == nil {
		rp.m = map[hash.Hash]*probe{}
		rp.armed = map[hash.Hash]bool{}
	}
	if rp.per == nil {
		rp.per = map[string]int{}
	}
	rp.drop(bid) // none held, as bid was dropped; kept straight anyway
	rp.m[bid] = &probe{series: r.Batch.Series, r: r, from: p.id, rng: rng, short: p.short(), due: now.Add(retakeWait()), wait: retakeWait()}
	rp.per[rng]++
	arm := !rp.armed[r.Batch.Series]
	rp.armed[r.Batch.Series] = true
	rp.mu.Unlock()
	if arm {
		id := r.Batch.Series
		time.AfterFunc(retakeWait(), func() { h.weighRetakes(id) })
	}
}

// weighRetakes weighs the versions of series id whose probation is due
// (see above), and sets the timer again for the rest.
func (h *Host) weighRetakes(id hash.Hash) {
	if h.hostContext().Err() != nil {
		return
	}
	hd, ok := h.n.Engine().Versions(id)
	now := time.Now()
	rp := &h.retakes
	// The probations due are read under rp.mu, and the versions weighed
	// with it released: p2p holds no lock of its own while calling the
	// node (AGENTS.md).
	type look struct {
		bid    hash.Hash
		seen   weight.Weight
		from   string
		answer bool
		others []string // untried other staters (C25)
	}
	var looks []look
	rp.mu.Lock()
	for bid, pr := range rp.m {
		if pr.series == id && !now.Before(pr.due) {
			looks = append(looks, look{bid, pr.seen, pr.from, pr.answer, append([]string(nil), pr.others[pr.tried:]...)})
		}
	}
	rp.mu.Unlock()
	held := make([]bool, len(looks))
	grown := make([]weight.Weight, len(looks))
	slow := make([]bool, len(looks))   // its layers ask is queued or open
	stale := make([]*peer, len(looks)) // the stater, its ask stale unanswered
	gone := make([]bool, len(looks))   // the stater left, unanswered
	alt := make([]*peer, len(looks))   // another stater to ask the layers of (C25)
	altN := make([]int, len(looks))    // how many others that tries
	for i, l := range looks {
		held[i] = ok && hd.Has(l.bid)
		if !held[i] {
			continue
		}
		if w, _ := hd.From(l.bid); w.Greater(l.seen) {
			grown[i] = w
			continue
		}
		if p := h.peerByID(l.from); p != nil {
			if p.layersPending(layerKey{id, layer.LevelBatch, l.bid}, now) {
				slow[i] = true
			} else if !l.answer {
				stale[i] = p
			}
		} else if !l.answer {
			// The stater left before answering: held back as a stale
			// one is, with no one to ask again, so a reconnect under a
			// new node id cannot take it straight back (RED-196, D336).
			gone[i] = true
		}
		// The stater brought no weight (slow, stale or gone): before the
		// version is judged or waits longer, its batch layers are asked
		// of another peer that stated it heavier, so a liar that answers
		// first cannot end a probation while an honest peer has the
		// layers (C25, D336).
		if slow[i] || stale[i] != nil || gone[i] {
			for j, o := range l.others {
				if q := h.peerByID(o); q != nil {
					alt[i], altN[i] = q, j+1
					break
				}
			}
			if alt[i] == nil {
				altN[i] = len(l.others)
			}
		}
	}
	var due []*probe
	var dueIDs []hash.Hash
	type reask struct {
		p      *peer
		serial uint64
		after  time.Duration
	}
	var reasks []reask
	rp.mu.Lock()
	for i, l := range looks {
		pr := rp.m[l.bid]
		if pr == nil {
			continue
		}
		switch {
		case !held[i]:
			rp.drop(l.bid) // dropped or gone already
		case !grown[i].IsZero():
			// Its weight grew: layers are still coming, so it is
			// given another wait, never cut short (C12.1).
			pr.seen, pr.due, pr.wait = grown[i], now.Add(retakeWait()), retakeWait()
		case alt[i] != nil:
			// Another stater is asked for its layers: one more wait
			// before it is judged (C25).
			pr.tried += altN[i]
			pr.due, pr.wait = now.Add(retakeWait()), retakeWait()
		case slow[i]:
			pr.tried += altN[i]
			// Its layers ask waits on the pace or is not answered yet:
			// a longer wait, never a drop (C23).
			pr.wait = min(2*pr.wait, retakeWaitMax*retakeWait())
			pr.due = now.Add(pr.wait)
		default:
			pr.tried += altN[i]
			rp.drop(l.bid)
			due = append(due, pr)
			dueIDs = append(dueIDs, l.bid)
			if stale[i] != nil || gone[i] {
				if rp.back == nil {
					rp.back = map[hash.Hash]int{}
				}
				if _, ok := rp.back[l.bid]; ok || len(rp.back) < retakeProbeMax {
					n := min(rp.back[l.bid], 6) // 2^6 = retakeWaitMax
					rp.back[l.bid]++
					after := retakeWait() << n
					rp.holdBack(l.bid, pr.rng, now, after)
					if stale[i] != nil {
						reasks = append(reasks, reask{stale[i], pr.r.Batch.Serial, after})
					}
				}
			}
		}
	}
	rp.mu.Unlock()
	for i, q := range alt {
		if q != nil {
			h.log.Info("version taken again on a stated weight brought no weight from its stater; its batch layers asked of another that stated it heavier", "series", id.Short(), "from", q.short())
			h.wantBatchLayers(q, id, looks[i].bid)
		}
	}
	if len(due) > 0 {
		dropped := map[hash.Hash]bool{}
		for _, bid := range h.n.PruneRetaken(id, dueIDs) {
			dropped[bid] = true
		}
		for i, pr := range due {
			bid := dueIDs[i]
			if dropped[bid] || !hd.Has(bid) {
				h.log.Info("version taken again on a stated weight dropped again, its weight here not heavier", "series", id.Short(), "batch", pr.r.Batch.Serial, "from", pr.short)
				continue
			}
			rp.mu.Lock()
			delete(rp.back, bid)
			rp.mu.Unlock()
			// Kept by the weight held here: passed on if it is now the
			// heaviest held of its batch (RED-169's rule otherwise).
			if w, _ := hd.From(bid); !w.IsZero() && !hd.HeaviestAt(pr.r.Batch.Serial).Greater(w) {
				h.Announce(pr.r, pr.from)
			}
		}
	}
	for _, a := range reasks {
		// The stater left its layers ask stale: ask its versions of the
		// batch again after a growing wait, so a slow peer's stated weight
		// can take the version again (C23).
		h.log.Info("version taken again on a stated weight judged with its layers ask unanswered; its versions asked again later", "series", id.Short(), "batch", a.serial, "from", a.p.short(), "after", a.after)
		time.AfterFunc(a.after, func() {
			a.p.mu.Lock()
			gone := a.p.gone
			a.p.mu.Unlock()
			if !gone && h.hostContext().Err() == nil {
				h.askDropped(a.p, id, a.serial)
			}
		})
	}
	h.rearmRetakes(id)
}

// layersPending reports whether a layers ask of k to p is queued or open
// and not yet stale.
func (p *peer) layersPending(k layerKey, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.gone {
		return false
	}
	for _, w := range p.layerWants {
		if w.key == k {
			return true
		}
	}
	for _, o := range p.layerAsks {
		if o.want.key == k && now.Sub(o.at) < p.h.layersTTL() {
			return true
		}
	}
	return false
}

// rearmRetakes sets series id's weighing timer for the soonest probation
// still due, or marks it unset when none is left.
func (h *Host) rearmRetakes(id hash.Hash) {
	rp := &h.retakes
	rp.mu.Lock()
	var next time.Time
	for _, pr := range rp.m {
		if pr.series == id && (next.IsZero() || pr.due.Before(next)) {
			next = pr.due
		}
	}
	if next.IsZero() {
		delete(rp.armed, id)
		rp.mu.Unlock()
		return
	}
	rp.mu.Unlock()
	time.AfterFunc(max(time.Until(next), askRetry), func() { h.weighRetakes(id) })
}
