package wallet_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

// RED-157 (D239): a payment request with no kind and format (made before
// the address change of D238) or with no policy is refused before any
// payment, so its address, which may be one no key can spend, is never
// paid. A request this release makes carries both, and checks.
func TestBlue054OldRequestsRefused(t *testing.T) {
	bob := newWallet(t, "bob", wallet.Options{})
	req, err := bob.Request(exS, 30, "coffee")
	must(t, err)
	if req.Kind != wallet.RequestFileKind || req.Format != wallet.RequestFormat {
		t.Fatalf("request %+v", req)
	}
	b, err := json.Marshal(req)
	must(t, err)
	var back wallet.Request
	must(t, json.Unmarshal(b, &back))
	if _, err := back.Check(exS); err != nil {
		t.Fatal(err)
	}
	old := req
	old.Kind, old.Format = "", 0
	if _, err := old.Check(exS); !errors.Is(err, wallet.ErrOldRequest) {
		t.Fatalf("a request from before D238: %v", err)
	}
	bare := req
	bare.Policy = nil
	if _, err := bare.Check(exS); err == nil || !strings.Contains(err.Error(), "no policy") {
		t.Fatalf("a request with no policy: %v", err)
	}
	later := req
	later.Format = wallet.RequestFormat + 1
	if _, err := later.Check(exS); err == nil || !strings.Contains(err.Error(), "later release") {
		t.Fatalf("a later request: %v", err)
	}
	other := req
	other.Kind = "poon-payment"
	if _, err := other.Check(exS); err == nil || !strings.Contains(err.Error(), "not a payment request") {
		t.Fatalf("another kind: %v", err)
	}
}
