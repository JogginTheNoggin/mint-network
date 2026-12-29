package p2p

import (
	"log/slog"
	"runtime"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// slowPeer is a peer whose send queue nothing reads, filled to half.
func slowPeer(h *Host) *peer {
	p := &peer{h: h, id: "slow", sendq: make(chan wire.Message, 16), done: make(chan struct{})}
	for len(p.sendq) < cap(p.sendq)/2 {
		p.sendq <- wire.Message{}
	}
	return p
}

func (p *peer) laterState() (n, bytes int, busy bool) {
	p.laterMu.Lock()
	defer p.laterMu.Unlock()
	return len(p.later), p.laterBytes, p.laterBusy
}

// RED-181 (D289): 600 answers of 1 MiB to a peer that reads nothing hold
// at most laterBytes and one sender goroutine, not 600 goroutines and
// 600 MiB; what waits is sent in order once the peer reads, a later
// answer behind an earlier one, and dropped when the peer goes.
func TestBlue073AnswersToASlowReaderAreBounded(t *testing.T) {
	h := waitHost(Config{})
	h.log = slog.New(slog.DiscardHandler)
	p := slowPeer(h)
	body := make([]byte, 64<<10)
	answer := make([]wire.Message, 16) // 1 MiB
	for i := range answer {
		answer[i] = wire.Message{Body: body}
	}
	before := runtime.NumGoroutine()
	for i := 0; i < 600; i++ {
		h.sendRoomy(p, answer)
	}
	if n, b, busy := p.laterState(); b > laterBytes || n != laterBytes/len(body) || !busy {
		t.Fatalf("600 answers to a slow reader: %d messages, %d bytes waiting (busy %v), at most %d bytes", n, b, busy, laterBytes)
	}
	if g := runtime.NumGoroutine() - before; g > 1 {
		t.Fatalf("600 answers to a slow reader started %d goroutines", g)
	}

	// The peer reads: what waits goes, in order, behind it a paced run.
	p.dropLater()
	tag := func(i byte) wire.Message { return wire.Message{Body: []byte{i}} }
	h.sendRoomy(p, []wire.Message{tag(1), tag(2)})
	h.sendPaced(p, []wire.Message{tag(3)})
	for len(p.sendq) > 0 {
		<-p.sendq // the filler
	}
	var got []byte
	deadline := time.Now().Add(5 * time.Second)
	for len(got) < 3 && time.Now().Before(deadline) {
		select {
		case m := <-p.sendq:
			got = append(got, m.Body[0])
		case <-time.After(10 * time.Millisecond):
		}
	}
	if string(got) != "\x01\x02\x03" {
		t.Fatalf("sent in the order %v, want 1 2 3", got)
	}
	eventually := func(what string, f func() bool) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); !f(); {
			if time.Now().After(end) {
				t.Fatal(what)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	eventually("the sender did not end once nothing waited", func() bool { _, _, busy := p.laterState(); return !busy })

	// With room in the send queue but something still waiting, a new
	// answer or paced run waits behind it rather than passing it.
	p.laterMu.Lock()
	p.later, p.laterBytes, p.laterBusy = []laterMsg{{m: tag(4)}}, 1, true // a sender between sends
	p.laterMu.Unlock()
	h.sendRoomy(p, []wire.Message{tag(5)})
	h.sendPaced(p, []wire.Message{tag(6)})
	if n, _, _ := p.laterState(); len(p.sendq) != 0 || n != 3 {
		t.Fatalf("with one waiting, %d sent past it and %d waiting, want 0 and 3", len(p.sendq), n)
	}
	p.dropLater()

	// The peer goes: what waits is dropped and the sender ends.
	for len(p.sendq) < cap(p.sendq)/2 {
		p.sendq <- wire.Message{}
	}
	h.sendRoomy(p, answer)
	close(p.done)
	eventually("what waits for a peer gone was kept", func() bool { n, b, busy := p.laterState(); return n == 0 && b == 0 && !busy })
	if n := h.sendLater(p, answer, false); n != 0 {
		t.Fatalf("%d messages queued for a peer gone", n)
	}
}

// RED-181 (D289): an entry naming an open ask as its RequestID is taken
// as part of the chain answer only while each entry of the asked kind
// builds on the one before it; another, such as a repeat of whatever the
// peer likes, is a push. A pool ask's credit entries stay allowed, and
// every answer stays within askReleases.
func TestBlue073ChainAnswerFollowsTheChain(t *testing.T) {
	p := &peer{asked: map[askKey]time.Time{}}
	rid, pid := hash.Hash{1}, hash.Hash{2}
	p.asked[askKey{wire.AskCreditEntries, rid}] = time.Now()
	p.asked[askKey{wire.AskPoolEntries, pid}] = time.Now()
	h := func(b byte) func() hash.Hash { return func() hash.Hash { return hash.Hash{0xc0, b} } }
	if !p.chainAnswer(rid, wire.TypeCreditEntry, h(1), hash.Hash{0xaa}) {
		t.Fatal("the first entry of a chain answer was not taken")
	}
	if !p.chainAnswer(rid, wire.TypeCreditEntry, h(2), hash.Hash{0xc0, 1}) {
		t.Fatal("an entry building on the one before was not taken")
	}
	if p.chainAnswer(rid, wire.TypeCreditEntry, h(9), hash.Hash{0xbb}) {
		t.Fatal("an entry off the chain was taken as part of the answer")
	}
	if !p.chainAnswer(rid, wire.TypeCreditEntry, h(3), hash.Hash{0xc0, 2}) {
		t.Fatal("the chain went on after an entry off it, and was not taken")
	}
	if p.chainAnswer(rid, wire.TypePoolEntry, h(4), hash.Hash{}) {
		t.Fatal("a pool entry was taken in a credit ask's answer")
	}
	// A pool ask: pool entries chain; credit entries before them go.
	if !p.chainAnswer(pid, wire.TypeCreditEntry, h(5), hash.Hash{}) || !p.chainAnswer(pid, wire.TypePoolEntry, h(6), hash.Hash{0xdd}) {
		t.Fatal("a pool ask's answer was not taken")
	}
	if !p.chainAnswer(pid, wire.TypeCreditEntry, h(7), hash.Hash{}) || p.chainAnswer(pid, wire.TypePoolEntry, h(8), hash.Hash{0xee}) {
		t.Fatal("a pool ask's answer: credit entries go, a pool entry off the chain does not")
	}
	// The bound.
	prev := hash.Hash{0xc0, 3}
	n := 0
	for i := 0; i < 2*askReleases; i++ {
		x := hash.Hash{0xd0, byte(i)}
		if p.chainAnswer(rid, wire.TypeCreditEntry, func() hash.Hash { return x }, prev) {
			n++
			prev = x
		}
	}
	if n != askReleases-3 {
		t.Fatalf("%d more entries taken for one ask, after 3; at most %d in all", n, askReleases)
	}
	// Forgotten with its ask.
	p.mu.Lock()
	p.unask(askKey{wire.AskCreditEntries, rid})
	_, last := p.extraLast[rid]
	p.mu.Unlock()
	if last || p.extras[rid] != 0 {
		t.Fatal("an ask dropped kept its chain")
	}
}
