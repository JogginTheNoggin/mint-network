package p2p

import (
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Previous before next on the wire (S6-18, G15.3, D316). A node passes on
// a batch before the items of its pools:
//
//   - the release worker takes a run of releases and announces them only
//     at its flush; the batches it took and has not announced yet are
//     noted, and an item of a pool of one of them that the node passes on
//     meanwhile is held, then passed on right after the run is announced,
//     in the order the items came;
//   - releases to a peer may wait in its background queue (sendPaced); an
//     item sent while a release of its own batch waits there joins it,
//     behind them, instead of going at once (RED-190, D317: behind its own
//     batch only, not the whole chain sent on connect).
//
// Within the items, a credit entry before its pool entry and a pool entry
// before its layers holds already, since a node keeps an item only once
// what it needs is held (D303).

// maxHeldItems bounds the items held for runs not yet announced, for all
// series together; past it an item is passed on at once, as before.
const maxHeldItems = 4096

// runOrder is the batches taken and not yet announced, and the items held
// behind them.
type runOrder struct {
	mu      sync.Mutex
	pending map[hash.Hash]map[hash.Hash]bool // series → batch ids
	held    map[hash.Hash][]heldItem         // series → items, in order
	n       int
}

type heldItem struct {
	t    wire.Type
	body []byte
	skip string
}

// taken notes batch bid of series id as taken by the worker, not yet
// announced.
func (o *runOrder) taken(id, bid hash.Hash) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.pending == nil {
		o.pending = map[hash.Hash]map[hash.Hash]bool{}
	}
	if o.pending[id] == nil {
		o.pending[id] = map[hash.Hash]bool{}
	}
	o.pending[id][bid] = true
}

// announced ends series id's run and returns the items held behind it.
func (o *runOrder) announced(id hash.Hash) []heldItem {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.pending, id)
	out := o.held[id]
	delete(o.held, id)
	o.n -= len(out)
	return out
}

// any reports whether series id has a run not yet announced.
func (o *runOrder) any(id hash.Hash) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.pending[id]) > 0
}

// hold holds an item of series id when batch bid is in its run not yet
// announced, and reports whether it did.
func (o *runOrder) hold(id, bid hash.Hash, it heldItem) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.pending[id][bid] || o.n >= maxHeldItems {
		return false
	}
	if o.held == nil {
		o.held = map[hash.Hash][]heldItem{}
	}
	o.held[id] = append(o.held[id], it)
	o.n++
	return true
}

// itemPool returns the pool id an item's body names.
func itemPool(t wire.Type, body []byte) (hash.Hash, bool) {
	switch t {
	case wire.TypeCreditEntry:
		e, err := credit.Decode(body)
		return e.Pool, err == nil
	case wire.TypePoolEntry:
		e, err := poolentry.Decode(body)
		if err != nil {
			return hash.Hash{}, false
		}
		return e.Pool, true
	case wire.TypeLeveled:
		pid, _, err := wire.DecodeLeveled(body)
		return pid, err == nil
	}
	return hash.Hash{}, false
}

// holdBehindRun holds an item of series id that names a pool of a batch
// the worker took and has not announced yet (S6-18), and reports whether
// it did.
func (h *Host) holdBehindRun(t wire.Type, id hash.Hash, body []byte, skip string) bool {
	if !h.order.any(id) {
		return false
	}
	pid, ok := itemPool(t, body)
	if !ok {
		return false
	}
	hd, ok := h.n.Engine().Versions(id)
	if !ok {
		return false
	}
	bid, ok := hd.BatchOf(pid)
	return ok && h.order.hold(id, bid, heldItem{t: t, body: body, skip: skip})
}

// itemBatch returns the batch id and pool id of an item of series id, or
// zero hashes when they are not known.
func (h *Host) itemBatch(t wire.Type, id hash.Hash, body []byte) (bid, pid hash.Hash) {
	pid, ok := itemPool(t, body)
	if !ok {
		return hash.Hash{}, hash.Hash{}
	}
	hd, ok := h.n.Engine().Versions(id)
	if !ok {
		return hash.Hash{}, hash.Hash{}
	}
	if bid, ok = hd.BatchOf(pid); !ok {
		return hash.Hash{}, hash.Hash{}
	}
	return bid, pid
}

// sendItem sends a pool item to p: behind what waits in p's background
// queue while a release of its own batch waits there, so the batch goes
// before its pools' items; else at once (RED-190, D317). bid gives the
// item's batch, worked out only when something waits.
func (h *Host) sendItem(p *peer, m wire.Message, bid func() (hash.Hash, bool)) {
	if p.waitsBehind(bid) {
		h.sendLater(p, []wire.Message{m}, false)
		return
	}
	p.send(m)
}
