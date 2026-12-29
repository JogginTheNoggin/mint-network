package p2p

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// The messages a peer is sent later (RED-181, D289). An answer or a run
// of releases that does not fit below half the peer's send queue waits in
// one queue per peer, bounded by laterBytes, drained by one goroutine at
// a time. Before, each such answer started its own goroutine holding the
// whole answer, so a peer that read slowly kept every answer it asked for
// in memory until it disconnected. What does not fit the bound is dropped:
// an entry is asked for again (C8), and releases are sent again on the
// next connect.

// laterBytes bounds the bytes waiting for one peer. An empty queue always
// takes the first message, however large.
const laterBytes = 4 << 20

// laterMsg is one message waiting; paced: sent at releasePace.
type laterMsg struct {
	m     wire.Message
	paced bool
}

// sendLater queues ms for p, in order, behind what already waits, as far
// as laterBytes allows, and starts p's sender if none runs. It reports how
// many were queued.
func (h *Host) sendLater(p *peer, ms []wire.Message, paced bool) int {
	p.laterMu.Lock()
	defer p.laterMu.Unlock()
	if p.closed() {
		return 0
	}
	n := 0
	for _, m := range ms {
		if len(p.later) > 0 && p.laterBytes+len(m.Body) > laterBytes {
			break
		}
		p.later = append(p.later, laterMsg{m, paced})
		p.laterBytes += len(m.Body)
		if bid, ok := laterBatch(m); ok {
			if p.laterBatches == nil {
				p.laterBatches = make(map[hash.Hash]int)
			}
			p.laterBatches[bid]++
		}
		n++
	}
	if n < len(ms) {
		h.log.Debug("answer cut short: the peer reads slowly", "peer", p.short(), "dropped", len(ms)-n)
	}
	if n > 0 && !p.laterBusy {
		p.laterBusy = true
		go h.drainLater(p, p.laterGen)
	}
	return n
}

// laterBatch returns the batch id of a release waiting in a peer's later
// queue: the id releaseMsg puts in its header, computed by this node.
func laterBatch(m wire.Message) (hash.Hash, bool) {
	if (m.Type != wire.TypeRelease && m.Type != wire.TypeAnswerRelease) || m.Batch == nil {
		return hash.Hash{}, false
	}
	return *m.Batch, true
}

// waitsBehind reports whether a pool item of batch bid sent to p must go
// behind what waits in p's later queue: while a release of its own batch
// waits there, so the batch goes first (S6-18, G15.3), or, its batch not
// known, while anything waits, as D316 had it. Any other item goes at
// once: a whole chain of releases sent on connect no longer holds back
// every item for its length at releasePace (RED-190, D317). bid is worked
// out only if anything waits.
func (p *peer) waitsBehind(bid func() (hash.Hash, bool)) bool {
	if !p.waitingLater() {
		return false
	}
	b, ok := bid()
	p.laterMu.Lock()
	defer p.laterMu.Unlock()
	if len(p.later) == 0 {
		return false
	}
	return !ok || p.laterBatches[b] > 0
}

// unlaterLocked takes a release that leaves p's later queue out of
// laterBatches, with p.laterMu held.
func (p *peer) unlaterLocked(m wire.Message) {
	bid, ok := laterBatch(m)
	if !ok || p.laterBatches == nil {
		return
	}
	if p.laterBatches[bid]--; p.laterBatches[bid] <= 0 {
		delete(p.laterBatches, bid)
	}
}

// waitingLater reports whether anything waits to be sent to p, so a new
// answer goes behind it rather than past it.
func (p *peer) waitingLater() bool {
	p.laterMu.Lock()
	defer p.laterMu.Unlock()
	return len(p.later) > 0
}

// drainLater sends what waits for p, in order, never filling more than
// half of its send queue, a paced message at most releasePace a second.
// It ends when nothing waits or the connection closes, or once what it
// drained was dropped (gen, D290): a sender started after that drains the
// queue alone, so no two senders pop it.
func (h *Host) drainLater(p *peer, gen uint64) {
	room := func() bool { return len(p.sendq) < max(cap(p.sendq)/2, 1) }
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	pace := time.Second / time.Duration(max(h.releasesPace(), 1))
	var last time.Time
	for {
		p.laterMu.Lock()
		if p.laterGen != gen {
			p.laterMu.Unlock()
			return
		}
		if len(p.later) == 0 {
			p.later, p.laterBusy, p.laterBatches = nil, false, nil
			p.laterMu.Unlock()
			return
		}
		lm := p.later[0]
		p.laterMu.Unlock()
		for !room() || (lm.paced && time.Since(last) < pace) {
			select {
			case <-p.done:
				p.dropLater()
				return
			case <-tick.C:
			}
		}
		// Sent and popped together, only while the queue is still the one
		// this sender drains (p.send never blocks).
		p.laterMu.Lock()
		if p.laterGen != gen || len(p.later) == 0 {
			p.laterMu.Unlock()
			return
		}
		p.send(lm.m)
		p.unlaterLocked(lm.m)
		p.later[0] = laterMsg{}
		p.later = p.later[1:]
		p.laterBytes -= len(lm.m.Body)
		p.laterMu.Unlock()
		if lm.paced {
			last = time.Now()
		}
	}
}

// dropLater forgets what waits for p, as its connection closes.
func (p *peer) dropLater() {
	p.laterMu.Lock()
	p.later, p.laterBytes, p.laterBusy, p.laterBatches = nil, 0, false, nil
	p.laterGen++ // a sender still running stops (D290)
	p.laterMu.Unlock()
}
