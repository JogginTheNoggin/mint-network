package p2p

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Layers requests (S6-06, S6-07, G14.3, D312): a node asks a peer for the
// layers it counted on one target at one level (types 82 and 83,
// FeatureCreditItems version 6), and the peer answers in the order it
// counted them, a page at a time.
//
// A node asks for the layers of each target an entry it asked for, or the
// chase gave it again, makes newly held (creditpool's WantLayers): the
// tally may have forgotten that target's layers, and layers pushed while
// it was not held were dropped (C7.3, C8). It asks the peer that sent the
// entry. Asks wait in a queue per peer (at most maxLayerWants targets)
// and go out at most maxLayerAsks at a time, the next as each is answered,
// under the ask pace (askpace.go, W-43, D313); the next page of a fetch
// goes first in the queue.
//
// The layers in a reply are taken as requested data: counted (each once,
// by its hash, whatever order the peer sends them in), kept, and not
// passed on (G15.2, FW 8) nor rewarded. A reply that says the peer holds
// more asks for the next page for as long as each page brings a layer
// that counts here and did not come in an earlier page of the same
// fetch, so a target with more layers than one page has all of them
// weighed, with no cap on pages (no depth limits), and a peer that
// repeats itself is not asked again (as C21). A layer that does not
// check is an offence, as a pushed one is. A reply to an ask this node
// opened is not charged to the replier's request budget; the first reply
// claims the ask in dispatch, so a second reply with the same request id
// is charged (Black's R35 D note).

const (
	// maxLayerAsks bounds the layers asks open to one peer.
	maxLayerAsks = 16
	// maxLayerWants bounds the targets waiting to be asked of one peer;
	// past it a target is not asked for, and its layers come as pushed.
	maxLayerWants = 4096
)

// layerKey names one target at one level of one series.
type layerKey struct {
	series hash.Hash
	level  layer.Level
	target hash.Hash
}

// layerWant is a target waiting to be asked of a peer: from position
// from, with the nonces counted from earlier pages of its fetch in seen.
type layerWant struct {
	key  layerKey
	pid  hash.Hash
	from uint32
	seen map[uint64]struct{}
}

// layerAsk is an open layers ask to a peer.
type layerAsk struct {
	want    layerWant
	ask     wire.LayersAsk
	at      time.Time
	claimed bool // a reply to it reached dispatch
}

// claimLayerAsk reports whether rid is an open layers ask to p no reply
// has claimed yet, and claims it: only the first reply is free.
func (p *peer) claimLayerAsk(rid hash.Hash) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	a, ok := p.layerAsks[rid]
	if !ok || a.claimed {
		return false
	}
	a.claimed = true
	return true
}

// wantLayers queues the layer asks res names (the WantLayers of an entry
// of pool pid of series id that p sent and this node took), and sends
// what the window lets go.
func (h *Host) wantLayers(p *peer, id, pid hash.Hash, res node.PoolsAdded) {
	var ws []layerWant
	for _, r := range res.Results {
		for _, w := range r.Pool.Want {
			if w.Kind == creditpool.WantLayers {
				ws = append(ws, layerWant{key: layerKey{id, w.Level, w.Hash}, pid: pid})
			}
		}
	}
	if len(ws) == 0 {
		return
	}
	p.mu.Lock()
	if p.layerQueued == nil {
		p.layerQueued = map[layerKey]struct{}{}
	}
	for _, w := range ws {
		if _, ok := p.layerQueued[w.key]; ok || len(p.layerWants) >= maxLayerWants {
			continue
		}
		p.layerQueued[w.key] = struct{}{}
		p.layerWants = append(p.layerWants, w)
	}
	p.mu.Unlock()
	h.pumpLayers(p)
}

// wantBatchLayers queues an ask to p for the batch layers on batch
// version bid of series id, as for a target an entry makes held: a
// version taken again after a Prune (C12.1, D330) lost the layers it had.
func (h *Host) wantBatchLayers(p *peer, id, bid hash.Hash) {
	k := layerKey{id, layer.LevelBatch, bid}
	p.mu.Lock()
	if p.layerQueued == nil {
		p.layerQueued = map[layerKey]struct{}{}
	}
	_, queued := p.layerQueued[k]
	full := !queued && len(p.layerWants) >= maxLayerWants
	if !queued && !full {
		p.layerQueued[k] = struct{}{}
		p.layerWants = append([]layerWant{{key: k}}, p.layerWants...)
	}
	p.mu.Unlock()
	if full {
		// No room in the queue: tried again later, never dropped (C47.2).
		h.retryBatchLayers(p, k)
		return
	}
	h.pumpLayers(p)
}

