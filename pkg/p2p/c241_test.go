package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C24.1 (D337): a versions reply in two pages. Page 1 states two dropped
// versions heavier; one retake a window, so it takes the first and
// refuses the second, which keeps the versions want for a re-ask after
// the window, and asks for page 2. Page 2 refuses nothing. The ask pace
// is full when the window ends. The re-ask is not lost: it waits on the
// pace and goes out once there is room, and the second version is taken
// with no new push.
func TestC241ARefusalOnAnEarlierPageIsStillAskedAgainOnceThePaceHasRoom(t *testing.T) {
	// Page 2 empty, or restating the version page 1 took (now on
	// probation, which sets a later re-ask of its own, C25.1): either
	// way the sooner re-ask stands.
	t.Run("empty page 2", func(t *testing.T) { refusalOnPage1(t, false) })
	t.Run("page 2 restates the taken version", func(t *testing.T) { refusalOnPage1(t, true) })
}

func refusalOnPage1(t *testing.T, restate bool) {
	defer p2p.SetRetakeBounds(0, 1, time.Second)()
	// Three asks per 5 s: the versions ask, its page 2 and the first
	// version's layers ask fill it.
	a, r, sec, id, ds := droppedSetupMany(t, func(c *p2p.Config) {
		c.AskPace = 3
		c.RequestPaceWindow = 5 * time.Second
	})
	if len(ds) < 2 {
		t.Fatalf("the Prune dropped %d versions; the test needs 2", len(ds))
	}
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: ds[0].b})
	heavy := []byte{0x7f, 0xff, 0xff}
	reply := func(m wire.Message, flags uint8, xs ...dropped) {
		var rep wire.BatchReply
		for _, x := range xs {
			rep.Releases = append(rep.Releases, x.b)
			rep.Weights = append(rep.Weights, heavy)
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: flags}, Body: rep.EncodeFor(true)})
	}
	asks := 0
	deadline := time.Now().Add(30 * time.Second)
	for !hd.Has(ds[1].bid) {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("the refused version not taken again (%d versions asks): %v\n%s", asks, err, a.log)
		}
		switch m.Type {
		case wire.TypeBatchAsk:
			asks++
			q, _ := wire.DecodeBatchAsk(m.Body)
			switch {
			case asks == 1:
				reply(m, wire.FlagLast|wire.FlagMore, ds[0], ds[1]) // page 1: one taken, one refused
			case q.From > 0:
				if restate {
					reply(m, wire.FlagLast, ds[0]) // page 2: held already, nothing refused
				} else {
					reply(m, wire.FlagLast) // page 2: nothing
				}
			default:
				reply(m, wire.FlagLast, ds[1]) // the re-ask
			}
		case wire.TypeLayersAsk:
			q, _ := wire.DecodeLayersAsk(m.Body)
			var ns []uint64
			for _, x := range ds {
				if x.bid == q.Target {
					ns = x.nonces
				}
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: ns}.Encode()})
		}
	}
	if asks < 3 {
		t.Fatalf("%d versions asks: no page 2 or no re-ask", asks)
	}
}
