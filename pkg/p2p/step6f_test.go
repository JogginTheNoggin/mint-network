package p2p_test

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D286 (FW 8, ORANGE-076 P3): a node behind on its running chain asks a
// peer for the batch holding a pool id. The release that answers, marked,
// is taken and not passed on. The next release, pushed by the same peer
// while the ask is still fresh, is passed on.
func TestRunningChainAnswerIsNotPassedOn(t *testing.T) {
	t.Parallel()
	const n = 4
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, n+2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x[:n], nil)
	id := s.ID()

	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	h := full.Hash()
	answer, push := x[n], x[n+1]
	k := answer.Batch.StartPool
	pid := full.PoolID(k)
	serial, _ := full.PoolRange(k)
	claim := testutil.NewKeys(full).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), full, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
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
	other := dialRawWith(t, a, []wire.Section{sec}, feats)
	verifiedN(t, a, 2, r, other)
	send := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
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

	// The answer, marked: taken on the running chain, not passed on.
	send(wire.TypeAnswerRelease, answer.Encode())
	eventually(t, "a to take the answer", func() bool { return hd.Has(answer.Batch.ID(h)) })
	if announced(answer, 2*time.Second) {
		t.Fatalf("a running-chain answer was passed on\n%s", a.log)
	}
	// A push of the next batch in the same window: passed on.
	send(wire.TypeRelease, push.Encode())
	if !announced(push, 10*time.Second) {
		t.Fatalf("a running-chain release pushed while an ask was fresh was not passed on\n%s", a.log)
	}
}