// layersTTL is how long a layers ask waits for its answer before it is
// stale: askTTL, or Config.layersAskTTL when a test set it (D592).
func (h *Host) layersTTL() time.Duration {
	if h.cfg.layersAskTTL > 0 {
		return h.cfg.layersAskTTL
	}
	return askTTL
}

// pumpLayers forgets p's stale layers asks and sends queued ones while
// fewer than maxLayerAsks are open and the ask pace has room (W-43,
// D313). With asks waiting and no room, it tries again after askRetry.
func (h *Host) pumpLayers(p *peer) {
	now := time.Now()
	var again []layerKey // batch layers asks gone stale or refused (C47.2)
	p.mu.Lock()
	for k, o := range p.layerAsks {
		if now.Sub(o.at) >= h.layersTTL() {
			delete(p.layerAsks, k)
			delete(p.layerQueued, o.want.key)
			if o.want.key.level == layer.LevelBatch {
				again = append(again, o.want.key)
			}
		}
	}
	var out []wire.Message
	retry, batch := false, false
	for len(p.layerWants) > 0 && len(p.layerAsks) < maxLayerAsks && !p.gone {
		if !h.layersRoom(p, now) {
			retry = true
			break
		}
		w := p.layerWants[0]
		p.layerWants = p.layerWants[1:]
		if m, ok := h.layersAskLocked(p, w, now); ok {
			h.noteAsk(p, now)
			out = append(out, m)
			batch = batch || w.key.level == layer.LevelBatch
		} else {
			delete(p.layerQueued, w.key)
			if w.key.level == layer.LevelBatch {
				again = append(again, w.key)
			}
		}
	}
	if len(p.layerWants) == 0 {
		p.layerWants = nil // let the backing array go
	}
	if retry && !p.layerRetry {
		p.layerRetry = true
		time.AfterFunc(askRetry, func() {
			p.mu.Lock()
			p.layerRetry = false
			p.mu.Unlock()
			h.pumpLayers(p)
		})
	}
	p.mu.Unlock()
	for _, m := range out {
		p.send(m)
	}
	if batch {
		// A batch layers ask left unanswered is found stale here once
		// its TTL has passed, though nothing else pumps p (C47.2).
		time.AfterFunc(h.layersTTL()+askRetry, func() { h.pumpLayers(p) })
	}
	for _, k := range again {
		h.retryBatchLayers(p, k)
	}
}

// layersAskLocked opens an ask to p for w's layers from position w.from
// and returns its message. p.mu is held.
func (h *Host) layersAskLocked(p *peer, w layerWant, now time.Time) (wire.Message, bool) {
	iss, ok := h.issuers[w.key.series]
	if !ok {
		return wire.Message{}, false
	}
	var nb [8]byte
	rand.Read(nb[:])
	a := wire.LayersAsk{Pool: w.pid, Level: w.key.level, Target: w.key.target, From: w.from, Nonce: binary.BigEndian.Uint64(nb[:])}
	sec := wire.SeriesSection(iss, w.key.series)
	body := a.Encode()
	rid := wire.RequestID(wire.TypeLayersAsk, sec, body)
	if p.layerAsks == nil {
		p.layerAsks = map[hash.Hash]*layerAsk{}
	}
	p.layerAsks[rid] = &layerAsk{want: w, ask: a, at: now}
	return wire.Message{Header: wire.Header{Type: wire.TypeLayersAsk, Section: sec, RequestID: rid}, Body: body}, true
}

