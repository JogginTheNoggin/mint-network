package p2p_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// G15.2, FW 8 (D282): requested data is never passed on. A pool entry
// pushed without its credit entry makes the node ask the sender for it;
// the credit entry sent in answer is taken but not passed on, while the
// pool entry, pushed and taken once its credit entry is here, is.
func TestRequestedEntryIsNotPassedOn(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	serial, _ := run.PoolRange(k)
	claim := testutil.NewKeys(run).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), run, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), run, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}

	// watch lists the feature at version 1: it is passed items, never
	// asked.
	watch := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
	verified(t, a, watch)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}})
	verified(t, a, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: pe.Encode()})
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no ask for the credit entry: %v", err)
		}
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		if q, err := wire.DecodeCreditAsk(m.Body); err == nil && q.Kind == wire.AskCreditEntries && slices.Contains(q.Hashes, ce.Hash(run)) {
			break
		}
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: ce.Encode()})

	gotPool := false
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		m, _, err := watch.readUntil(deadline)
		if err != nil {
			break
		}
		switch m.Type {
		case wire.TypeCreditEntry:
			t.Fatal("the requested credit entry was passed on")
		case wire.TypePoolEntry:
			gotPool = true
			deadline = time.Now().Add(500 * time.Millisecond) // a credit entry passed on would come by now
		}
	}
	if !gotPool {
		t.Fatal("the pushed pool entry, taken once its credit entry came, was not passed on")
	}
}
