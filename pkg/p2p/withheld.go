package p2p

import (
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Releases taken as answers and not announced: rivals (RED-179, D285)
// and releases of the running chain (RED-180, D287). A rival
// release taken as an answer to this node's ask is requested data, not
// passed on (G15.2, FW 8). The peer that sent it may mark any rival it
// pushes as an answer within its answer credit, and the node then holds
// that rival, so another peer's honest push of it later is Known and
// would be dropped: the rival would reach no one through this node. So
// the batch ids taken as answers are remembered for 4×askTTL, and a push
// of one by another peer, which is not requested data, announces it then.

// withheldMax bounds the rivals remembered; past it a new one is not
// remembered, and is passed on only as before.
const withheldMax = 4096

type withheldRival struct {
	from string // the peer it was taken from as an answer
	at   time.Time
}

type withheldSet struct {
	mu sync.Mutex
	m  map[hash.Hash]withheldRival
}

// add remembers batch bid, taken from peer from as an answer at now.
func (w *withheldSet) add(bid hash.Hash, from string, now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.m == nil {
		w.m = make(map[hash.Hash]withheldRival)
	}
	if _, ok := w.m[bid]; !ok && len(w.m) >= withheldMax {
		w.expireLocked(now)
		if len(w.m) >= withheldMax {
			return
		}
	}
	w.m[bid] = withheldRival{from, now}
}

// pushed reports, and forgets, whether batch bid was taken as an answer
// within 4×askTTL from a peer other than from: from's push of it is then
// the first this node may pass on.
func (w *withheldSet) pushed(bid hash.Hash, from string, now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	r, ok := w.m[bid]
	if !ok {
		return false
	}
	if now.Sub(r.at) >= 4*askTTL {
		delete(w.m, bid)
		return false
	}
	if r.from == from {
		return false
	}
	delete(w.m, bid)
	return true
}

// any reports whether a release is remembered.
func (w *withheldSet) any() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.m) > 0
}

// expire forgets the rivals remembered 4×askTTL ago or more.
func (w *withheldSet) expire(now time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.expireLocked(now)
}

func (w *withheldSet) expireLocked(now time.Time) {
	for b, r := range w.m {
		if now.Sub(r.at) >= 4*askTTL {
			delete(w.m, b)
		}
	}
}
