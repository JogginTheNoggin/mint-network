package seriesver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-167: taking the n-th release costs a constant number of witness
// checks however deep the chain, and so does a rival of the newest batch
// (as blue053_test.go does for the series path).
func TestBlue062WitnessChecksPerRelease(t *testing.T) {
	const n = 300
	p := testutil.OpenChainParams()
	rs := testutil.ChainReleases(p, n, func(uint64) uint64 { return 1 })
	hd, err := seriesver.New(testutil.MustSeries(p), seriesver.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range rs {
		before := series.WitnessChecks()
		if res, err := hd.AddRelease(r); err != nil || res.Missing {
			t.Fatalf("release %d: %+v %v", i, res, err)
		}
		if used := series.WitnessChecks() - before; used > 2 {
			t.Fatalf("release %d cost %d witness checks", i, used)
		}
	}
	// A rival of batch n-1: the same previous as the held tip, two pools
	// in place of one.
	parent, err := testutil.MustSeries(p).Version(rs[:n-1])
	if err != nil {
		t.Fatal(err)
	}
	b, err := parent.NextBatch(2, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	rival := testutil.SignBatch(parent, b, "issuer")
	before := series.WitnessChecks()
	res, err := hd.AddRelease(rival)
	if err != nil || res.Missing || res.Known {
		t.Fatalf("rival at depth %d: %+v %v", n, res, err)
	}
	if used := series.WitnessChecks() - before; used > 2 {
		t.Fatalf("a rival at depth %d cost %d witness checks", n, used)
	}
}
