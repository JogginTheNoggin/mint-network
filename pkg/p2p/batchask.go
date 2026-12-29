package p2p

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sort"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Batch requests (S6-05, G14.3, D309): a node asks a peer for a batch of
// a series by number, for its newest batch, or for every version of a
// number it holds (types 80 and 81, FeatureCreditItems version 5). The
// releases in a reply are taken as marked answers (type 19): checked as
// any release, not rewarded and not passed on until another peer pushes
// them (C17, FW 8). A versions ask whose reply says the peer holds more
// asks for the next page, for as long as each page brings a version this
// node holds after taking it and did not hold before: each version is
// signed by the series' issuer, so an honest peer runs out, and one that
// repeats itself, or sends a version that is checked but not kept (one
// waiting on a previous version this node lacks), is not asked again
// (C21). There is no cap on pages, so a fetch is never ended for good by
// its length (no depth limits). A reply to an ask this node opened is not
// charged to the replier's request budget, as answers to its batch-of
// asks are not (C15, C21).

// claimBatchAsk reports whether the ask with request id rid is open to p
// and no reply has claimed it yet, and claims it: only the first reply to
// an ask is free of the request budget (Black's R35 D note, D312).
func (p *peer) claimBatchAsk(rid hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.batchAsks[rid]
	if !ok || a.claimed {
		return false
	}
	a.claimed = true
	p.batchAsks[rid] = a
	return true
}

// maxBatchAsks bounds the batch asks open to one peer.
const maxBatchAsks = 16

// batchAsk is an open batch ask to a peer.
type batchAsk struct {
	series  hash.Hash
	ask     wire.BatchAsk
	at      time.Time
	claimed bool // a reply to it reached dispatch
}

// askBatch asks p for the batches of series id that kind and serial name,
// from position from of what p holds for them. It reports whether the ask
// was sent: p must answer batch asks, the series must be followed, p
// must have fewer than maxBatchAsks open, and the ask pace must have room
// (W-43, D313).
func (h *Host) askBatch(p *peer, id hash.Hash, kind uint8, serial uint64, from uint32) bool {
	iss, ok := h.issuers[id]
	if !ok {
		return false
	}
	var nb [8]byte
	rand.Read(nb[:])
	a := wire.BatchAsk{Kind: kind, Serial: serial, From: from, Nonce: binary.BigEndian.Uint64(nb[:])}
	sec := wire.SeriesSection(iss, id)
	body := a.Encode()
	rid := wire.RequestID(wire.TypeBatchAsk, sec, body)
	now := time.Now()
	p.mu.Lock()
	for k, o := range p.batchAsks {
		if now.Sub(o.at) >= askTTL {
			delete(p.batchAsks, k)
		}
	}
	if len(p.batchAsks) >= maxBatchAsks || p.gone || !h.askRoom(p, now) {
		p.mu.Unlock()
		return false
	}
	h.noteAsk(p, now)
	if p.batchAsks == nil {
		p.batchAsks = map[hash.Hash]batchAsk{}
	}
	p.batchAsks[rid] = batchAsk{series: id, ask: a, at: now}
	p.mu.Unlock()
	p.send(wire.Message{Header: wire.Header{Type: wire.TypeBatchAsk, Section: sec, RequestID: rid}, Body: body})
	return true
}

// batchReleases returns what this node holds for ask a on series s: the
// release of batch a.Serial on its chain (of a series whose fields
// follow, the newest, which proves every batch before it), its newest
// release, or every held version of a.Serial by id.
func (h *Host) batchReleases(s *series.Series, a wire.BatchAsk) []series.Release {
	if a.Kind == wire.BatchVersions {
		if hd, ok := h.n.Engine().Versions(s.ID()); ok {
			return hd.VersionsOf(a.Serial)
		}
	}
	newest, ok := s.NewestRelease()
	if !ok {
		return nil
	}
	if a.Kind == wire.BatchNewest {
		return []series.Release{newest}
	}
	if s.Params().FieldsFollow() {
		if newest.Batch.Serial >= a.Serial {
			return []series.Release{newest}
		}
		return nil
	}
	if r, ok := s.ReleaseOf(a.Serial); ok {
		return []series.Release{r}
	}
	return nil
}

