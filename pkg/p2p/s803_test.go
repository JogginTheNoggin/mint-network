package p2p_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-03 (NP 10, D367), the done test's first half: a node set to build
// for pool P builds only for P, credit entries and pool entries alike,
// and build.off stops both; neither choice touches what the node takes
// from a peer (C9, G17.4): with building off, the node still takes and
// selects a peer's pool entry for a pool it does not build for.
func TestS803ANodeSetToBuildForPoolPBuildsOnlyForP(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	b, _ := chainNode(t, "b", p, x, nil)
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	ctx := context.Background()
	keys := testutil.NewKeys(run)
	k0, k1 := x[0].Batch.StartPool, x[1].Batch.StartPool
	s0, _ := run.PoolRange(k0)
	s1, _ := run.PoolRange(k1)
	c0 := keys.Claim(s0, testutil.P("alice", 100))
	c1 := keys.Claim(s1, testutil.P("bob", 100))
	for _, tn := range []*tnode{a, b} {
		if _, err := tn.n.HandleTx(c0, engine.Local); err != nil {
			t.Fatal(err)
		}
		if _, err := tn.n.HandleTx(c1, engine.Local); err != nil {
			t.Fatal(err)
		}
	}

	setBuild := func(bs nodepolicy.Build) {
		pol := a.n.Running()
		pol.Build = bs
		if err := pol.Validate(); err != nil {
			t.Fatal(err)
		}
		a.n.SetRunning(pol)
	}
	refused := func(what string, err error) {
		t.Helper()
		if !errors.Is(err, nodepolicy.ErrNotBuilding) {
			t.Fatalf("%s: %v, want ErrNotBuilding", what, err)
		}
	}

	setBuild(nodepolicy.Build{For: []nodepolicy.BuildFor{{Series: id, Pools: []uint64{k1}}}})
	_, _, err := a.n.BuildCreditEntry(ctx, id, c0.Credit, 1<<20)
	refused("credit entry in pool P0", err)
	_, _, err = a.n.BuildPool(ctx, id, k0, 1<<20)
	refused("pool entry of P0", err)
	if _, _, err := a.n.BuildCredit(ctx, id, s1, 1<<20); err != nil {
		t.Fatalf("credit entry in P: %v", err)
	}
	if _, _, err := a.n.BuildPool(ctx, id, k1, 1<<20); err != nil {
		t.Fatalf("pool entry of P: %v", err)
	}

	// A credit listed alone: its credit entries, not its pool's entries.
	setBuild(nodepolicy.Build{For: []nodepolicy.BuildFor{{Series: id, Credits: []uint64{s0}}}})
	if _, _, err := a.n.BuildCredit(ctx, id, s0, 1<<20); err != nil {
		t.Fatalf("listed credit: %v", err)
	}
	_, _, err = a.n.BuildPool(ctx, id, k0, 1<<20)
	refused("pool entry of a pool only a credit of is listed", err)

	// Another series listed: nothing of this one.
	setBuild(nodepolicy.Build{For: []nodepolicy.BuildFor{{Series: hash.Hash{1}}}})
	_, _, err = a.n.BuildPool(ctx, id, k0, 1<<20)
	refused("series not listed", err)

	// Off: no builds, and a peer's pool entry for P0 is taken and
	// selected all the same.
	setBuild(nodepolicy.Build{Off: true})
	_, _, err = a.n.BuildPool(ctx, id, k0, 1<<20)
	refused("off", err)
	_, _, err = a.n.BuildCredit(ctx, id, s1, 1<<20)
	refused("off", err)
	if _, _, err := b.n.BuildCredit(ctx, id, s0, 1<<20); err != nil {
		t.Fatal(err)
	}
	pe, _, err := b.n.BuildPool(ctx, id, k0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	a.connect(b)
	selects := func() bool {
		hd, ok := a.n.Engine().Versions(id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(x[0].Batch.ID(h))
		if !ok {
			return false
		}
		tip, _, err := cp.Selected(k0)
		return err == nil && tip == pe.Hash(h)
	}
	eventuallyFor(t, 10*time.Second, "a, building off, to select b's pool entry for P0", selects, a, b)
}
