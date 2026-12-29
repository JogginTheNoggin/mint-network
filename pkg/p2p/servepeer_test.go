package p2p_test

import (
	"slices"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// servePeer is a raw test peer that holds pool and credit entries and
// answers the node's credit asks for them as a node does (entryChains: a
// chain answer per hash asked, newest first, each message carrying the
// hash asked as its request id, at most askReleases messages), and that
// can resend what the node drops (CU-12, the Rainbow R27 test-kit row,
// D577). What it answers is set per ask kind (answerPool, answerCredit),
// so a test can make a peer that answers pool asks but not credit asks
// (C33.1's walk-only case). Every ask it reads is logged with its time.
type servePeer struct {
	r   *rawPeer
	sec wire.Section

	mu     sync.Mutex
	pools  map[hash.Hash][]byte // pool entry hash -> encoded
	prevs  map[hash.Hash]hash.Hash
	cIn    map[hash.Hash][]hash.Hash // pool entry -> its credit entries
	creds  map[hash.Hash][]byte      // credit entry hash -> encoded
	cPrev  map[hash.Hash]hash.Hash
	asks   []servedAsk
	answer func(kind uint8, x hash.Hash) bool
	// pageEnd, when set, ends a chain answer before each entry (pool or
	// credit) it reports, other than the one asked, as a page boundary
	// there would.
	pageEnd func(ph hash.Hash) bool
}

// servedAsk is one hash of a credit ask the peer read.
type servedAsk struct {
	kind     uint8
	x        hash.Hash
	at       time.Time
	answered bool
}

// servePageCap is a node's askReleases: the most messages one chain answer
// carries; the asker asks again from the oldest it got.
const servePageCap = 64

// newServePeer wraps r, holding nothing yet, answering every ask.
func newServePeer(r *rawPeer, sec wire.Section) *servePeer {
	return &servePeer{r: r, sec: sec,
		pools: map[hash.Hash][]byte{}, prevs: map[hash.Hash]hash.Hash{}, cIn: map[hash.Hash][]hash.Hash{},
		creds: map[hash.Hash][]byte{}, cPrev: map[hash.Hash]hash.Hash{},
		answer: func(uint8, hash.Hash) bool { return true }}
}

// holdPool adds pool entry pe; its credit entries are added by
// holdCredit.
func (s *servePeer) holdPool(h hash.Func, pe []byte) hash.Hash {
	e, err := poolentry.Decode(pe)
	if err != nil {
		s.r.t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ph := e.Hash(h)
	s.pools[ph], s.prevs[ph], s.cIn[ph] = pe, e.Previous, e.Credits
	return ph
}

// holdCredit adds credit entry ce, hash m, previous prev.
func (s *servePeer) holdCredit(m, prev hash.Hash, ce []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.creds[m], s.cPrev[m] = ce, prev
}

// setAnswer sets which asked hashes the peer answers.
func (s *servePeer) setAnswer(f func(kind uint8, x hash.Hash) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.answer = f
}

// setPageEnd sets where pool chain answers end (nil: at what the peer
// holds and the page cap only).
func (s *servePeer) setPageEnd(f func(ph hash.Hash) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pageEnd = f
}

// asked returns the asks read so far.
func (s *servePeer) asked() []servedAsk {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.asks)
}

// send writes m as rawPeer.write does, but from any goroutine: a write
// error (the node closed the link) ends nothing but the write.
func (s *servePeer) send(m wire.Message) {
	wire.WriteFrameFor(s.r.c, wire.AsBatch(m), s.r.scope5)
}

// push sends a pool entry and its credit entries the peer holds, credit
// entries first, as pushes.
func (s *servePeer) push(ph hash.Hash) {
	s.mu.Lock()
	var ms []wire.Message
	for _, m := range s.cIn[ph] {
		if b, ok := s.creds[m]; ok {
			ms = append(ms, wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: s.sec}, Body: b})
		}
	}
	if b, ok := s.pools[ph]; ok {
		ms = append(ms, wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: s.sec}, Body: b})
	}
	s.mu.Unlock()
	for _, m := range ms {
		s.send(m)
	}
}

// resend pushes each pool entry of phs, in that order, that held reports
// the node does not hold yet, every each, until all are held or stop
// closes: what the node dropped (a full queue, a budget, a bound) is
// sent again, as an honest peer passing it on again would. Oldest first
// lets each find the one before it held.
func (s *servePeer) resend(phs []hash.Hash, held func(hash.Hash) bool, each time.Duration, stop <-chan struct{}) {
	for {
		left := 0
		for _, ph := range phs {
			if !held(ph) {
				left++
				s.push(ph)
			}
		}
		if left == 0 {
			return
		}
		select {
		case <-stop:
			return
		case <-time.After(each):
		}
	}
}

// answerAsks reads from the node until stop closes, answering its credit asks
// for pool and credit entries as set, and the follow requests and pings
// as any raw peer does.
func (s *servePeer) answerAsks(stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		default:
		}
		m, _, err := s.r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil || m.Type != wire.TypeCreditAsk {
			continue
		}
		a, err := wire.DecodeCreditAsk(m.Body)
		if err != nil || (a.Kind != wire.AskPoolEntries && a.Kind != wire.AskCreditEntries) {
			continue
		}
		for _, x := range a.Hashes {
			s.mu.Lock()
			ok := s.answer(a.Kind, x)
			s.asks = append(s.asks, servedAsk{kind: a.Kind, x: x, at: time.Now(), answered: ok})
			var out []wire.Message
			if ok {
				out = s.chainAnswerLocked(a.Kind, x)
			}
			s.mu.Unlock()
			for _, o := range out {
				s.send(o)
			}
		}
	}
}

// chainAnswerLocked is the chain answer to ask x of kind, oldest first, as
// entryChains builds it. s.mu is held.
func (s *servePeer) chainAnswerLocked(kind uint8, ask hash.Hash) []wire.Message {
	var back []wire.Message // newest first
	put := func(t wire.Type, body []byte) bool {
		if len(back) >= servePageCap {
			return false
		}
		back = append(back, wire.Message{Header: wire.Header{Type: t, Section: s.sec, RequestID: ask}, Body: body})
		return true
	}
	seen := map[hash.Hash]bool{}
	for x := ask; x != (hash.Hash{}) && !seen[x]; {
		seen[x] = true
		if kind == wire.AskCreditEntries {
			b, ok := s.creds[x]
			if !ok || (s.pageEnd != nil && x != ask && s.pageEnd(x)) || !put(wire.TypeCreditEntry, b) {
				break
			}
			x = s.cPrev[x]
			continue
		}
		b, ok := s.pools[x]
		if !ok || (s.pageEnd != nil && x != ask && s.pageEnd(x)) || !put(wire.TypePoolEntry, b) {
			break
		}
		cs := s.cIn[x]
		for i := len(cs) - 1; i >= 0; i-- {
			if cb, ok := s.creds[cs[i]]; ok && !put(wire.TypeCreditEntry, cb) {
				break
			}
		}
		x = s.prevs[x]
	}
	slices.Reverse(back)
	return back
}
