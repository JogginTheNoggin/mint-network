package p2p

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Releases of an explicit batch chain (RED-153, D236). Each release of
// such a chain carries fields nothing else gives, so a node needs every
// one, in order, and none proves the ones before it. A node that joins
// late is sent the whole chain on connect, back to back: it holds the
// releases past its next batch, bounded, and one worker per series takes
// them in order as the batch before each arrives, writing node.json once
// per run rather than once per release (RED-154). The sender pages them
// so they never fill a peer's send queue (sendPaced).

const (
	// heldPerBatch is how many different releases of one batch number
	// are held, from any peers: rival versions, or a liar's, beside the
	// one that will check.
	heldPerBatch = 4
	// heldBytes caps the bytes of the releases held for one series, so
	// p2p.held_releases at its ceiling with large witnesses stays small.
	heldBytes = 64 << 20
	// chainRun is the most releases taken before node.json is written.
	chainRun = 1024
	// lateRivals bounds the releases of a batch the worker took another
	// release of, kept to be taken as rivals after the run (D517).
	lateRivals = 64
)

// chainLinger is how long a worker waits for the next batch's release
// when later ones are held, before it writes what it took and stops: the
// releases of one connect arrive a few at a time, and a run per arrival
// would write node.json for each. A variable only so tests can change it.
var chainLinger = 250 * time.Millisecond

// chainQueue holds, per series, the releases of an explicit chain that
// wait for the batch before them, and whether its worker runs.
type chainQueue struct {
	mu      sync.Mutex
	series  map[hash.Hash]*chainHeld
	stopped bool
	wg      sync.WaitGroup
}

type chainHeld struct {
	at    map[uint64][]heldCand // by batch number
	n     int                   // releases held
	bytes int
	busy  bool
}

type heldCand struct {
	r    series.Release
	enc  []byte
	from *peer
	// asked: from marked it as an answer to this node's ask, counted
	// against answerCredit; once taken it is requested data, not
	// rewarded and not passed on (FW 8, D286).
	asked bool
}

// heldCount returns how many releases are held for series id (tests).
func (q *chainQueue) heldCount(id hash.Hash) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	if c := q.series[id]; c != nil {
		return c.n
	}
	return 0
}

// offer holds r, passed on by from, and starts the series' worker when
// none runs. A copy of a release already held is dropped. When the series
// holds max releases or heldBytes, the highest batch held is let go for a
// lower one, so the batches nearest the next one are the ones kept; a
// release higher than every one held is then dropped. A release not held
// is no loss: it is passed on again on the next connect.
func (q *chainQueue) offer(r series.Release, from *peer, asked bool, max int, work func(hash.Hash)) {
	enc := r.Encode()
	id, k := r.Batch.Series, r.Batch.Serial
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.stopped {
		return
	}
	if q.series == nil {
		q.series = map[hash.Hash]*chainHeld{}
	}
	c := q.series[id]
	if c == nil {
		c = &chainHeld{at: map[uint64][]heldCand{}}
		q.series[id] = c
	}
	cands := c.at[k]
	for i, h := range cands {
		if string(h.enc) == string(enc) {
			if h.asked && !asked && from != nil && h.from != from {
				// Held as an answer from its sender; another peer pushes
				// it, so it is a push after all: rewarded and passed on
				// as from's (RED-180).
				cands[i].asked, cands[i].from = false, from
			}
			return
		}
	}
	if len(cands) >= heldPerBatch || len(enc) > heldBytes {
		return
	}
	for c.n+1 > max || c.bytes+len(enc) > heldBytes {
		top, ok := c.highest()
		if !ok || top <= k {
			return
		}
		c.drop(top)
	}
	c.at[k] = append(cands, heldCand{r: r, enc: enc, from: from, asked: asked})
	c.n++
	c.bytes += len(enc)
	if !c.busy {
		c.busy = true
		q.wg.Add(1)
		go func() {
			defer q.wg.Done()
			work(id)
		}()
	}
}

func (c *chainHeld) highest() (uint64, bool) {
	var top uint64
	ok := false
	for k := range c.at {
		if !ok || k > top {
			top, ok = k, true
		}
	}
	return top, ok
}

func (c *chainHeld) drop(k uint64) {
	for _, h := range c.at[k] {
		c.n--
		c.bytes -= len(h.enc)
	}
	delete(c.at, k)
}

