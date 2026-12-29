package rpc_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-04 and S8-14 over the interface (D388, D390): a payment whose
// inputs only the credit path holds is taken by POST /v1/tx with
// credit_only set and forward unset, and GET /v1/credit/address reads it
// by credit; bad input to the read is refused before any read (RK13.2).
func TestS814SubmitCreditOnlyAndReadTheAddressByCredit(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	claim := f.k.Claim(5, P("alice", 100))
	if _, err := f.c.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildCredit(id, 5, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildPool(id, 1, 0); err != nil {
		t.Fatal(err)
	}
	pay := f.k.Spend(5, []testutil.In{f.k.Out(claim, 0, "alice")}, P("bob", 30), P("alice", 70))
	r, err := f.c.SubmitTx(pay)
	if err != nil || !r.Forward {
		t.Fatalf("submit: %+v, %v", r, err)
	}
	bob := f.k.Addr("bob")
	a, err := f.c.CreditAddress(rpc.CreditAddressQuery{Series: &id, Address: bob})
	if err != nil || a.Balance != 0 || len(a.Pending) != 1 || a.Pending[0].Received != 30 || a.Pending[0].Serial != 5 {
		t.Fatalf("bob before the build: %+v, %v", a, err)
	}
	if _, err := f.c.BuildCredit(id, 5, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildPool(id, 1, 0); err != nil {
		t.Fatal(err)
	}
	a, err = f.c.CreditAddress(rpc.CreditAddressQuery{Series: &id, Address: bob, Serials: []uint64{5}})
	if err != nil || a.Balance != 30 || a.Credits["5"] != 30 || a.HoldingsCount != 1 || a.Holdings[0].CreditID == "" {
		t.Fatalf("bob after the build: %+v, %v", a, err)
	}
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	for _, q := range []string{
		"id=" + bob.String() + "&serial=x",
		"id=" + bob.String() + "&credits=" + strconv.Itoa(engine.MaxAddressCredits+1),
		"id=" + bob.String() + "&credits=-1",
		"id=" + bob.String() + "&holdings=-1",
		"id=nothex",
	} {
		if got := raw(t, f, "GET", "/v1/credit/address?series="+id.String()+"&"+q, tok, ""); got != http.StatusBadRequest {
			t.Fatalf("%s: status %d", q, got)
		}
	}
}
