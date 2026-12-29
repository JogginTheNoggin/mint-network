package p2p

import (
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Batch layers reach every node (S9-26, D487, D488). A batch layer is
// never pushed as an item: a leveled item names a pool, and a batch layer
// sent as one is malformed (wire.DecodeLeveled). It goes only by a layers
// ask (types 82 and 83), so each node asks for the batch layers of a
// version when it may lack some:
//
//   - every version it takes, from the peer that sent it, and with the
//     first rival of a batch number the version held before it too
//     (takeRivalOne);
//   - every held version a peer's versions reply states heavier than its
//     own weight here (handleBatchReply);
//   - and, so that a peer that gained layers is asked at all, a node that
//     counts a batch layer, from the RPC or from a peer, pushes that
//     version's release again (type 14). A peer that holds two or more
//     versions of that batch number takes the push of a held version as
//     a reason to ask the pusher for that batch's versions, whose reply
//     states their weights (passHeld).
//
// No new message: types 14, 80, 81, 82 and 83 as they are. Selection
// reads no stated weight: a stated weight only starts an ask, and each
// layer the ask brings is checked in full and counted as any other, so
// nothing valid or selected changes and no heavier checked history is
// refused (C9, C46). An implied series has one version of each batch and
// no batch layers (node.AddBatchLayer refuses them), so it needs none of
// this.

// batchLayerPushDelay is how long after a batch layer is counted the
// node pushes its version's release, so a burst of layers on one version
// (an owner grinding, or a page of a layers reply) is told once.
var batchLayerPushDelay = time.Second

// layerPushes is the versions whose release is due to be pushed again.
type layerPushes struct {
	mu  sync.Mutex
	due map[hash.Hash]bool
}

// onBatchLayer is the node's batch layer observer: once the delay ends,
// the release of the version l is on goes to every peer that follows its
// series, the one it came from too (a node that holds it already asks
// nothing, its own weight being as much).
func (h *Host) onBatchLayer(id hash.Hash, l layer.Leveled) {
	h.layerPush.mu.Lock()
	if h.layerPush.due[l.Target] {
		h.layerPush.mu.Unlock()
		return
	}
	if h.layerPush.due == nil {
		h.layerPush.due = map[hash.Hash]bool{}
	}
	h.layerPush.due[l.Target] = true
	h.layerPush.mu.Unlock()
	time.AfterFunc(batchLayerPushDelay, func() {
		h.layerPush.mu.Lock()
		delete(h.layerPush.due, l.Target)
		h.layerPush.mu.Unlock()
		if h.hostContext().Err() != nil {
			return
		}
		hd, ok := h.n.Engine().Versions(id)
		if !ok {
			return
		}
		r, ok := hd.Release(l.Target)
		if !ok {
			return // dropped meanwhile
		}
		h.log.Info("batch layer counted: release passed on again", "series", id.Short(), "batch", r.Batch.Serial)
		h.Announce(r, "")
	})
}

// passHeld acts on p's push of r, a release of a version this node holds
// already: when it holds two or more versions of r's batch number, it
// asks p for that batch's versions, whose reply states their weights at
// p, so a version p holds heavier has its batch layers asked
// (handleBatchReply). With one version held there is nothing to select
// between: its layers are asked when a rival of it is taken. A release
// p sent in answer to a versions ask starts none (C12.1c), and the ask
// is one per batch number open at a time (askDropped).
func (h *Host) passHeld(p *peer, r series.Release, bid hash.Hash) {
	hd, ok := h.n.Engine().Versions(r.Batch.Series)
	if !ok || p.versionsAnswer(bid) || hd.CountAt(r.Batch.Serial) < 2 {
		return
	}
	h.askDropped(p, r.Batch.Series, r.Batch.Serial)
}

// wantVersionLayers asks p for the batch layers of version bid, just
// taken from p, of batch number k of series id. When bid is the first
// rival of k (two versions held now), the other version's layers are
// asked too: while it was held alone, pushes of it asked nothing
// (passHeld), so p may hold layers on it that this node lacks. With more
// held, their layers were asked as each was taken or pushed.
func (h *Host) wantVersionLayers(p *peer, id, bid hash.Hash, k uint64) {
	hd, ok := h.n.Engine().Versions(id)
	if !ok {
		return
	}
	h.wantBatchLayers(p, id, bid)
	if hd.CountAt(k) != 2 {
		return
	}
	s, ok := h.n.Engine().Series(id)
	if !ok {
		return
	}
	for _, r := range hd.VersionsOf(k) {
		if o := r.Batch.ID(s.Hash()); o != bid {
			h.wantBatchLayers(p, id, o)
		}
	}
}

// statedHeavier reports whether st, a weight p states for held version
// bid, is above this node's own from(batch k) of it.
func statedHeavier(hd *seriesver.Holder, bid hash.Hash, st []byte) bool {
	w, err := weight.FromBytes(st)
	if err != nil {
		return false
	}
	own, ok := hd.From(bid)
	return ok && w.Greater(own)
}
