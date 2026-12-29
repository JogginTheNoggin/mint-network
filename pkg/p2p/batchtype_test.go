package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

var feats7 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.BatchVersion}, {Name: wire.FeatureScope5, Ver: 1}}

// readBatch reads from r until a message carrying the release of batch
// serial k, and returns its type and, for a batch push, its mark. With
// only84, any release sent as type 14 or 19 on the way fails the test.
func readBatch(t *testing.T, a *tnode, r *rawPeer, k uint64, only84 bool) (wire.Type, uint8) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no release of batch %d: %v\n%s", k, err, a.log)
		}
		body, mark := m.Body, uint8(0)
		switch {
		case m.Type == wire.TypeBatch:
			if mark, body, err = wire.DecodeBatch(m.Body); err != nil {
				t.Fatal(err)
			}
		case m.Type.IsRelease():
			if only84 {
				t.Fatalf("a release went as type %s to a version 7 peer", m.Type)
			}
		default:
			continue
		}
		rel, err := series.DecodeRelease(body)
		if err != nil {
			t.Fatal(err)
		}
		if rel.Batch.Serial == k {
			return m.Type, mark
		}
	}
}

// S6-02 (G14.2, D328): a batch travels as its own type, 84, between
// nodes that list credit-items 7, pushed or in answer, and is taken as a
// release; a version 7 peer is sent no release type at all, from the
// batches sent on connect on. A peer below version 7 is no longer kept
// at all: it is refused at the hello, below the credit-items floor
// (S9-23, D498; TestS923APeerBelowTheFloorIsRefusedAtTheHello), so no
// release goes as 14 or 19 to anyone.
func TestABatchTravelsAsItsOwnType(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	id, h := full.ID(), full.Hash()
	a := startNodeInfo(t, "a", nodepolicy.SeriesInfo{Params: p, Releases: x[:2]}, nodepolicy.Follow{Series: &id}, nil)
	sec := wire.SeriesSection(p.Issuer, id)
	q := dialRawWith(t, a, []wire.Section{sec}, feats7)
	n7 := dialRawWith(t, a, []wire.Section{sec}, feats7)
	verifiedN(t, a, 2, q, n7)
	rel := x[2]
	bid := rel.Batch.ID(h)
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeBatch, Section: sec, Batch: &bid}, Body: wire.EncodeBatch(wire.BatchPushed, rel.Encode())})
	eventuallyFor(t, 20*time.Second, "a to take the batch push", func() bool { return batches(a, id) == 3 })
	if ty, mark := readBatch(t, a, n7, rel.Batch.Serial, true); ty != wire.TypeBatch || mark != wire.BatchPushed {
		t.Fatalf("a version 7 peer got %s mark %d, want a batch push", ty, mark)
	}
	// Asked for by id, the batch comes back marked as an answer.
	ask := wire.CreditAsk{Kind: wire.AskReleases, Hashes: []hash.Hash{bid}}
	n7.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditAsk, Section: sec}, Body: ask.Encode()})
	if ty, mark := readBatch(t, a, n7, rel.Batch.Serial, true); ty != wire.TypeBatch || mark != wire.BatchAnswer {
		t.Fatalf("the answer came as %s mark %d, want a batch answer", ty, mark)
	}
	// A bad mark is malformed: the peer that sent it is dropped.
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeBatch, Section: sec}, Body: []byte{9, 1}})
	eventuallyFor(t, 10*time.Second, "a to drop the bad batch push", func() bool {
		return len(a.h.Peers()) == 1
	})
}
