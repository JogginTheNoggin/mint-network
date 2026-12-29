package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-148 (D231): a stranger that connects first and drops a stranded
// payment does not keep it off the network: an honest node verified after
// it is sent it too.
func TestBlue051StrandedSurvivesAFirstStranger(t *testing.T) {
	t.Parallel()
	a, b := startNode(t, "a", nil), startNode(t, "b", nil)
	_, err := a.n.HandleTx(exKeys.Claim(serialsIn(1)[0], P("bob", 100)), engine.Local)
	must(t, err)
	stranger := dialRawWith(t, a, []wire.Section{poolSection()}, nil)
	if n := txsPushed(stranger, 1500*time.Millisecond); n != 1 {
		t.Fatalf("the stranger was sent %d transactions", n)
	}
	stranger.c.Close() // and drops it
	a.connect(b)
	eventually(t, "the payment to reach b", func() bool { return b.n.Engine().CreditPendingTotal() == 1 })
}
