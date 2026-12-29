package wallet_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

// buildIn builds credit m's credit entry and then its pool's pool entry
// on n's credit path.
func (n creditNode) buildIn(t *testing.T, m uint64) {
	t.Helper()
	ctx := context.Background()
	ce, _, err := n.e.BuildCreditEntry(ctx, n.s.ID(), n.s.Credit(m), 0, 1<<20)
	must(t, err)
	_, err = n.e.AddCreditEntry(n.s.ID(), ce, creditpool.Sender{})
	must(t, err)
	pe, _, err := n.e.BuildPoolEntry(ctx, n.s.ID(), n.s.PoolID(n.s.PoolOf(m)), 0, 1<<20)
	must(t, err)
	_, err = n.e.AddPoolPage(n.s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{})
	must(t, err)
}

// S8-05 (G19.3, D370), claims on the credit path. Batch 0 is closed, its
// claim address one of Alice's keys; batch 1 is open. Alice's wallet
// claims credit 0 to the claim address, in one output signed by its key,
// and Bob's wallet, which holds no key for it, is refused before anything
// is sent. An open claim takes any outputs (credit 5, split two ways).
// RK5.3: a closed claim with two outputs, or with its one output
// elsewhere, is refused, and an open claim of a credit someone holds is
// refused.
func TestS805OpenAndClosedClaimsOnTheCreditPath(t *testing.T) {
	p := testutil.ExplicitParams(1, 2, 4)
	s := testutil.MustSeries(p)
	alice, bob := newWallet(t, "alice", wallet.Options{}), newWallet(t, "bob", wallet.Options{})
	claims, err := alice.NewAddress(s, "claims of batch 0")
	must(t, err)
	b0, err := s.NextBatch(1, p.Issuer, claims.Address)
	must(t, err)
	_, err = s.AddRelease(testutil.SignBatch(s, b0, "issuer"))
	must(t, err)
	b1, err := s.NextBatch(1, p.Issuer, hash.Zero)
	must(t, err)
	_, err = s.AddRelease(testutil.SignBatch(s, b1, "issuer"))
	must(t, err)
	n := creditNode{newNodeFor(t, s)}
	id := s.ID()

	// Closed: Bob is refused, Alice claims to the claim address.
	if _, err := bob.Claim(s, n, 0); !errors.Is(err, wallet.ErrClosedBatch) {
		t.Fatalf("bob's closed claim: %v", err)
	}
	sent, err := alice.Claim(s, n, 0)
	must(t, err)
	if sent.To != claims.Address {
		t.Fatal("alice's closed claim does not pay the claim address")
	}
	n.buildIn(t, 0)
	hs, err := n.e.CreditHoldings(id, s.Credit(0))
	must(t, err)
	if len(hs) != 1 || hs[0].Portion.Address != claims.Address || hs[0].Portion.Amount != s.Supply() {
		t.Fatalf("credit 0 holdings %+v", hs)
	}
	// A fresh address after it is not the claim address again.
	o, err := alice.NewAddress(s, "next")
	must(t, err)
	if o.Address == claims.Address {
		t.Fatal("the claim address was given out again")
	}

	k := testutil.NewKeys(s)
	half := s.Supply() / 2
	for name, c := range map[string]*tx.Tx{
		"closed, two outputs":    k.Claim(1, testutil.P("A", half), testutil.P("B", s.Supply()-half)),
		"closed, paid elsewhere": k.Claim(2, testutil.P("A", s.Supply())),
		"claim of a credit held": k.Claim(0, testutil.P("A", s.Supply())),
	} {
		if _, err := n.e.HoldCreditTx(id, c, false); err == nil {
			t.Errorf("%s was held", name)
		}
	}
	if _, err := n.e.HoldCreditTx(id, k.Claim(1, testutil.P("A", half), testutil.P("B", s.Supply()-half)), false); !errors.Is(err, tx.ErrClosedClaim) {
		t.Errorf("closed with two outputs: %v, want ErrClosedClaim", err)
	}

	// Open: any outputs; Alice's wallet claims credit 4 to a fresh address.
	split := k.Claim(5, testutil.P("A", half), testutil.P("B", s.Supply()-half))
	_, err = n.e.HoldCreditTx(id, split, false)
	must(t, err)
	n.buildIn(t, 5)
	hs, err = n.e.CreditHoldings(id, s.Credit(5))
	must(t, err)
	if len(hs) != 2 {
		t.Fatalf("open split claim holdings %+v", hs)
	}
	if _, err := n.e.HoldCreditTx(id, k.Claim(5, testutil.P("C", s.Supply())), false); err == nil {
		t.Fatal("an open claim of a credit held was held")
	}
	sent, err = alice.Claim(s, n, 4)
	must(t, err)
	if sent.To == claims.Address {
		t.Fatal("an open claim reused the claim address")
	}
	n.buildIn(t, 4)
	if _, err := bob.Claim(s, n, 4); err == nil {
		t.Fatal("bob's claim of a credit alice holds was taken")
	}
}
