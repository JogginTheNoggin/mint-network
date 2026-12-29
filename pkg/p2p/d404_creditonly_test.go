package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-19 (D404, D405): a payment node a takes on the credit path alone
// (D388) is sent on to node b on type 10, and b takes it the same way:
// held per credit, not pool-wide. Each node keeps it across a restart:
// b, opened again on its directory, holds it per credit and builds it
// into the credit's next credit entry.
func TestD404CreditOnlyPaymentSpreadsAndIsKept(t *testing.T) {
	// An explicit series, whose batch versions keep their credit and pool
	// entries across a restart (D274), with one open batch.
	p := testutil.ExplicitParams(1, 2, 4)
	s0 := testutil.MustSeries(p)
	nb, err := s0.NextBatch(1, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	r := testutil.SignBatch(s0, nb, "issuer")
	if _, err := s0.AddRelease(r); err != nil {
		t.Fatal(err)
	}
	a, _ := chainNode(t, "a", p, []series.Release{r}, nil)
	b, _ := chainNode(t, "b", p, []series.Release{r}, nil)
	id := s0.ID()
	s, _ := a.n.Engine().SelectedSeries(id)
	h := s.Hash()
	a.connect(b)
	ctx := context.Background()
	k := testutil.NewKeys(s)
	const serial = 0
	pool := s.PoolOf(serial)
	m := s.Credit(serial)
	alice := k.Addr("alice")
	aliceHolds := func(tn *tnode) bool {
		got := tn.n.Engine().CreditBalance(id, []series.CreditID{m}, func(x hash.Hash) bool { return x == alice })
		return got[m] == 100
	}

	// The claim goes both ways, then only the credit path builds it in
	// (types 15 and 16 to b): the pool-wide pools still hold it pending,
	// so a spend of it lacks its inputs there (ErrDependsOnPending).
	claim := k.Claim(serial, testutil.P("alice", 100))
	if res, err := a.n.SubmitTx(claim); err != nil {
		t.Fatalf("claim: %+v, %v", res, err)
	}
	if _, _, err := a.n.BuildCredit(ctx, id, serial, 1<<20); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.n.BuildPool(ctx, id, pool, 1<<20); err != nil {
		t.Fatal(err)
	}
	eventuallyFor(t, 10*time.Second, "b to hold the claim on the credit path", func() bool { return aliceHolds(b) }, a, b)

	pay := k.Spend(serial, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 30), testutil.P("alice", 70))
	tid := pay.TID(h)
	res, err := a.n.SubmitTx(pay)
	if err != nil || !res.Forward {
		t.Fatalf("a's submit: %+v, %v", res, err)
	}
	heldPerCredit := func(tn *tnode) bool {
		for _, it := range tn.n.Engine().CreditPending(id, m) {
			if it.TID == tid {
				return true
			}
		}
		return false
	}
	eventuallyFor(t, 10*time.Second, "b to hold the payment per credit", func() bool { return heldPerCredit(b) }, a, b)

	// b restarts: the credit-only log brings the payment back.
	dir := b.n.Dir()
	b.stop()
	if err := b.n.Close(); err != nil {
		t.Fatal(err)
	}
	b2, err := node.Open(dir, node.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer b2.Close()
	got := b2.Engine().CreditPending(id, m)
	if len(got) != 1 || got[0].TID != tid {
		t.Fatalf("b after a restart holds %v per credit, want the payment", got)
	}
	ce, _, err := b2.BuildCredit(ctx, id, serial, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if len(ce.Txs) != 1 || ce.Txs[0].TID(h) != tid {
		t.Fatalf("b's credit entry after a restart holds %d transactions", len(ce.Txs))
	}
	if _, _, err := b2.BuildPool(ctx, id, pool, 1<<20); err != nil {
		t.Fatal(err)
	}
	if n := b2.Engine().CreditPendingLen(id); n != 0 {
		t.Fatalf("still %d pending per credit after a pool entry selected it", n)
	}
}
