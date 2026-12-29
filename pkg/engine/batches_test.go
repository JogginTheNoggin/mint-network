package engine_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// A node follows the batches of a series that exist at it (D166, SB 8.2).
// A claim in a batch it has not seen released waits: it is refused with
// tx.ErrWaiting, kept nowhere, and taken once the release arrives. A
// serial no batch can ever hold is invalid. (The pool-wide entry of such
// a pool went with CO-10, D623; the credit path's items wait for their
// release in pkg/creditpool and pkg/seriesver.)
func TestSeriesWaitsForBatchRelease(t *testing.T) {
	// Two nodes with their own copies of the series, so each knows its
	// own releases.
	a := testutil.MustSeries(testutil.IssuedParams(2, 4, 4))
	b := testutil.MustSeries(testutil.IssuedParams(2, 4, 4))
	na, nb := engine.New(engine.DefaultConfig()), engine.New(engine.DefaultConfig())
	na.AddSeries(a)
	nb.AddSeries(b)
	for _, e := range []*engine.Engine{na, nb} {
		if err := e.FollowSeries(a.ID()); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(na.FollowedPools()); n != 2 {
		t.Fatalf("batch 0 only: %d pools followed", n)
	}
	k := testutil.NewKeys(a)

	early := k.Claim(1, P("alice", 100))
	if _, err := na.TakeTx(early, engine.Pushed); err != nil {
		t.Fatalf("a batch 0 claim: %v", err)
	}
	// The payer holds the release already, so its claim names batch 1's
	// pool (a credit_id names its pool, D241); this node has not seen it.
	payer := testutil.MustSeries(testutil.IssuedParams(2, 4, 4))
	if _, err := payer.AddRelease(testutil.Release(payer, 1)); err != nil {
		t.Fatal(err)
	}
	late := testutil.NewKeys(payer).Claim(9, P("bob", 100))
	for i := 0; i < 2; i++ {
		if _, err := na.TakeTx(late, engine.Pushed); !errors.Is(err, tx.ErrWaiting) {
			t.Fatalf("try %d before the release: %v", i, err)
		}
	}
	never := k.Claim(32, P("bob", 100))
	if _, err := na.TakeTx(never, engine.Pushed); err == nil || errors.Is(err, tx.ErrWaiting) {
		t.Fatalf("a serial past the last batch: %v", err)
	}

	if added, err := a.AddRelease(testutil.Release(a, 1)); err != nil || !added {
		t.Fatalf("release: %v %v", added, err)
	}
	if n := len(na.FollowedPools()); n != 4 {
		t.Fatalf("after the release: %d pools followed", n)
	}
	if _, err := na.TakeTx(late, engine.Pushed); err != nil {
		t.Fatalf("after the release: %v", err)
	}
	if _, err := b.AddRelease(testutil.Release(b, 1)); err != nil {
		t.Fatal(err)
	}
	// The same release again adds nothing and costs no batch-id work.
	if added, err := b.AddRelease(testutil.Release(b, 1)); err != nil || added {
		t.Fatalf("the same release again: %v %v", added, err)
	}
}
