package seriesver_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/batchver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

var local creditpool.Sender

// fixture is a node holding batches 0 and 1 of an open explicit chain (one
// pool each), and the releases of a rival chain forking at batch 0: batch
// 0' and batch 1', of two pools each.
type fixture struct {
	p     series.Params
	base  *series.Series
	held  []series.Release
	rival []series.Release
	hd    *seriesver.Holder
}

func newFixture(t *testing.T, cfg seriesver.Config) *fixture {
	t.Helper()
	p := testutil.OpenChainParams()
	f := &fixture{p: p, held: testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })}
	f.base = testutil.MustSeries(p)
	for _, r := range f.held[:2] {
		if _, err := f.base.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	rs := testutil.MustSeries(p)
	for _, n := range []uint64{2, 2} {
		b, err := rs.NextBatch(n, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(rs, b, "issuer")
		if _, err := rs.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		f.rival = append(f.rival, r)
	}
	hd, err := seriesver.New(f.base, cfg)
	if err != nil {
		t.Fatal(err)
	}
	f.hd = hd
	return f
}

func (f *fixture) id(r series.Release) hash.Hash { return r.Batch.ID(f.base.Hash()) }

// version returns the series under chain rs.
func (f *fixture) version(t *testing.T, rs ...series.Release) *series.Series {
	t.Helper()
	s, err := f.base.Version(rs)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// entries builds, under s, a claim of the first credit of pool k and the
// pool entry from the pool root that includes it.
func entries(t *testing.T, s *series.Series, k uint64) (*credit.Entry, *poolentry.Entry) {
	t.Helper()
	serial, _ := s.PoolRange(k)
	claim := testutil.NewKeys(s).Claim(serial, testutil.P("alice", 100))
	pid := s.PoolID(k)
	ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(s.Hash(), pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(s.Hash(), pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	return ce, pe
}

// weigh takes in a credit entry and pool entry of pool k under s, and a
// layer on the pool entry of strength at least min; it returns the
// layer's strength and the batch switch, if any.
func (f *fixture) weigh(t *testing.T, s *series.Series, k uint64, min int) (int, seriesver.Result) {
	t.Helper()
	ce, pe := entries(t, s, k)
	if r, err := f.hd.AddCreditEntry(ce, local); err != nil || r.Unknown || !r.Pool.Pending {
		t.Fatalf("credit entry in pool %d: %+v %v", k, r, err)
	}
	if r, err := f.hd.AddPoolEntry(pe, local); err != nil || r.Unknown || r.Pool.Missing {
		t.Fatalf("pool entry in pool %d: %+v %v", k, r, err)
	}
	h := s.Hash()
	if m := s.MinLayerStrength(); min < m {
		min = m
	}
	l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, min, 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	r, counted, err := f.hd.AddLayer(s.PoolID(k), l)
	if err != nil || !counted {
		t.Fatalf("layer in pool %d: %v %v", k, counted, err)
	}
	return l.Strength(h), r
}

func hasWant(ws []seriesver.Want, w seriesver.Want) bool {
	for _, x := range ws {
		if x == w {
			return true
		}
	}
	return false
}

// addRival takes in the rival releases and checks that each asks for its
// batch layers and every one of its pools (C9.3).
func (f *fixture) addRival(t *testing.T) {
	t.Helper()
	for i, r := range f.rival {
		res, err := f.hd.AddRelease(r)
		if err != nil || res.Missing || res.Known {
			t.Fatalf("rival batch %d: %+v %v", i, res, err)
		}
		s := f.version(t, f.rival[:i+1]...)
		if !hasWant(res.Want, seriesver.Want{Kind: seriesver.WantBatchLayers, Hash: f.id(r)}) {
			t.Fatalf("rival batch %d: its layers not asked for: %+v", i, res.Want)
		}
		// One ask for the batch's pools, paged with PoolIDs (RED-166).
		if !hasWant(res.Want, seriesver.Want{Kind: seriesver.WantPools, Hash: f.id(r)}) {
			t.Fatalf("rival batch %d: its pools not asked for: %+v", i, res.Want)
		}
		ids := f.hd.PoolIDs(f.id(r), 0, r.Batch.EndPool-r.Batch.StartPool+1)
		for k := r.Batch.StartPool; k <= r.Batch.EndPool; k++ {
			if ids[k-r.Batch.StartPool] != s.PoolID(k) {
				t.Fatalf("rival batch %d: pool %d's id differs", i, k)
			}
		}
	}
}

// C9 tests 1 and 2: a rival of batch 0, heavier only through the second
// pool of its later batch, is selected. Every pool of a version is
// weighed whatever the node follows (a Holder has no follow setting), so
// a node following one pool and a node following all select the same
// version; the selected series and the pools to replace follow it.
func TestC9RivalOfBatch0HeavierThroughLaterPoolsIsSelected(t *testing.T) {
	f := newFixture(t, seriesver.Config{})
	heldTip := f.id(f.held[1])
	if f.hd.Tip() != heldTip {
		t.Fatal("the held chain is not selected at start")
	}
	sHeld := f.version(t, f.held[:2]...)
	hs, _ := f.weigh(t, sHeld, f.held[1].Batch.StartPool, 0)
	f.addRival(t)
	if f.hd.Tip() != heldTip {
		t.Fatal("a lighter rival was selected")
	}
	sRival := f.version(t, f.rival...)
	second := f.rival[1].Batch.EndPool
	if second == f.rival[1].Batch.StartPool {
		t.Fatal("the rival's batch 1 has one pool")
	}
	_, r := f.weigh(t, sRival, second, hs+2)
	if r.Switch == nil || f.hd.Tip() != f.id(f.rival[1]) {
		t.Fatalf("the heavier rival was not selected: %+v", r)
	}
	if got := f.hd.Selected(); got.PoolID(second) != sRival.PoolID(second) {
		t.Fatal("the selected series does not follow the rival chain")
	}
	if pools := f.hd.PoolsOf(f.id(f.rival[1])); len(pools) != 2 || pools[1] != sRival.PoolID(second) {
		t.Fatalf("PoolsOf the rival batch 1: %v", pools)
	}
}

// C9 test 3: a rival version is pruned while lighter. An item of its pool
// is then Unknown and asks for the batch holding that pool (C10); the
// rival fetched again asks for its layers and pools, survives the next
// Prune, and once shown heavier is selected.
func TestC9PrunedVersionShownHeavierIsFetchedAgain(t *testing.T) {
	f := newFixture(t, seriesver.Config{KeepVersions: -1})
	sHeld := f.version(t, f.held[:2]...)
	hs, _ := f.weigh(t, sHeld, f.held[1].Batch.StartPool, 0)
	f.addRival(t)
	if pr := f.hd.Prune(); pr.Versions != 0 {
		t.Fatalf("Prune dropped versions just taken in: %+v", pr)
	}
	if pr := f.hd.Prune(); pr.Versions != 2 {
		t.Fatalf("Prune of the lighter rival: %+v", pr)
	}
	for _, r := range f.rival {
		if f.hd.Has(f.id(r)) {
			t.Fatal("the pruned rival is still held")
		}
	}
	sRival := f.version(t, f.rival...)
	second := f.rival[1].Batch.EndPool
	ce, _ := entries(t, sRival, second)
	r, err := f.hd.AddCreditEntry(ce, local)
	want := seriesver.Want{Kind: seriesver.WantBatchOf, Hash: sRival.PoolID(second)}
	if err != nil || !r.Unknown || !hasWant(r.Want, want) {
		t.Fatalf("an entry of the pruned rival: %+v %v", r, err)
	}
	// Batch 1' alone waits for batch 0'.
	r, err = f.hd.AddRelease(f.rival[1])
	if err != nil || !r.Missing || !hasWant(r.Want, seriesver.Want{Kind: seriesver.WantBatch, Hash: f.id(f.rival[0])}) {
		t.Fatalf("batch 1' before batch 0': %+v %v", r, err)
	}
	f.addRival(t)
	if pr := f.hd.Prune(); pr.Versions != 0 {
		t.Fatalf("Prune dropped the rival fetched again: %+v", pr)
	}
	if _, r = f.weigh(t, sRival, second, hs+2); r.Switch == nil || f.hd.Tip() != f.id(f.rival[1]) {
		t.Fatalf("the rival shown heavier was not selected: %+v", r)
	}
}

// C10 test 5: a peer holding batch 2 sends an entry of its pool before the
// batch. The entry is Unknown, asks for the batch holding that pool, and
// nothing is held or counted against it; a second item naming the same
// pool waits on that ask (RED-168); once the batch is fetched the entry
// is taken.
func TestC10EntryBeforeItsBatchIsTakenAfterTheBatch(t *testing.T) {
	f := newFixture(t, seriesver.Config{})
	s2 := f.version(t, f.held...)
	k := f.held[2].Batch.StartPool
	ce, pe := entries(t, s2, k)
	want := seriesver.Want{Kind: seriesver.WantBatchOf, Hash: s2.PoolID(k)}
	r, err := f.hd.AddCreditEntry(ce, local)
	if err != nil || !r.Unknown || !hasWant(r.Want, want) {
		t.Fatalf("credit entry before its batch: %+v %v", r, err)
	}
	r, err = f.hd.AddPoolEntry(pe, local)
	if err != nil || !r.Unknown || len(r.Want) != 0 {
		t.Fatalf("pool entry before its batch: %+v %v", r, err)
	}
	if r, err = f.hd.AddRelease(f.held[2]); err != nil || r.Missing || r.Outcome != batchver.Extended {
		t.Fatalf("batch 2: %+v %v", r, err)
	}
	if f.hd.Tip() != f.id(f.held[2]) {
		t.Fatal("batch 2 extends the selected chain but is not its tip")
	}
	if r, err = f.hd.AddCreditEntry(ce, local); err != nil || r.Unknown || !r.Pool.Pending {
		t.Fatalf("credit entry after its batch: %+v %v", r, err)
	}
	if r, err = f.hd.AddPoolEntry(pe, local); err != nil || r.Unknown || r.Pool.Missing {
		t.Fatalf("pool entry after its batch: %+v %v", r, err)
	}
}

// An implied series has one version of each batch.
func TestImpliedSeriesHasOneVersion(t *testing.T) {
	if _, err := seriesver.New(testutil.ExampleSeries(), seriesver.Config{}); err == nil {
		t.Fatal("a Holder of an implied series")
	}
}