// handleBatchAsk answers a batch ask with up to wire.MaxBatchReply
// releases from the position it names, and the more marker when this
// node holds more. An ask of a series this node does not follow is
// answered with none, as a request for a pool not held is.
func (h *Host) handleBatchAsk(p *peer, m wire.Message) error {
	a, err := wire.DecodeBatchAsk(m.Body)
	if err != nil {
		return err
	}
	if m.Section.Depth != 2 || m.RequestID != wire.RequestID(m.Type, m.Section, m.Body) {
		return fmt.Errorf("%w: a batch ask outside a series section, or with another id", wire.ErrMalformed)
	}
	var rs []series.Release
	// A kind this build does not know gets an empty reply, no offence
	// (W-40, D311).
	if s := h.followedGrowing(m.Section.Series); s != nil && a.Known() && m.Section.Issuer == h.issuers[m.Section.Series] {
		rs = h.batchReleases(s, a)
	}
	var rep wire.BatchReply
	// A versions reply states each version's weight here to a peer that
	// takes that form (S6-11, D329).
	weighted := weightedReply(a.Kind)
	var hd *seriesver.Holder
	if weighted {
		hd, _ = h.n.Engine().Versions(m.Section.Series)
	}
	flags := wire.FlagLast
	if from := uint64(a.From); from < uint64(len(rs)) {
		end := min(from+wire.MaxBatchReply, uint64(len(rs)))
		for _, r := range rs[from:end] {
			rep.Releases = append(rep.Releases, r.Encode())
			if weighted {
				var st []byte
				if s := h.followedGrowing(m.Section.Series); s != nil && hd != nil {
					if w, ok := hd.Stated(r.Batch.ID(s.Hash())); ok {
						st = w.Bytes()
					}
				}
				rep.Weights = append(rep.Weights, st)
			}
		}
		if end < uint64(len(rs)) {
			flags |= wire.FlagMore
		}
	}
	p.send(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: flags}, Body: rep.EncodeFor(weighted)})
	return nil
}

