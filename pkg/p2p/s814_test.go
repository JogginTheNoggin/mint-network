package p2p_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// creditWallet serves tn's RPC and returns a wallet node reading it from
// the credit path, and its client.
func creditWallet(t *testing.T, tn *tnode, s *series.Series) (*rpc.WalletNode, *rpc.Client) {
	t.Helper()
	tok := strings.Repeat("5", 64)
	srv := httptest.NewServer(rpc.NewHandler(tn.n, tok))
	t.Cleanup(srv.Close)
	c := rpc.NewClient(strings.TrimPrefix(srv.URL, "http://"), tok)
	h := s.Hash()
	return rpc.NewCreditWalletNode(c, s.ID(), func(t *tx.Tx) hash.Hash { return t.TID(h) }), c
}

func testWallet(t *testing.T, name string) *wallet.Wallet {
	t.Helper()
	w, err := wallet.Create(filepath.Join(t.TempDir(), name+".json"), "pass "+name, wallet.Options{Iterations: 1, Memory: 32})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// S8-14 (G22.3, D373), the done test: claim and pay by credit end to end
// on two nodes over the RPC's credit-path reads. Batch 0 is closed, its
// claim address one of Alice's keys: Bob's wallet, holding no key for it,
// is refused before anything is sent, and Alice's claim pays the claim
// address only. Alice pays Bob from credit 0 on node a, which builds the
// credit and pool entries; node b takes them, and Bob's wallet on b reads
// the payment selected and his balance from the credit chain.
func TestS814ClaimAndPayByCreditOnTwoNodes(t *testing.T) {
	t.Parallel()
	p := testutil.ExplicitParams(1, 2, 4)
	s0 := testutil.MustSeries(p)
	alice, bob := testWallet(t, "alice"), testWallet(t, "bob")
	claims, err := alice.NewAddress(s0, "claims of batch 0")
	if err != nil {
		t.Fatal(err)
	}
	var rs []series.Release
	for _, to := range []hash.Hash{claims.Address, hash.Zero} {
		b, err := s0.NextBatch(1, p.Issuer, to)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(s0, b, "issuer")
		if _, err := s0.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		rs = append(rs, r)
	}
	a, _ := chainNode(t, "a", p, rs, nil)
	b, _ := chainNode(t, "b", p, rs, nil)
	id := s0.ID()
	s, _ := a.n.Engine().SelectedSeries(id)
	na, _ := creditWallet(t, a, s)
	nb, cb := creditWallet(t, b, s)
	ctx := context.Background()
	// Since CO-12b (D617) a transaction is held per credit alone, so a
	// builds the credit and pool entries only.
	build := func(serial uint64) {
		t.Helper()
		if _, _, err := a.n.BuildCredit(ctx, id, serial, 1<<20); err != nil {
			t.Fatal(err)
		}
		if _, _, err := a.n.BuildPool(ctx, id, s.PoolOf(serial), 1<<20); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := bob.Claim(s, na, 0); !errors.Is(err, wallet.ErrClosedBatch) {
		t.Fatalf("bob's closed claim: %v", err)
	}
	if n := a.n.Engine().CreditPendingLen(id); n != 0 {
		t.Fatalf("bob's refused claim reached the node: %d pending", n)
	}
	claim, err := alice.Claim(s, na, 0)
	if err != nil {
		t.Fatal(err)
	}
	if claim.To != claims.Address {
		t.Fatal("alice's closed claim does not pay the claim address")
	}
	build(0)
	if bal, err := alice.Balance(s, na); err != nil || bal[0] != s.Supply() {
		t.Fatalf("alice's balance after the claim: %v %v", bal, err)
	}

	to, err := bob.NewAddress(s, "from alice")
	if err != nil {
		t.Fatal(err)
	}
	pay, u, err := alice.Pay(s, na, to.Address, 30, wallet.PayOptions{Credits: []uint64{0}})
	if err != nil || u != nil || len(pay.Legs) != 1 {
		t.Fatalf("pay: %+v %+v %v", pay, u, err)
	}
	if st, err := na.Payment(id, 0, pay.Legs[0].TID); err != nil || !st.Pending || st.Selected {
		t.Fatalf("pending payment: %+v %v", st, err)
	}
	build(0)

	if err := bob.WatchCredits(s, 0); err != nil {
		t.Fatal(err)
	}
	a.connect(b)
	eventuallyFor(t, 10*time.Second, "bob's wallet on b to read the payment selected", func() bool {
		st, err := nb.Payment(id, 0, pay.Legs[0].TID)
		return err == nil && st.Selected
	}, a, b)
	if bal, err := bob.Balance(s, nb); err != nil || bal[0] != 30 {
		t.Fatalf("bob's balance on b: %v %v", bal, err)
	}
	st, err := cb.Settlement(id, 0, pay.Legs[0].TID, "pool-entry", weight.Zero)
	if err != nil || !st.Selected || st.Settled == nil || !*st.Settled || st.Bar == nil {
		t.Fatalf("b's settlement read: %+v %v", st, err)
	}
	if bal, err := alice.Balance(s, na); err != nil || bal[0] != s.Supply()-30 {
		t.Fatalf("alice's balance after paying: %v %v", bal, err)
	}
}
