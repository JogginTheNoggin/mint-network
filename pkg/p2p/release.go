package p2p

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Batch releases (D168, SB 8.2): nodes pass on the releases of each
// series they follow whose batches need them, so a batch's pools open at
// every node that follows the series, not only where the owner ran poon
// batch add. A release is information: one a node has not seen
// yet only leaves the batch's transactions waiting there, never refused,
// so passing them on changes how soon a node knows, never what it
// accepts.

// releaseMsg is the message that passes r on.
//
// The header carries the release's batch id, so a peer that lists
// FeatureScope5 gets it in the five-field section of its batch (S6-01,
// D307). The id is the release's own, computed, never guessed (Black's
// R32 D point 1); a series this host does not hold leaves it unset, and
// the release goes in the four-field form. Every kept peer lists the
// feature (a floor, D515), so every frame is written in the five-field
// framing (CU-11).
func (h *Host) releaseMsg(r series.Release) wire.Message {
	m := wire.Message{Body: r.Encode()}
	m.Type, m.Section = wire.TypeRelease, wire.SeriesSection(h.issuers[r.Batch.Series], r.Batch.Series)
	if s, ok := h.n.Engine().Series(r.Batch.Series); ok {
		bid := r.Batch.ID(s.Hash())
		m.Batch = &bid
	}
	return m
}

// answerMsg is the message that sends r to p in answer to its ask: marked
// as an answer (C17, D284), written as type 84 mark 1 (D499; every kept
// peer takes the mark, D516).
func (h *Host) answerMsg(p *peer, r series.Release) wire.Message {
	m := h.releaseMsg(r)
	m.Type = wire.TypeAnswerRelease
	return m
}

// followedGrowing returns the series this host follows, by id, when it
// can gain batches.
func (h *Host) followedGrowing(id hash.Hash) *series.Series {
	if _, ok := h.issuers[id]; !ok {
		return nil
	}
	s, ok := h.n.Engine().Series(id)
	if !ok || !s.Grows() {
		return nil
	}
	return s
}

// sendReleases sends a peer that just connected the releases of every
// series this host follows that has any (series.Series.Releases), paged
// so a long explicit chain never fills the peer's send queue (RED-153).
// A peer that does not know the message type ignores it. It returns the
// batch versions sent, for sendReleasesSince.
func (h *Host) sendReleases(p *peer) map[hash.Hash]bool {
	ms := h.releaseMsgs()
	h.sendPaced(p, ms)
	sent := make(map[hash.Hash]bool, len(ms))
	for _, m := range ms {
		if m.Batch != nil {
			sent[*m.Batch] = true
		}
	}
	return sent
}

// sendReleasesSince sends p, once it is verified, the releases this node
// took after the connect's sendReleases, sent the batch versions that
// sent: Announce passes a new release only to verified peers, so one
// taken between the connect and the end of verifying p reached p by
// neither, and nothing else sends it while the link is up (D536). Run
// after p is verified, so a release taken from then on goes by Announce;
// one that goes both ways is a repeat the peer drops with no hashing
// (D165).
func (h *Host) sendReleasesSince(p *peer, sent map[hash.Hash]bool) {
	var ms []wire.Message
	for _, m := range h.releaseMsgs() {
		if m.Batch == nil || !sent[*m.Batch] {
			ms = append(ms, m)
		}
	}
	h.sendPaced(p, ms)
}

// releaseMsgs is what sendReleases sends: the releases of each followed
// series, then the rival versions held.
func (h *Host) releaseMsgs() []wire.Message {
	var ms []wire.Message
	for id := range h.issuers {
		s := h.followedGrowing(id)
		if s == nil {
			continue
		}
		for _, r := range s.Releases() {
			ms = append(ms, h.releaseMsg(r))
		}
		// Then the rival versions held, each after the release it builds
		// on, so they reach every node and are weighed there (D266): the
		// versions off the chain the node runs, which the versions may
		// not select (RED-171, D273).
		if hd, ok := h.n.Engine().Versions(id); ok {
			tip, _ := s.NewestID()
			for _, r := range hd.RivalsOf(tip) {
				ms = append(ms, h.releaseMsg(r))
			}
		}
	}
	return ms
}

// Announce passes r on to the connected peers that follow any of its
// series, except the one named by skip (the sender, or "").
func (h *Host) Announce(r series.Release, skip string) {
	m := h.releaseMsg(r)
	for _, p := range h.verifiedFor(m.Section) {
		if p.id != skip {
			p.send(m)
		}
	}
}

