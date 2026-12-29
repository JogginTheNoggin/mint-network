package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// creditOnlyClaim gives node a of cs a claim of serial cs.first, 60 for
// alice and 40 for erin, that only the credit path builds in (the pool-wide pending pool still
// holds it pending), and returns it: a spend of it is then a payment the
// node holds on the credit path alone (D404).
func creditOnlyClaim(t *testing.T, cs *creditSeries, a *tnode) *tx.Tx {
	t.Helper()
	claim := cs.keys.Claim(cs.first, testutil.P("alice", 60), testutil.P("erin", 40))
	if res, err := a.n.SubmitTx(claim); err != nil {
		t.Fatalf("claim: %+v, %v", res, err)
	}
	ctx := context.Background()
	if _, _, err := a.n.BuildCredit(ctx, cs.id, cs.first, 1<<20); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.n.BuildPool(ctx, cs.id, cs.k, 1<<20); err != nil {
		t.Fatal(err)
	}
	return claim
}

// txsFrom reads what r is pushed for d and returns the transaction ids of
// the transactions (type 10) among it.
func txsFrom(t *testing.T, r *rawPeer, h hash.Func, d time.Duration) map[hash.Hash]bool {
	t.Helper()
	out := map[hash.Hash]bool{}
	until := time.Now().Add(d)
	for time.Now().Before(until) {
		m, _, err := r.readUntil(until)
		if err != nil || m.Type != wire.TypeTx {
			continue
		}
		tt, err := wire.DecodeTx(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		out[tt.TID(h)] = true
	}
	return out
}

// S8-19 (D413): a payment held on the credit path alone, taken while the
// node had no peer, is stranded like any pending transaction, and the
// next peers verified are sent it (resendPending reads the pending
// transactions per credit too), until strandedFanout peers had it. A
// peer it was not sent to that pushes it back shows it spread: it is
// forgotten, as a pool-wide one is (RED-148), though the node answers the
// repeat with the set per credit's ErrKnown.
func TestD413StrandedCreditOnlyPaymentIsResent(t *testing.T) {
	t.Parallel()
	cs := newCreditSeries(t, nil)
	a := cs.node(t, "a", nil)
	claim := creditOnlyClaim(t, cs, a)
	pay := cs.keys.Spend(cs.first, []testutil.In{cs.keys.Out(claim, 0, "alice")}, testutil.P("bob", 20), testutil.P("alice", 40))
	res, err := a.n.SubmitTx(pay)
	if err != nil || !res.Forward {
		t.Fatalf("pay: %+v, %v", res, err)
	}
	before := a.h.StrandedCount()
	if before < 1 {
		t.Fatalf("%d stranded, want the payment among them", before)
	}
	tid := pay.TID(cs.h)
	for i := 1; i <= p2p.StrandedFanout+1; i++ {
		r := dialRaw(t, a, []wire.Section{cs.sec})
		got := txsFrom(t, r, cs.h, 1500*time.Millisecond)
		if want := i <= p2p.StrandedFanout; got[tid] != want {
			t.Fatalf("peer %d sent the credit-only payment: %v, want %v (sent %d)", i, got[tid], want, len(got))
		}
		r.c.Close()
	}

	// A second stranded credit-only payment, pushed back by a peer it was
	// not sent to: forgotten. It is stranded only once the node has let
	// go of the last raw peer: one it has not yet seen close would be
	// sent it instead.
	eventually(t, "a to let go of every raw peer", func() bool { return len(a.h.Peers()) == 0 })
	stranded := a.h.StrandedCount()
	pay2 := cs.keys.Spend(cs.first, []testutil.In{cs.keys.Out(claim, 1, "erin")}, testutil.P("carol", 40))
	if res, err := a.n.SubmitTx(pay2); err != nil {
		t.Fatalf("pay2: %+v, %v", res, err)
	}
	n := a.h.StrandedCount()
	if n != stranded+1 {
		t.Fatalf("%d stranded after pay2, want %d", n, stranded+1)
	}
	// The raw peer pushes it before it answers the node's follow
	// requests, so before it is verified and sent anything.
	r := dialRaw(t, a, []wire.Section{cs.sec})
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeTx, Section: wire.PoolSection(cs.p.Issuer, cs.id, cs.pid)}, Body: pay2.Encode()})
	eventually(t, "the payment pushed back to be forgotten", func() bool { return a.h.StrandedCount() == n-1 })
}

// S8-19's setup port of TestBadWitnessTxIsOffence (RED-009), now that a
// node takes a peer's payment on the credit path alone (D404): a spend of
// a portion only the credit path holds that is refused honestly (it
// spends nothing held) costs the peer nothing, while one whose witness
// signs another transaction is an offence.
func TestS819BadWitnessCreditTxIsOffence(t *testing.T) {
	tr, err := tracking.New(tracking.Config{LoopbackAsOne: true}, "")
	must(t, err)
	cs := newCreditSeries(t, nil)
	a := cs.node(t, "a", func(c *p2p.Config) { c.Tracker = tr })
	claim := creditOnlyClaim(t, cs, a)
	r := dialRaw(t, a, []wire.Section{cs.sec})
	verified(t, a, r)
	sec := wire.PoolSection(cs.p.Issuer, cs.id, cs.pid)
	push := func(t2 *tx.Tx) {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeTx, Section: sec}, Body: t2.Encode()})
	}
	// A spend of a portion that does not exist is refused, honestly.
	push(cs.keys.Spend(cs.first, []testutil.In{{Input: tx.Input{TID: hash.Hash{9}}, Owner: "alice"}}, testutil.P("bob", 100)))
	time.Sleep(200 * time.Millisecond)
	if st := tr.Status("127.0.0.1:1", time.Now()); st.FlagTotal != 0 {
		t.Fatalf("a refused spend was an offence: %+v", st)
	}
	// A valid spend of the claim is held on the credit path alone: the
	// setup reaches the check the offence is about.
	good := cs.keys.Spend(cs.first, []testutil.In{cs.keys.Out(claim, 0, "alice")}, testutil.P("dave", 60))
	// A spend whose witness signs another transaction is an offence.
	bad := cs.keys.Spend(cs.first, []testutil.In{cs.keys.Out(claim, 0, "alice")}, testutil.P("bob", 60))
	other := cs.keys.Spend(cs.first, []testutil.In{cs.keys.Out(claim, 0, "alice")}, testutil.P("carol", 60))
	bad.Witnesses[0] = other.Witnesses[0]
	push(bad)
	eventually(t, "a flag for a bad witness", func() bool { return tr.Status("127.0.0.1:1", time.Now()).FlagTotal > 0 })
	push(good)
	eventually(t, "the good spend held on the credit path", func() bool {
		for _, it := range a.n.Engine().CreditPending(cs.id, cs.run.Credit(cs.first)) {
			if it.TID == good.TID(cs.h) {
				return true
			}
		}
		return false
	})
}