// handleBatchReply takes in the releases of a reply to this node's batch
// ask, each as a marked answer, and asks for the next page of a versions
// ask while the reply says there is more and brought a version not held
// before. A reply to no open ask is ignored; a release of another series,
// or of another batch than a number or versions ask named, is malformed.
func (h *Host) handleBatchReply(p *peer, m wire.Message) error {
	p.mu.Lock()
	o, ok := p.batchAsks[m.RequestID]
	delete(p.batchAsks, m.RequestID)
	p.mu.Unlock()
	if !ok {
		return nil
	}
	rep, err := wire.DecodeBatchReplyFor(m.Body, weightedReply(o.ask.Kind))
	if err != nil {
		return err
	}
	if len(rep.Weights) == len(rep.Releases) && len(rep.Weights) > 1 {
		byStated(&rep)
	}
	s := h.followedGrowing(o.series)
	if s == nil {
		return nil
	}
	hd, _ := h.n.Engine().Versions(o.series)
	sec := wire.SeriesSection(h.issuers[o.series], o.series)
	fresh := false
	var later time.Duration // ask the versions again after this (C24)
	for i, b := range rep.Releases {
		r, err := series.DecodeRelease(b)
		if err != nil {
			return fmt.Errorf("%w: %v", wire.ErrMalformed, err)
		}
		switch {
		case r.Batch.Series != o.series:
			return fmt.Errorf("%w: a batch reply with a release of another series", wire.ErrMalformed)
		case o.ask.Kind == wire.BatchVersions && r.Batch.Serial != o.ask.Serial,
			o.ask.Kind == wire.BatchByNumber && r.Batch.Serial < o.ask.Serial:
			return fmt.Errorf("%w: a batch reply with batch %d for batch %d", wire.ErrMalformed, r.Batch.Serial, o.ask.Serial)
		}
		bid := r.Batch.ID(s.Hash())
		// A version a Prune dropped that the peer states heavier than any
		// held of its batch is taken again, and its batch layers asked
		// for, so the node's own weight can reach what was stated (C12.1,
		// D330). Selection reads no stated weight.
		// It is on probation until its weight here is known, and not
		// passed on before (RED-194, D332).
		// One this node's own bounds refuse (the probation slots, or the
		// peer's retakes this window) is asked for again later, so it is
		// not lost until the peer pushes it again (C24, D335).
		retake := false
		if hd != nil && i < len(rep.Weights) && !hd.Dropped(bid) && h.retakes.on(bid) {
			// On probation under another stater: this peer is noted, so
			// its layers are asked if the stater brings none (C25, D336),
			// and it is asked again once the probation is judged, so a
			// drop leaves it a later ask even if it was not noted (C25.1).
			if st, err := weight.FromBytes(rep.Weights[i]); err == nil && st.Greater(hd.HeaviestAt(r.Batch.Serial)) {
				later = max(later, h.retakes.other(bid, p.id, remoteRange(p), time.Now()))
			}
		}
		if hd != nil && i < len(rep.Weights) && hd.Dropped(bid) {
			if st, err := weight.FromBytes(rep.Weights[i]); err == nil && st.Greater(hd.HeaviestAt(r.Batch.Serial)) {
				now := time.Now()
				rng := remoteRange(p)
				switch ok, held, left := h.retakes.roomOr(bid, rng, now); {
				case held:
					// A stater in this range left its layers ask
					// stale: held back (RED-195), whatever node id
					// states it now, and asked again once the wait
					// ends (RED-196, C25, D336; C24).
					later = max(later, left)
				case !ok:
					later = max(later, retakeLater())
				case !p.retakeRoom(now):
					later = max(later, p.retakeLeft(now))
				default:
					if retake = hd.Undrop(bid); retake {
						h.probeRetake(bid, r, p, rng, now)
					}
				}
			}
		}
		had := hd != nil && hd.Has(bid)
		if had && i < len(rep.Weights) && !retake && !h.retakes.on(bid) && statedHeavier(hd, bid, rep.Weights[i]) {
			// A held version p states heavier than it weighs here: its
			// batch layers are asked of p, and each one brought is
			// checked and counted as any other (S9-26). The stated weight
			// selects nothing.
			h.wantBatchLayers(p, o.series, bid)
		}
		p.mu.Lock()
		p.answerMarks = min(p.answerMarks+1, answerCap)
		if o.ask.Kind == wire.BatchVersions {
			// Read by takeRivalOne in this call: an answer to a versions
			// ask starts no versions ask of its own (C12.1c, D333).
			p.inVersions = bid
		}
		p.mu.Unlock()
		err = h.handleRelease(p, wire.Message{Header: wire.Header{Type: wire.TypeAnswerRelease, Section: sec}, Body: b})
		p.mu.Lock()
		p.inVersions = hash.Zero
		p.mu.Unlock()
		if err != nil {
			return err
		}
		// New only if held now and not before: a version checked but not
		// kept would otherwise count on every page (C21).
		if hd != nil && !had && hd.Has(bid) {
			fresh = true
			if retake {
				w, _ := hd.From(bid)
				h.retakes.see(bid, w)
				h.log.Info("dropped version stated heavier, taken again", "series", o.series.Short(), "batch", r.Batch.Serial, "from", p.short())
				h.wantBatchLayers(p, o.series, bid)
			}
		}
	}
	more := m.More() && o.ask.Kind == wire.BatchVersions && fresh
	if more {
		h.askBatchPage(p, o.series, o.ask.Kind, o.ask.Serial, o.ask.From+uint32(len(rep.Releases)))
	}
	switch {
	case later > 0 && o.ask.Kind == wire.BatchVersions:
		h.versionsLater(p, batchNum{o.series, o.ask.Serial}, later)
	case !more && o.ask.Kind == wire.BatchVersions:
		p.doneVersions(batchNum{o.series, o.ask.Serial})
	}
	return nil
}

// versionsLater keeps the versions want of k to p and asks for those
// versions again after d, as askDropped would (under the ask pace, tried
// again while it has no room), when a dropped version p stated heavier
// was refused by this node's own bounds (C24, D335): once the window
// ends or a slot frees, the reply's stated weight takes it again. The
// want, dated d ahead, keeps a push from starting a second ask meanwhile.
func (h *Host) versionsLater(p *peer, k batchNum, d time.Duration) {
	since := time.Now().Add(d)
	p.mu.Lock()
	if p.gone {
		p.mu.Unlock()
		return
	}
	if p.versionsWant == nil {
		p.versionsWant = map[batchNum]time.Time{}
	}
	if at, ok := p.versionsWant[k]; ok && at.After(time.Now()) && at.Before(since) {
		// A sooner re-ask is set already (an earlier page's refusal): it
		// stands, and its reply sets the later one again if still due
		// (C24.1, D337).
		p.mu.Unlock()
		return
	}
	p.versionsWant[k] = since
	p.mu.Unlock()
	time.AfterFunc(d, func() {
		if h.hostContext().Err() == nil {
			h.tryDropped(p, k, since)
		}
	})
}