// next removes and returns the releases held for batch k of series id,
// and the ones held below k, a batch the series holds already (another
// version of it, or a copy), and says how many later ones are held. With
// none for k and last set it marks the worker stopped, under the same
// lock as offer, so a release offered after it starts a new one.
func (q *chainQueue) next(id hash.Hash, k uint64, last bool) (cands, below []heldCand, ahead int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	c := q.series[id]
	if c == nil {
		return nil, nil, 0
	}
	for b := range c.at {
		if b < k {
			below = append(below, c.at[b]...)
			c.drop(b)
		}
	}
	cands = c.at[k]
	if q.stopped {
		cands, below, last = nil, nil, true
	}
	if len(cands) == 0 {
		if last {
			c.busy = false
			if c.n == 0 {
				delete(q.series, id)
			}
		}
		return nil, below, c.n
	}
	c.drop(k)
	return cands, below, c.n
}

// forget lets go of every release p passed on that is held, after one of
// them did not check: a peer that passes on forged releases cannot keep
// the room it took.
func (q *chainQueue) forget(p *peer) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, c := range q.series {
		for k, cands := range c.at {
			keep := cands[:0]
			for _, h := range cands {
				if h.from == p {
					c.n--
					c.bytes -= len(h.enc)
					continue
				}
				keep = append(keep, h)
			}
			if len(keep) == 0 {
				delete(c.at, k)
			} else {
				c.at[k] = keep
			}
		}
	}
}

func (q *chainQueue) stop() {
	q.mu.Lock()
	q.stopped = true
	q.series = nil
	q.mu.Unlock()
	q.wg.Wait()
}

// workChain is the worker of series id: it takes the held release of
// the series' next batch, then the next, and so on, until none is held
// for the next batch. Of several held for one batch, the first that
// checks is taken; one built on another version of the chain is dropped
// with no offence (RED-152), and one that does not check is an offence of
// the peer that passed it on. node.json is written after each run of
// chainRun releases and at the end, and each release taken is passed on.
func (h *Host) workChain(id hash.Hash) {
	ctx := h.hostContext()
	var taken []heldCand
	// late are releases of a batch the run took another release of: a
	// rival offered while the node took the chain (a peer sends its
	// rivals after its chain on connect). They are taken as rivals once
	// the run is written, as a rival of a held batch is, at most
	// lateRivals a run, so a rival is not left until the versions check
	// or the next connect sends it again (D517).
	var late []heldCand
	keepLate := func(cs []heldCand) {
		for _, c := range cs {
			if len(late) < lateRivals {
				late = append(late, c)
			}
		}
	}
	takeLate := func() {
		s := h.followedGrowing(id)
		for _, c := range late {
			if s == nil || ctx.Err() != nil {
				break
			}
			if s.Holds(c.r) {
				continue // the release the run took, from another peer
			}
			if err := h.takeRival(c.r, c.from, time.Now(), c.asked); err != nil {
				h.chain.forget(c.from)
				h.misbehave(c.from, err)
			}
		}
		late = late[:0]
	}
	flush := func() {
		if len(taken) == 0 {
			takeLate()
			return
		}
		if err := h.n.SaveReleases(id); err != nil {
			h.log.Warn("releases not written to node.json", "series", id.Short(), "count", len(taken), "err", err)
		}
		now := time.Now()
		sec := wire.SeriesSection(h.issuers[id], id).Text()
		for _, c := range taken {
			if c.from != nil && !c.asked {
				h.tr.FirstDelivery(c.from.key, sec, "release", now)
			}
		}
		last := taken[len(taken)-1].r
		h.log.Info("releases kept", "series", id.Short(), "count", len(taken), "to batch", last.Batch.Serial)
		if !h.AddPools(id) && h.cfg.Reload != nil {
			h.log.Info("reloading to index released batches' pools", "series", id.Short(), "batch", last.Batch.Serial)
			h.cfg.Reload()
		}
		h.announceRun(id, taken)
		// The items held behind this run go now, after it (S6-18, D316).
		for _, it := range h.order.announced(id) {
			h.passCreditItem(it.t, id, it.body, it.skip)
		}
		// The items each sender kept waiting on a batch-of ask are taken
		// in again, as after a rival release (ORANGE-074 P2): a batch
		// pushed just before its pools' items is checked here, in the
		// worker, after the items reached the work loop and waited on it.
		// Nothing else would take them before the sender sent them again
		// (G15.3, D303).
		seen := map[*peer]bool{}
		for _, c := range taken {
			if c.from == nil || seen[c.from] {
				continue
			}
			seen[c.from] = true
			if err := h.retake(c.from, c.from.takeBatchWaits()); err != nil {
				h.misbehave(c.from, err)
			}
		}
		taken = taken[:0]
		takeLate()
	}
	defer flush()
	var idle time.Time
	for {
		s := h.followedGrowing(id)
		if s == nil {
			h.chain.next(id, ^uint64(0), true)
			return
		}
		cands, below, ahead := h.chain.next(id, s.Batches(), false)
		keepLate(below)
		if len(cands) == 0 {
			if ahead > 0 && (idle.IsZero() || time.Since(idle) < chainLinger) {
				if idle.IsZero() {
					idle = time.Now()
				}
				select {
				case <-ctx.Done():
				case <-time.After(chainLinger / 10):
				}
				continue
			}
			flush()
			cands, below, _ = h.chain.next(id, s.Batches(), true)
			keepLate(below)
			if len(cands) == 0 {
				takeLate()
				return
			}
		}
		idle = time.Time{}
		if g := h.chainGate.Load(); g != nil {
			(*g)(id, s.Batches(), len(cands))
		}
		for i, c := range cands {
			took, err := h.n.TakeReleaseContext(ctx, c.r)
			switch {
			case err != nil && ctx.Err() != nil:
				h.chain.next(id, ^uint64(0), true)
				return
			case errors.Is(err, series.ErrRelease):
				h.chain.forget(c.from)
				h.misbehave(c.from, invalidItem{err: fmt.Errorf("passed on a release that does not check: %w", err), kind: "release"})
				continue
			case errors.Is(err, series.ErrOtherChain), errors.Is(err, series.ErrOtherVersion):
				// Another version of the chain: held in the batch versions
				// (D266); never an offence for that alone (RED-152).
				if err := h.takeRival(c.r, c.from, time.Now(), c.asked); err != nil {
					h.chain.forget(c.from)
					h.misbehave(c.from, err)
				}
				continue
			case err != nil:
				continue
			}
			if took {
				if !c.asked && c.from != nil {
					// The batch a walk asked of it by id, or one it marked
					// earlier (C17; since every kept peer marks, no longer
					// found by the pools asked, D516).
					c.asked = c.from.answersAsk(c.r.Batch.ID(s.Hash()), time.Now())
				}
				if c.asked && c.from != nil {
					// Not passed on: another peer's push of it later
					// passes it on (RED-180, as D285 for rivals).
					h.withheld.add(c.r.Batch.ID(s.Hash()), c.from.id, time.Now())
				}
				taken = append(taken, c)
				h.order.taken(id, c.r.Batch.ID(s.Hash()))
			}
			// The rest held for this batch are other versions of it:
			// taken as rivals after the run (D517).
			keepLate(cands[i+1:])
			break // taken, here or by another call meanwhile
		}
		if len(taken) >= chainRun {
			flush()
		}
	}
}

