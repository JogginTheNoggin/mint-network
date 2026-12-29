package wallet_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

// creditNode is an engineNode that builds pool 0 on the credit path.
type creditNode struct{ *engineNode }

// build builds a credit entry for each credit given and then a pool entry
// of pool 0, all on the credit path.
func (n creditNode) build(t *testing.T, serials ...uint64) {
	t.Helper()
	ctx := context.Background()
	for _, m := range serials {
		ce, _, err := n.e.BuildCreditEntry(ctx, n.s.ID(), n.s.Credit(m), 0, 1<<20)
		if errors.Is(err, engine.ErrNothingToBuild) {
			continue
		}
		must(t, err)
		_, err = n.e.AddCreditEntry(n.s.ID(), ce, creditpool.Sender{})
		must(t, err)
	}
	pe, _, err := n.e.BuildPoolEntry(ctx, n.s.ID(), n.s.PoolID(0), 0, 1<<20)
	must(t, err)
	_, err = n.e.AddPoolPage(n.s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{})
	must(t, err)
}

// S8-04 (G19.1, G19.2): holdings and balances read from the credit chains
// by credit_id; a payment over three credits makes three transactions,
// each held at its credit's head; change goes to an address not used
// before; once built in, the receiver's balance on the credit path is the
// amount.
func TestS804PaymentOverThreeCreditsOnTheCreditPath(t *testing.T) {
	n := creditNode{newNode(t)}
	s, id := n.s, n.s.ID()
	alice, bob := newWallet(t, "alice", wallet.Options{}), newWallet(t, "bob", wallet.Options{})
	for _, m := range []uint64{1, 2, 3} {
		_, err := alice.Claim(s, n, m)
		must(t, err)
	}
	n.build(t, 1, 2, 3)
	bal, err := alice.Balance(s, n)
	must(t, err)
	if bal[1] != 100 || bal[2] != 100 || bal[3] != 100 {
		t.Fatalf("alice's balance on the credit path %v", bal)
	}
	used := map[hash.Hash]bool{}
	for _, m := range []uint64{1, 2, 3} {
		hs, err := n.e.CreditHoldings(id, s.Credit(m))
		must(t, err)
		for _, h := range hs {
			used[h.Portion.Address] = true
		}
	}

	to, _ := bob.NewAddress(s, "")
	p, _, err := alice.Pay(s, n, to.Address, 250, wallet.PayOptions{})
	must(t, err)
	if len(p.Legs) != 3 {
		t.Fatalf("legs %+v: want three, one per credit", p.Legs)
	}
	var sum uint64
	for _, l := range p.Legs {
		sum += l.Amount
		held := false
		for _, it := range n.e.CreditPending(id, s.Credit(l.Serial)) {
			held = held || it.TID == l.TID
		}
		if !held {
			t.Fatalf("leg of credit %d is not held at its credit's head", l.Serial)
		}
		if l.Change > 0 {
			tt, err := tx.Decode(l.Tx)
			must(t, err)
			if c := tt.Outputs[len(tt.Outputs)-1].Address; used[c] || c == to.Address {
				t.Fatal("change went to an address used before")
			}
		}
	}
	if sum != 250 {
		t.Fatalf("legs pay %d", sum)
	}
	n.build(t, 1, 2, 3)
	got := n.e.CreditBalance(id, []series.CreditID{s.Credit(1), s.Credit(2), s.Credit(3)}, func(a hash.Hash) bool { return a == to.Address })
	if got[s.Credit(1)]+got[s.Credit(2)]+got[s.Credit(3)] != 250 {
		t.Fatalf("bob's balance on the credit path %v", got)
	}
	if n.e.CreditPendingLen(id) != 0 {
		t.Fatal("the payment is still pending after it was built in")
	}
}
