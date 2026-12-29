package seriesver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-189: VersionsOf reads the versions of one batch number from an
// index kept by number, in step with what is held: every version of batch
// 0 by id, and after a prune only those still held.
func TestVersionsOfFollowsWhatIsHeld(t *testing.T) {
	p := testutil.ExplicitParams(1, 16, 4)
	p.AllowClosed, p.AllowRotation = false, false
	base := testutil.MustSeries(p)
	hd, err := seriesver.New(base, seriesver.Config{KeepVersions: -1, PruneAfter: 2, RememberDropped: 4})
	if err != nil {
		t.Fatal(err)
	}
	s := testutil.MustSeries(p)
	for k := uint64(1); k <= 5; k++ {
		b, err := s.NextBatch(k, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := hd.AddRelease(testutil.SignBatch(s, b, "issuer")); err != nil {
			t.Fatal(err)
		}
	}
	held := func() int {
		n := 0
		for _, id := range hd.Held() {
			if r, ok := hd.Release(id); ok && r.Batch.Serial == 0 {
				n++
			}
		}
		return n
	}
	check := func(when string) {
		t.Helper()
		vs := hd.VersionsOf(0)
		if len(vs) != held() {
			t.Fatalf("%s: %d versions of batch 0, %d held", when, len(vs), held())
		}
		for i := 1; i < len(vs); i++ {
			if vs[i-1].Batch.ID(base.Hash()).Compare(vs[i].Batch.ID(base.Hash())) >= 0 {
				t.Fatalf("%s: not by id", when)
			}
		}
	}
	if len(hd.VersionsOf(0)) != 5 {
		t.Fatalf("%d versions of batch 0", len(hd.VersionsOf(0)))
	}
	check("before a prune")
	hd.Prune()
	hd.Prune()
	check("after a prune")
	if len(hd.VersionsOf(0)) == 5 {
		t.Fatal("the prune dropped nothing: the test does not show the index kept in step")
	}
	if len(hd.VersionsOf(1)) != 0 {
		t.Fatal("versions of a batch not held")
	}
}
