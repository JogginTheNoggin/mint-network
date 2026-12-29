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

// RED-179 (D285): a peer with an ask open marks an unrelated rival it
// pushes as an answer. The node takes it and does not pass it on; when
// another peer then pushes the same release, the node passes it on. The
// true answer, pushed later by another peer, is passed on too. The peer
// that sent a rival as an answer sending it again passes on nothing.
func TestBlue071RivalTakenAsAnAnswerIsPassedOnWhenPushed(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 5, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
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
	ry, answer := rival(0) // the batch the node asks for
	_, marked := rival(1)  // an unrelated rival r marks as an answer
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
	honest := dialRawWith(t, a, []wire.Section{sec}, feats)
	verified(t, a, honest)
	verifiedN(t, a, 3, r, other, honest)
	send := func(c *rawPeer, ty wire.Type, body []byte) {
		c.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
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

	send(r, wire.TypeCreditEntry, ce.Encode())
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

	// r marks an unrelated rival as an answer: taken, not passed on.
	send(r, wire.TypeAnswerRelease, marked.Encode())
	eventually(t, "a to take the marked rival", func() bool { return hd.Has(marked.Batch.ID(h)) })
	if announced(marked, 2*time.Second) {
		t.Fatal("setup: the marked rival was passed on as a push")
	}
	// r sending it again as a push passes on nothing.
	send(r, wire.TypeRelease, marked.Encode())
	if announced(marked, 2*time.Second) {
		t.Fatalf("the peer that marked a rival as an answer had it passed on by pushing it again\n%s", a.log)
	}
	// Another peer pushes it: passed on.
	send(honest, wire.TypeRelease, marked.Encode())
	if !announced(marked, 10*time.Second) {
		t.Fatalf("a rival taken as an answer was not passed on when another peer pushed it\n%s", a.log)
	}

	// The true answer: taken, not passed on, until another peer pushes it.
	send(r, wire.TypeAnswerRelease, answer.Encode())
	eventually(t, "a to take the answer", func() bool { return hd.Has(answer.Batch.ID(h)) })
	if announced(answer, 2*time.Second) {
		t.Fatal("setup: the answer was passed on")
	}
	send(honest, wire.TypeRelease, answer.Encode())
	if !announced(answer, 10*time.Second) {
		t.Fatalf("the answer was not passed on when another peer pushed it\n%s", a.log)
	}
}
