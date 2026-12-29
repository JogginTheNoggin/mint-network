package wallet_test

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

// RK5.4 (S8-07, G19.6, D379): a payment file names the credit each leg is
// signed for, and a payload signed for one credit is refused on another:
// a leg whose credit_id is not its transaction's is refused before any
// signing, and a signature gathered for credit A, moved into the same
// payment on credit B, is refused by poon sign (SignWith), by a
// co-signing wallet and on submit, naming the credit, because the tid it
// signed covers credit_id. A leg written before credit_id was added
// still signs.
func TestRK54APayloadSignedForOneCreditIsRefusedOnAnother(t *testing.T) {
	s := testutil.MustSeries(testutil.ExampleParams())
	h := s.Hash()
	alg := policy.AlgEd25519
	seed := make([]byte, policy.SeedSize)
	rand.Read(seed)
	a, _ := policy.NewSigner(alg, seed)
	rand.Read(seed)
	b, _ := policy.NewSigner(alg, seed)
	shared := policy.ThresholdParams{K: 2, Keys: []policy.Key{{Alg: alg, Public: a.Public()}, {Alg: alg, Public: b.Public()}}}.Policy()
	sid := s.ID()
	var pool hash.Hash
	rand.Read(pool[:])
	var in hash.Hash
	rand.Read(in[:])
	leg := func(serial uint64, withID bool) wallet.UnsignedLeg {
		m := series.CreditID{Pool: pool, Serial: serial}
		tt := &tx.Tx{Credit: m, Inputs: []tx.Input{{TID: in}}, Outputs: []tx.Output{{Amount: 1}}, Witnesses: []policy.Witness{{Policy: shared}}}
		l := wallet.UnsignedLeg{Serial: serial, Pool: pool, Tx: tt.Encode(), Inputs: []wallet.PartialWitness{{Policy: shared.Encode()}}}
		if withID {
			l.CreditID = wallet.CreditIDText(m)
		}
		return l
	}
	file := func(l wallet.UnsignedLeg) *wallet.Unsigned {
		b, _ := json.Marshal(wallet.Unsigned{Kind: wallet.PaymentFileKind, Format: wallet.PaymentFormat, Series: sid, Hash: s.Params().HashID.Name(), Legs: []wallet.UnsignedLeg{l}})
		var u wallet.Unsigned
		if err := json.Unmarshal(b, &u); err != nil {
			t.Fatal(err)
		}
		return &u
	}

	// Signed for credit 1 by a.
	u1 := file(leg(1, true))
	if n, err := wallet.SignWith(u1, h, alg, a); err != nil || n != 1 {
		t.Fatalf("signing credit 1: %d %v", n, err)
	}
	// The same payment on credit 2, carrying a's signature for credit 1.
	moved := leg(2, true)
	moved.Inputs = u1.Legs[0].Inputs
	u2 := file(moved)
	if _, err := wallet.SignWith(u2, h, alg, b); !errors.Is(err, wallet.ErrOtherCredit) {
		t.Fatalf("poon sign on credit 2 with credit 1's signature: %v", err)
	}
	// A leg that says credit 1 but holds credit 2's transaction.
	lied := leg(2, true)
	lied.CreditID = wallet.CreditIDText(series.CreditID{Pool: pool, Serial: 1})
	lied.Serial = 2
	if _, err := file(lied).DecodeLeg(0); !errors.Is(err, wallet.ErrOtherCredit) {
		t.Fatalf("a leg naming another credit: %v", err)
	}
	// Signed in full for credit 1, the payment finishes and verifies.
	if n, err := wallet.SignWith(u1, h, alg, b); err != nil || n != 1 {
		t.Fatalf("b on credit 1: %d %v", n, err)
	}
	ft, err := u1.Legs[0].Finish()
	if err != nil {
		t.Fatal(err)
	}
	reg := policy.Default()
	typ, _ := reg.Type(ft.Witnesses[0].Policy.Type)
	if err := typ.Satisfy(reg, ft.Witnesses[0].Policy.Params, ft.Witnesses[0].Data, policy.Message(ft.TID(h))); err != nil {
		t.Fatalf("credit 1's witness: %v", err)
	}
	// Its finished witness, put on credit 2's transaction, does not verify.
	t2, _ := tx.Decode(leg(2, true).Tx)
	if err := typ.Satisfy(reg, ft.Witnesses[0].Policy.Params, ft.Witnesses[0].Data, policy.Message(t2.TID(h))); err == nil {
		t.Fatal("credit 1's witness verified on credit 2")
	}
	// A leg from before credit_id still signs.
	old := file(leg(3, false))
	if n, err := wallet.SignWith(old, h, alg, a); err != nil || n != 1 {
		t.Fatalf("an old leg: %d %v", n, err)
	}
	// A co-signing wallet refuses the moved signature too.
	w := newWallet(t, "cosigner", wallet.Options{})
	if _, err := w.Cosign(s, u2); !errors.Is(err, wallet.ErrOtherCredit) {
		t.Fatalf("cosign with credit 1's signature on credit 2: %v", err)
	}
	if _, err := w.Cosign(s, u1); err != nil {
		t.Fatalf("cosign on credit 1, signed for credit 1: %v", err)
	}
}

