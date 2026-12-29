package engine_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// buildCredits builds and takes in the next credit entry of each of
// serials from its pending transactions, then pool 0's next pool entry,
// all on the credit path.
func buildCredits(t *testing.T, e *engine.Engine, s *series.Series, serials ...uint64) {
	t.Helper()
	ctx, id := context.Background(), s.ID()
	for _, m := range serials {
		ce, _, err := e.BuildCreditEntry(ctx, id, s.Credit(m), 0, 1<<16)
		if err != nil {
			t.Fatalf("credit %d: %v", m, err)
		}
		if _, err := e.AddCreditEntry(id, ce, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
	}
	pe, _, err := e.BuildPoolEntry(ctx, id, s.PoolID(0), 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddPoolPage(id, []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
}

// creditOnlyEngine returns an engine following pool 0 of the example
// series in which the credit path holds claims of credits 1 and 2 (to
// alice) in a selected pool entry, and the pool-wide ledger holds
// neither: every spend of them has inputs only the credit path holds.
func creditOnlyEngine(t *testing.T) (*engine.Engine, *series.Series, *testutil.Keys, []*tx.Tx) {
	t.Helper()
	s := testutil.ExampleSeries()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowPool(s.ID(), 0); err != nil {
		t.Fatal(err)
	}
	k := testutil.NewKeys(s)
	var claims []*tx.Tx
	for _, m := range []uint64{1, 2} {
		c := k.Claim(m, testutil.P("alice", 100))
		if _, err := e.HoldCreditTx(s.ID(), c, true); err != nil {
			t.Fatal(err)
		}
		claims = append(claims, c)
	}
	buildCredits(t, e, s, 1, 2)
	return e, s, k, claims
}

// S8-04 (D388): a payment submitted to the node whose inputs only the
// credit path holds is taken there: held per credit, forwarded (D404),
// and built in by the credit path. Since CO-12b (D617) every transaction
// is taken that way, and since CO-10 (D623) there is no other path. The
// set's own refusals (a rival, a bad witness, unknown inputs) are
// answered; a repeat is ErrSeen.
func TestS804SubmitTakesACreditOnlyPayment(t *testing.T) {
	e, s, k, claims := creditOnlyEngine(t)
	h, id := s.Hash(), s.ID()
	toBob := k.Spend(1, []testutil.In{k.Out(claims[0], 0, "alice")}, testutil.P("bob", 100))

	res, err := e.SubmitTx(toBob)
	if err != nil || !res.Forward || res.TID != toBob.TID(h) {
		t.Fatalf("submit: %+v, %v", res, err)
	}
	if got := e.CreditPending(id, toBob.Credit); len(got) != 1 || got[0].TID != toBob.TID(h) {
		t.Fatalf("held per credit %v", got)
	}
	// A repeat is on the seen list (as HandleTx answers one, D617).
	if _, err := e.SubmitTx(toBob); !errors.Is(err, engine.ErrSeen) {
		t.Fatalf("again: %v", err)
	}
	toEve := k.Spend(1, []testutil.In{k.Out(claims[0], 0, "alice")}, testutil.P("eve", 100))
	if _, err := e.SubmitTx(toEve); !errors.Is(err, mempool.ErrConflict) {
		t.Fatalf("rival: %v", err)
	}
	forged := k.Spend(2, []testutil.In{k.Out(claims[1], 0, "eve")}, testutil.P("eve", 100))
	if _, err := e.SubmitTx(forged); !errors.Is(err, mempool.ErrInvalid) || !errors.Is(err, tx.ErrWitness) {
		t.Fatalf("a spend signed by another key: %v", err)
	}
	ghost := k.Spend(2, []testutil.In{k.Out(toEve, 0, "eve")}, testutil.P("eve", 100))
	if _, err := e.SubmitTx(ghost); !errors.Is(err, mempool.ErrInvalid) {
		t.Fatalf("inputs no path holds: %v", err)
	}
	if n := e.CreditPendingLen(id); n != 1 {
		t.Fatalf("%d held per credit, want the one payment", n)
	}

	buildCredits(t, e, s, 1)
	if n := e.CreditPendingLen(id); n != 0 {
		t.Fatalf("still pending after it was built in (%d)", n)
	}
	bob := k.Addr("bob")
	if got := e.CreditBalance(id, []series.CreditID{toBob.Credit}, func(a hash.Hash) bool { return a == bob }); got[toBob.Credit] != 100 {
		t.Fatalf("bob holds %v", got)
	}
}

// CO-12b (D617, C52.1): TakeTx asks no pool-wide pending pool first, so
// a claim the set per credit let go of as aged leaves room for a rival,
// which is held per credit and forwarded. Since CO-10 (D623) there is no
// pool-wide pool to hold the old claim back, so the rival is simply
// taken; the test keeps its name for C52.1's records.
func TestCO12bAPoolWideRefusalNoLongerRefuses(t *testing.T) {
	s := testutil.ExampleSeries()
	cfg := engine.DefaultConfig()
	cfg.PendingTxAge = time.Millisecond
	e := engine.New(cfg)
	e.AddSeries(s)
	if err := e.FollowPool(s.ID(), 0); err != nil {
		t.Fatal(err)
	}
	k := testutil.NewKeys(s)
	old := k.Claim(3, testutil.P("alice", 100))
	if _, err := e.TakeTx(old, engine.Stored); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if n := e.PruneAgedCreditTx(); n != 1 {
		t.Fatalf("pruned %d", n)
	}
	rival := k.Claim(3, testutil.P("bob", 100))
	res, err := e.TakeTx(rival, engine.Pushed)
	if err != nil || !res.Forward || res.TID != rival.TID(s.Hash()) {
		t.Fatalf("take: %+v, %v", res, err)
	}
	if got := e.CreditPending(s.ID(), rival.Credit); len(got) != 1 || got[0].TID != res.TID {
		t.Fatalf("held per credit %v", got)
	}
	if _, err := e.TakeTx(rival, engine.Pushed); !errors.Is(err, engine.ErrSeen) {
		t.Fatalf("again: %v", err)
	}
}

// CO-12b (D617, C52.2, C7): a transaction refused because what it spends
// is not held yet does not go on the seen list, so it is taken when it
// comes again after its input.
func TestCO12bMissingInputIsTakenLater(t *testing.T) {
	s := testutil.ExampleSeries()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowPool(s.ID(), 0); err != nil {
		t.Fatal(err)
	}
	k := testutil.NewKeys(s)
	claim := k.Claim(3, testutil.P("alice", 100))
	spend := k.Spend(3, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 100))
	if _, err := e.TakeTx(spend, engine.Pushed); err == nil || errors.Is(err, engine.ErrSeen) {
		t.Fatalf("a spend of a claim not held: %v", err)
	}
	if _, err := e.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	buildCredits(t, e, s, 3)
	if res, err := e.TakeTx(spend, engine.Pushed); err != nil || !res.Forward {
		t.Fatalf("the spend after its claim: %+v, %v", res, err)
	}
}

// S8-14 (D390): the address read by credit gives what an address holds
// and has pending on the credit path, credit by credit, a page of
// credits at a time.
func TestS814AddressReadByCredit(t *testing.T) {
	e, s, k, claims := creditOnlyEngine(t)
	id := s.ID()
	alice, bob := k.Addr("alice"), k.Addr("bob")
	toBob := k.Spend(1, []testutil.In{k.Out(claims[0], 0, "alice")}, testutil.P("bob", 60), testutil.P("alice", 40))
	if _, err := e.SubmitTx(toBob); err != nil {
		t.Fatal(err)
	}
	a, err := e.CreditAddress(id, alice, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Holdings) != 2 || a.Read != 2 || a.Next != nil || len(a.Pending) != 1 || a.Pending[0].Spends != 1 || a.Pending[0].Received != 40 {
		t.Fatalf("alice before the build: %+v", a)
	}
	b, err := e.CreditAddress(id, bob, nil, 0, 0)
	if err != nil || len(b.Holdings) != 0 || len(b.Pending) != 1 || b.Pending[0].Received != 60 {
		t.Fatalf("bob before the build: %+v, %v", b, err)
	}
	buildCredits(t, e, s, 1)
	b, err = e.CreditAddress(id, bob, []uint64{1}, 0, 0)
	if err != nil || len(b.Holdings) != 1 || b.Holdings[0].Portion.Amount != 60 || b.Holdings[0].Credit != s.Credit(1) || len(b.Pending) != 0 {
		t.Fatalf("bob after the build: %+v, %v", b, err)
	}
	// A page of one credit, then the rest from Next.
	p1, err := e.CreditAddress(id, alice, nil, 0, 1)
	if err != nil || p1.Read != 1 || p1.Next == nil || *p1.Next != 2 || len(p1.Holdings) != 1 || p1.Holdings[0].Portion.Amount != 40 {
		t.Fatalf("first page: %+v, %v", p1, err)
	}
	p2, err := e.CreditAddress(id, alice, nil, *p1.Next, 1)
	if err != nil || p2.Read != 1 || p2.Next != nil || len(p2.Holdings) != 1 || p2.Holdings[0].Credit != s.Credit(2) {
		t.Fatalf("second page: %+v, %v", p2, err)
	}
	if _, err := e.CreditAddress(hash.Hash{1}, alice, nil, 0, 0); !errors.Is(err, engine.ErrUnknownSeries) {
		t.Fatalf("unknown series: %v", err)
	}
}
