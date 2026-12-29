package rpc_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// GUI ORANGE-029 (D230): the address view prints a page of holdings on
// request, with the count and the balance still over every holding. Read
// on the credit path since CO-12a removed the pool-wide address read.
func TestAddressHoldingsPage(t *testing.T) {
	f := newFixture(t)
	k := f.k
	id := f.s.ID()
	for _, serial := range []uint64{4, 5, 6} {
		_, err := f.c.SubmitTx(k.Claim(serial, P("alice", 100)))
		must(t, err)
		_, err = f.c.BuildCredit(id, serial, 0)
		must(t, err)
	}
	_, err := f.c.BuildPool(id, 1, 0)
	must(t, err)
	q := rpc.CreditAddressQuery{Series: &id, Address: k.Addr("alice"), Serials: []uint64{4, 5, 6}}
	all, err := f.c.CreditAddress(q)
	must(t, err)
	if len(all.Holdings) != 3 || all.HoldingsCount != 3 || all.Balance != 300 {
		t.Fatalf("all holdings: %d listed, count %d, balance %d", len(all.Holdings), all.HoldingsCount, all.Balance)
	}
	q.Holdings = 2
	page, err := f.c.CreditAddress(q)
	must(t, err)
	if len(page.Holdings) != 2 || page.HoldingsCount != 3 || page.Balance != 300 || page.Holdings[0] != all.Holdings[0] {
		t.Fatalf("a page of 2: %d listed, count %d, balance %d", len(page.Holdings), page.HoldingsCount, page.Balance)
	}
}
