package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C47 (D496, D497): the batch layer asks of S9-26 never end on one lost
// message.

// C47.1, C47.3: a holds A and B of batch 1 at weight 0, and the peer's
// push of B, which would start S9-26's asks, never came. The versions
// check asks the peer for batch 1's versions anyway; the reply states B
// heavier, B's layers are asked, and a ends on B. The check goes on
// after that: it is a pace, not an end.
func TestC47ALostPushIsFoundByTheVersionsCheck(t *testing.T) {
	t.Parallel()
	p, x, b, _, bid := rivalSetup(t)
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) { c.CheckEvery = 100 * time.Millisecond })
	id := s.ID()
	if _, err := a.n.TakeRival(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verified(t, a, r)
	ns := nonces(grindBatch(t, a, id, bid, 0, 4))
	asks, layered := 0, false
	deadline := time.Now().Add(20 * time.Second)
	for asks < 2 || !layered {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the versions check (%d asks, layers asked %v): %v\n%s", asks, layered, err, a.log)
		}
		switch m.Type {
		case wire.TypeBatchAsk:
			q, err := wire.DecodeBatchAsk(m.Body)
			if err != nil || q.Kind != wire.BatchVersions || q.Serial != 1 {
				t.Fatalf("batch ask %+v %v", q, err)
			}
			asks++
			rep := wire.BatchReply{Releases: [][]byte{x[1].Encode(), b.Encode()}, Weights: [][]byte{nil, {0x7f, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
		case wire.TypeLayersAsk:
			q, err := wire.DecodeLayersAsk(m.Body)
			if err != nil || q.Level != layer.LevelBatch || q.Target != bid {
				t.Fatalf("layers ask %+v %v: only B is stated heavier", q, err)
			}
			var rep wire.LayersReply
			if !layered {
				rep.Nonces = ns
			}
			layered = true
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		}
	}
	eventuallyFor(t, 20*time.Second, "a to end on B", func() bool {
		_, tip, ok := selectedAt(a, id, 1)
		return ok && tip == bid
	}, a)
}

// C47.2, C47.3: the peer pushes B, and the batch layers asks that push
// starts are lost (never answered). With no versions check running, the
// ask goes stale after askTTL and is asked again; the peer answers that
// one and a ends on B.
func TestC47ALostLayersReplyIsAskedAgain(t *testing.T) {
	t.Parallel()
	p, x, b, _, bid := rivalSetup(t)
	// No weight check, so no versions check; a short pace window, so the
	// ask asked again is not held by the pace the lost ones spent.
	// A layers ask goes stale after ttl, not askTTL's 30 s: a host setting
	// for tests only (CU-13, D592); the rule is the same.
	const ttl = 6 * time.Second
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		c.RequestPaceWindow = 5 * time.Second
		p2p.SetLayersAskTTL(c, ttl)
	})
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verified(t, a, r)
	ns := nonces(grindBatch(t, a, id, bid, 0, 4))
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b.Encode()})
	first := map[hash.Hash]time.Time{}
	deadline := time.Now().Add(60 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for B's layers asked again: %v\n%s", err, a.log)
		}
		if m.Type != wire.TypeLayersAsk {
			continue
		}
		q, err := wire.DecodeLayersAsk(m.Body)
		if err != nil || q.Level != layer.LevelBatch {
			t.Fatalf("layers ask %+v %v", q, err)
		}
		at, again := first[q.Target]
		if !again {
			first[q.Target] = time.Now() // lost: never answered
			continue
		}
		if time.Since(at) < ttl*5/6 {
			t.Fatalf("asked again after %v, before the first went stale", time.Since(at))
		}
		var rep wire.LayersReply
		if q.Target == bid {
			rep.Nonces = ns
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		if q.Target == bid {
			break
		}
	}
	eventuallyFor(t, 20*time.Second, "a to end on B", func() bool {
		_, tip, ok := selectedAt(a, id, 1)
		return ok && tip == bid
	}, a)
}
