package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

var feats8 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.BatchPoolsVersion}, {Name: wire.FeatureScope5, Ver: 1}}

// S6-11 (G14.5, D329): a batch-of answer to a peer at credit-items 8
// names each pool asked by its number, so the peer indexes it without
// paging the pool ids before it. A peer at 7, once sent the plain answer,
// is refused at the hello since S9-23 (D498), so every answer names the
// pool by number.
func TestABatchOfAnswerNamesThePoolByNumber(t *testing.T) {
	p := testutil.OpenChainParams()
	p.MaxPools = series.NoLimit
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 3000 })
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r8 := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verified(t, a, r8)
	if closed, _ := dialBelowFloor(t, a, feats7, 5*time.Second); !closed {
		t.Fatal("a peer at credit-items 7 was kept")
	}
	run, _ := a.n.Engine().Series(id)
	k := x[1].Batch.EndPool
	pid := run.PoolID(k)
	eventuallyFor(t, 20*time.Second, "a to index the last pool", func() bool {
		hd, ok := a.n.Engine().Versions(id)
		if !ok {
			return false
		}
		_, ok = hd.BatchOf(pid)
		return ok
	})
	ask := wire.CreditAsk{Kind: wire.AskBatchOf, Hashes: []hash.Hash{pid}}
	for _, tc := range []struct {
		r    *rawPeer
		mark uint8
	}{{r8, wire.BatchAnswerPools}} {
		tc.r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditAsk, Section: sec}, Body: ask.Encode()})
		deadline := time.Now().Add(15 * time.Second)
		for {
			m, _, err := tc.r.readUntil(deadline)
			if err != nil {
				t.Fatalf("no answer with mark %d: %v", tc.mark, err)
			}
			if m.Type != wire.TypeBatch {
				continue
			}
			mark, refs, rel, err := wire.DecodeBatchPools(m.Body)
			if err != nil || mark == wire.BatchPushed {
				continue
			}
			got, err := series.DecodeRelease(rel)
			if err != nil || got.Batch.Serial != x[1].Batch.Serial {
				continue
			}
			if mark != tc.mark {
				t.Fatalf("answer mark %d, want %d", mark, tc.mark)
			}
			if mark == wire.BatchAnswerPools && (len(refs) != 1 || refs[0].Pool != pid || refs[0].Number != k) {
				t.Fatalf("answer names %+v, want pool %d", refs, k)
			}
			break
		}
	}
}

// S6-11 (D329): a versions reply to a peer at credit-items 8 states each
// version's weight here. (A peer below, once sent the plain form, is not
// kept since S9-23, D498.)
func TestAVersionsReplyStatesWeights(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats8)
	verified(t, a, r)
	body := wire.BatchAsk{Kind: wire.BatchVersions, Serial: 1, Nonce: 7}.Encode()
	rid := wire.RequestID(wire.TypeBatchAsk, sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchAsk, Section: sec, RequestID: rid}, Body: body})
	deadline := time.Now().Add(15 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatal(err)
		}
		if m.Type != wire.TypeBatchReply || m.RequestID != rid {
			continue
		}
		rep, err := wire.DecodeBatchReplyFor(m.Body, true)
		if err != nil || len(rep.Releases) != 1 || len(rep.Weights) != 1 {
			t.Fatalf("reply %+v %v", rep, err)
		}
		w, err := weight.FromBytes(rep.Weights[0])
		hd, _ := a.n.Engine().Versions(id)
		want, _ := hd.Stated(x[1].Batch.ID(s.Hash()))
		if err != nil || w.Cmp(want) != 0 {
			t.Fatalf("stated %v, want %v (%v)", w, want, err)
		}
		return
	}
}
