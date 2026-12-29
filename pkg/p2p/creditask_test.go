package p2p_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C15.4 (step 6b, D278): a peer streams the items of batch n+1, which the
// node does not hold yet, past its budgets. The node asks it for the
// batch holding their pool, takes the release it sends in answer, takes
// the items sent again, and charges the peer nothing.
func TestC15ItemsOfNextBatchAskAndChargeNothing(t *testing.T) {
	const budget = 10
	small := func(c *p2p.Config) {
		cfg := tracking.DefaultConfig()
		cfg.Budgets[tracking.KindLayer] = budget
		cfg.Budgets[tracking.KindEntry] = 2 * budget
		c.Tracker, _ = tracking.New(cfg, "")
	}
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x[:1], small)
	id := s.ID()
	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range x {
		if _, err := full.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	h := full.Hash()
	sec := wire.SeriesSection(p.Issuer, id)

	// The items of batch 1's one pool: a credit entry, the pool entry on
	// it, and 4 × budget layers on the pool entry.
	k := x[1].Batch.StartPool
	pid := full.PoolID(k)
	serial, _ := full.PoolRange(k)
	claim := testutil.NewKeys(full).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), full, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(full, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), full, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	ph := pe.Hash(h)
	var ls []layer.Leveled
	var w weight.Weight = weight.FromUint64(0)
	for next := uint64(0); len(ls) < 4*budget; {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, ph, next, full.MinLayerStrength(), 1<<30)
		if !ok {
			t.Fatal("no layer")
		}
		next = l.Nonce + 1
		ls = append(ls, l)
		w = w.Add(l.Weight(h))
	}

	hd, ok := a.n.Engine().Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}})
	verified(t, a, r)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	items := func() {
		push(wire.TypeCreditEntry, ce.Encode())
		push(wire.TypePoolEntry, pe.Encode())
	}
	layers := func() {
		for _, l := range ls {
			push(wire.TypeLeveled, wire.EncodeLeveled(pid, l))
		}
	}
	items()
	layers()

	// The node asks for the batch holding the pool.
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no batch-of ask: %v", err)
		}
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		q, err := wire.DecodeCreditAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		if q.Kind == wire.AskBatchOf && slices.Contains(q.Hashes, pid) {
			break
		}
	}
	push(wire.TypeRelease, x[1].Encode())
	eventuallyFor(t, 20*time.Second, "a to take batch 1", func() bool { return batches(a, id) == 2 })

	held := func() bool {
		cp, ok := hd.Pools(x[1].Batch.ID(h))
		if !ok {
			return false
		}
		kk, ok := cp.PoolIndex(pid)
		return ok && cp.HoldsPool(kk, ph)
	}
	eventuallyFor(t, 20*time.Second, "a to take the items sent again", func() bool {
		if !held() {
			items()
			time.Sleep(100 * time.Millisecond)
		}
		return held()
	})
	layers()
	eventuallyFor(t, 20*time.Second, "a to count the layers sent again", func() bool {
		cp, _ := hd.Pools(x[1].Batch.ID(h))
		return cp.Tally().Layers(layer.LevelPoolEntry, ph).Cmp(w) >= 0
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

// A node answers a credit ask with what it holds: the release of the
// batch holding a pool id, and credit and pool entries by hash.
func TestCreditAskIsAnswered(t *testing.T) {
	in := newItemNet(t, 1, nil)
	a := in.nodes[0]
	r := dialRawWith(t, a, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}})
	verified(t, a, r)
	ask := func(kind uint8, hs ...hash.Hash) {
		q := wire.CreditAsk{Kind: kind, Hashes: hs}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditAsk, Section: in.sec}, Body: q.Encode()})
	}
	want := func(ty wire.Type, ok func(wire.Message) bool) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			m, _, err := r.readUntil(deadline)
			if err != nil {
				t.Fatalf("no %v in answer: %v", ty, err)
			}
			if m.Type == ty && ok(m) {
				return
			}
		}
	}
	// The answer is marked as one (type 19 read back from 84): the
	// connect's plain release of the same batch is read by verified
	// now that it waits for r itself (CU-01), so it is no longer
	// mistaken for the answer.
	ask(wire.AskBatchOf, in.pid)
	want(wire.TypeAnswerRelease, func(m wire.Message) bool {
		rel, err := series.DecodeRelease(m.Body)
		return err == nil && rel.Batch.ID(in.h) == in.batch
	})
	ask(wire.AskPoolEntries, in.pe)
	want(wire.TypePoolEntry, func(m wire.Message) bool {
		e, err := poolentry.Decode(m.Body)
		return err == nil && e.Hash(in.h) == in.pe
	})
	ask(wire.AskCreditEntries, in.ce)
	want(wire.TypeCreditEntry, func(m wire.Message) bool {
		e, err := credit.Decode(m.Body)
		return err == nil && e.Pool == in.pid
	})
}
