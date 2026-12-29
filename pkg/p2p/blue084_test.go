package p2p_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-194 (D332): a peer states a dropped version heavy and never sends
// the layers it implies (it answers the layers ask with none). The node takes the version again (C12.1), but
// passes it on to no other peer, and once its probation is over, with no
// weight here to keep it, a Prune drops it again.
func TestBlue084AStatedRetakeWithNoWeightIsDroppedAgainAndNotPassedOn(t *testing.T) {
	defer p2p.SetRetakeWait(time.Second)()
	a, r, sec, id, bid, b, _ := droppedSetup(t)
	o := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verifiedN(t, a, 2, r, o)
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	answered := false
	deadline := time.Now().Add(20 * time.Second)
	for !answered {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the versions ask: %v\n%s", err, a.log)
		}
		if m.Type == wire.TypeBatchAsk {
			rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
			answered = true
		}
	}
	eventuallyFor(t, 10*time.Second, "a to take B again", func() bool { return hd.Has(bid) })
	// The stater answers B's layers ask with none: an answered fetch that
	// brings no weight ends probation (C23 extends only a fetch still
	// queued or open).
	for asked := false; !asked; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the layers ask: %v\n%s", err, a.log)
		}
		if m.Type == wire.TypeLayersAsk {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{}.Encode()})
			asked = true
		}
	}
	// A second peer of the same sender pushes B, which would pass on a
	// rival taken as an answer (RED-179): not one on probation.
	s := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verifiedN(t, a, 3, o, s)
	s.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	// Probation ends with no weight here, and B is dropped.
	eventuallyFor(t, 20*time.Second, "a to drop B again", func() bool { return !hd.Has(bid) && hd.Dropped(bid) })
	for {
		m, _, err := o.readUntil(time.Now().Add(200 * time.Millisecond))
		if err != nil {
			break
		}
		if carries(m, b) {
			t.Fatal("a passed on a version taken again on a stated weight alone")
		}
	}
}

// RED-194 (D332), C12.1 kept: a dropped version stated heavier whose
// layers do come is taken again, stays past its probation, and is then
// passed on as the heaviest held of its batch.
func TestBlue084AStatedRetakeWhoseWeightComesStaysAndIsPassedOn(t *testing.T) {
	defer p2p.SetRetakeWait(time.Second)()
	a, r, sec, id, bid, b, nonces := droppedSetup(t)
	o := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verifiedN(t, a, 2, r, o)
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	deadline := time.Now().Add(20 * time.Second)
	for layered := false; !layered; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the asks: %v\n%s", err, a.log)
		}
		switch m.Type {
		case wire.TypeBatchAsk:
			rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
		case wire.TypeLayersAsk:
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: nonces}.Encode()})
			layered = true
		}
	}
	eventuallyFor(t, 20*time.Second, "a to end on B", func() bool {
		_, tip, ok := selectedAt(a, id, 1)
		return ok && tip == bid
	})
	got := false
	end := time.Now().Add(15 * time.Second)
	for !got {
		m, _, err := o.readUntil(end)
		if err != nil {
			t.Fatalf("B not passed on after its probation: %v\n%s", err, a.log)
		}
		got = carries(m, b)
	}
	if !hd.Has(bid) {
		t.Fatal("a dropped B after its weight came")
	}
}

// carries reports whether m sends release b, as a release or a batch
// push (S6-02).
func carries(m wire.Message, b []byte) bool {
	if m.Type == wire.TypeBatch {
		var err error
		if m, _, err = wire.FromBatch(m); err != nil {
			return false
		}
	}
	return (m.Type == wire.TypeRelease || m.Type == wire.TypeAnswerRelease) && bytes.Equal(m.Body, b)
}
