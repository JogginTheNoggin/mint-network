package p2p_test

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-30 and S6-23 (G15.5, G15.8, D304): a node behind on a growing series
// whose batches' fields follow is pushed a credit entry of a pool of the
// next batch. The item names a pool id the node has not seen, so it asks
// the sender for the batch holding it. The release that answers, marked,
// is taken but not passed on, and the credit entry that waited on it is
// taken in again without being sent again. A later release the same peer
// pushes is passed on.
func TestImpliedBatchIsAskedForAndItsAnswerNotPassedOn(t *testing.T) {
	t.Parallel()
	const n = 3
	info, s := growingInfo(t)
	id := s.ID()
	full := testutil.MustSeries(s.Params())
	var rels []series.Release
	for k := uint64(1); k <= n+2; k++ {
		r := testutil.Release(full, k)
		if _, err := full.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		rels = append(rels, r)
	}
	info.Releases = rels[:n-1] // batches 0 to n-1
	a := startNodeInfo(t, "a", info, nodepolicy.Follow{Series: &id}, nil)
	answer, push := rels[n-1], rels[n]
	h := full.Hash()
	k := answer.Batch.StartPool
	pid := full.PoolID(k)
	serial, _ := full.PoolRange(k)
	claim := testutil.NewKeys(full).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), full, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}

	sec := wire.SeriesSection(full.Params().Issuer, id)
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	r := dialRawWith(t, a, []wire.Section{sec}, feats)
	other := dialRawWith(t, a, []wire.Section{sec}, feats)
	verifiedN(t, a, 2, r, other)
	send := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	// passedOn reads other until it gets a message of type ty with body,
	// or d passes.
	passedOn := func(ty wire.Type, body []byte, d time.Duration) bool {
		t.Helper()
		deadline := time.Now().Add(d)
		for {
			m, _, err := other.readUntil(deadline)
			if err != nil {
				return false
			}
			if (m.Type == ty || ty == wire.TypeRelease && m.Type.IsRelease()) && bytes.Equal(m.Body, body) {
				return true
			}
		}
	}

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

	// The answer, marked: taken, not passed on; the credit entry that
	// waited on it is taken and passed on.
	send(wire.TypeAnswerRelease, answer.Encode())
	eventually(t, "a to take the answer", func() bool { return released(a, full) == n })
	if !passedOn(wire.TypeCreditEntry, ce.Encode(), 10*time.Second) {
		t.Fatalf("the credit entry that waited on the batch was not taken in again\n%s", a.log)
	}
	if passedOn(wire.TypeRelease, answer.Encode(), 2*time.Second) {
		t.Fatalf("a release sent in answer was passed on\n%s", a.log)
	}
	// A push of the next batch: passed on.
	send(wire.TypeRelease, push.Encode())
	if !passedOn(wire.TypeRelease, push.Encode(), 10*time.Second) {
		t.Fatalf("a release pushed after an answer was not passed on\n%s", a.log)
	}
}

// S6-30 (D304), the answering side: a node on a growing series whose
// batches' fields follow answers a batch-of ask about a pool it holds
// with its newest release, marked.
func TestImpliedBatchOfAskIsAnswered(t *testing.T) {
	const n = 3
	info, s := growingInfo(t)
	id := s.ID()
	full := testutil.MustSeries(s.Params())
	var rels []series.Release
	for k := uint64(1); k <= n; k++ {
		r := testutil.Release(full, k)
		if _, err := full.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		rels = append(rels, r)
	}
	info.Releases = rels
	a := startNodeInfo(t, "a", info, nodepolicy.Follow{Series: &id}, nil)
	sec := wire.SeriesSection(full.Params().Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}})
	verified(t, a, r)
	newest := rels[n-1]
	pid := full.PoolID(newest.Batch.StartPool)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditAsk, Section: sec}, Body: wire.CreditAsk{Kind: wire.AskBatchOf, Hashes: []hash.Hash{pid}}.Encode()})
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no answer: %v\n%s", err, a.log)
		}
		if m.Type == wire.TypeAnswerRelease && bytes.Equal(m.Body, newest.Encode()) {
			return
		}
	}
}
