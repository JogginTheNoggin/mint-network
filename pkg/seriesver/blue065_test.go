package seriesver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-171 (D273): TipOnLayers is the chain selected on what a node keeps
// over a restart, the versions and their batch layers. A rival made
// heavier by pool items alone is selected (Tip) but not on layers; batch
// layers on it make the two agree.
func TestBlue065TipOnLayers(t *testing.T) {
	f := newFixture(t, seriesver.Config{})
	heldTip, rivalTip := f.id(f.held[1]), f.id(f.rival[1])
	if f.hd.TipOnLayers() != heldTip {
		t.Fatal("with nothing weighed, the chain on layers is not the held one")
	}
	f.addRival(t)
	if f.hd.TipOnLayers() != heldTip {
		t.Fatal("a rival with no weight is selected on layers: ties must keep the selected chain")
	}
	sRival := f.version(t, f.rival...)
	f.weigh(t, sRival, f.rival[1].Batch.StartPool, 0)
	if f.hd.Tip() != rivalTip {
		t.Fatal("pool items did not make the rival selected; the test proves nothing")
	}
	if got := f.hd.TipOnLayers(); got != heldTip {
		t.Fatalf("a rival heavier on pool items alone is selected on layers: %s", got.Short())
	}
	h := f.base.Hash()
	start := uint64(0)
	for i := 0; f.hd.TipOnLayers() != rivalTip; i++ {
		if i == 20 {
			t.Fatal("twenty batch layers on the rival did not select it on layers")
		}
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, rivalTip, start, f.base.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if counted, _, err := f.hd.AddBatchLayer(l); err != nil || !counted {
			t.Fatalf("batch layer %d: %v %v", i, counted, err)
		}
	}
	if f.hd.Tip() != rivalTip {
		t.Fatal("the selection changed")
	}
}

// RED-172 (D273): IndexStep works out a held version's pool ids a bounded
// step at a time, the selected chain's whole; meanwhile an item of a pool
// not yet indexed is Unknown with Indexing set and asks for nothing, and
// once its pool is reached it is taken. A rival's pools are indexed up to
// IndexRivals pool ids in all; past that an item of one asks again (C10).
func TestBlue065IndexStep(t *testing.T) {
	p := testutil.OpenChainParams()
	p.MaxPools = series.NoLimit
	rs := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 100 })
	base := testutil.MustSeries(p)
	hd, err := seriesver.New(base, seriesver.Config{IndexPools: 16})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hd.AddRelease(rs[0]); err != nil {
		t.Fatal(err)
	}
	s, err := base.Version(rs)
	if err != nil {
		t.Fatal(err)
	}
	last := rs[0].Batch.EndPool
	_, pe := entries(t, s, last)
	r, err := hd.AddPoolEntry(pe, local)
	if err != nil || !r.Unknown || !r.Indexing || len(r.Want) != 0 {
		t.Fatalf("pool entry of a pool not yet indexed of a selected batch: %+v %v", r, err)
	}
	steps := 0
	for hd.IndexStep(hd.Tip()) {
		if steps++; steps > 10 {
			t.Fatal("IndexStep does not finish")
		}
	}
	if steps != 5 || hd.Indexing() {
		t.Fatalf("84 pool ids in steps of 16 took %d more steps; indexing %v", steps, hd.Indexing())
	}
	if r, err := hd.AddPoolEntry(pe, local); err != nil || r.Unknown || !r.Pool.Missing {
		t.Fatalf("pool entry once its pool is indexed: %+v %v", r, err)
	}

	// A rival batch 0 of 100 pools beside a held batch 0 of one: 17 pool
	// ids are indexed when both are taken, IndexStep stops at 40.
	held := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 1 })
	base2 := testutil.MustSeries(p)
	if _, err := base2.AddRelease(held[0]); err != nil {
		t.Fatal(err)
	}
	hd2, err := seriesver.New(base2, seriesver.Config{IndexPools: 16, IndexRivals: 40})
	if err != nil {
		t.Fatal(err)
	}
	rv := testutil.MustSeries(p)
	b, err := rv.NextBatch(100, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	rr := testutil.SignBatch(rv, b, "issuer")
	if _, err := hd2.AddRelease(rr); err != nil {
		t.Fatal(err)
	}
	for steps = 0; hd2.IndexStep(hd2.Tip()); steps++ {
		if steps > 10 {
			t.Fatal("IndexStep does not stop at IndexRivals")
		}
	}
	sr, err := base.Version([]series.Release{rr})
	if err != nil {
		t.Fatal(err)
	}
	_, inside := entries(t, sr, rr.Batch.StartPool+38)
	if r, err := hd2.AddPoolEntry(inside, local); err != nil || r.Unknown {
		t.Fatalf("pool entry of a rival pool indexed within IndexRivals: %+v %v", r, err)
	}
	_, past := entries(t, sr, rr.Batch.StartPool+39)
	want := seriesver.Want{Kind: seriesver.WantBatchOf, Hash: sr.PoolID(rr.Batch.StartPool + 39)}
	if r, err := hd2.AddPoolEntry(past, local); err != nil || !r.Unknown || r.Indexing || !hasWant(r.Want, want) {
		t.Fatalf("pool entry of a rival pool past IndexRivals: %+v %v", r, err)
	}
	// Named as the chain the caller runs, the rival is indexed whole
	// whatever IndexRivals, though the versions do not select it.
	rid := rr.Batch.ID(base.Hash())
	for steps = 0; hd2.IndexStep(rid); steps++ {
		if steps > 10 {
			t.Fatal("IndexStep does not finish the running chain")
		}
	}
	_, last2 := entries(t, sr, rr.Batch.EndPool)
	if r, err := hd2.AddPoolEntry(last2, local); err != nil || r.Unknown {
		t.Fatalf("pool entry of the last pool of the chain run: %+v %v", r, err)
	}
}
