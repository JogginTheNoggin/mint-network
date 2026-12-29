package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
)

// ORANGE-054 finding 4 (D225): a transaction a node took while it had no
// peer is sent to a peer once one is verified.
func TestPendingSentToANewPeer(t *testing.T) {
	a, b := startNode(t, "a", nil), startNode(t, "b", nil)
	_, err := a.n.HandleTx(exKeys.Claim(5, P("bob", 100)), engine.Local)
	must(t, err)
	time.Sleep(100 * time.Millisecond)
	if b.n.Engine().CreditPendingTotal() != 0 {
		t.Fatal("b had the claim before it met a")
	}
	a.connect(b)
	eventually(t, "the claim to reach b", func() bool { return b.n.Engine().CreditPendingTotal() == 1 })
}