// handleRelease takes in a release a peer passed on. A release of a
// series this node does not follow, or of a batch it already holds, is
// dropped with no hashing (D165's point 4). A later one has its witness
// checked at once (one signature, no chain), and is then taken as
// takeRelease says, or held a moment so that only the highest of a burst
// is taken (RED-078). A release that does not check is an offence: it
// depends only on the series and the batch it names as previous, so no
// honest node passes one on. One built on another version of the batch
// before it may check on that version's chain, so it is counted as a
// repeat, as another version is (RED-152). A release of an explicit chain
// is held until the batch before it is here, bounded, and taken in order
// by the series' worker (RED-153, chainQueue).
func (h *Host) handleRelease(p *peer, m wire.Message) error {
	r, err := series.DecodeRelease(m.Body)
	if err != nil {
		return fmt.Errorf("%w: %v", wire.ErrMalformed, err)
	}
	if r.Batch.Series != m.Section.Series || m.Section.Depth != 2 {
		return fmt.Errorf("%w: a release outside the section it was sent in", wire.ErrMalformed)
	}
	s := h.followedGrowing(r.Batch.Series)
	if s == nil || m.Section.Issuer != h.issuers[r.Batch.Series] {
		return nil // not a series this node follows
	}
	// A five-field section names the release's batch: one naming another
	// is outside its section too (S6-01, D307). Checked by one hash of
	// the batch, only where the release is checked anyway, so a release
	// held is still dropped with no hashing (D165).
	inBatch := func() error {
		if m.Batch != nil && *m.Batch != r.Batch.ID(s.Hash()) {
			return fmt.Errorf("%w: a release outside the batch section it was sent in", wire.ErrMalformed)
		}
		return nil
	}
	now := time.Now()
	// Marked as an answer by p: taken as requested if it was counted
	// against the answers this node's asks let p send (C17, D284), and if
	// it goes to the batch versions (ORANGE-076).
	marked := m.Type == wire.TypeAnswerRelease && p.takeMark()
	rival := func() error {
		if err := inBatch(); err != nil {
			return err
		}
		if marked {
			p.markAnswer(r.Batch.ID(s.Hash()), now)
		}
		return h.takeRival(r, p, now, false)
	}
	k := r.Batch.Serial
	explicitChain := !s.Params().FieldsFollow()
	if newest, ok := s.Newest(); ok && k <= newest {
		// The newest batch of an explicit chain may have another version,
		// so it is looked up (D266); of an implied series it has one.
		if (k == newest && !explicitChain) || s.Holds(r) {
			// A batch this node holds, crossing with its own on an honest
			// link, or sent to a node that just connected: nothing to
			// take, and not a repeat (RED-078). One taken as an answer
			// from another peer, and so not passed on, is passed on now
			// that p pushes it (RED-180).
			// Its id is worked out only while one is withheld, so a
			// release held is still dropped with no hashing (D165).
			if !marked && h.withheld.any() && h.withheld.pushed(r.Batch.ID(s.Hash()), p.id, now) {
				h.log.Info("release taken as an answer passed on, as pushed", "series", r.Batch.Series.Short(), "batch", k, "from", p.short())
				h.Announce(r, p.id)
			}
			// A push of the version of an explicit chain this node runs
			// may say p gained batch layers on it (S9-26, passHeld).
			if !marked && explicitChain {
				h.passHeld(p, r, r.Batch.ID(s.Hash()))
			}
			// An answer naming pools of a batch held here, not yet
			// indexed that far: indexed now, and what waited on them is
			// taken in again (S6-11, D329).
			if marked && h.usePoolRefs(p, r.Batch.Series) {
				h.retakeOthers(r.Batch.Series, p)
				return h.retake(p, p.takeBatchWaits())
			}
			return nil
		}
		// Another version of a batch this node holds. Of an explicit
		// chain it is held in the series' batch versions (G4.6, D266).
		// Of an implied series every batch has one version: not checked,
		// so not rewarded; counted as a repeat.
		if explicitChain {
			return rival()
		}
		if a := h.tr.Repeat(p.key, now); a != tracking.None {
			return h.act(p, a)
		}
		return nil
	}
	if err := inBatch(); err != nil {
		return err
	}
	explicit := !s.Params().FieldsFollow()
	if err := s.CheckReleaseSigned(r); err != nil {
		switch {
		case errors.Is(err, series.ErrBatchWaiting):
			// Its previous batch is not here yet: held for an explicit
			// chain, checked in full when its turn comes.
			if explicit {
				h.chain.offer(r, p, marked, h.cfg.HeldReleases, h.workChain)
			}
			return nil
		case errors.Is(err, series.ErrOtherChain):
			// The next batch of another version of the chain: held in the
			// batch versions (D266).
			return rival()
		case errors.Is(err, series.ErrOtherVersion):
			// The batch was taken between the look at the newest above
			// and this check (the chain worker took another version of
			// it meanwhile): another version of a held batch, as above,
			// never an offence (RED-152, D517).
			if explicit {
				return rival()
			}
			return nil
		}
		return invalidItem{err: fmt.Errorf("passed on a release that does not check: %w", err), kind: "release"}
	}
	if explicit {
		h.chain.offer(r, p, marked, h.cfg.HeldReleases, h.workChain)
		return nil
	}
	// Taken in the series' worker, or held, or covered by a higher one
	// held: the read loop goes on either way (RED-082).
	h.rel.offer(r, p, marked, now, h.workRelease)
	return nil
}

