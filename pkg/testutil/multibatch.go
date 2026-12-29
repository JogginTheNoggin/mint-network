package testutil

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// The multi-batch example (S9-09, D433) is the series of SB 9.1 with the
// three batches of SB 9.2. It sits beside ExampleParams, which keeps its
// one implied batch because most tests build on it.

// MultiBatchParams returns the series of SB 9.1: 1,000 units in each
// credit, pools of 100, 2 to 10 pools per batch, no batch limit, open and
// closed claims, issuer A (the key "A") and rotation, with the example
// series' hash, policy types and algorithms. Its batches name their own
// pool counts, so each needs the issuer's release (MultiBatchReleases).
func MultiBatchParams() series.Params {
	p := ExampleParams()
	p.Supply, p.PoolSize, p.MinPools, p.MaxPools, p.MaxBatches = 1_000, 100, 2, 10, series.NoLimit
	p.AllowClosed, p.AllowIssuer, p.AllowRotation = true, true, true
	p.Issuer = NewKey(ExampleSeries(), "A").Address
	return p
}

// MultiBatchStep is one batch of SB 9.2: its pool count, the issuer it
// names (the issuer in force after it) and its claim address (zero for
// open claims).
type MultiBatchStep struct {
	Pools  uint64
	Issuer string // a key label
	Claim  string // a key label, or "" for open claims
}

// MultiBatchSteps are SB 9.2's three batches, each signed by A: batch 0
// of 4 pools closed to X, batch 1 of 2 open pools, and batch 2 of 10
// pools closed to Y, which rotates the issuer to B.
var MultiBatchSteps = []MultiBatchStep{{4, "A", "X"}, {2, "A", ""}, {10, "B", "Y"}}

// MultiBatchReleases returns the three releases of SB 9.2, in order, each
// signed by A. Adding them to MultiBatchSeries' bare series gives credits
// 0 to 1,599 in pools 0 to 15.
func MultiBatchReleases() []series.Release {
	s := MustSeries(MultiBatchParams())
	out := make([]series.Release, 0, len(MultiBatchSteps))
	for _, st := range MultiBatchSteps {
		claim := hash.Zero
		if st.Claim != "" {
			claim = NewKey(s, st.Claim).Address
		}
		b, err := s.NextBatch(st.Pools, NewKey(s, st.Issuer).Address, claim)
		if err != nil {
			panic(err)
		}
		r := SignBatch(s, b, "A")
		if _, err := s.AddRelease(r); err != nil {
			panic(err)
		}
		out = append(out, r)
	}
	return out
}

// MultiBatchSeries returns the SB 9.1 series with the three releases of
// SB 9.2 added.
func MultiBatchSeries() *series.Series {
	s := MustSeries(MultiBatchParams())
	for _, r := range MultiBatchReleases() {
		if _, err := s.AddRelease(r); err != nil {
			panic(err)
		}
	}
	return s
}
