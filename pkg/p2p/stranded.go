package p2p

import (
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// maxStranded bounds the pending transactions remembered as stranded,
// across every pool. Past it, a newly stranded one is not remembered and
// waits to travel inside an entry like any other.
const maxStranded = 4096

// strandedFanout is how many peers (by tracker key, so one address is one
// peer however often it connects) a stranded transaction is sent to
// before it is forgotten (RED-148).
const strandedFanout = 3

// strandedSet remembers the pending transactions this node took while no
// peer was there to forward them to (RED-145). Only these are sent to a
// newly verified peer (resendPending): a transaction that was forwarded
// when it came in already reached the network, and pushing it again on
// every connection made peers that hold it count repeats and flag an
// honest node that reconnects, and gave a stranger who only says hello a
// batch of transactions each time. One is sent to each peer once, and
// forgotten once strandedFanout peers had it, or once a peer it was not
// sent to pushes it back (it spread), or once it is no longer pending:
// the first peer verified alone is not trusted to pass it on, since a
// stranger that connects first and drops it would keep it off the
// network (RED-148).
type strandedSet struct {
	mu    sync.Mutex
	pools map[engine.PoolKey]map[hash.Hash]*strandedTx
	n     int
}

// strandedTx is one stranded transaction: when it was taken and the
// peers it was sent to.
type strandedTx struct {
	at   time.Time
	sent []string
}

func (st *strandedTx) sentTo(key string) bool {
	for _, k := range st.sent {
		if k == key {
			return true
		}
	}
	return false
}

// add remembers tid in pool k, unless the set is full.
func (s *strandedSet) add(k engine.PoolKey, tid hash.Hash, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.n >= maxStranded {
		return
	}
	if s.pools == nil {
		s.pools = map[engine.PoolKey]map[hash.Hash]*strandedTx{}
	}
	m := s.pools[k]
	if m == nil {
		m = map[hash.Hash]*strandedTx{}
		s.pools[k] = m
	}
	if _, ok := m[tid]; !ok {
		m[tid] = &strandedTx{at: now}
		s.n++
	}
}

// take returns which of pending (transaction ids in pool k, in the pool's
// order) are stranded and not yet sent to the peer with tracker key key,
// up to limit, and notes them sent to it; one sent to strandedFanout
// peers is forgotten. Stranded ids no longer pending (built into an
// entry, or dropped) are forgotten too.
func (s *strandedSet) take(k engine.PoolKey, pending []hash.Hash, limit int, key string) []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.pools[k]
	if len(m) == 0 {
		return nil
	}
	var out []int
	still := make(map[hash.Hash]bool, len(m))
	for i, tid := range pending {
		st, ok := m[tid]
		if !ok {
			continue
		}
		still[tid] = true
		if len(out) >= limit || st.sentTo(key) {
			continue
		}
		out = append(out, i)
		st.sent = append(st.sent, key)
		if len(st.sent) >= strandedFanout {
			delete(m, tid)
			s.n--
		}
	}
	for tid := range m {
		if !still[tid] {
			delete(m, tid)
			s.n--
		}
	}
	if len(m) == 0 {
		delete(s.pools, k)
	}
	return out
}

// seen notes that the peer with tracker key key pushed tid of pool k to
// this node: when it was not sent that peer, the transaction reached the
// network some other way, and is forgotten (RED-148). One pushed back by
// a peer it was sent to proves nothing: a stranger could do that to have
// it forgotten.
func (s *strandedSet) seen(k engine.PoolKey, tid hash.Hash, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.pools[k]
	st, ok := m[tid]
	if !ok || st.sentTo(key) {
		return
	}
	delete(m, tid)
	s.n--
	if len(m) == 0 {
		delete(s.pools, k)
	}
}

// count returns how many transactions are remembered as stranded.
func (s *strandedSet) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.n
}