// takeRelease checks r in full and keeps it, rewards p, the peer that
// passed it on, with a first delivery, and passes it on. A copy taken by
// another call at the same time is dropped: only the first is rewarded
// and passed on (ORANGE-036). One marked as an answer to this node's ask
// (asked) is kept, its pools indexed, but not rewarded or passed on until
// another peer pushes it (FW 8, S6-23, D304). Either way, the items p kept
// waiting on a batch-of ask are then taken in again (S6-30, D304), and so
// are the items other peers kept waiting on a pool the batch holds
// (S6-24, D308).
func (h *Host) takeRelease(r series.Release, p *peer, asked bool) error {
	ctx := h.hostContext()
	res, err := h.n.AddReleaseContext(ctx, r)
	switch {
	case err != nil && ctx.Err() != nil:
		// The node is stopping: the check ended, which says nothing of
		// the release.
		return nil
	case errors.Is(err, series.ErrRelease):
		return invalidItem{err: fmt.Errorf("passed on a release that does not check: %w", err), kind: "release"}
	case errors.Is(err, series.ErrOtherChain), errors.Is(err, series.ErrOtherVersion), errors.Is(err, node.ErrRivalWaiting):
		return nil // another version of the chain: never an offence (RED-152)
	case err != nil:
		h.log.Warn("release not kept", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "err", err)
		return nil
	case !res.Added && !res.Taken:
		return nil
	case res.Rival:
		h.tr.FirstDelivery(p.key, wire.SeriesSection(h.issuers[r.Batch.Series], r.Batch.Series).Text(), "release", time.Now())
		h.log.Info("rival release kept", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "from", p.short())
		h.Announce(r, p.id)
		return nil
	}
	if asked {
		h.log.Info("release kept, as asked", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "batches", res.Batches, "from", p.short())
		if s, ok := h.n.Engine().Series(r.Batch.Series); ok {
			h.withheld.add(r.Batch.ID(s.Hash()), p.id, time.Now())
		}
		h.indexReleased(r)
	} else {
		h.tr.FirstDelivery(p.key, wire.SeriesSection(h.issuers[r.Batch.Series], r.Batch.Series).Text(), "release", time.Now())
		h.log.Info("release kept", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "batches", res.Batches, "from", p.short())
		h.Released(r, p.id)
	}
	h.usePoolRefs(p, r.Batch.Series) // pools named by number (S6-11, D329)
	h.retakeOthers(r.Batch.Series, p)
	return h.retake(p, p.takeBatchWaits())
}