// retakeLater is how long after a refusal for full probation slots the
// versions are asked again: one ask life (a test may set it shorter).
func retakeLater() time.Duration {
	if d := retakeWindowTest.Load(); d > 0 {
		return time.Duration(d)
	}
	return askTTL
}

// retakeWindowTest, when set (tests only), stands in for askTTL as the
// retake window and the wait after a refusal.
var retakeWindowTest atomic.Int64

// retakeLeft is how long until p's retake window ends, at least askRetry.
func (p *peer) retakeLeft(now time.Time) time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return max(p.retakeFrom.Add(retakeLater()).Sub(now), askRetry)
}

// batchNum names one batch number of one series.
type batchNum struct {
	series hash.Hash
	serial uint64
}

// askDropped asks p for the versions of batch serial of series id after p
// pushed a release of a version a Prune dropped (C12.1b, D331): p may hold
// it as the heavier one, and the weights its reply states decide whether
// it is taken again (D330). At most one such ask is open or waiting per
// peer and batch number; while the ask pace or the open asks leave no
// room, it tries again each askRetry (W-43). Once it is answered, or
// askTTL after it was last sent or tried, a later push starts another:
// a pace, never a cap that ends it.
func (h *Host) askDropped(p *peer, id hash.Hash, serial uint64) {
	k := batchNum{id, serial}
	now := time.Now()
	p.mu.Lock()
	if at, ok := p.versionsWant[k]; ok && now.Sub(at) < askTTL {
		p.mu.Unlock()
		return
	}
	if p.versionsWant == nil {
		p.versionsWant = map[batchNum]time.Time{}
	}
	for o, at := range p.versionsWant {
		if now.Sub(at) >= askTTL {
			delete(p.versionsWant, o)
		}
	}
	p.versionsWant[k] = now
	p.mu.Unlock()
	h.tryDropped(p, k, now)
}

// tryDropped sends the versions ask askDropped started, or tries again
// after askRetry while it is still wanted at since and p is here.
func (h *Host) tryDropped(p *peer, k batchNum, since time.Time) {
	if h.askBatch(p, k.series, wire.BatchVersions, k.serial, 0) {
		p.mu.Lock()
		if at, ok := p.versionsWant[k]; ok && at.Equal(since) {
			p.versionsWant[k] = time.Now()
		}
		p.mu.Unlock()
		return
	}
	p.mu.Lock()
	at, ok := p.versionsWant[k]
	want := ok && at.Equal(since) && !p.gone
	if want {
		// Still waiting on the pace: kept open, never dropped.
		since = time.Now()
		p.versionsWant[k] = since
	} else if ok && at.Equal(since) {
		delete(p.versionsWant, k)
	}
	p.mu.Unlock()
	if !want || h.followedGrowing(k.series) == nil {
		return
	}
	time.AfterFunc(askRetry, func() { h.tryDropped(p, k, since) })
}

// versionsAnswer reports whether batch version bid is the release of a
// versions reply from p being taken now (C12.1c, D333).
func (p *peer) versionsAnswer(bid hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !bid.IsZero() && p.inVersions == bid
}

// doneVersions forgets the versions ask of k to p once it is answered, so
// a later push of a dropped version of k can start another.
//
// A want dated ahead is a re-ask that versionsLater set for a version this
// node's bounds refused, on this page or an earlier one: it is kept, so
// its timer's tryDropped finds it and goes on trying while the ask pace
// has no room (C24.1, D337).
func (p *peer) doneVersions(k batchNum) {
	p.mu.Lock()
	if at, ok := p.versionsWant[k]; ok && !at.After(time.Now()) {
		delete(p.versionsWant, k)
	}
	p.mu.Unlock()
}

// askBatchPage asks p for the next page of a fetch, and while the ask
// pace or the open asks leave no room, tries again each askRetry until
// p is gone: a fetch is slowed by the pace, never ended (W-43, D313).
func (h *Host) askBatchPage(p *peer, id hash.Hash, kind uint8, serial uint64, from uint32) {
	if h.askBatch(p, id, kind, serial, from) {
		return
	}
	p.mu.Lock()
	gone := p.gone
	p.mu.Unlock()
	if gone || h.followedGrowing(id) == nil {
		return
	}
	time.AfterFunc(askRetry, func() { h.askBatchPage(p, id, kind, serial, from) })
}

