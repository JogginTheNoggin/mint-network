package p2p_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C12.1c (D333): a node holds A of batch 1 and drops B in a Prune while
// connected to a peer that holds B. The peer then pushes the items of B′,
// a batch 2 built on B; the node's batch-of ask is answered with B′,
// whose walk asks for B; B comes back as the walk's marked answer and is
// answered Dropped. That starts a versions ask of batch 1, the peer
// states B heavier, B and then B′ are taken, B's layers come, and the
// node ends on B′. Without the trigger nothing follows the Dropped answer
// and it stays on A.
func TestC121cAWalkAnswerOfADroppedVersionStartsAVersionsAsk(t *testing.T) {
	a, r, sec, id, bid, b, nonces := droppedSetup(t)
	hd, _ := a.n.Engine().Versions(id)
	run, _ := a.n.Engine().Series(id)
	p := run.Params()
	x0, ok := hd.Selected().ReleaseOf(0)
	if !ok {
		t.Fatal("no batch 0")
	}
	rb, err := series.DecodeRelease(b)
	if err != nil {
		t.Fatal(err)
	}
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []series.Release{x0, rb} {
		if _, err := ry.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	nb, err := ry.NextBatch(1, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	b2 := testutil.SignBatch(ry, nb, "issuer")
	if _, err := ry.AddRelease(b2); err != nil {
		t.Fatal(err)
	}
	h := ry.Hash()
	b2id := b2.Batch.ID(h)
	k := b2.Batch.StartPool
	pid := ry.PoolID(k)
	serial, _ := ry.PoolRange(k)
	claim := testutil.NewKeys(ry).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), ry, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(ry, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), ry, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	// B′'s layers, so the chain through B is heavier however B′ is
	// weighed.
	min := max(run.MinLayerStrength(), 1)
	var layers2 []uint64
	var next uint64
	for len(layers2) < 8 {
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, b2id, next, min, 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		layers2, next = append(layers2, l.Nonce), l.Nonce+1
	}
	push(wire.TypeCreditEntry, ce.Encode())
	push(wire.TypePoolEntry, pe.Encode())
	deadline := time.Now().Add(30 * time.Second)
	versions := false
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting (versions ask sent: %v): %v\n%s", versions, err, a.log)
		}
		switch m.Type {
		case wire.TypeCreditAsk:
			q, err := wire.DecodeCreditAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case q.Kind == wire.AskBatchOf && slices.Contains(q.Hashes, pid):
				push(wire.TypeAnswerRelease, b2.Encode())
			case q.Kind == wire.AskReleases && slices.Contains(q.Hashes, bid):
				push(wire.TypeAnswerRelease, b)
			}
		case wire.TypeBatchAsk:
			q, err := wire.DecodeBatchAsk(m.Body)
			if err != nil || q.Kind != wire.BatchVersions || q.Serial != 1 {
				t.Fatalf("batch ask %+v %v", q, err)
			}
			versions = true
			rep := wire.BatchReply{Releases: [][]byte{b}, Weights: [][]byte{{0x7f, 0xff, 0xff}}}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.EncodeFor(true)})
		case wire.TypeLayersAsk:
			q, err := wire.DecodeLayersAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			var ns []uint64
			switch q.Target {
			case bid:
				ns = nonces
			case b2id:
				ns = layers2
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{Nonces: ns}.Encode()})
		}
		if _, tip, ok := selectedAt(a, id, 2); ok && tip == b2id {
			return
		}
	}
}
