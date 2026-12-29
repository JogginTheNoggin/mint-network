package node_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S7-03 and S7-04 (D351): the node's credit.* settings reach the batch
// versions and their pools: keep_versions (floor 2) and the pending
// limits, the defaults when left out.
func TestS703S704CreditSettingsReachTheVersions(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id := s.ID()
	for name, c := range map[string]struct {
		set                      nodepolicy.Credit
		keep, pending, perCredit int
		age                      time.Duration
	}{
		"defaults": {nodepolicy.Credit{}, seriesver.DefaultKeepVersions, nodepolicy.BoundCreditMaxPending.Default, nodepolicy.BoundCreditPendingPerCredit.Default, 24 * time.Hour},
		"floors":   {nodepolicy.Credit{KeepVersions: 2, MaxPending: 64, PendingPerCredit: 4, PendingAgeSeconds: 600}, 2, 64, 4, 10 * time.Minute},
		"ceilings": {nodepolicy.Credit{KeepVersions: 256, MaxPending: 1 << 20, PendingPerCredit: 4096, PendingAgeSeconds: 30 * 24 * 3600}, 256, 1 << 20, 4096, 30 * 24 * time.Hour},
	} {
		f := newFixture(t, func(pol *nodepolicy.Policy) {
			pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x})
			pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id})
			pol.Credit = c.set
		})
		n := f.open()
		hd, ok := n.Engine().Versions(id)
		if !ok {
			t.Fatalf("%s: no versions", name)
		}
		pc := hd.PoolsConfig()
		if hd.KeepVersions() != c.keep || pc.MaxPending != c.pending || pc.PendingPerCredit != c.perCredit || pc.PendingAge != c.age {
			t.Fatalf("%s: keep %d, pending %d, per credit %d, age %v", name, hd.KeepVersions(), pc.MaxPending, pc.PendingPerCredit, pc.PendingAge)
		}
		n.Close()
	}
	// Below a floor or above a ceiling is refused, the bound named.
	for _, c := range []nodepolicy.Credit{{KeepVersions: 1}, {KeepVersions: 257}, {MaxPending: 63}, {PendingPerCredit: 3}, {PendingAgeSeconds: 599}} {
		pol := nodepolicy.Default()
		pol.Credit = c
		if err := pol.Validate(); err == nil {
			t.Fatalf("%+v taken", c)
		}
	}
}
