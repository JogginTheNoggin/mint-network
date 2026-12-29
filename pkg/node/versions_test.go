package node_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// Step 4d-3b-1 (D266): a release of another version of an explicit chain
// is taken into the series' batch versions, never refused for that
// (lifting Black's C1 on the release path), and kept in versions.json,
// not node.json; the node keeps running its chain. On start the rivals
// are taken in again, each checked in full; one that no longer checks is
// left out.
func TestRivalReleasesAreHeldAndKept(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	y := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 2 }) // rival batch 0, then batch 1 on it
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id, h := s.ID(), s.Hash()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x[:1]})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id})
	})
	n := f.open()
	// Batch 1' before batch 0': waits, not invalid, nothing kept.
	if _, err := n.AddRelease(y[1]); !errors.Is(err, node.ErrRivalWaiting) {
		t.Fatalf("batch 1' before batch 0': %v", err)
	}
	for _, r := range y {
		res, err := n.AddRelease(r)
		if err != nil || !res.Rival || !res.Added || res.Batches != 1 {
			t.Fatalf("rival batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	if res, err := n.AddRelease(y[1]); err != nil || !res.Rival || res.Added {
		t.Fatalf("rival batch 1 again: %+v %v", res, err)
	}
	// The running chain still extends, and its batch versions with it.
	if res, err := n.AddRelease(x[1]); err != nil || res.Rival || !res.Added || res.Batches != 2 {
		t.Fatalf("batch 1 of the running chain: %+v %v", res, err)
	}
	hd, ok := n.Engine().Versions(id)
	if !ok || !hd.Has(x[1].Batch.ID(h)) || hd.Tip() != x[1].Batch.ID(h) {
		t.Fatal("the batch versions do not follow the running chain")
	}
	pol, err := nodepolicy.Load(filepath.Join(f.dir, nodepolicy.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := pol.Series[1].Releases; len(got) != 2 || got[1].Batch.ID(h) != x[1].Batch.ID(h) {
		t.Fatalf("node.json keeps %d releases", len(got))
	}
	n.Close()

	// Taken in again on start.
	n = f.open()
	hd, _ = n.Engine().Versions(id)
	for _, r := range y {
		if !hd.Has(r.Batch.ID(h)) {
			t.Fatalf("rival batch %d not taken in again on start", r.Batch.Serial)
		}
	}
	n.Close()

	// A rival whose witness was changed no longer checks: left out, and
	// the one built on it waits.
	path := filepath.Join(f.dir, node.VersionsFileName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var es []struct {
		Series   json.RawMessage  `json:"series"`
		Releases []series.Release `json:"releases"`
	}
	if err := json.Unmarshal(b, &es); err != nil || len(es) != 1 || len(es[0].Releases) != 2 {
		t.Fatalf("%s: %v %+v", node.VersionsFileName, err, es)
	}
	bad := testutil.SignBatch(s, y[0].Batch, "someone else")
	es[0].Releases[0] = bad
	b, _ = json.Marshal(es)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	n = f.open()
	defer n.Close()
	hd, _ = n.Engine().Versions(id)
	if hd.Has(y[0].Batch.ID(h)) || hd.Has(y[1].Batch.ID(h)) {
		t.Fatal("a rival that no longer checks was taken in")
	}
	if !hd.Has(x[1].Batch.ID(h)) {
		t.Fatal("the running chain is not held")
	}
}
