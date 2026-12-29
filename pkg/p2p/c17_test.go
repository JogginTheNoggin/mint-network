package p2p_test

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C17 (D284): a peer has a batch-of ask open from this node and pushes an
// unrelated new rival release. The node takes it and announces it to its
// other peers. The release that answers the ask, marked as an answer, is
// taken and not announced.
func TestC17PushDuringAskIsAnnounced(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 5, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()

	// rival builds a batch of 2 pools, where the running chain has 1, on
	// batch base of the running chain.
	rival := func(base int) (*series.Series, series.Release) {
		t.Helper()
		ry, err := series.New(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, rel := range x[:base+1] {
			if _, err := ry.AddRelease(rel); err != nil {
				t.Fatal(err)
			}
		}
		b, err := ry.NextBatch(2, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(ry, b, "issuer")
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		return ry, r
	}
	ry, answer := rival(0) // the batch the node will ask for
	_, push := rival(1)    // an unrelated rival the peer just took
	h := ry.Hash()
	k := answer.Batch.StartPool
	pid := ry.PoolID(k)
	serial, _ := ry.PoolRange(k)
	claim := testutil.NewKeys(ry).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), ry, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}

	hd, ok := a.n.Engine().Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	sec := wire.SeriesSection(p.Issuer, id)
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 3}}
	r := dialRawWith(t, a, []wire.Section{sec}, feats)
	verified(t, a, r)
	other := dialRawWith(t, a, []wire.Section{sec}, feats)
	verified(t, a, other)
	verifiedN(t, a, 2, r, other)
	send := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	// announced reports whether other is sent rel within d.
	announced := func(rel series.Release, d time.Duration) bool {
		t.Helper()
		want := rel.Encode()
		deadline := time.Now().Add(d)
		for {
			m, _, err := other.readUntil(deadline)
			if err != nil {
				return false
			}
			if m.Type.IsRelease() && bytes.Equal(m.Body, want) {
				return true
			}
		}
	}

	// An item of the rival's pool: a holds no such pool, so it asks r for
	// the batch holding it.
	send(wire.TypeCreditEntry, ce.Encode())
	deadline := time.Now().Add(15 * time.Second)
	for asked := false; !asked; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no batch-of ask: %v\n%s", err, a.log)
		}
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		q, err := wire.DecodeCreditAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		asked = q.Kind == wire.AskBatchOf && slices.Contains(q.Hashes, pid)
	}

	// The ask is fresh. A pushed rival is taken and passed on.
	send(wire.TypeRelease, push.Encode())
	if !announced(push, 10*time.Second) {
		t.Fatalf("a rival pushed while an ask was fresh was not passed on\n%s", a.log)
	}
	if !hd.Has(push.Batch.ID(h)) {
		t.Fatal("the pushed rival was not taken")
	}

	// The answer, marked: taken, not passed on.
	send(wire.TypeAnswerRelease, answer.Encode())
	eventually(t, "a to take the answer", func() bool { return hd.Has(answer.Batch.ID(h)) })
	if announced(answer, 2*time.Second) {
		t.Fatalf("the answer to a's ask was passed on\n%s", a.log)
	}
}
