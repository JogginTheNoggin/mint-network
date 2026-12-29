package series_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-189: ReleaseOf finds batch k's release of an explicit chain without
// copying the chain (no allocation), and reports a batch not held.
func TestReleaseOfLooksUpWithoutCopying(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 50, func(uint64) uint64 { return 1 })
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	for k := range x {
		r, ok := s.ReleaseOf(uint64(k))
		if !ok || r.Batch != x[k].Batch {
			t.Fatalf("batch %d: %v", k, ok)
		}
	}
	if _, ok := s.ReleaseOf(50); ok {
		t.Fatal("a batch not held was found")
	}
	if n := testing.AllocsPerRun(100, func() { s.ReleaseOf(37) }); n != 0 {
		t.Fatalf("%v allocations a lookup", n)
	}
}
