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

// RED-180 (D287): a peer with an ask open marks running-chain releases
// as answers, the asked one and one nobody asked for. Each is taken and
// not passed on until another peer pushes it, when it is; the marking
// peer pushing it again passes on nothing. A marked release still held
// waiting for the batch before it is passed on once another peer pushes
// the same release meanwhile.
func TestBlue072RunningChainAnswerIsPassedOnWhenPushed(t *testing.T) {
	t.Parallel()
	const n = 4
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, n+3, func(uint64) uint64 { return 1 })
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
	answer, marked, waits := x[n], x[n+1], x[n+2]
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
	honest := dialRawWith(t, a, []wire.Section{sec}, feats)
	verifiedN(t, a, 3, r, other, honest)
	sendBy := func(c *rawPeer, ty wire.Type, body []byte) {
		c.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	send := func(ty wire.Type, body []byte) { sendBy(r, ty, body) }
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
		t.Fatal("setup: the answer was passed on")
	}

	// r marks the batch after next, which waits for the next batch; the
	// honest peer pushes the same release while it waits.
	send(wire.TypeAnswerRelease, waits.Encode())
	time.Sleep(200 * time.Millisecond)
	sendBy(honest, wire.TypeRelease, waits.Encode())
	time.Sleep(200 * time.Millisecond)
	// r marks the next batch, which nobody asked for: taken, not passed
	// on; r sending it again passes on nothing.
	send(wire.TypeAnswerRelease, marked.Encode())
	eventually(t, "a to take the marked release", func() bool { return hd.Has(marked.Batch.ID(h)) })
	// The waiting batch is taken after it, as the honest peer's push:
	// passed on.
	if !announced(waits, 10*time.Second) {
		t.Fatalf("a release marked as an answer and pushed by another peer while it waited was not passed on\n%s", a.log)
	}
	send(wire.TypeRelease, marked.Encode())
	if announced(marked, 2*time.Second) {
		t.Fatalf("the peer that marked a release had it passed on by pushing it again\n%s", a.log)
	}
	// Another peer pushes it: passed on. So is the answer.
	sendBy(honest, wire.TypeRelease, marked.Encode())
	if !announced(marked, 10*time.Second) {
		t.Fatalf("a running-chain release taken as an answer was not passed on when another peer pushed it\n%s", a.log)
	}
	sendBy(honest, wire.TypeRelease, answer.Encode())
	if !announced(answer, 10*time.Second) {
		t.Fatalf("the answer was not passed on when another peer pushed it\n%s", a.log)
	}
}
