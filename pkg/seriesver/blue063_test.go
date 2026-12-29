package seriesver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-169: PruneDue follows PruneAfter (versions off the selected chain); a version Prune drops is Dropped
// until it is held again or RememberDropped newer ones push it out.
func TestBlue063DroppedAndPruneDue(t *testing.T) {
	p := testutil.ExplicitParams(1, 16, 4)
	p.AllowClosed, p.AllowRotation = false, false
	base := testutil.MustSeries(p)
	h := base.Hash()
	hd, err := seriesver.New(base, seriesver.Config{KeepVersions: -1, PruneAfter: 2, RememberDropped: 4})
	if err != nil {
		t.Fatal(err)
	}
	s := testutil.MustSeries(p)
	var rs []series.Release
	for k := uint64(1); k <= 8; k++ {
		b, err := s.NextBatch(k, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		rs = append(rs, testutil.SignBatch(s, b, "issuer"))
	}
	// The first is selected (nothing else held); the rest are rivals.
	for i, r := range rs[:3] {
		if _, err := hd.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		if due := hd.PruneDue(); due != (i == 2) {
			t.Fatalf("after %d releases, PruneDue %v", i+1, due)
		}
	}
	hd.Prune() // spares the versions just taken
	if hd.PruneDue() {
		t.Fatal("PruneDue right after Prune")
	}
	if pr := hd.Prune(); pr.Versions != 2 {
		t.Fatalf("second Prune dropped %d", pr.Versions)
	}
	for _, r := range rs[1:3] {
		if id := r.Batch.ID(h); hd.Has(id) || !hd.Dropped(id) {
			t.Fatal("a dropped rival is held, or not Dropped")
		}
	}
	if hd.Dropped(rs[0].Batch.ID(h)) {
		t.Fatal("the selected version is Dropped")
	}
	// Held again: no longer Dropped.
	if res, err := hd.AddRelease(rs[1]); err != nil || res.Known {
		t.Fatalf("taking a dropped rival again: %+v %v", res, err)
	}
	if hd.Dropped(rs[1].Batch.ID(h)) {
		t.Fatal("a rival held again is still Dropped")
	}
	// RememberDropped 4: the oldest dropped is forgotten first.
	for _, r := range rs[3:] {
		if _, err := hd.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	hd.Prune()
	hd.Prune()
	if hd.Dropped(rs[2].Batch.ID(h)) {
		t.Fatal("the oldest dropped is still remembered past RememberDropped")
	}
	if !hd.Dropped(rs[7].Batch.ID(h)) {
		t.Fatal("the newest dropped is not remembered")
	}
}
