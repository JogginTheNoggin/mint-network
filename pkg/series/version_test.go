package series_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// A rival version of batch 1 is held as the series of its own chain: its
// pools have their own ids, each version's credits pass CheckCredit only
// against their own version, and neither's pool id cache answers for the
// other (Black's C4, D260).
func TestVersionFollowsItsOwnChain(t *testing.T) {
	p := testutil.OpenChainParams()
	rs := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	held := testutil.MustSeries(p)
	for _, r := range rs {
		if _, err := held.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	// The rival of batch 1: two pools where the held one has one.
	alt := rs[1].Batch
	alt.PoolCount, alt.EndPool, alt.EndCredit = 2, alt.StartPool+1, alt.StartCredit+2*p.PoolSize-1
	rival := testutil.SignBatch(held, alt, "issuer")
	if _, err := held.AddRelease(rival); !errors.Is(err, series.ErrOtherVersion) {
		t.Fatalf("the held series took a rival: %v", err)
	}
	v, err := held.Version([]series.Release{rs[0], rival})
	if err != nil {
		t.Fatal(err)
	}
	if v.ID() != held.ID() || v.Batches() != 2 {
		t.Fatal("the version is not of the same series")
	}
	if id, ok := v.NewestID(); !ok || id != alt.ID(held.Hash()) {
		t.Fatal("NewestID")
	}
	// Pool 0 is in batch 0, shared; pool 1 is in batch 1, whose versions
	// differ; pool 2 exists only in the rival.
	if v.PoolID(0) != held.PoolID(0) {
		t.Fatal("a shared batch's pool id differs")
	}
	if v.PoolID(1) == held.PoolID(1) || v.PoolID(1) == hash.Zero {
		t.Fatal("pool 1 has the same id under both versions")
	}
	if held.PoolID(2) != hash.Zero || v.PoolID(2) == hash.Zero {
		t.Fatal("pool 2 should exist only in the rival")
	}
	serial, _ := held.PoolRange(1)
	mine, theirs := held.Credit(serial), v.Credit(serial)
	if err := held.CheckCredit(mine); err != nil {
		t.Fatal(err)
	}
	if err := v.CheckCredit(theirs); err != nil {
		t.Fatal(err)
	}
	if err := held.CheckCredit(theirs); !errors.Is(err, series.ErrWrongPool) {
		t.Fatalf("the held series took the rival's credit: %v", err)
	}
	if err := v.CheckCredit(mine); !errors.Is(err, series.ErrWrongPool) {
		t.Fatalf("the rival took the held series' credit: %v", err)
	}
	// A chain that skips a batch, or breaks one, is refused.
	if _, err := held.Version([]series.Release{rival}); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("a chain without batch 0: %v", err)
	}
	bad := rival
	bad.Batch.Previous = hash.Hash{1}
	if _, err := held.Version([]series.Release{rs[0], bad}); err == nil {
		t.Fatal("a broken chain was taken")
	}
}

// A series whose batch fields follow has one version of each batch.
func TestVersionOfAnImpliedSeries(t *testing.T) {
	if _, err := testutil.ExampleSeries().Version(nil); !errors.Is(err, series.ErrOneVersion) {
		t.Fatalf("implied: %v", err)
	}
}
