package engine_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// shared is an engine following pool 0 where credit 1's claim, built in,
// pays Alice 50, Mallory 25 and Mallory's second address 25.
func shared(t *testing.T, s *series.Series, k *testutil.Keys) (*engine.Engine, *tx.Tx) {
	t.Helper()
	e := builderEngine(t, s)
	claim := k.Claim(1, testutil.P("alice", 50), testutil.P("mallory", 25), testutil.P("mallory2", 25))
	if _, err := e.TakeTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	buildBoth(t, e, s, s.Credit(1))
	return e, claim
}

// RED-211 (D366, Black C39), Red's "Test to keep": in each cycle the
// node builds its credit entry holding Alice's held payment (1
// transaction), then Mallory sends one on the same head moving her two
// portions to herself (2 transactions, never sent as transactions). The
// pool entry the node builds names the entry with Alice's payment, which
// leaves the pending set. Red measured Mallory's named in five of five.
func TestBlue096ASelfTransferWithMoreTransactionsNeverKeepsAHeldPaymentOut(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	e, claim := shared(t, s, k)
	self := []*tx.Tx{
		k.Spend(1, []testutil.In{k.Out(claim, 1, "mallory")}, testutil.P("mallory3", 25)),
		k.Spend(1, []testutil.In{k.Out(claim, 2, "mallory2")}, testutil.P("mallory4", 25)),
	}
	prev, who := claim, "alice"
	for cycle, to := range []string{"bob", "carol", "dave"} {
		pay := k.Spend(1, []testutil.In{k.Out(prev, 0, who)}, testutil.P(to, 50))
		if _, err := e.HoldCreditTx(s.ID(), pay, true); err != nil {
			t.Fatalf("cycle %d: payment: %v", cycle, err)
		}
		own, _, err := e.BuildCreditEntry(context.Background(), s.ID(), m, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.AddCreditEntry(s.ID(), own, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
		mallory := creditOn(t, e, s, m, headOf(t, e, s, m), self, 0, peerSender)
		buildPool(t, e, s)
		if got := headOf(t, e, s, m); got != own.Hash(s) {
			t.Fatalf("cycle %d: the pool entry named %v, not the entry with Alice's payment (Mallory's %v)", cycle, got.Short(), mallory.Hash(s).Short())
		}
		if n := e.CreditPendingLen(s.ID()); n != 0 {
			t.Fatalf("cycle %d: the payment is still pending (%d held)", cycle, n)
		}
		prev, who = pay, to
	}
}

// RED-211, Black C39 path 3: whose entry it is plays no part. A peer's
// entry that includes both held payments beats the node's own that
// includes one; with the same held payments, the first seen is named, a
// peer's over the node's own; and the same pending set gives the same
// pool entry in 20 builds.
func TestBlue096HeldPaymentsDecideNotWhoseEntryItIs(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	setup := func() (*engine.Engine, *tx.Tx, *tx.Tx) {
		e, claim := shared(t, s, k)
		pay := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 50))
		mpay := k.Spend(1, []testutil.In{k.Out(claim, 1, "mallory")}, testutil.P("erin", 25))
		for _, x := range []*tx.Tx{pay, mpay} {
			if _, err := e.HoldCreditTx(s.ID(), x, false); err != nil {
				t.Fatal(err)
			}
		}
		return e, pay, mpay
	}

	e, pay, mpay := setup()
	head := headOf(t, e, s, m)
	creditOn(t, e, s, m, head, []*tx.Tx{pay}, 0, creditpool.Sender{}) // own, one held, first
	peer := creditOn(t, e, s, m, head, []*tx.Tx{pay, mpay}, 0, peerSender)
	buildPool(t, e, s)
	if headOf(t, e, s, m) != peer.Hash(s) {
		t.Fatal("the node's own entry with fewer held payments was named over a peer's")
	}

	e, pay, _ = setup()
	head = headOf(t, e, s, m)
	first := creditOn(t, e, s, m, head, []*tx.Tx{pay}, 0, peerSender)
	creditOn(t, e, s, m, head, []*tx.Tx{pay}, first.Nonce+1, creditpool.Sender{})
	var want poolentry.Entry
	for i := 0; i < 20; i++ {
		pe, _, err := e.BuildPoolEntry(context.Background(), s.ID(), s.PoolID(0), 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			want = *pe
		} else if pe.Hash(s.Hash()) != want.Hash(s.Hash()) {
			t.Fatalf("build %d planned another pool entry", i)
		}
	}
	buildPool(t, e, s)
	if headOf(t, e, s, m) != first.Hash(s) {
		t.Fatal("with the same held payments, the node's own entry was named over a peer's first seen")
	}
}

// RED-211, Black C39 path 1 (C9): the ranking is only what this node
// builds. A node whose own plan names the entry with Alice's held payment
// still takes and selects a heavier peer history naming Mallory's
// self-transfer.
func TestBlue096AHeavierHistoryNamingTheSelfTransferStillWins(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	a, claim := shared(t, s, k)
	b, _ := shared(t, s, k) // the same builds, so the same history
	if selected(t, a, s) != selected(t, b, s) {
		t.Fatal("a and b differ")
	}
	head := headOf(t, a, s, m)
	self := []*tx.Tx{
		k.Spend(1, []testutil.In{k.Out(claim, 1, "mallory")}, testutil.P("mallory3", 25)),
		k.Spend(1, []testutil.In{k.Out(claim, 2, "mallory2")}, testutil.P("mallory4", 25)),
	}
	pay := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 50))

	// a holds only Mallory's entry and builds a pool entry naming it.
	mallory := creditOn(t, a, s, m, head, self, 0, peerSender)
	malloryPE := buildPool(t, a, s)
	// b holds Alice's payment and both entries; its own plan names the
	// entry with Alice's payment.
	if _, err := b.HoldCreditTx(s.ID(), pay, true); err != nil {
		t.Fatal(err)
	}
	alice := creditOn(t, b, s, m, head, []*tx.Tx{pay}, 0, creditpool.Sender{})
	creditOn(t, b, s, m, head, self, 0, peerSender)
	own, _, err := b.BuildPoolEntry(context.Background(), s.ID(), s.PoolID(0), 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if len(own.Credits) != 1 || own.Credits[0] != alice.Hash(s) {
		t.Fatal("b's own plan does not name the entry with Alice's payment")
	}
	if rs, err := b.AddPoolPage(s.ID(), []*poolentry.Entry{malloryPE}, peerSender); err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		t.Fatalf("peer's pool entry: %+v %v", rs, err)
	}
	for i, start := 0, uint64(0); i < 64 && selected(t, b, s) != malloryPE.Hash(h); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, malloryPE.Hash(h), start, s.MinLayerStrength(), 1<<20)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if _, _, err := b.AddLayer(s.ID(), s.PoolID(0), l); err != nil {
			t.Fatal(err)
		}
	}
	if selected(t, b, s) != malloryPE.Hash(h) || headOf(t, b, s, m) != mallory.Hash(s) {
		t.Fatal("b did not select the heavier history naming Mallory's entry")
	}
}
