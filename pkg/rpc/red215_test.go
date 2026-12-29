package rpc_test

import (
	"encoding/hex"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// red215Chain builds credit 5 of f's series with a claim and then n
// payments of alice to herself, one credit entry and one pool entry each,
// and returns the credit entries' hashes, oldest first.
func red215Chain(t *testing.T, f *fixture, n int) []hash.Hash {
	t.Helper()
	id := f.s.ID()
	claim := f.k.Claim(5, P("alice", 100))
	if _, err := f.c.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	var out []hash.Hash
	build := func() {
		ce, err := f.c.BuildCredit(id, 5, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.c.BuildPool(id, 1, 0); err != nil {
			t.Fatal(err)
		}
		out = append(out, ce.Hash)
	}
	build()
	last := claim
	for i := 0; i < n; i++ {
		pay := f.k.Spend(5, []testutil.In{f.k.Out(last, 0, "alice")}, P("alice", 100))
		if _, err := f.n.Engine().HoldCreditTx(id, pay, true); err != nil {
			t.Fatal(err)
		}
		build()
		last = pay
	}
	return out
}

func sameHoldings(a, b []rpc.Holding) bool {
	return slices.EqualFunc(a, b, func(x, y rpc.Holding) bool { return x == y })
}

// RED-215 (D391): a credit proof can start after a since credit entry the
// receiver already trusts. With since in the middle the proof carries only
// the entries after it; alone it is refused, and against the receiver's
// kept proof it gives the same holdings as the full proof. A since not on
// the chain is refused by the node, and a since not on the kept proof's
// chain, a kept proof of another credit or a kept proof that is trimmed
// itself is refused by the check. The proof joined with the kept one checks
// alone, with the same holdings. The full proof from the credit root stays
// the default (Black's R70 D terms).
func TestRED215ProofSinceAKeptEntryGivesTheFullReplaysHoldings(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	es := red215Chain(t, f, 3) // 4 credit entries
	kept, err := f.c.CreditProof(id, 5, creditpool.BackAll)
	if err != nil {
		t.Fatal(err)
	}
	if kept.Since != nil || len(kept.Chain) != 4 {
		t.Fatalf("the default is the full proof: %v %d", kept.Since, len(kept.Chain))
	}
	// The credit moves on after the receiver kept that proof.
	more := red215More(t, f, 4)
	es = append(es, more...)

	full, err := f.c.CreditProof(id, 5, creditpool.BackAll)
	if err != nil {
		t.Fatal(err)
	}
	fc, err := rpc.CheckCreditProof(f.s, full, hash.Hash{})
	if err != nil || fc.CreditEntries != 8 {
		t.Fatalf("the full proof: %+v %v", fc, err)
	}

	for _, k := range []int{1, 3} { // in the middle, and the kept proof's head
		since := es[k]
		cp, err := f.c.CreditProofSince(id, 5, creditpool.BackAll, since)
		if err != nil {
			t.Fatal(err)
		}
		if cp.Since == nil || *cp.Since != since || len(cp.Chain) != len(es)-k-1 {
			t.Fatalf("since entry %d: %v, %d entries", k, cp.Since, len(cp.Chain))
		}
		if _, err := rpc.CheckCreditProof(f.s, cp, hash.Hash{}); !errors.Is(err, rpc.ErrProofSince) {
			t.Fatalf("a proof with since checks alone: %v", err)
		}
		c, err := rpc.CheckCreditProofKept(f.s, cp, kept, hash.Hash{})
		if err != nil {
			t.Fatalf("since entry %d against the kept proof: %v", k, err)
		}
		if !sameHoldings(c.Holdings, fc.Holdings) || c.Head != fc.Head || c.CreditEntries != fc.CreditEntries || c.SinceEntries != len(cp.Chain) || c.Work.Cmp(fc.Work) != 0 {
			t.Fatalf("since entry %d: %+v, full %+v", k, c, fc)
		}
		j, err := rpc.JoinCreditProof(cp, kept)
		if err != nil {
			t.Fatal(err)
		}
		if j.Since != nil || !slices.Equal(j.Chain, full.Chain) {
			t.Fatalf("joined at %d: not the full chain", k)
		}
		jc, err := rpc.CheckCreditProof(f.s, j, hash.Hash{})
		if err != nil || !sameHoldings(jc.Holdings, fc.Holdings) {
			t.Fatalf("the joined proof: %+v %v", jc, err)
		}
	}

	// A since past the kept proof's head is on the node's chain but not on
	// the kept one: the receiver can't replay from it.
	cp, err := f.c.CreditProofSince(id, 5, creditpool.BackAll, es[5])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rpc.CheckCreditProofKept(f.s, cp, kept, hash.Hash{}); !errors.Is(err, rpc.ErrProofSince) {
		t.Fatalf("a since past the kept head: %v", err)
	}
	// The sender states another since: nothing it states alone is trusted.
	cp, err = f.c.CreditProofSince(id, 5, creditpool.BackAll, es[3])
	if err != nil {
		t.Fatal(err)
	}
	forged := cp
	x := es[1]
	forged.Since = &x
	if _, err := rpc.CheckCreditProofKept(f.s, forged, kept, hash.Hash{}); err == nil {
		t.Fatal("a since that does not lead into the chain checked")
	}
	forged = cp
	forged.Chain = slices.Clone(cp.Chain[1:])
	if _, err := rpc.CheckCreditProofKept(f.s, forged, kept, hash.Hash{}); err == nil {
		t.Fatal("an entry dropped after since checked")
	}
	// A trimmed kept proof is refused, as is a kept proof of another
	// credit.
	if _, err := rpc.CheckCreditProofKept(f.s, cp, cp, hash.Hash{}); !errors.Is(err, rpc.ErrProofSince) {
		t.Fatalf("a trimmed kept proof: %v", err)
	}
	if _, err := f.c.SubmitTx(f.k.Claim(6, P("carol", 100))); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildCredit(id, 6, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildPool(id, 1, 0); err != nil {
		t.Fatal(err)
	}
	other, err := f.c.CreditProof(id, 6, creditpool.BackAll)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rpc.CheckCreditProofKept(f.s, cp, other, hash.Hash{}); !errors.Is(err, rpc.ErrProofSince) {
		t.Fatalf("a kept proof of another credit: %v", err)
	}

	// The node refuses a since that is not on the chain to the head: an
	// unknown hash, and credit 6's entry.
	for _, since := range []hash.Hash{{7}, other.Head.Proof.Head} {
		if _, err := f.c.CreditProofSince(id, 5, creditpool.BackAll, since); code(err) != rpc.CodeNotFound {
			t.Fatalf("since %s: %v", since.Short(), err)
		}
	}
	// The credit root as since is the full proof; the head as since
	// carries no entry and checks against a kept proof holding the head.
	root := credit.Root(f.s.Hash(), f.s.PoolID(1), 5)
	if r, err := f.c.CreditProofSince(id, 5, creditpool.BackAll, root); err != nil || r.Since != nil || len(r.Chain) != 8 {
		t.Fatalf("since the credit root: %v %v", r.Since, err)
	}
	head, err := f.c.CreditProofSince(id, 5, creditpool.BackAll, es[7])
	if err != nil || len(head.Chain) != 0 {
		t.Fatalf("since the head: %d %v", len(head.Chain), err)
	}
	if c, err := rpc.CheckCreditProofKept(f.s, head, full, hash.Hash{}); err != nil || !sameHoldings(c.Holdings, fc.Holdings) {
		t.Fatalf("since the head, against the full proof: %v", err)
	}
	// Bad input is refused before any read.
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	if got := raw(t, f, "GET", "/v1/proof/credit?series="+id.String()+"&serial=5&since=zz", tok, ""); got != http.StatusBadRequest {
		t.Fatalf("since=zz: %d", got)
	}
}

// red215More adds n more self-payments to credit 5, after its head.
func red215More(t *testing.T, f *fixture, n int) []hash.Hash {
	t.Helper()
	id := f.s.ID()
	r, err := f.c.CreditChainPage(id, 5, 0, rpc.MaxCreditChainPage)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := hex.DecodeString(r.Entries[len(r.Entries)-1])
	e, err := credit.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	last := e.Txs[len(e.Txs)-1]
	var out []hash.Hash
	for i := 0; i < n; i++ {
		pay := f.k.Spend(5, []testutil.In{f.k.Out(last, 0, "alice")}, P("alice", 100))
		if _, err := f.n.Engine().HoldCreditTx(id, pay, true); err != nil {
			t.Fatal(err)
		}
		ce, err := f.c.BuildCredit(id, 5, 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.c.BuildPool(id, 1, 0); err != nil {
			t.Fatal(err)
		}
		out = append(out, ce.Hash)
		last = pay
	}
	return out
}

// RED-215 (D392): GET /v1/credit/chain answers a page: limit entries at
// most from from on, with the path's length and more; the default and the
// ceiling hold, and a page past the end is empty.
func TestRED215CreditChainReadIsPaged(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	es := red215Chain(t, f, 4) // 5 credit entries
	all, err := f.c.CreditChain(id, 5)
	if err != nil || len(all.Entries) != 5 || all.Length != 5 || all.More || all.From != 0 {
		t.Fatalf("the default page holds a short chain: %+v %v", all, err)
	}
	var got []string
	for from := uint64(0); ; {
		r, err := f.c.CreditChainPage(id, 5, from, 2)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Entries) > 2 || r.Length != 5 || r.From != from || r.Head != es[4] {
			t.Fatalf("page from %d: %+v", from, r)
		}
		got = append(got, r.Entries...)
		from += uint64(len(r.Entries))
		if !r.More {
			break
		}
	}
	if !slices.Equal(got, all.Entries) {
		t.Fatal("the pages are not the chain")
	}
	for i, want := range es {
		b, _ := hex.DecodeString(got[i])
		e, err := credit.Decode(b)
		if err != nil || e.Hash(f.s) != want {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	if r, err := f.c.CreditChainPage(id, 5, 9, 2); err != nil || len(r.Entries) != 0 || r.More || r.Length != 5 {
		t.Fatalf("past the end: %+v %v", r, err)
	}
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	for _, q := range []string{"limit=0", "limit=4097", "limit=x", "from=x"} {
		if got := raw(t, f, "GET", "/v1/credit/chain?series="+id.String()+"&serial=5&"+q, tok, ""); got != http.StatusBadRequest {
			t.Errorf("%s: %d", q, got)
		}
	}
	if got := raw(t, f, "GET", "/v1/credit/chain?series="+id.String()+"&serial=5&limit=4096", tok, ""); got != http.StatusOK {
		t.Errorf("the ceiling itself: %d", got)
	}
}
