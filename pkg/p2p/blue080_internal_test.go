package p2p

import (
	"encoding/binary"
	"log/slog"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-190 (D317): on connect a node queues a peer the whole chain of
// releases, paced at releasePace. A pool item passed on meanwhile goes at
// once unless a release of its own batch still waits; then it goes behind
// that release, so the batch still goes first (S6-18). Before, every item
// waited for the whole chain: 1,000 releases held each for 100 s.
func TestBlue080AnItemWaitsOnlyBehindItsOwnBatch(t *testing.T) {
	h := waitHost(Config{})
	h.log = slog.New(slog.DiscardHandler)
	p := &peer{h: h, id: "new", sendq: make(chan wire.Message, 256), done: make(chan struct{})}
	defer close(p.done)
	batch := func(i int) hash.Hash {
		var b hash.Hash
		b[0] = 0xba
		binary.LittleEndian.PutUint32(b[1:], uint32(i))
		return b
	}
	var rels []wire.Message
	for i := range 1000 {
		b := batch(i)
		rels = append(rels, wire.Message{Header: wire.Header{Type: wire.TypeRelease, Batch: &b}, Body: []byte{byte(i)}})
	}
	h.sendPaced(p, rels)
	item := func(tag byte) wire.Message {
		return wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: []byte{0x17, tag}}
	}
	known := func(b hash.Hash) func() (hash.Hash, bool) { return func() (hash.Hash, bool) { return b, true } }

	// An item of a batch not waiting goes within one pace tick, past the
	// chain.
	start := time.Now()
	h.sendItem(p, item(1), known(hash.Hash{0x01}))
	got := false
	for !got && time.Since(start) < time.Second {
		select {
		case m := <-p.sendq:
			got = m.Type == wire.TypeCreditEntry && m.Body[1] == 1
		case <-time.After(10 * time.Millisecond):
		}
	}
	if !got || time.Since(start) > time.Second/time.Duration(releasePace) {
		t.Fatalf("an item of a batch held long ago behind 1,000 releases: sent %v after %v, want within one pace tick", got, time.Since(start))
	}

	// One of a batch still waiting goes behind that batch's release; one
	// whose batch is not known goes behind everything, as before.
	h.sendItem(p, item(2), known(batch(500)))
	h.sendItem(p, item(3), func() (hash.Hash, bool) { return hash.Hash{}, false })
	p.laterMu.Lock()
	at, rel500, n := -1, -1, len(p.later)
	for i, lm := range p.later {
		if lm.m.Type == wire.TypeCreditEntry && lm.m.Body[1] == 2 {
			at = i
		}
		if lm.m.Batch != nil && *lm.m.Batch == batch(500) {
			rel500 = i
		}
	}
	last := p.later[n-1].m
	p.laterMu.Unlock()
	if at < 0 || rel500 < 0 || at < rel500 {
		t.Fatalf("an item of a batch still waiting is at %d, its release at %d: want it behind", at, rel500)
	}
	if last.Type != wire.TypeCreditEntry || last.Body[1] != 3 {
		t.Fatal("an item of a batch not known did not wait behind the queue")
	}

	// The count follows the queue: drained, a batch no longer holds its
	// items back; dropped, nothing is counted.
	p.dropLater()
	for len(p.sendq) > 0 {
		<-p.sendq
	}
	b, c := batch(7), batch(8)
	h.sendLater(p, []wire.Message{
		{Header: wire.Header{Type: wire.TypeRelease, Batch: &b}, Body: []byte{7}},
		{Header: wire.Header{Type: wire.TypeRelease, Batch: &c}, Body: []byte{8}},
	}, true)
	if !p.waitsBehind(known(c)) {
		t.Fatal("an item of a batch whose release waits went past it")
	}
	// b's release is sent first; c's waits a pace tick behind it.
	if m := <-p.sendq; m.Batch == nil || *m.Batch != b {
		t.Fatal("the first release sent is not b's")
	}
	if p.waitsBehind(known(b)) {
		t.Fatal("b's release was sent, and an item of b still waits behind c's")
	}
	deadline := time.Now().Add(2 * time.Second)
	for p.waitingLater() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	p.laterMu.Lock()
	left := len(p.laterBatches)
	p.laterMu.Unlock()
	if p.waitingLater() || left != 0 || p.waitsBehind(known(c)) {
		t.Fatalf("drained, the release still holds items back (%d batches counted)", left)
	}
	h.sendPaced(p, rels[:300])
	p.dropLater()
	p.laterMu.Lock()
	left = len(p.laterBatches)
	p.laterMu.Unlock()
	if left != 0 {
		t.Fatalf("dropped, %d batches still counted", left)
	}
}
