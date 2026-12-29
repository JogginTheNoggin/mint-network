package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S8-02, B3.21 on the ask and chase paths (Black R63 D amendment 2): a
// node whose pending set holds the first seen of two conflicting payments,
// and so refused the other, still takes a peer's credit entry holding the
// other and selects its pool history, whether the credit entry comes in
// answer to the node's own ask (a pool entry pushed before its credit
// entry) or through the catch-up a node runs on a peer's tips (the pool
// walk, then the asks for the credit entries it did not bring).
func TestS802SecondSeenTakenOnAskAndChasePaths(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	b, _ := chainNode(t, "b", p, x, nil)
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, b, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}})
	verified(t, b, r)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}

	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	serial, _ := run.PoolRange(k)
	keys := testutil.NewKeys(run)
	ctx := context.Background()
	build := func() (*credit.Entry, *poolentry.Entry) {
		t.Helper()
		ce, _, err := a.n.BuildCreditEntry(ctx, id, run.Credit(serial), 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		pe, _, err := a.n.BuildPoolEntry(ctx, id, pid, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		return ce, pe
	}
	selects := func(ph hash.Hash) func() bool {
		return func() bool {
			hd, ok := b.n.Engine().Versions(id)
			if !ok {
				return false
			}
			cp, ok := hd.Pools(x[1].Batch.ID(h))
			if !ok {
				return false
			}
			tip, _, err := cp.Selected(k)
			return err == nil && tip == ph
		}
	}
	// rivals has b hold the first of two spends of in, refuse the second,
	// and a hold the second.
	rivals := func(in testutil.In, mine, theirs string) *tx.Tx {
		t.Helper()
		bs := keys.Spend(serial, []testutil.In{in}, testutil.P(mine, 100))
		as := keys.Spend(serial, []testutil.In{in}, testutil.P(theirs, 100))
		if _, err := b.n.Engine().HoldCreditTx(id, bs, true); err != nil {
			t.Fatal(err)
		}
		if _, err := b.n.Engine().HoldCreditTx(id, as, false); err == nil {
			t.Fatal("b's set took the second seen")
		}
		if _, err := a.n.Engine().HoldCreditTx(id, as, false); err != nil {
			t.Fatal(err)
		}
		return as
	}

	claim := keys.Claim(serial, testutil.P("alice", 100))
	if _, err := a.n.HandleTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	ce1, pe1 := build()
	push(wire.TypeCreditEntry, ce1.Encode())
	push(wire.TypePoolEntry, pe1.Encode())
	eventuallyFor(t, 10*time.Second, "b to take the claim's entries", selects(pe1.Hash(h)))

	// The ask path: the pool entry first; b asks for its credit entry,
	// which comes as the answer.
	toBob := rivals(keys.Out(claim, 0, "alice"), "eve", "bob")
	ce2, pe2 := build()
	if ce2.Txs[0].TID(h) != toBob.TID(h) {
		t.Fatal("a's credit entry does not hold the payment b refused")
	}
	push(wire.TypePoolEntry, pe2.Encode())
	deadline := time.Now().Add(10 * time.Second)
	for asked := false; !asked; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("b never asked for the credit entry: %v", err)
		}
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		q, err := wire.DecodeCreditAsk(m.Body)
		if err != nil || q.Kind != wire.AskCreditEntries {
			continue
		}
		for _, x := range q.Hashes {
			if x == ce2.Hash(run) {
				asked = true
			}
		}
	}
	push(wire.TypeCreditEntry, ce2.Encode())
	eventuallyFor(t, 10*time.Second, "b to select the pool entry whose credit entry it asked for", selects(pe2.Hash(h)))
	// The pending pool is rechecked just after the selection is seen
	// (afterPoolResults), so it is waited for, not read at once.
	eventuallyFor(t, 5*time.Second, "b to hold nothing pending after the ask path", func() bool {
		return b.n.Engine().CreditPendingLen(id) == 0
	})

	// The chase path: a builds the next one with no link to b, then b
	// connects and catches up from a's tips.
	rivals(keys.Out(toBob, 0, "bob"), "mallory", "carol")
	_, pe3 := build()
	b.connect(a)
	eventuallyFor(t, 20*time.Second, "b to catch up a's pool history and select it", selects(pe3.Hash(h)))
	// The pending pool is rechecked just after the selection is seen
	// (afterPoolResults), so it is waited for, not read at once.
	eventuallyFor(t, 5*time.Second, "b to hold nothing pending after the chase path", func() bool {
		return b.n.Engine().CreditPendingLen(id) == 0
	})
}
