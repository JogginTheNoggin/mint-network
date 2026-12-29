package engine_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// builderEngine is an engine following pool 0 of the example series.
func builderEngine(t *testing.T, s *series.Series) *engine.Engine {
	t.Helper()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowPool(s.ID(), 0); err != nil {
		t.Fatal(err)
	}
	return e
}

// buildBoth builds credit m's next credit entry on e and then pool 0's
// next pool entry, taking each in as its own, and returns them.
func buildBoth(t *testing.T, e *engine.Engine, s *series.Series, m series.CreditID) (*credit.Entry, *poolentry.Entry) {
	t.Helper()
	ctx := context.Background()
	ce, _, err := e.BuildCreditEntry(ctx, s.ID(), m, 0, 1<<20)
	if err != nil {
		t.Fatalf("build credit entry: %v", err)
	}
	if r, err := e.AddCreditEntry(s.ID(), ce, creditpool.Sender{}); err != nil || r.Pool.Missing || r.Unknown {
		t.Fatalf("own credit entry: %+v, %v", r, err)
	}
	pe, _, err := e.BuildPoolEntry(ctx, s.ID(), s.PoolID(0), 0, 1<<20)
	if err != nil {
		t.Fatalf("build pool entry: %v", err)
	}
	if rs, err := e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		t.Fatalf("own pool entry: %+v, %v", rs, err)
	}
	return ce, pe
}

// give hands a credit entry and pool entry built on one node to another,
// as a peer's items, and fails if either is refused.
func give(t *testing.T, e *engine.Engine, s *series.Series, ce *credit.Entry, pe *poolentry.Entry) {
	t.Helper()
	spend := creditpool.Sender{Spend: func(uint64) bool { return true }}
	if r, err := e.AddCreditEntry(s.ID(), ce, spend); err != nil || r.Pool.Missing {
		t.Fatalf("peer's credit entry: %+v, %v", r, err)
	}
	if rs, err := e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, spend); err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		t.Fatalf("peer's pool entry: %+v, %v", rs, err)
	}
}

func selected(t *testing.T, e *engine.Engine, s *series.Series) hash.Hash {
	t.Helper()
	cp, ok := e.CreditPools(s.ID())
	if !ok {
		t.Fatal("no credit pools")
	}
	tip, _, err := cp.Selected(0)
	if err != nil {
		t.Fatal(err)
	}
	return tip
}

// S8-02: a node builds a credit entry on the credit's head from its
// pending transactions and a pool entry on the pool's selected tip with
// the head root right; a second node takes both in under a peer's full
// checks and selects the same history, and the payments leave both
// nodes' pending sets.
func TestS802BuildsCreditAndPoolEntriesAPeerTakes(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	a, b := builderEngine(t, s), builderEngine(t, s)
	k := testutil.NewKeys(s)
	ctx := context.Background()

	// Nothing pending: nothing to build.
	m := s.Credit(1)
	if _, _, err := a.BuildCreditEntry(ctx, s.ID(), m, 0, 1<<20); !errors.Is(err, engine.ErrNothingToBuild) {
		t.Fatalf("empty credit: %v", err)
	}
	if _, _, err := a.BuildPoolEntry(ctx, s.ID(), s.PoolID(0), 0, 1<<20); !errors.Is(err, engine.ErrNothingToBuild) {
		t.Fatalf("empty pool: %v", err)
	}
	if _, _, err := a.BuildCreditEntry(ctx, s.ID(), s.Credit(s.Credits()-1), 0, 1<<20); !errors.Is(err, engine.ErrNotFollowed) {
		t.Fatalf("unfollowed credit: %v", err)
	}

	claim := k.Claim(1, testutil.P("alice", 100))
	for _, e := range []*engine.Engine{a, b} {
		if _, err := e.TakeTx(claim, engine.Local); err != nil {
			t.Fatal(err)
		}
	}
	ce, pe := buildBoth(t, a, s, m)
	if ce.Previous != credit.Root(h, m.Pool, m.Serial) || len(ce.Txs) != 1 || ce.Txs[0].TID(h) != claim.TID(h) {
		t.Fatalf("first credit entry %+v: want the claim alone on the credit_root", ce)
	}
	heads, err := poolentry.HeadsOf(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	heads.Set(1, ce.Hash(s))
	if pe.HeadRoot != heads.Root() || pe.Previous != poolentry.Root(h, s.PoolID(0)) {
		t.Fatal("pool entry's head root or previous is wrong")
	}
	if a.CreditPendingLen(s.ID()) != 0 || selected(t, a, s) != pe.Hash(h) {
		t.Fatal("builder: the claim is still pending or its pool entry is not selected")
	}
	give(t, b, s, ce, pe)
	if b.CreditPendingLen(s.ID()) != 0 || selected(t, b, s) != pe.Hash(h) {
		t.Fatal("peer: the claim is still pending or the pool entry is not selected")
	}

	// A payment on the new head: built on a, included and selected on b.
	toBob := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100))
	if _, err := a.HoldCreditTx(s.ID(), toBob, true); err != nil {
		t.Fatal(err)
	}
	ce2, pe2 := buildBoth(t, a, s, m)
	if ce2.Previous != ce.Hash(s) || pe2.Previous != pe.Hash(h) {
		t.Fatal("second build is not on the head and selected tip")
	}
	give(t, b, s, ce2, pe2)
	if selected(t, b, s) != pe2.Hash(h) {
		t.Fatal("peer did not select the payment's pool entry")
	}
}