// announceRun passes the releases taken on to the peers that follow the
// series, but each one's sender, paged (sendPaced).
func (h *Host) announceRun(id hash.Hash, run []heldCand) {
	sec := wire.SeriesSection(h.issuers[id], id)
	for _, p := range h.verifiedFor(sec) {
		var ms []wire.Message
		for _, c := range run {
			if !c.asked && (c.from == nil || c.from.id != p.id) {
				ms = append(ms, h.releaseMsg(c.r))
			}
		}
		h.sendPaced(p, ms)
	}
}

// releasePace is how many releases a second sendPaced sends one peer:
// half the default entry budget a peer gives this node (1,200 a minute,
// which releases count against), so a long chain never puts this node over
// a peer's budget, where the rest would be dropped and this node flagged.
// A test makes it fast for one host with SetReleasesPace
// (Config.releasesPace, D592).
const releasePace = 10

// releasesPace is releasePace for this host: Config.releasesPace when a
// test set it.
func (h *Host) releasesPace() int {
	if h.cfg.releasesPace > 0 {
		return h.cfg.releasesPace
	}
	return releasePace
}

// sendRoomy sends ms to p in order, in the background when they do not
// fit, never filling more than half of p's send queue: for an answer p
// asked for, which spends none of p's budget for this node (D288).
func (h *Host) sendRoomy(p *peer, ms []wire.Message) {
	room := func() bool { return len(p.sendq) < max(cap(p.sendq)/2, 1) }
	for len(ms) > 0 && room() && !p.waitingLater() {
		p.send(ms[0])
		ms = ms[1:]
	}
	if len(ms) > 0 {
		// The rest waits in p's one queue, bounded (RED-181).
		h.sendLater(p, ms, false)
	}
}

// sendPaced sends ms, releases, to p in order, in the background, at
// releasePace a second and never filling more than half of p's send
// queue, so a long chain of releases neither closes the connection with a
// full queue, nor crowds out its other messages, nor passes the peer's
// budget (RED-153). A few go at once. It stops when the connection
// closes.
func (h *Host) sendPaced(p *peer, ms []wire.Message) {
	if len(ms) == 0 {
		return
	}
	room := func() bool { return len(p.sendq) < max(cap(p.sendq)/2, 1) }
	burst := min(h.releasesPace(), cap(p.sendq)/4)
	if len(ms) <= burst && room() && !p.waitingLater() {
		for _, m := range ms {
			p.send(m)
		}
		return
	}
	// In p's one queue, bounded (RED-181).
	h.sendLater(p, ms, true)
}
