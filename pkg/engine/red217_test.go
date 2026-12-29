package engine_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// red217Series returns an open explicit chain whose batches may hold up
// to 8,192 pools of one credit, the issuer's releases of batches of the
// sizes held, and a rival chain forking at batch 0 with batches of the
// sizes rival.
func red217Series(t *testing.T, held, rival []uint64) (series.Params, []series.Release, []series.Release) {
	t.Helper()
	p := testutil.OpenChainParams()
	p.PoolSize, p.MaxPools = 1, 8192
	x := testutil.ChainReleases(p, len(held), func(k uint64) uint64 { return held[k] })
	rs := testutil.MustSeries(p)
	var y []series.Release
	for _, n := range rival {
		b, err := rs.NextBatch(n, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(rs, b, "issuer")
		if _, err := rs.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		y = append(y, r)
	}
	return p, x, y
}

// selectRival takes the rival releases into hd and batch layers on the
// rival's tip until hd selects it.
func selectRival(t *testing.T, hd *seriesver.Holder, base *series.Series, rival []series.Release) {
	t.Helper()
	for i, r := range rival {
		if _, err := hd.AddRelease(r); err != nil {
			t.Fatalf("rival batch %d: %v", i, err)
		}
	}
	h := base.Hash()
	tip := rival[len(rival)-1].Batch.ID(h)
	start := uint64(0)
	for i := 0; hd.Tip() != tip; i++ {
		if i == 40 {
			t.Fatal("forty batch layers did not select the rival")
		}
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, tip, start, base.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if counted, _, err := hd.AddBatchLayer(l); err != nil || !counted {
			t.Fatalf("batch layer %d: %v %v", i, counted, err)
		}
	}
}

// RED-217 (D427), Red's test to keep: a node follows batches 0 and 1 by
// number, 2,047 pools each (4,094, just under the 4,096 a node
// announces). The issuer's rival chain has batch 0 of 4,000 pools and
// batch 1 of 2,049, each within the most its rule was given at start
// (4,096 and 4,096 less 2,047). Once the rival is selected, the batches
// share one budget in the order named: batch 0 is followed, batch 1 is
// past the budget and is not, and is named; the node follows at most
// 4,096 pools. Before, each batch had only its own most and the node
// followed 6,049.
func TestRED217BatchFollowsShareOneBudget(t *testing.T) {
	p, x, y := red217Series(t, []uint64{2047, 2047}, []uint64{4000, 2049})
	s := testutil.MustSeries(p)
	for _, r := range x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	id := s.ID()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowBatch(id, 0, engine.MaxSections); err != nil {
		t.Fatal(err)
	}
	if err := e.FollowBatch(id, 1, engine.MaxSections-2047); err != nil {
		t.Fatal(err)
	}
	if n := e.FollowedCount(); n != 4094 {
		t.Fatalf("followed %d pools before the switch, want 4,094", n)
	}
	if nf := e.BatchesNotFollowed(); len(nf) != 0 {
		t.Fatalf("batches not followed before the switch: %+v", nf)
	}
	hd, ok := e.Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	selectRival(t, hd, s, y)
	if n := e.FollowedCount(); n > engine.MaxSections || n != 4000 {
		t.Fatalf("followed %d pools after the switch, want batch 0's 4,000 (at most %d)", n, engine.MaxSections)
	}
	if got := len(e.FollowedPools()); got != 4000 {
		t.Fatalf("FollowedPools lists %d", got)
	}
	if got := len(e.ListedPools()); got != 4000 {
		t.Fatalf("ListedPools lists %d", got)
	}
	var each int
	e.EachFollowedPoolOf(id, func(engine.PoolKey) { each++ })
	if each != 4000 {
		t.Fatalf("EachFollowedPoolOf gives %d", each)
	}
	b1 := y[1].Batch.StartPool
	if e.Follows(engine.PoolKey{Series: id, Index: b1}) {
		t.Fatal("a pool of the batch past the budget is followed")
	}
	if !e.Follows(engine.PoolKey{Series: id, Index: 3999}) {
		t.Fatal("the last pool of batch 0 is not followed")
	}
	nf := e.BatchesNotFollowed()
	if len(nf) != 1 || nf[0].Series != id || nf[0].Batch != 1 || nf[0].Pools != 2049 || nf[0].Room != engine.MaxSections-4000 {
		t.Fatalf("batches not followed %+v, want batch 1 with 2,049 pools and room for %d", nf, engine.MaxSections-4000)
	}
}

// RED-217 (D427): the budget is MaxSections less the follow list's other
// sections (a series followed whole is one, a pool by index one), taken
// by the batches in the order first named. A batch past what is left is
// skipped, and a later one that still fits is followed.
func TestRED217BudgetInOrderNamedLessListedSections(t *testing.T) {
	p, x, _ := red217Series(t, []uint64{3000, 1000, 96, 50}, nil)
	s := testutil.MustSeries(p)
	for _, r := range x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	id := s.ID()
	// A second series followed whole: one section.
	other := testutil.MustSeries(testutil.ExampleParams())
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	e.AddSeries(other)
	if err := e.FollowSeries(other.ID()); err != nil {
		t.Fatal(err)
	}
	// Named 1, 0, 3, 2: batch 1 (1,000) and batch 0 (3,000) leave 95 of
	// the 4,095 the whole series leaves; batch 3 (50) fits, batch 2 (96)
	// does not.
	for _, b := range []uint64{1, 0, 3, 2} {
		if err := e.FollowBatch(id, b, engine.MaxSections); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	e.EachFollowedPoolOf(id, func(engine.PoolKey) { n++ })
	if n != 4050 {
		t.Fatalf("followed %d pools of the series, want batches 1, 0 and 3 (4,050)", n)
	}
	nf := e.BatchesNotFollowed()
	if len(nf) != 1 || nf[0].Batch != 2 || nf[0].Room != 45 {
		t.Fatalf("batches not followed %+v, want batch 2 with room 45", nf)
	}
	// A pool followed by index takes one more section: batch 3 still
	// fits (44 left), and the pool, inside batch 2, is followed by index.
	if err := e.FollowPool(id, x[2].Batch.StartPool); err != nil {
		t.Fatal(err)
	}
	n = 0
	e.EachFollowedPoolOf(id, func(engine.PoolKey) { n++ })
	if n != 4051 {
		t.Fatalf("followed %d pools of the series, want 4,051", n)
	}
	if !e.Follows(engine.PoolKey{Series: id, Index: x[2].Batch.StartPool}) || e.Follows(engine.PoolKey{Series: id, Index: x[2].Batch.StartPool + 1}) {
		t.Fatal("batch 2: only the pool followed by index is followed")
	}
}
