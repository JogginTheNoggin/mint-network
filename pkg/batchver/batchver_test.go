package batchver_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/batchver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

type fixture struct {
	s    *series.Series
	h    hash.Func
	root hash.Hash
	t    *tally.Tally
	v    *batchver.Versions
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	s := testutil.ExampleSeries()
	b0, ok := s.Batch(0)
	if !ok {
		t.Fatal("no batch 0")
	}
	f := &fixture{s: s, h: s.Hash(), root: b0.Previous, t: tally.New(s.Hash(), 0)}
	f.v = batchver.New(s, f.root, f.t)
	return f
}

// batch makes a version of batch k after prev; claim tells versions of
// one batch apart, as an issuer's chosen field would.
func (f *fixture) batch(k uint64, prev hash.Hash, claim byte) series.Batch {
	return series.Batch{Series: f.s.ID(), Serial: k, Previous: prev, PoolCount: 1,
		StartPool: k, EndPool: k, StartCredit: 4 * k, EndCredit: 4*k + 3, ClaimAddress: hash.Hash{claim}}
}

func (f *fixture) add(t *testing.T, b series.Batch, want batchver.Outcome) (hash.Hash, *batchver.Switch) {
	t.Helper()
	got, sw, err := f.v.Add(b)
	if err != nil || got != want {
		t.Fatalf("add batch %d: %v %v, want %v", b.Serial, got, err, want)
	}
	return b.ID(f.h), sw
}

func (f *fixture) layer(t *testing.T, id hash.Hash, min int) (bool, *batchver.Switch) {
	t.Helper()
	l, ok := layer.GrindLeveled(f.h, layer.LevelBatch, id, 0, min, 1<<24)
	if !ok {
		t.Fatal("no layer")
	}
	counted, sw, err := f.v.AddLayer(l)
	if err != nil {
		t.Fatal(err)
	}
	return counted, sw
}

func pow(n uint) weight.Weight { return weight.OfStrength(int(n)) }

// A rival of batch 1 must beat batch 1 and every later batch built on it
// (SB 7.3): beating batch 1 alone is not enough; beating the whole chain
// switches, with batch 2 going out with batch 1 (SB 7.4).
func TestRivalMustBeatEveryLaterBatch(t *testing.T) {
	f := newFixture(t)
	b0, _ := f.add(t, f.batch(0, f.root, 0), batchver.Extended)
	b1, _ := f.add(t, f.batch(1, b0, 1), batchver.Extended)
	b2, _ := f.add(t, f.batch(2, b1, 0), batchver.Extended)
	f.v.SetPools(b1, pow(10))
	f.v.SetPools(b2, pow(10))
	r1, _ := f.add(t, f.batch(1, b0, 2), batchver.Inactive)
	if _, sw := f.v.SetPools(r1, pow(10).Add(pow(5))); sw != nil {
		t.Fatal("a rival lighter than batch 1 and 2 together was selected")
	}
	if w, _ := f.v.From(b1); w.Cmp(pow(11)) != 0 {
		t.Fatalf("from(batch 1) %v, want 2^11", w)
	}
	// Equal is not enough: the held chain stays on a tie.
	if _, sw := f.v.SetPools(r1, pow(11)); sw != nil {
		t.Fatal("a tie switched")
	}
	_, sw := f.v.SetPools(r1, pow(11).Add(pow(0)))
	if sw == nil || len(sw.Out) != 2 || sw.Out[0] != b2 || sw.Out[1] != b1 || len(sw.In) != 1 || sw.In[0] != r1 || sw.Fork != b0 {
		t.Fatalf("switch %+v", sw)
	}
	if _, id, ok := f.v.Selected(1); !ok || id != r1 {
		t.Fatal("batch 1 not the rival")
	}
	if _, _, ok := f.v.Selected(2); ok {
		t.Fatal("batch 2 of the old version still selected")
	}
	if f.v.IsSelected(b2) || !f.v.IsSelected(r1) {
		t.Fatal("selection flags")
	}
}

