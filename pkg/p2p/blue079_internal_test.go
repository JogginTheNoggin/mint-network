package p2p

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-187 (D300): a peer fills its wait bytes under one unanswered ask
// with same-length orphan entries that differ only in their last bytes,
// then resends the last one kept. Whether it waits there already is a
// lookup: a resend costs about the same with the wait bytes full as with
// ten kept, where a scan of every body made it hundreds of times as much.
func TestBlue079AResendDoesNotScanWhatWaits(t *testing.T) {
	h := waitHost(Config{})
	p := &peer{h: h, id: "r", sendq: make(chan wire.Message, 16), done: make(chan struct{})}
	h.peers[p.id] = p
	x := hash.Hash{0xb0, 0x79}
	k := askKey{wire.AskCreditEntries, x}
	p.mu.Lock()
	p.asked = map[askKey]time.Time{k: time.Now()}
	p.askedN[k.kind]++
	p.mu.Unlock()
	res := node.PoolsAdded{Results: []seriesver.Result{{Pool: creditpool.Result{
		Missing: true, Want: []creditpool.Want{{Kind: creditpool.WantCreditEntry, Hash: x}},
	}}}}
	entry := func(i int) wire.Message {
		b := make([]byte, 128)
		binary.LittleEndian.PutUint64(b[120:], uint64(i)) // the nonce, last
		return wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: b}
	}
	keep := func(m wire.Message) { p.keepWaiting(m, res, hash.Hash{}, hash.Hash{}, wire.Section{}, time.Now()) }
	resends := func(m wire.Message) time.Duration {
		best := time.Hour
		for range 5 {
			start := time.Now()
			for range 1000 {
				keep(m)
			}
			best = min(best, time.Since(start))
		}
		return best
	}

	n := 0
	for ; n < 10; n++ {
		keep(entry(n))
	}
	few := resends(entry(n - 1))
	for {
		before, _ := p.waitState()
		keep(entry(n))
		if after, _ := p.waitState(); after == before {
			break
		}
		n++
	}
	if n < 5000 {
		t.Fatalf("only %d kept under the ask: the test does not fill the wait bytes", n)
	}
	full := resends(entry(n - 1))
	t.Logf("1,000 resends: %v with 10 kept, %v with %d kept", few, full, n)
	if full > 5*few+5*time.Millisecond {
		t.Fatalf("1,000 resends took %v with %d kept and %v with 10: a resend scans what waits", full, n, few)
	}
	if got, _ := p.waitState(); got != n {
		t.Fatalf("resends were kept again: %d wait, want %d", got, n)
	}

	// The set follows the waits: what is let go may wait again.
	p.mu.Lock()
	if len(p.waitSet[k]) != n {
		p.mu.Unlock()
		t.Fatalf("%d in the set for %d waiting", len(p.waitSet[k]), n)
	}
	p.mu.Unlock()
	if ws := p.takeWaiting(k.kind, x); len(ws) != n {
		t.Fatalf("took %d of %d", len(ws), n)
	}
	p.mu.Lock()
	left := len(p.waitSet)
	p.mu.Unlock()
	if left != 0 {
		t.Fatal("the set kept what was taken")
	}
	keep(entry(0))
	if got, _ := p.waitState(); got != 1 {
		t.Fatalf("an entry taken and sent again waits %d times, want once", got)
	}

	// An item of a chain answer pushed out (evictLocked) may wait again.
	rid := hash.Hash{0xb0, 0x7a}
	p.mu.Lock()
	p.asked[askKey{wire.AskCreditEntries, rid}] = time.Now()
	p.mu.Unlock()
	ans := entry(1 << 20)
	ans.RequestID = rid
	keep(ans)
	p.mu.Lock()
	evicted := p.evictLocked(hash.Hash{}, time.Now())
	in := p.waitsOnLocked(k, ans)
	p.mu.Unlock()
	if !evicted || in {
		t.Fatalf("a chain answer pushed out (evicted %v) is still in the set (%v)", evicted, in)
	}
	keep(ans)
	p.mu.Lock()
	in = p.waitsOnLocked(k, ans)
	p.mu.Unlock()
	if !in {
		t.Fatal("a chain answer pushed out and sent again does not wait")
	}
}