// S8-02, B3.21 (Black R63 D amendment 2) and amendment 3: a node whose set
// holds the first seen of two conflicting payments, and so refused the
// other, still takes a peer's credit entry holding the other, and selects
// its pool history once heavier than its own build. Its own items get no
// advantage: the peer's heavier history replaces them, and its own
// payment, now spent at the head, does not come back.
func TestS802PeerEntryWithSecondSeenTakenAndHeavierWins(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	a, b := builderEngine(t, s), builderEngine(t, s)
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	claim := k.Claim(1, testutil.P("alice", 100))
	for _, e := range []*engine.Engine{a, b} {
		if _, err := e.TakeTx(claim, engine.Local); err != nil {
			t.Fatal(err)
		}
	}
	ce, pe := buildBoth(t, a, s, m)
	give(t, b, s, ce, pe)

	toBob := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100))
	toEve := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("eve", 100))
	if _, err := a.HoldCreditTx(s.ID(), toBob, false); err != nil {
		t.Fatal(err)
	}
	if _, err := b.HoldCreditTx(s.ID(), toEve, true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.HoldCreditTx(s.ID(), toBob, false); !errors.Is(err, mempool.ErrConflict) {
		t.Fatalf("b's set took the second seen: %v", err)
	}
	_, ownPE := buildBoth(t, b, s, m) // b's own build holds toEve
	peerCE, peerPE := buildBoth(t, a, s, m)
	if peerCE.Txs[0].TID(h) != toBob.TID(h) {
		t.Fatal("a's credit entry does not hold toBob")
	}
	give(t, b, s, peerCE, peerPE) // taken, though b's set refused toBob
	cp, _ := b.CreditPools(s.ID())
	if !cp.HoldsPool(0, peerPE.Hash(h)) {
		t.Fatal("b did not hold the peer's pool entry")
	}
	if got := selected(t, b, s); got != ownPE.Hash(h) && got != peerPE.Hash(h) {
		t.Fatal("b selects neither build")
	}
	// Layers on the peer's pool entry until it is heavier (it may be
	// already, on its hash alone).
	for i, start := 0, uint64(0); i < 64 && selected(t, b, s) != peerPE.Hash(h); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, peerPE.Hash(h), start, s.MinLayerStrength(), 1<<20)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if _, _, err := b.AddLayer(s.ID(), s.PoolID(0), l); err != nil {
			t.Fatal(err)
		}
	}
	if selected(t, b, s) != peerPE.Hash(h) {
		t.Fatal("the peer's heavier history did not replace b's own")
	}
	if n := b.CreditPendingLen(s.ID()); n != 0 {
		t.Fatalf("b still holds %d pending; toEve is spent at the new head", n)
	}
}
