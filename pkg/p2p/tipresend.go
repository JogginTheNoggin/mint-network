package p2p

import (
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// The tip re-sent after a catch-up (D518; Black R80 D, D510's last
// one-check case). Data a node takes by asking is not passed on (FW 8).
// So a node that catches up on a pool by asking, and ends heavier than
// before (the layers a peer counted on the same history, beside its
// own), was found by its peers only at their next regular check. Now,
// when a layered search finishes, or a chase ends caught up, with the
// pool's computed weight above what it was when that started, the node
// pushes its selected tip of the pool to its peers, as a connect tip
// goes: a peer that holds it takes it as a repeat and weighs this node
// for the pool (D510), so it pulls what it lacks at once. Paced once per
// pool per raise: a pool's tip is re-sent only when its weight is above
// the one it was last re-sent at. It goes through the normal push path
// (PassCreditItem), under each peer's budget. A push only: nothing
// valid, weighed or selected changes.

// tipsTold is, per pool, the weight its tip was last re-sent at, up to
// maxTips pools (past that a raise is re-sent unmarked, no more often
// than its catch-ups end).
type tipsTold struct {
	mu sync.Mutex
	m  map[[2]hash.Hash]weight.Weight
}

// raised reports whether pool pid of series id at weight w is above the
// weight its tip was last re-sent at, and notes w if so, for at most max
// pools.
func (t *tipsTold) raised(id, pid hash.Hash, w weight.Weight, max int) bool {
	k := [2]hash.Hash{id, pid}
	t.mu.Lock()
	defer t.mu.Unlock()
	if last, ok := t.m[k]; ok && !w.Greater(last) {
		return false
	}
	if t.m == nil {
		t.m = map[[2]hash.Hash]weight.Weight{}
	}
	if _, ok := t.m[k]; ok || len(t.m) < max {
		t.m[k] = w
	}
	return true
}

// caughtUp follows the end of a catch-up on pool pid of series id that
// started with the pool at weight w0: when the pool now weighs more, and
// more than its tip was last re-sent at, the selected tip is pushed to
// every peer (D518).
func (h *Host) caughtUp(id, pid hash.Hash, w0 weight.Weight) {
	own := h.poolWeight(id, pid)
	if !own.Greater(w0) || !h.tipsTold.raised(id, pid, own, h.tipsBound()) {
		return
	}
	tip, ok := h.ownTip(id, pid)
	if !ok {
		return
	}
	hd, ok := h.n.Engine().PoolHome(id) // either kind (C46)
	if !ok {
		return
	}
	pe, ok := hd.PoolEntry(tip)
	if !ok {
		return
	}
	h.tipsResent.Add(1)
	h.log.Info("tip passed on again after a catch-up raised its weight", "series", id.Short(), "pool", pid.Short())
	h.PassCreditItem(wire.TypePoolEntry, id, pe.Encode(), "")
}
