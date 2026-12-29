package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// answerVersions answers r's asks until done holds or d passes: a
// versions ask with the releases of ds, each stated heavy, and a layers
// ask with the batch layers on its target when layered, else none. It
// returns how many versions asks it answered.
func answerVersions(t *testing.T, r *rawPeer, sec wire.Section, ds []dropped, layered bool, d time.Duration, done func() bool) int {
	t.Helper()
	end := time.Now().Add(d)
	n := 0
	for !done() && time.Now().Before(end) {
		m, _, err := r.readUntil(time.Now().Add(50 * time.Millisecond))
		if err != nil {
			continue
		}
		switch m.Type {
		case wire.TypeBatchAsk:
			n++
			var rep wire.BatchReply
			for _, x := range ds {
				rep.Releases = append(rep.Releases, x.b)
				rep.Weights = append(rep.Weights, []byte{0x7f, 0xff, 0xff})
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
		case wire.TypeLayersAsk:
			q, err := wire.DecodeLayersAsk(m.Body)
			if err != nil {
				t.Errorf("layers ask: %v", err)
				return n
			}
			var ns []uint64
			for _, x := range ds {
				if layered && x.bid == q.Target {
					ns = x.nonces
				}
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: ns}.Encode()})
		}
	}
	return n
}

// C24 (D335): a peer states two dropped versions heavier in one reply,
// past the retakes its stated weights may make in a window (1 here, 64
// by default). The second is not lost: once the window ends, the node
// asks the peer for those versions again, with no new push, and takes it.
func TestC24ARetakePastTheWindowIsAskedAgainLater(t *testing.T) {
	defer p2p.SetRetakeBounds(0, 1, 2*time.Second)()
	a, r, sec, id, ds := droppedSetupMany(t, nil)
	if len(ds) < 2 {
		t.Fatalf("the Prune dropped %d versions; the test needs 2", len(ds))
	}
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: ds[0].b})
	n := answerVersions(t, r, sec, ds[:2], true, 20*time.Second, func() bool { return hd.Has(ds[0].bid) && hd.Has(ds[1].bid) })
	if !hd.Has(ds[1].bid) {
		t.Fatalf("the second version, past the window, was not taken again (%d versions asks)\n%s", n, a.log)
	}
	if n < 2 {
		t.Fatalf("%d versions asks: the second version came with no ask again", n)
	}
}

// C24 (D335): with every probation slot held by another stater, an
// honest peer's heavier version is refused, not lost: the node asks that
// peer again later, with no new push, takes the version once a slot
// frees, and ends on it.
func TestC24AHeavierVersionRefusedForFullSlotsIsTakenOnceASlotFrees(t *testing.T) {
	defer p2p.SetRetakeWait(2 * time.Second)()
	defer p2p.SetRetakeBounds(1, 0, time.Second)()
	a, r, sec, id, ds := droppedSetupMany(t, nil)
	if len(ds) < 2 {
		t.Fatalf("the Prune dropped %d versions; the test needs 2", len(ds))
	}
	hd, _ := a.n.Engine().Versions(id)
	// The other stater takes the one slot with a version it brings no
	// weight for: its probation ends in a drop, which frees the slot.
	s := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verifiedN(t, a, 2, r, s)
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			answerVersions(t, s, sec, ds[:1], false, 200*time.Millisecond, func() bool { return false })
		}
	}()
	s.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: ds[0].b})
	eventuallyFor(t, 10*time.Second, "the other stater's version on probation", func() bool { return hd.Has(ds[0].bid) })

	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: ds[1].b})
	tip := func() hash.Hash { _, h, _ := selectedAt(a, id, 1); return h }
	n := answerVersions(t, r, sec, ds[1:2], true, 25*time.Second, func() bool { return tip() == ds[1].bid })
	if tip() != ds[1].bid {
		t.Fatalf("a did not end on the honest peer's heavier version (%d versions asks)\n%s", n, a.log)
	}
	if n < 2 {
		t.Fatalf("%d versions asks: the version was not refused for full slots first", n)
	}
}