// takeRival takes r, a release of another version of an explicit chain
// than the one the node runs, into the series' batch versions
// (node.TakeRival, D266): one that checks and is new is rewarded as a
// first delivery and passed on, so rival versions reach every node and
// are weighed there (lifting Black's C1 on the release path). One that
// does not check against the chain it names is an offence, as for any
// release. One already held is dropped, as a held release of the running
// chain is. One whose previous batch is held in no version yet is
// information, counted as a repeat (RED-152), and taken when it arrives
// again after that batch.
//
// A rival that waits while an ask to p is fresh starts or carries on a
// walk back of its version (C16, rivalwalk.go); once one it waits on is
// taken, the releases kept behind it are taken in turn.
//
// Once a rival release is taken, and no release kept by a walk waits on
// it, the items from p that waited on a batch-of ask are taken in again
// (ORANGE-074 P2): the version they name may be held now, and nothing
// else would send them again.
//
// requested is set for a release the chain buffer held as an answer to
// this node's ask (D286).
func (h *Host) takeRival(r series.Release, p *peer, now time.Time, requested bool) error {
	added := false
	for {
		next, took, err := h.takeRivalOne(r, p, now, requested)
		requested = true // a kept release is an answer to a walk ask
		added = added || took
		if err != nil {
			return err
		}
		if next == nil {
			break
		}
		r = *next
	}
	if !added {
		return nil
	}
	h.usePoolRefs(p, r.Batch.Series) // pools named by number (S6-11, D329)
	h.retakeOthers(r.Batch.Series, p)
	return h.retake(p, p.takeBatchWaits())
}

// takeRivalOne is takeRival for one release; it returns the release kept
// by a walk back that waits on r, once r is held, and whether r was added.
//
// A release that answers an ask of this node's (peer.answersAsk), or that
// was kept by a walk (requested), is requested data: taken, but not
// rewarded and not passed on (G15.2, FW 8, D282). Any other is a push,
// rewarded and announced even while an ask to p is fresh (C17, D284);
// a push in that window is still not charged (C15.3).
func (h *Host) takeRivalOne(r series.Release, p *peer, now time.Time, requested bool) (*series.Release, bool, error) {
	ctx := h.hostContext()
	var bid hash.Hash
	if s, ok := h.n.Engine().Series(r.Batch.Series); ok {
		bid = r.Batch.ID(s.Hash())
	}
	// Read for every rival release, so no note is left behind by one a
	// walk keeps or this node holds (ORANGE-076).
	marked := p.takeAnswer(bid, now)
	rv, err := h.n.TakeRival(ctx, r)
	switch {
	case err != nil && ctx.Err() != nil:
		return nil, false, nil
	case errors.Is(err, series.ErrRelease):
		return nil, false, invalidItem{err: fmt.Errorf("passed on a release that does not check: %w", err), kind: "release"}
	case err == nil && rv.Known:
		// Held already, as a release of the running chain sent again on
		// connect is (RED-078): nothing to take, and not a repeat. One
		// taken from another peer as an answer, and so not passed on,
		// is passed on now that p pushes it (RED-179).
		// A push of a held version may say p gained batch layers on it
		// (S9-26, passHeld).
		if !requested && !marked && !p.answersAsk(bid, now) {
			if !h.retakes.on(bid) && h.withheld.pushed(bid, p.id, now) {
				h.log.Info("rival release taken as an answer passed on, as pushed", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "from", p.short())
				h.Announce(r, p.id)
			}
			h.passHeld(p, r, bid)
		}
		return p.walkChild(bid), false, nil
	case errors.Is(err, node.ErrRivalWaiting) && p.answering(now):
		// An answer whose version forks deeper than the answer walked:
		// walk it back (C16).
		h.walkBack(p, r, bid, now)
		return nil, false, nil
	case err != nil || !rv.Added:
		if err == nil && rv.Dropped && !p.versionsAnswer(bid) {
			// A release of a version a Prune dropped, pushed (C12.1b,
			// D331) or sent as a walk's or a batch-of ask's answer
			// (C12.1c, D333): the peer may weigh it heavier, so ask it
			// for that batch's versions and let its stated weights decide
			// the retake. Only an answer to a versions ask starts none,
			// as that ask's reply is what it would bring.
			h.askDropped(p, r.Batch.Series, r.Batch.Serial)
		}
		if p.answering(now) {
			// Maybe an answer to this node's batch-of ask, which names
			// releases the asker may hold: not a repeat (C15.3, D278).
			return nil, false, nil
		}
		if a := h.tr.Repeat(p.key, now); a != tracking.None {
			return nil, false, h.act(p, a)
		}
		return nil, false, nil
	}
	if h.retakes.on(bid) {
		// Taken again on a stated weight: passed on only once its
		// weight here bears it out (RED-194, D332).
		if !requested && !marked {
			p.answersAsk(bid, now) // read, as for any rival
		}
		h.log.Info("rival release taken again on a stated weight, on probation", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "from", p.short())
	} else if requested || marked || p.answersAsk(bid, now) {
		h.log.Info("rival release kept, as asked", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "from", p.short())
		h.withheld.add(bid, p.id, now)
	} else {
		h.tr.FirstDelivery(p.key, wire.SeriesSection(h.issuers[r.Batch.Series], r.Batch.Series).Text(), "release", now)
		h.log.Info("rival release kept", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "from", p.short())
		h.Announce(r, p.id)
	}
	// Its batch layers are asked of p, and with the first rival of its
	// batch number those of the version held before: a version is taken
	// with no layers, and selection between them reads only layers held
	// here (S9-26). One
	// taken again on a stated weight has its own asked of the stater
	// (handleBatchReply), which its probation waits on (C23).
	if !h.retakes.on(bid) {
		h.wantVersionLayers(p, r.Batch.Series, bid, r.Batch.Serial)
	}
	if rv.Switched && h.cfg.Reload != nil {
		// The versions selected the chain this release is on (D270).
		h.log.Info("reloading to run the chain the batch versions selected", "series", r.Batch.Series.Short())
		h.cfg.Reload()
	}
	return p.walkChild(bid), true, nil
}