// maxPoolRefs bounds the pools named by number kept from one peer.
const maxPoolRefs = 4 * wire.MaxAskHashes

// poolRefsOf returns, by the batch holding each, the pool numbers of the
// pool ids in pids indexed here (S6-11, D329).
func (h *Host) poolRefsOf(hd *seriesver.Holder, pids []hash.Hash) map[hash.Hash][]wire.PoolRef {
	out := map[hash.Hash][]wire.PoolRef{}
	for _, pid := range pids {
		b, ok := hd.BatchOf(pid)
		if !ok {
			continue
		}
		if k, ok := hd.PoolNumber(pid); ok {
			out[b] = append(out[b], wire.PoolRef{Pool: pid, Number: k})
		}
	}
	return out
}

// notePoolRefs keeps the pools a batch-of answer from p named by number,
// to be indexed once the batch is held (usePoolRefs). The newest are
// kept past maxPoolRefs.
func (p *peer) notePoolRefs(refs []wire.PoolRef) {
	if len(refs) == 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.poolRefs = append(p.poolRefs, refs...)
	if n := len(p.poolRefs) - maxPoolRefs; n > 0 {
		p.poolRefs = append(p.poolRefs[:0:0], p.poolRefs[n:]...)
	}
}

// usePoolRefs indexes the pools p named by number in series id that a
// held batch version has with those ids, one pool id worked out each,
// and keeps the rest for a batch not held yet. It reports whether any
// was indexed, so the items waiting on them are taken in again.
func (h *Host) usePoolRefs(p *peer, id hash.Hash) bool {
	p.mu.Lock()
	refs := p.poolRefs
	p.poolRefs = nil
	p.mu.Unlock()
	if len(refs) == 0 {
		return false
	}
	hd, ok := h.n.Engine().Versions(id)
	if !ok {
		return false
	}
	var left []wire.PoolRef
	any := false
	for _, r := range refs {
		if hd.IndexPoolAt(r.Pool, r.Number) {
			any = true
		} else {
			left = append(left, r)
		}
	}
	if len(left) > 0 {
		p.notePoolRefs(left)
	}
	return any
}

// weightedReply reports whether a batch reply to an ask of kind states a
// weight per release: a versions reply (S6-11, D329), since every kept
// peer is at the credit-items floor, past wire.BatchPoolsVersion (D516).
func weightedReply(kind uint8) bool { return kind == wire.BatchVersions }

// byStated orders a weighted reply's releases heaviest stated first, so
// the versions a peer says are heaviest are taken and fetched first. The
// stated weights order fetching only: each version is weighed here from
// what it holds, whatever its peer stated (B1.7).
func byStated(rep *wire.BatchReply) {
	type rw struct {
		r []byte
		w weight.Weight
	}
	xs := make([]rw, len(rep.Releases))
	for i := range rep.Releases {
		w, err := weight.FromBytes(rep.Weights[i])
		if err != nil {
			w = weight.Zero
		}
		xs[i] = rw{rep.Releases[i], w}
	}
	sort.SliceStable(xs, func(i, j int) bool { return xs[i].w.Greater(xs[j].w) })
	for i := range xs {
		rep.Releases[i], rep.Weights[i] = xs[i].r, xs[i].w.Bytes()
	}
}

// retakeMax is how many dropped versions one peer's stated weights may
// have taken again in an askTTL window (C12.1, D330): a pace, never a cap
// that ends it, since a later window takes the next.
const retakeMax = askReleases

// retakeMaxTest, when set (tests only), stands in for retakeMax.
var retakeMaxTest atomic.Int64

// retakeRoom reports whether p's stated weights may have one more dropped
// version taken again in this window, and counts it.
func (p *peer) retakeRoom(now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if now.Sub(p.retakeFrom) >= retakeLater() {
		p.retakeFrom, p.retakeN = now, 0
	}
	limit := retakeMax
	if n := retakeMaxTest.Load(); n > 0 {
		limit = int(n)
	}
	if p.retakeN >= limit {
		return false
	}
	p.retakeN++
	return true
}