// RK5.5 (S8-07, Q4, G2.4, D378): the wallet's tags are "PO-" from file
// format 2. A format 1 wallet with a sealed seed is refused with a clear
// message that holds no secret; a watch-only format 1 wallet (no seed,
// no derived key) is read and written back as format 2; a later format
// is refused; and the same seed gives none of the old tag's keys, so no
// key is reused across the tags.
func TestRK55WalletsFromBeforeTheTagChange(t *testing.T) {
	seed := make([]byte, wallet.SeedSize)
	rand.Read(seed)
	w := newWallet(t, "new", wallet.Options{Seed: seed})
	b, err := os.ReadFile(w.Path())
	must(t, err)
	var f map[string]any
	must(t, json.Unmarshal(b, &f))
	if f["format"] != float64(2) {
		t.Fatalf("a new wallet is format %v", f["format"])
	}

	// The same seed under the old tag: none of its keys is the wallet's.
	old := map[string]bool{}
	for i := uint32(0); i < 40; i++ {
		m := hmac.New(sha256.New, seed)
		m.Write([]byte("PoON-wallet-ed25519-v1"))
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], i)
		m.Write(n[:])
		s, err := policy.NewSigner(policy.AlgEd25519, m.Sum(nil))
		must(t, err)
		old[string(s.Public())] = true
	}
	for _, k := range w.Keys() {
		if old[string(k.Public)] {
			t.Fatalf("key %d is the old tag's", k.Index)
		}
	}

	// Format 1 with a seed: refused, naming what to do, with no secret.
	f["format"] = 1
	b1, _ := json.Marshal(f)
	p1 := filepath.Join(t.TempDir(), "old.json")
	must(t, os.WriteFile(p1, b1, 0o600))
	_, err = wallet.Open(p1)
	if !errors.Is(err, wallet.ErrOldWallet) || !strings.Contains(err.Error(), "poon wallet create") {
		t.Fatalf("a format 1 wallet: %v", err)
	}
	sealed, _ := f["sealed"].(string)
	if sealed == "" || strings.Contains(err.Error(), sealed) || strings.Contains(err.Error(), hex.EncodeToString(seed)) {
		t.Fatalf("the error shows a secret: %v", err)
	}
	// Format 1 holding derived keys but no seal is refused too.
	delete(f, "sealed")
	b1, _ = json.Marshal(f)
	must(t, os.WriteFile(p1, b1, 0o600))
	if _, err := wallet.Open(p1); !errors.Is(err, wallet.ErrOldWallet) {
		t.Fatalf("format 1 with keys: %v", err)
	}

	// Watch-only format 1: read as format 2 and written so.
	pw := filepath.Join(t.TempDir(), "watch.json")
	must(t, os.WriteFile(pw, []byte(`{"format":1,"watch_only":true,"kdf":{},"sealed":"","keys":[],"gap":20,"later":"kept"}`), 0o600))
	ww, err := wallet.Open(pw)
	if err != nil || !ww.WatchOnly() {
		t.Fatalf("a watch-only format 1 wallet: %v", err)
	}
	must(t, ww.Save())
	bw, _ := os.ReadFile(pw)
	var fw map[string]any
	must(t, json.Unmarshal(bw, &fw))
	if fw["format"] != float64(2) || fw["later"] != "kept" {
		t.Fatalf("saved: %s", bw)
	}

	// A later format.
	f["format"] = 3
	b3, _ := json.Marshal(f)
	must(t, os.WriteFile(p1, b3, 0o600))
	if _, err := wallet.Open(p1); err == nil || errors.Is(err, wallet.ErrOldWallet) || !strings.Contains(err.Error(), "format 3") {
		t.Fatalf("format 3: %v", err)
	}
}
