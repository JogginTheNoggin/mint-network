package p2p

import (
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Unplaced pools (C43, D408). A pushed pool or credit entry that waits on
// entries before it (Missing) makes this node walk back with its sender,
// one ask noted per entry, held to maxAsked. A walk that meets that bound
// is not ended for good: the pool is noted here, with the newest entry
// that waited, and the regular check (creditCheck) weighs it with its
// peers each round as it weighs the pools it holds a tip of, held or not.
// A peer that states it heavier than this node's own computed weight
// (zero for a pool it holds nothing of) starts the regular check's chase,
// which pages the history from this node's leading pool entry, or from
// the pool root when it holds none (chaseAnchor), each page building on
// the one before, so nothing waits on asks and no bound of them stops it.
// So maxAsked stays a memory bound and only paces catch-up (C43): the
// walk goes on from the pool root until the history is placed.
//
// A pool leaves the set once the entry noted for it is held (placed), or
// once every peer the check weighs with has stated the pool no heavier
// than this node's own, or not held (shown lighter). A pool kept here
// costs only the regular check's paced weight asks.
//
// The set is bounded by maxUnplaced, a memory bound: a pool noted past it
// is weighed by the regular check's sweep of the followed pools (C44,
// D417), or noted again by the next entry of it pushed or the tips a
// peer sends on connect (S6-20), so the bound only paces. It is far
// above the pools of the default series (32×32), and holds about 15 MB at
// most.
const maxUnplaced = 1 << 16 // a test lowers it for one host (SetUnplacedMax, D592)

// unplacedBound is the bound above for this host: Config.unplacedMax when a
// test set it, maxUnplaced otherwise.
func (h *Host) unplacedBound() int {
	if h.cfg.unplacedMax > 0 {
		return h.cfg.unplacedMax
	}
	return maxUnplaced
}

// unplacedKey names one pool.
type unplacedKey struct{ series, pool hash.Hash }

// unplacedPool is one pool noted: the newest entry of it that waited,
// when, and the peers that stated it no heavier since.
type unplacedPool struct {
	tip     hash.Hash
	at      time.Time
	lighter map[string]bool
}

// unplacedPools is the set described above.
type unplacedPools struct {
	mu sync.Mutex
	m  map[unplacedKey]*unplacedPool
}

// noteUnplaced notes pool pid of series id: entry tip of it, pushed or
// sent in an answer, waits on entries before it (C43).
func (h *Host) noteUnplaced(id, pid, tip hash.Hash, now time.Time) {
	if pid == (hash.Hash{}) {
		return
	}
	k := unplacedKey{id, pid}
	u := &h.unplaced
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.m == nil {
		u.m = map[unplacedKey]*unplacedPool{}
	}
	if e, ok := u.m[k]; ok {
		if tip != (hash.Hash{}) {
			e.tip = tip
		}
		e.at = now
		e.lighter = nil // waiting again: asked of every peer again
		return
	}
	if len(u.m) >= h.unplacedBound() {
		h.unplacedFull.Add(1)
		return
	}
	u.m[k] = &unplacedPool{tip: tip, at: now}
	h.unplacedNoted.Add(1)
}

// unplacedList returns the pools noted, dropping first those whose noted
// entry is held now (placed).
func (h *Host) unplacedList() []unplacedKey {
	u := &h.unplaced
	u.mu.Lock()
	ks := make([]unplacedKey, 0, len(u.m))
	tips := make([]hash.Hash, 0, len(u.m))
	for k, e := range u.m {
		ks = append(ks, k)
		tips = append(tips, e.tip)
	}
	u.mu.Unlock()
	out := ks[:0]
	type found struct {
		k   unplacedKey
		tip hash.Hash
	}
	var placed []found
	for i, k := range ks {
		if tips[i] != (hash.Hash{}) {
			if hd, ok := h.n.Engine().PoolHome(k.series); ok { // either kind (C46, D445)
				if _, held := hd.PoolEntry(tips[i]); held {
					placed = append(placed, found{k, tips[i]})
					continue
				}
			}
		}
		out = append(out, k)
	}
	if len(placed) > 0 {
		u.mu.Lock()
		for _, f := range placed {
			// Only if the entry noted is still the one found held.
			if e, ok := u.m[f.k]; ok && e.tip == f.tip {
				delete(u.m, f.k)
				h.unplacedPlaced.Add(1)
			}
		}
		u.mu.Unlock()
	}
	return out
}

// unplacedWeighed notes peer p's weight reply for pool pid of series id:
// heavier than this node's own clears the peers noted lighter; no heavier,
// or not held, notes p lighter, and once every peer peers returns (the
// peers the check weighs with) is noted lighter the pool is dropped (shown
// lighter, C43).
func (h *Host) unplacedWeighed(p *peer, id, pid hash.Hash, heavier bool, peers func() []*peer) {
	k := unplacedKey{id, pid}
	u := &h.unplaced
	u.mu.Lock()
	defer u.mu.Unlock()
	e, ok := u.m[k]
	if !ok {
		return
	}
	if heavier {
		e.lighter = nil
		return
	}
	if e.lighter == nil {
		e.lighter = map[string]bool{}
	}
	e.lighter[p.id] = true
	for _, q := range peers() {
		if !e.lighter[q.id] {
			return
		}
	}
	delete(u.m, k)
	h.unplacedLighter.Add(1)
}

// unplacedLen is how many pools are noted.
func (h *Host) unplacedLen() int {
	h.unplaced.mu.Lock()
	defer h.unplaced.mu.Unlock()
	return len(h.unplaced.m)
}
