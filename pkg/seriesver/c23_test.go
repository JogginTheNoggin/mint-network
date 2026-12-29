package seriesver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// C23 (D333): versions taken again on a stated weight are judged alone
// (PruneSome), with no new Prune count. A version H taken just before is
// still spared as just taken, so its weight can come, and it is selected
// once it does; the probation versions, lighter, are dropped. Had the
// probation run a full Prune, it would have started a new Prune count,
// and the next Prune would have dropped H before its weight came.
func TestC23AVersionTakenJustBeforeAProbationPruneSurvivesAndIsSelected(t *testing.T) {
	f := newFixture(t, seriesver.Config{KeepVersions: -1})
	sHeld := f.version(t, f.held[:2]...)
	hs, _ := f.weigh(t, sHeld, f.held[1].Batch.StartPool, 0)
	f.addRival(t)
	f.hd.Prune()
	if pr := f.hd.Prune(); pr.Versions != 2 {
		t.Fatalf("Prune of the lighter rival: %+v", pr)
	}
	// The rival is taken again on a stated weight: on probation.
	var probe []hash.Hash
	for _, r := range f.rival {
		f.hd.Undrop(f.id(r))
		if res, err := f.hd.AddRelease(r); err != nil || res.Missing {
			t.Fatalf("rival taken again: %+v %v", res, err)
		}
		probe = append(probe, f.id(r))
	}
	// H, a rival of batch 1 on the held batch 0, is taken just before
	// the probation ends.
	rs := testutil.MustSeries(f.p)
	if _, err := rs.AddRelease(f.held[0]); err != nil {
		t.Fatal(err)
	}
	b, err := rs.NextBatch(2, f.p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	h := testutil.SignBatch(rs, b, "issuer")
	if res, err := f.hd.AddRelease(h); err != nil || res.Missing || res.Known {
		t.Fatalf("H: %+v %v", res, err)
	}
	f.hd.Age(probe)
	pr := f.hd.PruneSome(probe)
	if pr.Versions != 2 || len(pr.Dropped) != 2 {
		t.Fatalf("the probation versions, lighter, not dropped: %+v", pr)
	}
	for _, id := range probe {
		if f.hd.Has(id) || !f.hd.Dropped(id) {
			t.Fatal("a probation version is still held")
		}
	}
	if !f.hd.Has(f.id(h)) {
		t.Fatal("H, taken just before, was dropped with the probation versions")
	}
	// The next full Prune, when it comes (PruneDue), still finds H taken
	// since the last Prune: the probation started no new Prune count.
	if pr := f.hd.Prune(); !f.hd.Has(f.id(h)) {
		t.Fatalf("H lost its grace to the probation's Prune: %+v", pr)
	}
	// H has two pools to held batch 1's one: weighed in both, it is
	// heavier.
	sH := f.version(t, f.held[0], h)
	f.weigh(t, sH, h.Batch.StartPool, hs)
	if _, r := f.weigh(t, sH, h.Batch.EndPool, hs); f.hd.Tip() != f.id(h) {
		wh, _ := f.hd.From(f.id(h))
		w1, _ := f.hd.From(f.id(f.held[1]))
		t.Fatalf("H, heavier once its weight came, not selected: %+v tip %s H %s held1 %s wH %v w1 %v", r, f.hd.Tip().Short(), f.id(h).Short(), f.id(f.held[1]).Short(), wh, w1)
	}
}