// handleLayersAsk answers a layers ask with up to wire.MaxLayersReply
// nonces from the position it names, in the order this node counted
// them, and the more marker when it holds more. An ask of a series this
// node does not follow, a target it does not hold, or a level it does not
// know is answered with none, as a request for a pool not held is.
func (h *Host) handleLayersAsk(p *peer, m wire.Message) error {
	a, err := wire.DecodeLayersAsk(m.Body)
	if err != nil {
		return err
	}
	if m.Section.Depth != 2 || m.RequestID != wire.RequestID(m.Type, m.Section, m.Body) {
		return fmt.Errorf("%w: a layers ask outside a series section, or with another id", wire.ErrMalformed)
	}
	var rep wire.LayersReply
	flags := wire.FlagLast
	if iss, ok := h.issuers[m.Section.Series]; ok && iss == m.Section.Issuer && a.Known() {
		ns, more := h.n.Engine().LayersPage(m.Section.Series, a.Pool, a.Level, a.Target, int(a.From), wire.MaxLayersReply)
		rep.Nonces = ns
		if more {
			flags |= wire.FlagMore
		}
	}
	p.send(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: flags}, Body: rep.Encode()})
	return nil
}

// handleLayersReply takes in the layers of a reply to this node's layers
// ask and asks for the next page while the reply says there is more and
// brought a layer that counts here and was not in an earlier page. A
// reply to no open ask is ignored.
func (h *Host) handleLayersReply(p *peer, m wire.Message) error {
	p.mu.Lock()
	o, ok := p.layerAsks[m.RequestID]
	delete(p.layerAsks, m.RequestID)
	p.mu.Unlock()
	if !ok {
		return nil
	}
	defer h.pumpLayers(p)
	done := func() {
		p.mu.Lock()
		delete(p.layerQueued, o.want.key)
		p.mu.Unlock()
	}
	rep, err := wire.DecodeLayersReply(m.Body)
	if err != nil {
		done()
		return err
	}
	k := o.want.key
	if k.level == layer.LevelBatch {
		h.retakes.answered(k.target, p.id) // probation (C23, D333)
		p.batchLayersAnswered(k)           // its retry wait starts again (C47.2)
	}
	fresh, held := false, false
	seen := o.want.seen
	for _, n := range rep.Nonces {
		if _, ok := seen[n]; ok {
			continue // sent in an earlier page: not news
		}
		l := layer.Leveled{Level: k.level, Target: k.target, Nonce: n}
		res, err := h.n.AddLayer(k.series, o.want.pid, l)
		if err != nil {
			if creditpool.Invalid(err) && !errors.Is(err, engine.ErrUnknownSeries) && !errors.Is(err, node.ErrNotKnown) {
				done()
				return invalidItem{err: fmt.Errorf("sent a layer that does not check: %w", err), kind: "layer"}
			}
			break
		}
		if !res.Counted {
			if k.level == layer.LevelBatch && h.versionHeld(k.series, k.target) {
				// A batch layer held already, on a version still held:
				// the peer's order is its own, so the ones this node
				// lacks may come after it (S9-26). Not news, but the
				// pages go on.
				held = true
				continue
			}
			break // its target is not held (any more): no more to ask
		}
		if seen == nil {
			seen = map[uint64]struct{}{}
		}
		seen[n] = struct{}{}
		fresh = true
	}
	if held && !fresh {
		// A page of layers held already only: the next page is asked
		// while it starts no further than the layers counted here, as
		// a peer's list holds no more of them than that (S9-26).
		held = h.heldLayersPast(k.series, k.target, o.ask.From+uint32(len(rep.Nonces)))
	}
	if !m.More() || !(fresh || held) || len(rep.Nonces) == 0 {
		done()
		return nil
	}
	// The next page goes first in the queue, under the same pace as the
	// rest (W-43): it stays queued, never dropped, until there is room.
	next := o.want
	next.from, next.seen = o.ask.From+uint32(len(rep.Nonces)), seen
	p.mu.Lock()
	if p.gone {
		delete(p.layerQueued, k)
	} else {
		p.layerWants = append([]layerWant{next}, p.layerWants...)
	}
	p.mu.Unlock()
	return nil
}

// versionHeld reports whether batch version bid of series id is held.
func (h *Host) versionHeld(id, bid hash.Hash) bool {
	hd, ok := h.n.Engine().Versions(id)
	return ok && hd.Has(bid)
}

// heldLayersPast reports whether this node counts at least from batch
// layers on version bid of series id.
func (h *Host) heldLayersPast(id, bid hash.Hash, from uint32) bool {
	hd, ok := h.n.Engine().Versions(id)
	if !ok {
		return false
	}
	_, n, ok := hd.BatchLayerStat(bid)
	return ok && uint64(from) <= uint64(n)
}
