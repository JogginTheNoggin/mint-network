package p2p_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C16.3 (D280): a peer holds a rival version forked more than 64 batches
// below what the node holds and pushes the items of its newest batch. The
// batch-of answer walks back 64 releases, whose oldest waits; the node
// asks for the batch before it by id, takes the whole version once that
// answer lands, takes the items sent again, and charges nothing.
func TestC16DeepRivalIsWalkedBack(t *testing.T) {
	const run, depth = 81, 70
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, run, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()

	// The rival: batch 0 of the running chain, then depth batches, the
	// first of 2 pools where the running chain's has 1.
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ry.AddRelease(x[0]); err != nil {
		t.Fatal(err)
	}
	var y []series.Release
	for i := 0; i < depth; i++ {
		pools := uint64(1)
		if i == 0 {
			pools = 2
		}
		b, err := ry.NextBatch(pools, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(ry, b, "issuer")
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		y = append(y, r)
	}
	h := ry.Hash()
	newest := y[depth-1]
	k := newest.Batch.StartPool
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
	ph := pe.Hash(h)

	hd, ok := a.n.Engine().Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}})
	verified(t, a, r)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	items := func() {
		push(wire.TypeCreditEntry, ce.Encode())
		push(wire.TypePoolEntry, pe.Encode())
	}
	// waitAsk reads until a credit ask of kind naming want.
	waitAsk := func(kind uint8, want hash.Hash) {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		for {
			m, _, err := r.readUntil(deadline)
			if err != nil {
				t.Fatalf("no ask of kind %d for %s: %v", kind, want.Short(), err)
			}
			if m.Type != wire.TypeCreditAsk {
				continue
			}
			q, err := wire.DecodeCreditAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			if q.Kind == kind && slices.Contains(q.Hashes, want) {
				return
			}
		}
	}
	items()
	waitAsk(wire.AskBatchOf, pid)
	// The answer an answering node gives: the 64 newest of the version.
	for _, rel := range y[depth-64:] {
		push(wire.TypeRelease, rel.Encode())
	}
	waitAsk(wire.AskReleases, y[depth-65].Batch.ID(h))
	for _, rel := range y[:depth-64] {
		push(wire.TypeRelease, rel.Encode())
	}
	eventuallyFor(t, 30*time.Second, "a to hold the whole rival version", func() bool { return hd.Has(newest.Batch.ID(h)) })
	held := func() bool {
		cp, ok := hd.Pools(newest.Batch.ID(h))
		if !ok {
			return false
		}
		kk, ok := cp.PoolIndex(pid)
		return ok && cp.HoldsPool(kk, ph)
	}
	eventuallyFor(t, 30*time.Second, "a to take the items sent again", func() bool {
		if !held() {
			items()
			time.Sleep(100 * time.Millisecond)
		}
		return held()
	})
	now := time.Now()
	for _, key := range a.h.Tracker().Keys() {
		if st := a.h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged: %.1f\n%s", key, st.FlagTotal, a.log)
		}
	}
	if strings.Contains(a.log.String(), "invalid item") {
		t.Fatalf("an offence was counted:\n%s", a.log)
	}
}
