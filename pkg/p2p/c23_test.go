package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C23 (D333): a version taken again on a stated weight whose batch layers
// ask still waits on the ask pace is not dropped when its probation is
// first looked at: its wait is extended while the ask is queued or open.
func TestC23ARetakeWhoseLayersAskWaitsOnThePaceIsNotDroppedAtTheFirstLook(t *testing.T) {
	defer p2p.SetRetakeWait(500 * time.Millisecond)()
	// One ask a window: the versions ask takes it, and B's layers ask
	// waits.
	a, r, sec, id, bid, b, _ := droppedSetupWith(t, func(c *p2p.Config) { c.AskPace = 1 })
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	deadline := time.Now().Add(20 * time.Second)
	for answered := false; !answered; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the versions ask: %v\n%s", err, a.log)
		}
		if m.Type == wire.TypeBatchAsk {
			rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
			answered = true
		}
	}
	eventuallyFor(t, 10*time.Second, "a to take B again", func() bool { return hd.Has(bid) })
	// Several probation looks pass while the layers ask waits.
	end := time.Now().Add(3 * time.Second)
	for time.Now().Before(end) {
		m, _, err := r.readUntil(end)
		if err != nil {
			break
		}
		if m.Type == wire.TypeLayersAsk {
			t.Fatal("the layers ask went out past the pace")
		}
	}
	if !hd.Has(bid) || hd.Dropped(bid) {
		t.Fatalf("B dropped while its layers ask waited on the pace\n%s", a.log)
	}
}
