package p2p_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// heardItem reports whether o is sent the credit item body within d.
func heardItem(o *rawPeer, body []byte, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for {
		m, _, err := o.readUntil(deadline)
		if err != nil {
			return false
		}
		if m.Type.IsCreditItem() && bytes.Equal(m.Body, body) {
			return true
		}
	}
}

// S6-24 (G15.9), done by test (D308): a credit entry of a batch the node
// lacks is kept, not forwarded; once the batch arrives it is taken from
// what was kept, without being sent again, and forwarded then. What is
// kept is bounded per peer (maxWaiting, ORANGE-073), and one pushed out
// is taken when sent again (C8, TestC15ItemsOfNextBatchAskAndChargeNothing).
func TestWaitingItemOfAnUnseenBatchIsNotForwarded(t *testing.T) {
	t.Parallel()
	const n = 3
	a, rels, sec, r, q, o := c20Setup(t, n)
	next := rels[:n-1] // the node holds batches 0 to n-2; batch n-1 is next
	ce := c20Ask(t, a, next, sec, r)
	if heardItem(o, ce, time.Second) {
		t.Fatalf("an item of a batch the node lacks was forwarded\n%s", a.log)
	}
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: next[n-2].Encode()})
	eventuallyFor(t, 20*time.Second, "a to take the batch", func() bool { return batches(a, sec.Series) == n })
	if !heardItem(o, ce, 10*time.Second) {
		t.Fatalf("the kept item was not forwarded once its batch arrived\n%s", a.log)
	}
}
