package rpc_test

import (
	"context"
	"encoding/hex"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-213 (BLUE-097, Black C41.1), Red's "Test to keep": a head proof on
// a made-up pool entry (a fresh head table with a made-up head, any
// previous, no credit entries, nonce 0) fails CheckHeadProof when the
// series' minimum entry strength is above the pool entry's strength
// (poolentry.CheckForm's rule, ErrWeak), and a proof on a pool entry
// ground to that strength still checks.
func TestBlue097AForgedPoolEntryUnderTheMinimumStrengthFails(t *testing.T) {
	pr := testutil.ExampleParams()
	pr.MinEntryStrength = 8
	s := testutil.MustSeries(pr)
	sh := s.Hash()
	k := uint64(1)
	_, last := s.PoolRange(k)
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	heads.Set(last, hash.Hash{0xde, 0xad, 0xbe, 0xef})
	proofOn := func(e *poolentry.Entry) rpc.HeadProof {
		sib, _ := heads.Proof(last)
		head, _ := heads.Head(last)
		return rpc.HeadProof{Series: s.ID(), PoolEntry: hex.EncodeToString(e.Encode()),
			Proof: poolentry.Proof{Pool: s.PoolID(k), Serial: last, PoolEntry: e.Hash(sh), Head: head, Siblings: sib}}
	}
	forged := &poolentry.Entry{Pool: s.PoolID(k), Previous: hash.Hash{1}, HeadRoot: heads.Root()}
	for forged.Hash(sh).Strength() >= s.MinEntryStrength() {
		forged.Nonce++ // Red's nonce 0, unless it happens to reach 8
	}
	if _, err := rpc.CheckHeadProof(s, proofOn(forged)); !errors.Is(err, poolentry.ErrWeak) {
		t.Fatalf("a made-up pool entry under the minimum strength: %v, want ErrWeak", err)
	}
	ground, _, err := poolentry.Grind(context.Background(), s, &poolentry.Entry{Pool: s.PoolID(k), Previous: hash.Hash{1}, HeadRoot: heads.Root()}, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if e, err := rpc.CheckHeadProof(s, proofOn(ground)); err != nil || e.HeadRoot != heads.Root() {
		t.Fatalf("a pool entry at the minimum strength: %v", err)
	}
}

// viewFixture is a node following pool 1 of the example series with
// credit.proof_window set to window, and clients with the full and the
// view token.
func viewFixture(t *testing.T, window int) (s *series.Series, k *testutil.Keys, full, view *rpc.Client) {
	t.Helper()
	dir := t.TempDir()
	s = writePolicy(t, dir, "off")
	path := filepath.Join(dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	p.Credit.ProofWindow = window
	if err := nodepolicy.Save(path, p); err != nil {
		t.Fatal(err)
	}
	n, err := node.Open(dir, node.Options{})
	if err != nil {
		t.Fatal(err)
	}
	tok, err := rpc.LoadOrCreateToken(dir)
	if err != nil {
		t.Fatal(err)
	}
	vt := strings.Repeat("7", 64)
	h := rpc.NewHandler(n, tok)
	h.SetViewToken(vt)
	srv := httptest.NewServer(h)
	t.Cleanup(func() { srv.Close(); n.Close() })
	addr := strings.TrimPrefix(srv.URL, "http://")
	return s, testutil.NewKeys(s), rpc.NewClient(addr, tok), rpc.NewClient(addr, vt)
}

// RED-214 (BLUE-097, Black C41.2): the view token is served a head proof
// only as of the selected tip or one of the last credit.proof_window pool
// entries below it, and refused with a clear error past that; the full
// token is served as of any held pool entry, the same proof the view
// token got there while it was in reach.
func TestBlue097TheViewTokenIsServedWithinTheProofWindow(t *testing.T) {
	s, k, full, view := viewFixture(t, 1)
	id := s.ID()
	var pes []hash.Hash
	for serial := uint64(5); serial <= 7; serial++ {
		if _, err := full.SubmitTx(k.Claim(serial, P("alice", 100))); err != nil {
			t.Fatal(err)
		}
		if _, err := full.BuildCredit(id, serial, 0); err != nil {
			t.Fatal(err)
		}
		pe, err := full.BuildPool(id, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		pes = append(pes, pe.Hash)
	}
	// While pool entry 2 is one below the tip, the view token has it.
	inReach, err := view.HeadProof(id, 5, pes[1])
	if err != nil {
		t.Fatalf("one below the tip, window 1: %v", err)
	}
	if _, err := view.HeadProof(id, 5, hash.Hash{}); err != nil {
		t.Fatalf("the tip: %v", err)
	}
	_, err = view.HeadProof(id, 5, pes[0])
	if code(err) != rpc.CodeForbidden || !strings.Contains(err.Error(), "credit.proof_window") {
		t.Fatalf("two below the tip, window 1, view token: %v", err)
	}
	old, err := full.HeadProof(id, 5, pes[0])
	if err != nil {
		t.Fatalf("the full token, two below the tip: %v", err)
	}
	if _, err := rpc.CheckHeadProof(s, old); err != nil {
		t.Fatal(err)
	}
	again, err := full.HeadProof(id, 5, pes[1])
	if err != nil || !reflect.DeepEqual(again, inReach) {
		t.Fatalf("the full token's proof differs from the view token's: %+v %v", again, err)
	}
	if _, err := view.HeadProof(id, 5, hash.Hash{7}); code(err) != rpc.CodeNotFound {
		t.Fatalf("a pool entry not held: %v", err)
	}
}
