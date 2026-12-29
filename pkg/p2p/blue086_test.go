package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-196 (D336): a version held back is held back whoever states it, so
// a peer under a new node id cannot take it straight back; but the peer
// refused is asked for the versions again once the wait ends, and then
// its stated weight takes it, with no new push (C24: only delayed).
func TestBlue086AHeldBackVersionWaitsForEveryStaterAndIsAskedAgain(t *testing.T) {
	t.Parallel()
	a, r, sec, id, bid, b, _ := droppedSetup(t)
	hd, _ := a.n.Engine().Versions(id)
	p2p.HoldBack(a.h, bid, 3*time.Second)
	start := time.Now()
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	if _, n := statedReply(t, r, sec, b, 2*time.Second, func() bool { return false }); n == 0 {
		t.Fatalf("the push started no versions ask\n%s", a.log)
	}
	if hd.Has(bid) {
		t.Fatalf("a stated weight took back a held-back version\n%s", a.log)
	}
	ok, _ := statedReply(t, r, sec, b, 20*time.Second, func() bool { return hd.Has(bid) })
	if !ok {
		t.Fatalf("the refused peer was not asked again after the wait\n%s", a.log)
	}
	if time.Since(start) < 3*time.Second {
		t.Fatal("taken back before the wait ended")
	}
}

// RED-196 (D336): a stater that leaves before answering its layers ask,
// as one that reconnects under a new node id does, leaves the version
// held back once it is judged, so the next identity cannot take it
// straight back.
func TestBlue086AStaterThatLeftLeavesTheVersionHeldBack(t *testing.T) {
	defer p2p.SetRetakeWait(time.Second)()
	a, r, sec, id, bid, b, _ := droppedSetup(t)
	hd, _ := a.n.Engine().Versions(id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	if ok, _ := statedReply(t, r, sec, b, 20*time.Second, func() bool { return hd.Has(bid) }); !ok {
		t.Fatalf("a did not take B again\n%s", a.log)
	}
	r.c.Close()
	eventuallyFor(t, 20*time.Second, "a to drop B again", func() bool { return hd.Dropped(bid) })
	if !p2p.HeldBack(a.h, bid) {
		t.Fatalf("B dropped with no hold-back after its stater left\n%s", a.log)
	}
}

// C25 (Black R48 early read, D336): a liar L and an honest peer H, in
// different address ranges, both state a dropped version B heavier. L's
// reply comes first and takes B on probation; H's comes while B is on
// it. L never sends B's layers. Before B is judged, the node asks H for
// B's batch layers, H has them, and the node ends on B with no new push:
// a liar that answers first cannot keep a heavier version out.
func TestBlue086ALiarFirstCannotKeepAHeavierVersionOut(t *testing.T) {
	defer p2p.SetRetakeWait(time.Second)()
	a, l, sec, id, bid, b, nonces := droppedSetup(t)
	hd, _ := a.n.Engine().Versions(id)
	hp := dialRawWith(t, a, []wire.Section{sec}, feats8) // its own loopback range
	verifiedN(t, a, 2, l, hp)
	push := wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b}
	askOf := func(r *rawPeer) wire.Message {
		t.Helper()
		end := time.Now().Add(20 * time.Second)
		for {
			m, _, err := r.readUntil(end)
			if err != nil {
				t.Fatalf("waiting for a versions ask: %v\n%s", err, a.log)
			}
			if m.Type == wire.TypeBatchAsk {
				return m
			}
		}
	}
	reply := func(r *rawPeer, m wire.Message) {
		rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff, 0xff}}}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
	}
	l.write(push)
	hp.write(push)
	lq, hq := askOf(l), askOf(hp)
	reply(l, lq) // the liar first
	eventuallyFor(t, 10*time.Second, "a to take B on the liar's word", func() bool { return hd.Has(bid) })
	reply(hp, hq)
	// L stays silent; H answers B's layers ask when it comes.
	end := time.Now().Add(20 * time.Second)
	for {
		if _, tip, ok := selectedAt(a, id, 1); ok && tip == bid {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("a did not end on B: the honest peer's layers were never asked\n%s", a.log)
		}
		m, _, err := hp.readUntil(time.Now().Add(50 * time.Millisecond))
		if err == nil && m.Type == wire.TypeLayersAsk {
			hp.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: nonces}.Encode()})
		}
		l.readUntil(time.Now().Add(time.Millisecond)) // drained, never answered
	}
}

// C25.1 (Black R48 review, D336): four liars in four ranges state B
// heavier while it is on probation under L, filling the other staters
// noted, and H states it after them, so H is neither noted nor asked for
// B's layers. L answers B's layers ask with none, and B is dropped again.
// H is asked for B's versions again once the probation is judged, its
// reply takes B back, H sends the layers, and the node ends on B with no
// new push.
func TestBlue086AnHonestStaterNotNotedIsAskedAgainAfterTheDrop(t *testing.T) {
	defer p2p.SetRetakeWait(time.Second)()
	a, l, sec, id, bid, b, nonces := droppedSetup(t)
	hd, _ := a.n.Engine().Versions(id)
	var liars []*rawPeer
	for range 4 {
		liars = append(liars, dialRawWith(t, a, []wire.Section{sec}, feats8))
	}
	hp := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verifiedN(t, a, 6, append([]*rawPeer{l, hp}, liars...)...)
	push := wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b}
	askOf := func(r *rawPeer) wire.Message {
		t.Helper()
		end := time.Now().Add(20 * time.Second)
		for {
			m, _, err := r.readUntil(end)
			if err != nil {
				t.Fatalf("waiting for a versions ask: %v\n%s", err, a.log)
			}
			if m.Type == wire.TypeBatchAsk {
				return m
			}
		}
	}
	reply := func(r *rawPeer, m wire.Message) {
		rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff, 0xff}}}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
	}
	l.write(push)
	lq := askOf(l)
	asks := make([]wire.Message, len(liars))
	for i, lr := range liars {
		lr.write(push)
		asks[i] = askOf(lr)
	}
	hp.write(push)
	hq := askOf(hp)
	reply(l, lq)
	eventuallyFor(t, 10*time.Second, "a to take B on L's word", func() bool { return hd.Has(bid) })
	for i, lr := range liars {
		reply(lr, asks[i])
	}
	reply(hp, hq)
	// L answers B's layers ask with none, so B is judged and dropped; the
	// liars say nothing more. H answers every versions and layers ask.
	end := time.Now().Add(30 * time.Second)
	reasked := 0 // H's versions asks after its first reply
	for {
		if _, tip, ok := selectedAt(a, id, 1); ok && tip == bid {
			if reasked == 0 {
				t.Fatalf("a ended on B without asking H again: the test did not reach the drop\n%s", a.log)
			}
			return
		}
		if time.Now().After(end) {
			t.Fatalf("a did not end on B: the honest peer was asked again %d times\n%s", reasked, a.log)
		}
		if m, _, err := l.readUntil(time.Now().Add(20 * time.Millisecond)); err == nil && m.Type == wire.TypeLayersAsk {
			l.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{}.Encode()})
		}
		m, _, err := hp.readUntil(time.Now().Add(20 * time.Millisecond))
		switch {
		case err != nil:
		case m.Type == wire.TypeBatchAsk:
			reasked++
			reply(hp, m)
		case m.Type == wire.TypeLayersAsk:
			hp.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: nonces}.Encode()})
		}
		for _, lr := range liars {
			lr.readUntil(time.Now().Add(time.Millisecond)) // drained, never answered
		}
	}
}
