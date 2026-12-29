package node_test

import (
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-154 (D236): taking a release of a long explicit chain checks a
// constant number of witnesses, not the whole chain again, and node.json
// and the running policy still keep every release.
func TestBlue053ReleaseCostsNoReplay(t *testing.T) {
	const kept, more = 1500, 5
	p := testutil.OpenChainParams()
	all := testutil.ChainReleases(p, kept+more, func(uint64) uint64 { return 1 })
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id := s.ID()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		// The example series first, so a release of the chain would once
		// have rebuilt it too.
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: all[:kept]})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id})
	})
	n := f.open()
	defer n.Close()
	before := series.WitnessChecks()
	for _, r := range all[kept:] {
		res, err := n.AddRelease(r)
		if err != nil || !res.Added {
			t.Fatalf("batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	if used := series.WitnessChecks() - before; used > 3*more {
		t.Fatalf("%d witness checks for %d releases of a chain of %d", used, more, kept)
	}
	pol, err := nodepolicy.Load(filepath.Join(f.dir, nodepolicy.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := len(pol.Series[1].Releases); got != kept+more {
		t.Fatalf("node.json keeps %d releases", got)
	}
	if got := len(n.Running().Series[1].Releases); got != kept+more {
		t.Fatalf("the running policy keeps %d releases", got)
	}
	// A release taken again is checked again (RED-074), and adds nothing.
	if res, err := n.AddRelease(all[kept]); err != nil || res.Added {
		t.Fatalf("again: %+v %v", res, err)
	}
}