// beforeWorkRelease, when set (tests only), runs as the series' worker
// takes a release, with its mark (C20).
var beforeWorkRelease atomic.Pointer[func(asked bool)]

// workRelease is the series' worker: it takes r unless a release since
// covered it, and acts on the peer that passed r when r does not check.
func (h *Host) workRelease(r series.Release, p *peer, asked bool) {
	if f := beforeWorkRelease.Load(); f != nil {
		(*f)(asked)
	}
	s := h.followedGrowing(r.Batch.Series)
	if s == nil {
		return
	}
	if newest, ok := s.Newest(); ok && r.Batch.Serial <= newest {
		// Held already, taken as another's answer maybe while r waited
		// its turn: a push of it from p passes it on now, as handleRelease
		// does for one that arrives after (RED-180, C20, D305).
		if !asked && h.withheld.any() && s.Holds(r) && h.withheld.pushed(r.Batch.ID(s.Hash()), p.id, time.Now()) {
			h.log.Info("release taken as an answer passed on, as pushed", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "from", p.short())
			h.Announce(r, p.id)
		}
		return
	}
	if r.Batch.Serial > 1<<20 {
		// Worked out once in a process, in time: say so, so an owner sees
		// what the node is doing (RED-082).
		h.log.Info("checking a release of a far batch", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "from", p.short())
	}
	if err := h.takeRelease(r, p, asked); err != nil {
		h.misbehave(p, err)
	}
}

// Released brings the host up to date after the node took r in place
// (node.AddRelease): it indexes the batch's pools and passes r on to its
// peers but skip. When the host cannot index them as it would on start,
// it asks for a reload (Config.Reload), which leaves the node as a start
// onto the same node.json would; it reports whether it applied r itself.
func (h *Host) Released(r series.Release, skip string) bool {
	ok := h.indexReleased(r)
	h.Announce(r, skip)
	return ok
}

// indexReleased is Released without passing r on.
func (h *Host) indexReleased(r series.Release) bool {
	ok := h.AddPools(r.Batch.Series)
	if !ok && h.cfg.Reload != nil {
		h.log.Info("reloading to index a released batch's pools", "series", r.Batch.Series.Short(), "batch", r.Batch.Serial)
		h.cfg.Reload()
	}
	return ok
}

// AddPools indexes the followed pools of series id that are not indexed
// yet, after a release added pools to it, as the host indexes them on
// start (New). It reports false, and changes nothing, when that would not
// give what a start gives: the series is followed by a list of pools (its
// coverage can change), or the release makes a series followed whole
// large enough to be indexed by the pools in use (D154). A series this
// host does not follow, or a large one followed whole, needs nothing.
func (h *Host) AddPools(id hash.Hash) bool {
	if _, ok := h.issuers[id]; !ok || h.big[id] != nil {
		return true
	}
	eng := h.n.Engine()
	s, ok := eng.Series(id)
	if !ok {
		return true
	}
	if !eng.FollowsWhole(id) || s.PoolCount() >= engine.ListAll {
		return false
	}
	var add []engine.PoolKey
	eng.EachFollowedPoolOf(id, func(k engine.PoolKey) { add = append(add, k) })
	h.idxMu.Lock()
	defer h.idxMu.Unlock()
	for _, k := range add {
		if h.byKey[k] == nil {
			h.indexLocked(h.makePool(s, k))
		}
	}
	return true
}
