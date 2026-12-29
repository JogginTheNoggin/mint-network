package rpc_test

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// S8-07 (G19.5, PoO 17.6, D377): the credit chain read and the credit
// proof a wallet keeps and hands on. A payment made and built on the node
// is in the credit chain; the credit proof checks with the series alone
// and shows the receiver's portion; it carries the pool entries below the
// proved one back to an anchor with their work (Black's R69 D note); with
// back all it reaches the pool root, so the anchor needs no trust; a
// trusted pool entry is found on the chain and the work counted above it.
// Every forgery fails: a credit entry dropped, swapped or edited, a pool
// entry dropped or edited, another anchor, a trusted entry not on the
// chain.
func TestS807CreditProofsCarryTheChainAndWhatPlacesThePoolEntry(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	h := f.s.Hash()

	// Before anything: the chain is the credit root, and no proof exists.
	r, err := f.c.CreditChain(id, 5)
	if err != nil || r.Head != credit.Root(h, f.s.PoolID(1), 5) || r.Root != r.Head || len(r.Entries) != 0 {
		t.Fatalf("an empty credit: %+v %v", r, err)
	}
	if _, err := f.c.CreditProof(id, 5, creditpool.BackWindow); code(err) != rpc.CodeNotFound {
		t.Fatalf("no pool entry yet: %v", err)
	}

	claim := f.k.Claim(5, P("alice", 100))
	if _, err := f.c.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	ce1, err := f.c.BuildCredit(id, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	pe1, err := f.c.BuildPool(id, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	// The pool-wide pending pool still holds the claim, so the payment
	// goes to the pending set per credit directly, as the credit-path
	// tests do while the pool-wide pending pool runs (D524).
	pay := f.k.Spend(5, []testutil.In{f.k.Out(claim, 0, "alice")}, P("bob", 30), P("alice", 70))
	if _, err := f.n.Engine().HoldCreditTx(id, pay, true); err != nil {
		t.Fatal(err)
	}
	ce2, err := f.c.BuildCredit(id, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildPool(id, 1, 0); err != nil {
		t.Fatal(err)
	}
	// A third pool entry, for credit 6, so credit 5's proof hangs below it.
	if _, err := f.c.SubmitTx(f.k.Claim(6, P("carol", 100))); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildCredit(id, 6, 0); err != nil {
		t.Fatal(err)
	}
	pe3, err := f.c.BuildPool(id, 1, 0)
	if err != nil {
		t.Fatal(err)
	}

	r, err = f.c.CreditChain(id, 5)
	if err != nil || r.Head != ce2.Hash || len(r.Entries) != 2 || r.CreditID != f.s.PoolID(1).String()+"/5" {
		t.Fatalf("the credit chain: %+v %v", r, err)
	}
	for i, want := range []hash.Hash{ce1.Hash, ce2.Hash} {
		b, _ := hex.DecodeString(r.Entries[i])
		e, err := credit.Decode(b)
		if err != nil || e.Hash(f.s) != want {
			t.Fatalf("chain entry %d: %v", i, err)
		}
	}

	cp, err := f.c.CreditProof(id, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if cp.Kind != rpc.CreditProofKind || cp.Format != 1 || cp.Head.Format != 1 || cp.Head.Proof.PoolEntry != pe3.Hash || len(cp.Below) != 1 || len(cp.Chain) != 2 {
		t.Fatalf("the credit proof: %+v", cp)
	}
	chk, err := rpc.CheckCreditProof(f.s, cp, hash.Hash{})
	if err != nil {
		t.Fatalf("the credit proof does not check: %v", err)
	}
	if chk.Head != ce2.Hash || chk.CreditEntries != 2 || chk.ReachesPoolRoot || chk.AnchorTrusted || chk.PoolEntries != 2 || !chk.Includes(pay.TID(h)) || chk.Includes(hash.Hash{9}) {
		t.Fatalf("checked: %+v", chk)
	}
	if chk.Anchor != pe1.Hash {
		t.Fatalf("one below the tip hangs from the first pool entry: %s", chk.Anchor)
	}
	var bob uint64
	for _, x := range chk.Holdings {
		if x.Address == f.k.Addr("bob") {
			bob += x.Amount
		}
	}
	if bob != 30 || len(chk.Holdings) != 2 {
		t.Fatalf("the holdings at the head: %+v", chk.Holdings)
	}
	want := weight.OfStrength(cp.Head.Proof.PoolEntry.Strength())
	b0, _ := hex.DecodeString(cp.Below[0])
	e0, _ := poolentry.Decode(b0)
	want = want.Add(weight.OfStrength(e0.Hash(h).Strength()))
	if chk.Work.Cmp(want) != 0 {
		t.Fatalf("work %s, want %s", chk.Work, want)
	}

	// Back all reaches the pool root: nothing to trust about the anchor.
	all, err := f.c.CreditProof(id, 5, creditpool.BackAll)
	if err != nil || len(all.Below) != 2 {
		t.Fatalf("back all: %d %v", len(all.Below), err)
	}
	ca, err := rpc.CheckCreditProof(f.s, all, hash.Hash{})
	if err != nil || !ca.ReachesPoolRoot || ca.PoolEntries != 3 || ca.Anchor != poolentry.Root(h, f.s.PoolID(1)) {
		t.Fatalf("to the root: %+v %v", ca, err)
	}
	// A trusted pool entry on the chain: the work counts above it.
	ct, err := rpc.CheckCreditProof(f.s, all, pe1.Hash)
	if err != nil || !ct.AnchorTrusted || ct.Anchor != pe1.Hash || ct.PoolEntries != 2 || ct.Work.Cmp(want) != 0 {
		t.Fatalf("trusting the first pool entry: %+v %v", ct, err)
	}
	if _, err := rpc.CheckCreditProof(f.s, cp, hash.Hash{7}); !errors.Is(err, rpc.ErrProofAnchor) {
		t.Fatalf("a trusted entry not on the chain: %v", err)
	}

	forge := func(name string, edit func(*rpc.CreditProof)) {
		t.Helper()
		x := all
		x.Below, x.Chain = slices.Clone(all.Below), slices.Clone(all.Chain)
		edit(&x)
		if _, err := rpc.CheckCreditProof(f.s, x, hash.Hash{}); err == nil {
			t.Errorf("%s checked", name)
		}
	}
	forge("a credit entry dropped", func(x *rpc.CreditProof) { x.Chain = x.Chain[1:] })
	forge("the last credit entry dropped", func(x *rpc.CreditProof) { x.Chain = x.Chain[:1] })
	forge("credit entries swapped", func(x *rpc.CreditProof) { x.Chain[0], x.Chain[1] = x.Chain[1], x.Chain[0] })
	forge("a credit entry edited", func(x *rpc.CreditProof) { x.Chain[1] = flipNonce(t, x.Chain[1], true) })
	forge("a pool entry below dropped", func(x *rpc.CreditProof) { x.Below = x.Below[1:] })
	forge("a pool entry below edited", func(x *rpc.CreditProof) { x.Below[0] = flipNonce(t, x.Below[0], false) })
	forge("another anchor", func(x *rpc.CreditProof) { x.Anchor = hash.Hash{1} })
	forge("bad hex", func(x *rpc.CreditProof) { x.Chain[0] = "zz" })
	forge("another series", func(x *rpc.CreditProof) { x.Series = hash.Hash{1} })
	forge("another kind", func(x *rpc.CreditProof) { x.Kind = "poon-payment" })
	forge("another head", func(x *rpc.CreditProof) { x.Head.Proof.Head = ce1.Hash })
}

// flipNonce changes the nonce of a credit or pool entry's byte form, so
// its hash changes (and, almost surely, falls under the minimum strength).
func flipNonce(t *testing.T, x string, isCredit bool) string {
	t.Helper()
	b, err := hex.DecodeString(x)
	if err != nil {
		t.Fatal(err)
	}
	if isCredit {
		e, err := credit.Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		e.Nonce++
		return hex.EncodeToString(e.Encode())
	}
	e, err := poolentry.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	e.Nonce++
	return hex.EncodeToString(e.Encode())
}

// RED-214 carried to credit proofs (C41.2): the view token reaches back
// at most credit.proof_window pool entries, and never to the pool root;
// the full token reaches the root.
func TestS807TheViewTokenReachesBackWithinTheProofWindow(t *testing.T) {
	s, k, full, view := viewFixture(t, 1)
	id := s.ID()
	for serial := uint64(5); serial <= 7; serial++ {
		if _, err := full.SubmitTx(k.Claim(serial, P("alice", 100))); err != nil {
			t.Fatal(err)
		}
		if _, err := full.BuildCredit(id, serial, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := full.BuildPool(id, 1, 0); err != nil {
			t.Fatal(err)
		}
	}
	cp, err := view.CreditProof(id, 5, creditpool.BackWindow)
	if err != nil || len(cp.Below) != 1 {
		t.Fatalf("the node's own window: %d %v", len(cp.Below), err)
	}
	for _, back := range []int{2, creditpool.BackAll} {
		if _, err := view.CreditProof(id, 5, back); code(err) != rpc.CodeForbidden || !strings.Contains(err.Error(), "credit.proof_window") {
			t.Fatalf("back %d, view token: %v", back, err)
		}
	}
	all, err := full.CreditProof(id, 5, creditpool.BackAll)
	if err != nil || len(all.Below) != 2 {
		t.Fatalf("the full token to the root: %d %v", len(all.Below), err)
	}
	if c, err := rpc.CheckCreditProof(s, all, hash.Hash{}); err != nil || !c.ReachesPoolRoot {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := view.CreditChain(id, 5); err != nil {
		t.Fatalf("the view token reads the credit chain: %v", err)
	}
}

// W-67 (D377): a proof file carries a format number; a missing or other
// format, or another kind, is refused with a clear message before the
// strict decode, so a field a later format adds never fails as a bare
// unknown field.
func TestW67ProofFilesCarryAFormatNumber(t *testing.T) {
	good, err := json.Marshal(rpc.HeadProof{Format: rpc.HeadProofFormat})
	if err != nil {
		t.Fatal(err)
	}
	hp, cp, err := rpc.DecodeProof(good)
	if err != nil || hp == nil || cp != nil || hp.Format != 1 {
		t.Fatalf("format 1: %+v %+v %v", hp, cp, err)
	}
	for name, b := range map[string]string{
		"none":         `{"series":"` + hash.Hash{}.String() + `","later":1}`,
		"format 2":     `{"format":2,"series":"` + hash.Hash{}.String() + `","later":1}`,
		"credit, none": `{"kind":"poon-credit-proof","later":1}`,
		"credit, 2":    `{"kind":"poon-credit-proof","format":2,"later":1}`,
	} {
		_, _, err := rpc.DecodeProof([]byte(b))
		if !errors.Is(err, rpc.ErrProofFormat) || strings.Contains(err.Error(), "unknown field") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, _, err := rpc.DecodeProof([]byte(`{"kind":"poon-payment","format":1}`)); !errors.Is(err, rpc.ErrProofKind) {
		t.Errorf("another kind: %v", err)
	}
	// Format 1 with a field this release does not know is still refused,
	// by the strict decode.
	var m map[string]any
	if err := json.Unmarshal(good, &m); err != nil {
		t.Fatal(err)
	}
	m["later"] = 1
	b, _ := json.Marshal(m)
	if _, _, err := rpc.DecodeProof(b); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Errorf("an unknown field in format 1: %v", err)
	}
}
