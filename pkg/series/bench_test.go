package series_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// Orange's step 2 benchmarks (P1): building a series (its id), checking a
// release, and working out implied batches.

// BenchmarkSeriesID builds the default series: validate, encode, hash.
func BenchmarkSeriesID(b *testing.B) {
	p := series.Reserve()
	for b.Loop() {
		if _, err := series.New(p); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkBatchCheck checks one explicit batch release in full: its
// fields and the issuer's witness, on a fresh series each time so nothing
// is remembered.
func BenchmarkBatchCheck(b *testing.B) {
	p := testutil.ExplicitParams(1, 4, 10)
	s := testutil.MustSeries(p)
	bt, err := s.NextBatch(2, testutil.NewKey(s, "issuer").Address, s.ID())
	if err != nil {
		b.Fatal(err)
	}
	r := testutil.SignBatch(s, bt, "issuer")
	for b.Loop() {
		if err := testutil.MustSeries(p).CheckRelease(r); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkImpliedBatches works out the ids of the default series' 32
// implied batches and their 1,024 pools.
func BenchmarkImpliedBatches(b *testing.B) {
	s := testutil.MustSeries(series.Reserve())
	h := s.Hash()
	for b.Loop() {
		var prev [32]byte
		for k := uint64(0); k < 32; k++ {
			bt, _ := s.Batch(k)
			bt.Previous = prev
			id := bt.ID(h)
			for j := k * 32; j < (k+1)*32; j++ {
				series.PoolIDIn(h, id, j, 32)
			}
			prev = id
		}
	}
}
