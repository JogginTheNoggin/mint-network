package series_test

import (
	"errors"
	"math"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// openChain returns an explicit series of open batches of 1 to 4 pools of
// 4 credits, with an issuer and no rotation.
func openChain(t *testing.T) *series.Series {
	t.Helper()
	p := testutil.ExplicitParams(1, 4, 4)
	p.AllowClosed, p.AllowRotation = false, false
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// RED-152 (D236): a release of the next batch built on another version of
// the batch before it is ErrOtherChain, never ErrRelease, at a node that
// holds the other version; one on this node's chain that does not check
// is still ErrRelease.
func TestBlue053ReleaseOnRivalVersion(t *testing.T) {
	x, y := openChain(t), openChain(t)
	iss := x.Params().Issuer
	take := func(s *series.Series, pools uint64) series.Release {
		t.Helper()
		b, err := s.NextBatch(pools, iss, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(s, b, "issuer")
		if took, err := s.AddRelease(r); err != nil || !took {
			t.Fatalf("batch %d: %v", b.Serial, err)
		}
		return r
	}
	take(x, 2)
	ry := take(y, 3) // a rival batch 0
	if _, err := x.AddRelease(ry); !errors.Is(err, series.ErrOtherVersion) {
		t.Fatalf("rival batch 0: %v", err)
	}
	child := take(y, 1) // batch 1 on y's version
	for name, err := range map[string]error{"check": x.CheckReleaseSigned(child), "add": func() error { _, err := x.AddRelease(child); return err }()} {
		if !errors.Is(err, series.ErrOtherChain) || errors.Is(err, series.ErrRelease) {
			t.Fatalf("%s of batch 1 on the rival: %v", name, err)
		}
	}
	// On x's own chain, a forged witness is still invalid.
	b, _ := x.NextBatch(1, iss, hash.Zero)
	if err := x.CheckReleaseSigned(testutil.SignBatch(x, b, "mallory")); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("forged batch 1: %v", err)
	}
}

// RED-155 (D236): a max_witness_size past 2^31 − 1 is a limit, not none.
func TestBlue053WideWitnessLimitKept(t *testing.T) {
	for _, c := range []struct {
		max, want uint64
	}{
		{series.NoLimit, 0},
		{0, 1},
		{1 << 20, 1 << 20},
		{1<<31 + 1, 1<<31 + 1},
		{math.MaxInt64, math.MaxInt64},
		{math.MaxInt64 + 1, 0}, // past what any witness's size can be
	} {
		if c.want > math.MaxInt {
			continue // a 32-bit build: no witness can be that large
		}
		p := testutil.ExampleParams()
		p.MaxWitness = c.max
		s, err := series.New(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.MaxWitnessSize(); uint64(got) != c.want {
			t.Fatalf("max_witness_size %d: %d, want %d", c.max, got, c.want)
		}
	}
}
