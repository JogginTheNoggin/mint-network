package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C12.1 (D330) and C12.1b (D331): a node holds version A of batch 1 and
// drops version B in a Prune. B then gains batch layers at a peer, which
// pushes B again. B is answered Dropped, so the node asks the peer for
// the versions of batch 1; the peer states B heavier. The node takes B
// again, asks the peer for its batch layers, and ends on B. Nothing in
// the test starts the ask: without the trigger the node never asks, and
// without the retake it stays on A.
func TestADroppedVersionStatedHeavierIsTakenAgain(t *testing.T) {
	a, r, sec, id, bid, b, nonces := droppedSetup(t)
	// The peer pushes B again, as it would on connect: B is answered
	// Dropped, which starts the versions ask (C12.1b, D331).
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	deadline := time.Now().Add(20 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the asks: %v\n%s", err, a.log)
		}
		switch m.Type {
		case wire.TypeBatchAsk:
			rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
		case wire.TypeLayersAsk:
			q, err := wire.DecodeLayersAsk(m.Body)
			if err != nil || q.Level != layer.LevelBatch || q.Target != bid {
				t.Fatalf("layers ask %+v %v", q, err)
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: nonces}.Encode()})
			eventuallyFor(t, 20*time.Second, "a to end on B", func() bool {
				_, tip, ok := selectedAt(a, id, 1)
				return ok && tip == bid
			})
			return
		}
	}
}

// selectedAt returns the batch version tn selects at batch k.
func selectedAt(tn *tnode, id hash.Hash, k uint64) (uint64, hash.Hash, bool) {
	hd, ok := tn.n.Engine().Versions(id)
	if !ok {
		return 0, hash.Hash{}, false
	}
	sel := hd.Selected()
	if sel == nil {
		return 0, hash.Hash{}, false
	}
	rel, ok := sel.ReleaseOf(k)
	if !ok {
		return 0, hash.Hash{}, false
	}
	return k, rel.Batch.ID(sel.Hash()), true
}

// droppedSetup gives a node a that holds A of batch 1 and dropped B in a
// Prune, a raw peer r at credit-items 8, and batch layers on B.
func droppedSetup(t *testing.T) (a *tnode, r *rawPeer, sec wire.Section, id, bid hash.Hash, b []byte, nonces []uint64) {
	t.Helper()
	return droppedSetupWith(t, nil)
}

// droppedSetupWith is droppedSetup with a's config edited by edit.
func droppedSetupWith(t *testing.T, edit func(*p2p.Config)) (a *tnode, r *rawPeer, sec wire.Section, id, bid hash.Hash, b []byte, nonces []uint64) {
	t.Helper()
	a, r, sec, id, ds := droppedSetupMany(t, edit)
	return a, r, sec, id, ds[0].bid, ds[0].b, ds[0].nonces
}

// dropped is a version of batch 1 a Prune dropped, with batch layers on
// it.
type dropped struct {
	bid    hash.Hash
	b      []byte
	nonces []uint64
}

// droppedSetupMany is droppedSetupWith with every version the Prune
// dropped, in the order dropped.
func droppedSetupMany(t *testing.T, edit func(*p2p.Config)) (a *tnode, r *rawPeer, sec wire.Section, id hash.Hash, ds []dropped) {
	t.Helper()
	const n = 7
	p := testutil.OpenChainParams()
	p.MaxPools = n + 1
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, n)
	a, s := chainNode(t, "a", p, x, edit)
	id = s.ID()
	h := s.Hash()
	sec = wire.SeriesSection(p.Issuer, id)
	r = dialRawWith(t, a, []wire.Section{sec}, feats8)
	verified(t, a, r)
	hd, _ := a.n.Engine().Versions(id)
	// Taken at the node, not pushed by r: a version r pushed would have
	// its batch layers asked of r (S9-26), spending the ask pace these
	// tests set.
	for _, v := range vs[1:] {
		if _, err := a.n.TakeRival(context.Background(), v); err != nil {
			t.Fatal(err)
		}
	}
	eventuallyFor(t, 20*time.Second, "a to hold every version", func() bool { return len(hd.VersionsOf(1)) == n })
	hd.Prune() // spares what was taken since the last Prune
	pr := hd.Prune()
	if len(pr.Dropped) == 0 {
		t.Fatal("the Prune dropped nothing")
	}
	aid := x[1].Batch.ID(h)
	if sel, _ := hd.Pools(aid); sel == nil {
		t.Fatal("a does not hold A")
	}
	run, _ := a.n.Engine().Series(id)
	min := max(run.MinLayerStrength(), 1)
	for _, bid := range pr.Dropped {
		d := dropped{bid: bid}
		for _, v := range vs {
			if v.Batch.ID(h) == bid {
				d.b = v.Encode()
			}
		}
		if d.b == nil || !hd.Dropped(bid) {
			t.Fatal("no dropped version to state heavier")
		}
		// The peer's layers on it, for its versions reply stating it
		// heavier.
		var next uint64
		for len(d.nonces) < 8 {
			l, ok := layer.GrindLeveled(h, layer.LevelBatch, bid, next, min, 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			d.nonces, next = append(d.nonces, l.Nonce), l.Nonce+1
		}
		ds = append(ds, d)
	}
	return a, r, sec, id, ds
}

// C12.1b (D331): pushes of a dropped version while a versions ask of its
// batch number is open start no second ask to the same peer.
func TestPushesOfADroppedVersionOpenOneVersionsAsk(t *testing.T) {
	t.Parallel()
	_, r, sec, _, _, b, _ := droppedSetup(t)
	for range 4 {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b})
	}
	asks := 0
	deadline := time.Now().Add(3 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			break
		}
		if m.Type == wire.TypeBatchAsk {
			asks++
		}
	}
	if asks != 1 {
		t.Fatalf("%d versions asks for 4 pushes of a dropped version, want 1", asks)
	}
}
