package rpc_test

import (
	"encoding/hex"
	"errors"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-17 (G22.7, D375): a head proof from the node checks with the series
// alone, at the tip and as of an earlier pool entry, and a pool with no
// pool entry has none (not found). RK6.6 and RK13.4: every forgery fails
// (a wrong sibling, a sibling too many or too few, a head that is an
// inner node with the leaf tag dropped, another serial, a serial in the
// padding, a pool entry that is not the one named, another series).
func TestS817HeadProofsCheckAndForgeriesFail(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	if _, err := f.c.HeadProof(id, 5, hash.Hash{}); code(err) != rpc.CodeNotFound {
		t.Fatalf("no pool entry yet: %v", err)
	}
	if _, err := f.c.SubmitTx(f.k.Claim(5, P("alice", 100))); err != nil {
		t.Fatal(err)
	}
	ce5, err := f.c.BuildCredit(id, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	pe1, err := f.c.BuildPool(id, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.SubmitTx(f.k.Claim(6, P("bob", 100))); err != nil {
		t.Fatal(err)
	}
	ce6, err := f.c.BuildCredit(id, 6, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.BuildPool(id, 1, 0); err != nil {
		t.Fatal(err)
	}

	tip, err := f.c.HeadProof(id, 6, hash.Hash{})
	if err != nil || tip.Proof.Head != ce6.Hash {
		t.Fatalf("at the tip: %+v %v", tip, err)
	}
	if _, err := rpc.CheckHeadProof(f.s, tip); err != nil {
		t.Fatalf("tip proof: %v", err)
	}
	old, err := f.c.HeadProof(id, 6, pe1.Hash)
	if err != nil || old.Proof.PoolEntry != pe1.Hash || old.Proof.Head != credit.Root(f.s.Hash(), f.s.PoolID(1), 6) {
		t.Fatalf("as of the first pool entry, credit 6 was at its root: %+v %v", old, err)
	}
	if _, err := rpc.CheckHeadProof(f.s, old); err != nil {
		t.Fatalf("earlier proof: %v", err)
	}
	if p5, err := f.c.HeadProof(id, 5, pe1.Hash); err != nil || p5.Proof.Head != ce5.Hash {
		t.Fatalf("credit 5 as of the first: %+v %v", p5, err)
	} else if _, err := rpc.CheckHeadProof(f.s, p5); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.HeadProof(id, 6, hash.Hash{7}); code(err) != rpc.CodeNotFound {
		t.Fatalf("a pool entry not held: %v", err)
	}

	forge := func(name string, edit func(*rpc.HeadProof)) {
		t.Helper()
		hp := tip
		hp.Proof.Siblings = slices.Clone(tip.Proof.Siblings)
		edit(&hp)
		if _, err := rpc.CheckHeadProof(f.s, hp); err == nil {
			t.Errorf("%s checked", name)
		}
	}
	forge("wrong sibling", func(hp *rpc.HeadProof) { hp.Proof.Siblings[0][0] ^= 1 })
	forge("sibling too few", func(hp *rpc.HeadProof) { hp.Proof.Siblings = hp.Proof.Siblings[1:] })
	forge("sibling too many", func(hp *rpc.HeadProof) { hp.Proof.Siblings = append(hp.Proof.Siblings, hash.Hash{}) })
	forge("inner node as head", func(hp *rpc.HeadProof) {
		h := f.s.Hash()
		leaf := poolentry.Leaf(h, hp.Proof.Pool, hp.Proof.Serial, hp.Proof.Head)
		inner := poolentry.Node(h, leaf, hp.Proof.Siblings[0])
		if hp.Proof.Serial%2 == 1 {
			inner = poolentry.Node(h, hp.Proof.Siblings[0], leaf)
		}
		hp.Proof.Head, hp.Proof.Siblings = inner, hp.Proof.Siblings[1:]
		hp.Proof.Serial /= 2
	})
	forge("another head", func(hp *rpc.HeadProof) { hp.Proof.Head = ce5.Hash })
	forge("another serial", func(hp *rpc.HeadProof) { hp.Proof.Serial = 7 })
	forge("serial of another pool", func(hp *rpc.HeadProof) { hp.Proof.Serial = 1 })
	forge("serial past the series", func(hp *rpc.HeadProof) { hp.Proof.Serial = 1 << 40 })
	forge("pool entry not named", func(hp *rpc.HeadProof) { hp.Proof.PoolEntry = pe1.Hash })
	forge("pool entry bytes", func(hp *rpc.HeadProof) { hp.PoolEntry = old.PoolEntry })
	forge("bad hex", func(hp *rpc.HeadProof) { hp.PoolEntry = "zz" })
	forge("another series", func(hp *rpc.HeadProof) { hp.Series = hash.Hash{1} })

	// The padding: a pool of 3 credits has a fourth leaf, empty; a proof
	// naming it is refused before any hashing.
	pr := testutil.ExampleParams()
	pr.PoolSize = 3
	s3 := testutil.MustSeries(pr)
	heads, err := poolentry.HeadsOf(s3, 0)
	if err != nil {
		t.Fatal(err)
	}
	e := &poolentry.Entry{Pool: s3.PoolID(0), Previous: poolentry.Root(s3.Hash(), s3.PoolID(0)), HeadRoot: heads.Root()}
	sib, _ := heads.Proof(2)
	head, _ := heads.Head(2)
	good := rpc.HeadProof{Series: s3.ID(), Proof: poolentry.Proof{Pool: s3.PoolID(0), Serial: 2, PoolEntry: e.Hash(s3.Hash()), Head: head, Siblings: sib}, PoolEntry: hex.EncodeToString(e.Encode())}
	if _, err := rpc.CheckHeadProof(s3, good); err != nil {
		t.Fatalf("a pool of 3: %v", err)
	}
	pad := good
	pad.Proof.Serial = 3
	if _, err := rpc.CheckHeadProof(s3, pad); !errors.Is(err, poolentry.ErrOutside) {
		t.Fatalf("the padding leaf: %v", err)
	}
}
