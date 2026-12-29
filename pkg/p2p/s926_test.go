package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S9-26 (D487, D488): a rival batch version made heavier only by batch
// layers wins on every node, not only on the one the layers were added
// at.

// rivalSetup gives the explicit series p with a chain of two batches and
// a rival B of batch 1: x is the chain (A is x[1]), aid and bid the ids
// of A and B.
func rivalSetup(t *testing.T) (p series.Params, x []series.Release, b series.Release, aid, bid hash.Hash) {
	t.Helper()
	p = testutil.OpenChainParams()
	p.MaxPools = 3
	x = testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, 2)
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	h := s.Hash()
	return p, x, vs[1], x[1].Batch.ID(h), vs[1].Batch.ID(h)
}

// grindBatch returns n batch layers on version target, at the series'
// least strength, from nonce from on.
func grindBatch(t *testing.T, tn *tnode, id, target hash.Hash, from uint64, n int) []layer.Leveled {
	t.Helper()
	run, _ := tn.n.Engine().Series(id)
	min := max(run.MinLayerStrength(), 1)
	var out []layer.Leveled
	for next := from; len(out) < n; {
		l, ok := layer.GrindLeveled(run.Hash(), layer.LevelBatch, target, next, min, 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		out, next = append(out, l), l.Nonce+1
	}
	return out
}

func nonces(ls []layer.Leveled) []uint64 {
	out := make([]uint64, len(ls))
	for i, l := range ls {
		out[i] = l.Nonce
	}
	return out
}

// A rival taken from a peer has its batch layers asked of that peer, and
// so do the other versions of its batch number. Before S9-26 only a
// version taken again after a Prune had them asked, so a node that took
// B at weight 0 kept A however heavy B was at the peer.
func TestS926ARivalTakenHasItsBatchLayersAsked(t *testing.T) {
	t.Parallel()
	p, x, b, aid, bid := rivalSetup(t)
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verified(t, a, r)
	ns := nonces(grindBatch(t, a, id, bid, 0, 4))
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b.Encode()})
	asked := map[hash.Hash]bool{}
	deadline := time.Now().Add(20 * time.Second)
	for !asked[aid] || !asked[bid] {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the layers asks (asked %v): %v\n%s", asked, err, a.log)
		}
		if m.Type != wire.TypeLayersAsk {
			continue
		}
		q, err := wire.DecodeLayersAsk(m.Body)
		if err != nil || q.Level != layer.LevelBatch {
			t.Fatalf("layers ask %+v %v", q, err)
		}
		asked[q.Target] = true
		var rep wire.LayersReply
		if q.Target == bid {
			rep.Nonces = ns
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	}
	eventuallyFor(t, 20*time.Second, "a to end on B", func() bool {
		_, tip, ok := selectedAt(a, id, 1)
		return ok && tip == bid
	}, a)
}

// A peer's push of a version the node holds, when it holds two or more
// versions of that batch number, starts a versions ask; a held version
// the reply states heavier than its weight here has its batch layers
// asked, and the layers decide. This is how a node learns that a peer
// gained batch layers on a version both hold.
func TestS926AHeldVersionStatedHeavierHasItsLayersAsked(t *testing.T) {
	t.Parallel()
	p, x, b, aid, bid := rivalSetup(t)
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verified(t, a, r)
	hd, _ := a.n.Engine().Versions(id)
	// B is taken with no layers: the peer has none yet.
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b.Encode()})
	answered := 0
	deadline := time.Now().Add(20 * time.Second)
	for answered < 2 {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the first layers asks: %v\n%s", err, a.log)
		}
		if m.Type == wire.TypeLayersAsk {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{}.Encode()})
			answered++
		}
	}
	if !hd.Has(bid) {
		t.Fatal("a does not hold B")
	}
	if _, tip, _ := selectedAt(a, id, 1); tip != aid {
		t.Fatal("a left A with no layer on B")
	}
	// The peer gains layers on B and pushes B again.
	ns := nonces(grindBatch(t, a, id, bid, 0, 4))
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b.Encode()})
	deadline = time.Now().Add(20 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for the versions and layers asks: %v\n%s", err, a.log)
		}
		switch m.Type {
		case wire.TypeBatchAsk:
			q, err := wire.DecodeBatchAsk(m.Body)
			if err != nil || q.Kind != wire.BatchVersions || q.Serial != 1 {
				t.Fatalf("batch ask %+v %v", q, err)
			}
			rep := wire.BatchReply{Releases: [][]byte{x[1].Encode(), b.Encode()}, Weights: [][]byte{nil, {0x7f, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
		case wire.TypeLayersAsk:
			q, err := wire.DecodeLayersAsk(m.Body)
			if err != nil || q.Level != layer.LevelBatch || q.Target != bid {
				t.Fatalf("layers ask %+v %v: only B is stated heavier", q, err)
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: ns}.Encode()})
			eventuallyFor(t, 20*time.Second, "a to end on B", func() bool {
				_, tip, ok := selectedAt(a, id, 1)
				return ok && tip == bid
			}, a)
			return
		}
	}
}

// A batch layer added at one node (node.AddBatchLayer, what the RPC's
// add-batch-layer calls) reaches nodes it is not linked to: a—b—c, each
// holding A and B of batch 1 at weight 0. Layers on B at a make b and c
// select B; then heavier layers on A make every node go back to A; then
// more layers on B bring every node to B again, though b and c hold the
// first layers on B already and a lists those first (the pages go on past
// the layers held).
func TestS926BatchLayersAddedAtOneNodeReachEveryNode(t *testing.T) {
	t.Parallel()
	p, x, b, aid, bid := rivalSetup(t)
	a, s := chainNode(t, "a", p, x, nil)
	bn, _ := chainNode(t, "b", p, x, nil)
	c, _ := chainNode(t, "c", p, x, nil)
	id := s.ID()
	nodes := []*tnode{a, bn, c}
	for _, tn := range nodes {
		if _, err := tn.n.TakeRival(context.Background(), b); err != nil {
			t.Fatalf("%s: %v", tn.name, err)
		}
	}
	a.connect(bn)
	c.connect(bn)
	eventually(t, "b to link a and c", func() bool { return len(bn.h.Peers()) == 2 })
	on := func(what string, want hash.Hash) {
		t.Helper()
		eventuallyFor(t, 30*time.Second, what, func() bool {
			for _, tn := range nodes {
				if _, tip, ok := selectedAt(tn, id, 1); !ok || tip != want {
					return false
				}
			}
			return true
		}, nodes...)
	}
	// Layers on target at a, one at a time, until a selects it: a
	// layer's weight is its work, not one each.
	next := map[hash.Hash]uint64{}
	until := func(target hash.Hash) {
		t.Helper()
		for i := 0; ; i++ {
			if _, tip, ok := selectedAt(a, id, 1); ok && tip == target {
				return
			}
			if i == 64 {
				t.Fatal("a never selected the version layered")
			}
			l := grindBatch(t, a, id, target, next[target], 1)[0]
			next[target] = l.Nonce + 1
			res, err := a.n.AddBatchLayer(id, l)
			if err != nil || !res.Counted {
				t.Fatalf("layer not counted at a: %+v %v", res, err)
			}
		}
	}
	until(bid)
	on("every node to select B", bid)
	until(aid)
	on("every node to go back to A", aid)
	until(bid)
	on("every node to select B again", bid)
}
