package node_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-169: rival releases sent again and again are new only once. A node
// prunes its batch versions by count, not on each arrival, and a rival a
// Prune dropped is Dropped when sent again: not Added, so not a first
// delivery, an announce or a write.
func TestBlue063RivalsSentAgainAreNotNew(t *testing.T) {
	for _, c := range []struct {
		name   string
		rivals int
	}{
		{"10 rivals, no Prune due", 10},
		{"past two Prunes, some dropped", 2*seriesver.DefaultPruneAfter + 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := testutil.ExplicitParams(1, uint64(c.rivals)+2, 4)
			p.AllowClosed, p.AllowRotation = false, false
			x := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 1 })
			s, err := series.New(p)
			if err != nil {
				t.Fatal(err)
			}
			id, h := s.ID(), s.Hash()
			var rs []series.Release
			for i := 0; i < c.rivals; i++ {
				b, err := s.NextBatch(uint64(i)+2, p.Issuer, hash.Zero)
				if err != nil {
					t.Fatal(err)
				}
				rs = append(rs, testutil.SignBatch(s, b, "issuer"))
			}
			f := newFixture(t, func(pol *nodepolicy.Policy) {
				pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x})
				pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id})
			})
			defer func(d time.Duration) { node.VersionsWriteDelay = d }(node.VersionsWriteDelay)
			node.VersionsWriteDelay = time.Hour
			n := f.open()
			defer n.Close()
			added, dropped := 0, 0
			for round := 0; round < 5; round++ {
				for _, r := range rs {
					res, err := n.AddRelease(r)
					if err != nil || !res.Rival {
						t.Fatalf("round %d, rival of %d pools: %+v %v", round, r.Batch.PoolCount, res, err)
					}
					if res.Added {
						added++
					}
					if rv, err := n.TakeRival(t.Context(), r); err != nil || rv.Added {
						t.Fatalf("round %d: the same rival taken again: %+v %v", round, rv, err)
					} else if rv.Dropped {
						dropped++
					}
				}
			}
			if added != c.rivals {
				t.Fatalf("%d sends of %d rivals gave %d Added", 5*c.rivals, c.rivals, added)
			}
			hd, _ := n.Engine().Versions(id)
			held := 0
			for _, r := range rs {
				if hd.Has(r.Batch.ID(h)) {
					held++
				}
			}
			if c.rivals > seriesver.DefaultPruneAfter && (dropped == 0 || held == c.rivals) {
				t.Fatalf("past PruneAfter: %d held, %d sends seen as dropped", held, dropped)
			}
			t.Logf("%d held, %d sends seen as dropped", held, dropped)
		})
	}
}
