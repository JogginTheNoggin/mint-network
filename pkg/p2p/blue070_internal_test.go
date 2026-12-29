package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-178 (D283): a peer's disconnect gives back its waiting bytes and
// forgets its asks, and a job still being handled for it after asks
// nothing and keeps nothing. So 20 disconnects, each with a 4 MiB orphan
// handled after it, leave the node's total where it was, and an honest
// peer still keeps a waiting item.
func TestBlue070JobsAfterADisconnectKeepNothing(t *testing.T) {
	const mib = 1 << 20
	h := waitHost(Config{})
	body := make([]byte, 4*mib)
	now := time.Now()
	for i := 0; i < 20; i++ {
		p := &peer{h: h, id: string(rune('a' + i)), sendq: make(chan wire.Message, 8), done: make(chan struct{})}
		p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}}
		h.peers[p.id] = p
		// Before the disconnect: an ask and an item waiting on it.
		orphanWait(p, hash.Hash{byte(i), 1}, mib, body, now)
		if _, b := p.waitState(); b != mib {
			t.Fatalf("peer %d: %d bytes kept before its disconnect", i, b)
		}
		// The disconnect path.
		delete(h.peers, p.id)
		p.mu.Lock()
		p.leaveLocked()
		asks := len(p.asked)
		p.mu.Unlock()
		if asks != 0 || h.waitTotal.Load() != 0 {
			t.Fatalf("peer %d: %d asks and %d bytes left after its disconnect", i, asks, h.waitTotal.Load())
		}
		// A job handled after it: asks nothing, keeps nothing.
		if spend := h.waitOn(p, wire.Section{}, wire.AskCreditEntries, []hash.Hash{{byte(i), 2}}, now); spend {
			t.Fatalf("peer %d: a job after the disconnect spends", i)
		}
		p.mu.Lock()
		asks = len(p.asked)
		p.mu.Unlock()
		if asks != 0 {
			t.Fatalf("peer %d: a job after the disconnect opened %d asks", i, asks)
		}
		orphanWait(p, hash.Hash{byte(i), 3}, 4*mib, body, now)
		if n, b := p.waitState(); n != 0 || b != 0 {
			t.Fatalf("peer %d: a job after the disconnect kept %d items, %d bytes", i, n, b)
		}
		h.expireAsks(now.Add(10 * askTTL))
	}
	if got := h.waitTotal.Load(); got != 0 {
		t.Fatalf("20 disconnects left %d bytes counted", got)
	}
	honest := &peer{h: h, id: "honest"}
	h.peers[honest.id] = honest
	orphanWait(honest, hash.Hash{0xff}, 1000, body, now)
	if n, b := honest.waitState(); n != 1 || b != 1000 {
		t.Fatalf("an honest peer keeps %d items, %d bytes", n, b)
	}
}
