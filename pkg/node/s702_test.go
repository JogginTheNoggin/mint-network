package node_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S7-02 (G17.2a, D353): with every outside batch source off, the network
// is still on. AddRelease is the path a peer's release takes (p2p.Host
// calls it for each release a peer sends), and the node takes the batch
// while batch_sources.no_import is set. Only poon series add-release
// reads that setting (cli.TestS702ImportOffRefusesAddRelease).
func TestS702APeerReleaseIsTakenWithImportOff(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id := s.ID()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x[:2]})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id})
		pol.BatchSources = nodepolicy.BatchSources{NoImport: true}
	})
	n := f.open()
	defer n.Close()
	res, err := n.AddRelease(x[2])
	if err != nil || !res.Added {
		t.Fatalf("a peer's release with import off: %+v %v", res, err)
	}
	run, _ := n.Engine().Series(id)
	if run.Batches() != 3 {
		t.Fatalf("%d batches, want 3", run.Batches())
	}
}