// A rival of batch 0 is weighed like any other (no depth limit), and a
// batch layer counts only on a held batch.
func TestRootRivalAndBatchLayers(t *testing.T) {
	f := newFixture(t)
	b0, _ := f.add(t, f.batch(0, f.root, 0), batchver.Extended)
	b1, _ := f.add(t, f.batch(1, b0, 0), batchver.Extended)
	f.v.SetPools(b0, pow(8))
	f.v.SetPools(b1, pow(8))
	r0 := f.batch(0, f.root, 9)
	rid := r0.ID(f.h)
	if counted, _ := f.layer(t, rid, 4); counted {
		t.Fatal("a layer on a batch not held counted")
	}
	f.add(t, r0, batchver.Inactive)
	counted, sw := f.layer(t, rid, 12)
	if !counted || sw == nil || f.v.Tip() != rid || sw.Fork != f.root {
		t.Fatalf("root rival: %v %+v", counted, sw)
	}
	if again, _ := f.layer(t, rid, 12); again {
		t.Fatal("the same layer counted twice")
	}
}

// Add refuses another series, a wrong serial, and an orphan is missing
// data.
func TestAddRefusals(t *testing.T) {
	f := newFixture(t)
	b0, _ := f.add(t, f.batch(0, f.root, 0), batchver.Extended)
	if _, _, err := f.v.Add(f.batch(2, hash.Hash{7}, 0)); !errors.Is(err, batchver.ErrOrphan) {
		t.Fatalf("orphan: %v", err)
	}
	if _, _, err := f.v.Add(f.batch(2, b0, 0)); !errors.Is(err, batchver.ErrSerial) {
		t.Fatalf("serial: %v", err)
	}
	if _, _, err := f.v.Add(f.batch(1, f.root, 0)); !errors.Is(err, batchver.ErrSerial) {
		t.Fatalf("serial at the root: %v", err)
	}
	other := f.batch(1, b0, 0)
	other.Series = hash.Hash{1}
	if _, _, err := f.v.Add(other); !errors.Is(err, batchver.ErrOtherSeries) {
		t.Fatalf("other series: %v", err)
	}
	f.add(t, f.batch(0, f.root, 0), batchver.Known)
}

// Prune drops a lighter inactive chain and its batch layers, keeps one
// heavier after its fork whatever keep is, and keeps the selected chain.
func TestPrune(t *testing.T) {
	f := newFixture(t)
	b0, _ := f.add(t, f.batch(0, f.root, 0), batchver.Extended)
	b1, _ := f.add(t, f.batch(1, b0, 0), batchver.Extended)
	f.v.SetPools(b1, pow(10))
	light, _ := f.add(t, f.batch(1, b0, 1), batchver.Inactive)
	if counted, sw := f.layer(t, light, 2); !counted || sw != nil {
		t.Fatalf("layer on the light rival: %v %+v", counted, sw)
	}
	if f.t.Layers(layer.LevelBatch, light).IsZero() {
		t.Fatal("layer not counted")
	}
	// A version held since the last Prune is spared once, so its pools
	// can be reported before it is judged lighter (RED-164).
	if n := f.v.Prune(0); n != 0 || !f.v.Has(light) {
		t.Fatalf("pruned %d versions held since the last Prune", n)
	}
	if n := f.v.Prune(0); n != 1 || f.v.Has(light) || !f.v.Has(b1) || !f.v.Has(b0) {
		t.Fatalf("pruned %d", n)
	}
	if !f.t.Layers(layer.LevelBatch, light).IsZero() {
		t.Fatal("a dropped version's layers still counted")
	}
	heavy, _ := f.add(t, f.batch(1, b0, 2), batchver.Inactive)
	if _, sw := f.layer(t, heavy, 12); sw == nil || f.v.Tip() != heavy {
		t.Fatal("the heavier rival was not selected")
	}
	// The old batch 1 is now the lighter inactive chain; it was held
	// before the last Prune, so it is not spared.
	if n := f.v.Prune(0); n != 1 || f.v.Has(b1) || !f.v.Has(heavy) {
		t.Fatalf("pruned %d after the switch", n)
	}
}
