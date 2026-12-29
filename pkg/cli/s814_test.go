package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-14 (G22.3, D373, D389): the wallet's balance and status and poon pay
// read holdings and payments from each credit's chain by credit_id, so
// what the credit-path builder built counts with no pool-wide entry. The
// pool-wide read and its -credit-path flag went in CO-12a: the flag is an
// unknown flag (D597). A payment whose inputs only the credit path holds
// is taken there alone (D388) and built in by the credit path, and poon
// address reads it by credit (D390).
func TestS814WalletAndPayReadTheCreditPath(t *testing.T) {
	createIterations = 1
	defer func() { createIterations = 0 }()
	t.Setenv("POON_PASSPHRASE", "pw")
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, filepath.Join(root, "policies", "default"))
	defer stop()
	aw := append([]string{"-wallet", filepath.Join(root, "w.json")}, r...)
	cli(t, nil, append([]string{"wallet", "create"}, aw...)...)
	cli(t, nil, append([]string{"wallet", "claim", "-serial", "5"}, aw...)...)
	cli(t, nil, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	cli(t, nil, append([]string{"build", "pool", "-pool", "1"}, r...)...)

	type balance struct {
		Credits map[string]uint64
		Total   uint64
	}
	var cred balance
	cli(t, &cred, append([]string{"wallet", "balance"}, aw...)...)
	if cred.Total == 0 || cred.Credits["5"] != cred.Total {
		t.Fatalf("balance on the credit path %+v", cred)
	}
	if _, err := runErr(append([]string{"wallet", "balance", "-credit-path=false"}, aw...)...); err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
		t.Fatalf("wallet balance -credit-path=false: %v", err)
	}
	var rows []sentStatus
	cli(t, &rows, append([]string{"wallet", "status"}, aw...)...)
	if len(rows) != 1 || !rows[0].Claim || len(rows[0].Legs) != 1 || rows[0].Legs[0].State != "selected" || rows[0].Legs[0].Entry == nil {
		t.Fatalf("status on the credit path: %+v", rows)
	}

	// The wallet pays from what only the credit path holds: taken, and
	// selected once the credit path builds it in.
	to := strings.Repeat("cd", 32)
	cli(t, nil, append([]string{"wallet", "pay", "-to", to, "-amount", "5"}, aw...)...)
	cli(t, nil, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	cli(t, nil, append([]string{"build", "pool", "-pool", "1"}, r...)...)
	rows = nil
	cli(t, &rows, append([]string{"wallet", "status"}, aw...)...)
	if len(rows) != 2 || rows[1].Claim || len(rows[1].Legs) != 1 || rows[1].Legs[0].State != "selected" {
		t.Fatalf("status of the payment: %+v", rows)
	}

	// poon pay with a key: the pool-wide ledger holds nothing of credit 6,
	// the credit path does, and no pool-wide entry is built.
	seed := seedFile(t, strings.Repeat("a1", 32))
	cli(t, nil, append([]string{"claim", "-seed-file", seed, "-serial", "6"}, r...)...)
	cli(t, nil, append([]string{"build", "credit", "-serial", "6"}, r...)...)
	cli(t, nil, append([]string{"build", "pool", "-pool", "1"}, r...)...)
	pay := append([]string{"pay", "-seed-file", seed, "-serial", "6", "-to", to, "-amount", "10"}, r...)
	if _, err := runErr(append(pay, "-credit-path=false")...); err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
		t.Fatalf("pay -credit-path=false: %v", err)
	}
	nos := append([]string{"pay", "-seed-file", seed, "-to", to, "-amount", "10"}, r...)
	if _, err := runErr(nos...); err == nil || !strings.Contains(err.Error(), "no -serial was given") || !strings.Contains(err.Error(), "pay with -serial 6") {
		t.Fatalf("pay with no -serial, by credit: %v", err)
	}
	var sent struct {
		TID     hash.Hash
		Forward bool
		// credit_only went with CO-12b (D617): every payment is taken on
		// the credit path.
		CreditOnly *bool `json:"credit_only"`
	}
	cli(t, &sent, pay...)
	if sent.TID.IsZero() || sent.CreditOnly != nil || !sent.Forward {
		t.Fatalf("pay on the credit path: %+v", sent)
	}

	type addr struct {
		Balance  uint64
		Credits  map[string]uint64
		Holdings []struct {
			Serial uint64
			TID    hash.Hash
			Amount uint64
		}
		HoldingsCount int `json:"holdings_count"`
		Pending       []struct {
			Serial   uint64
			TID      hash.Hash
			Received uint64
		}
		CreditsRead int     `json:"credits_read"`
		Next        *uint64 `json:"next"`
	}
	var a addr
	cli(t, &a, append([]string{"address", to, "-serial", "6"}, r...)...)
	if a.Balance != 0 || len(a.Pending) != 1 || a.Pending[0].TID != sent.TID || a.Pending[0].Received != 10 || a.CreditsRead != 1 {
		t.Fatalf("address before the build: %+v", a)
	}
	cli(t, nil, append([]string{"build", "credit", "-serial", "6"}, r...)...)
	cli(t, nil, append([]string{"build", "pool", "-pool", "1"}, r...)...)
	a = addr{}
	cli(t, &a, append([]string{"address", to}, r...)...)
	if a.Balance != 15 || a.Credits["5"] != 5 || a.Credits["6"] != 10 || a.HoldingsCount != 2 || len(a.Pending) != 0 || a.Next != nil {
		t.Fatalf("address by credit: %+v", a)
	}
	a = addr{}
	cli(t, &a, append([]string{"address", to, "-limit", "1", "-holdings", "1"}, r...)...)
	if a.CreditsRead != 1 || a.Next == nil || *a.Next != 6 || a.Balance != 5 || len(a.Holdings) != 1 {
		t.Fatalf("a page of one credit: %+v", a)
	}
	a = addr{}
	cli(t, &a, append([]string{"address", to, "-limit", "1", "-from", "6"}, r...)...)
	if a.CreditsRead != 1 || a.Next != nil || a.Balance != 10 {
		t.Fatalf("the next page: %+v", a)
	}
	a = addr{}
	cli(t, &a, append([]string{"address", to}, r...)...)
	if a.Balance != 15 || a.HoldingsCount != 2 {
		t.Fatalf("address with no flag: %+v", a)
	}
	for _, bad := range [][]string{{"-below", "3"}, {"-pool", "1"}, {"-from", "6", "-serial", "6"}, {"-limit", "5000"}} {
		if _, err := runErr(append(append([]string{"address", to}, bad...), r...)...); err == nil {
			t.Fatalf("address %v was taken", bad)
		}
	}
	if _, err := runErr(append([]string{"address", to, "-credit-path=false"}, r...)...); err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
		t.Fatalf("address -credit-path=false: %v", err)
	}
}

// S8-14: poon claim refuses, before sending, a claim of a credit in a
// closed batch to any address but the batch's claim address; an open
// batch takes any.
func TestS814ClosedClaimPaysOnlyTheClaimAddress(t *testing.T) {
	p := testutil.ExplicitParams(1, 2, 4)
	s := testutil.MustSeries(p)
	claims := testutil.NewKey(s, "claims").Address
	for _, to := range []hash.Hash{claims, hash.Zero} {
		b, err := s.NextBatch(1, p.Issuer, to)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddRelease(testutil.SignBatch(s, b, "issuer")); err != nil {
			t.Fatal(err)
		}
	}
	other := testutil.NewKey(s, "other").Address
	if err := closedClaim(s, 0, other); err == nil || !strings.Contains(err.Error(), "closed batch") {
		t.Fatalf("closed claim elsewhere: %v", err)
	}
	if err := closedClaim(s, 0, claims); err != nil {
		t.Fatalf("closed claim to the claim address: %v", err)
	}
	if err := closedClaim(s, 4, other); err != nil {
		t.Fatalf("open claim: %v", err)
	}
}
