package node_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// keptRivals reads the rival releases versions.json keeps, or -1 when
// there is no file.
func keptRivals(t *testing.T, dir string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, node.VersionsFileName))
	if os.IsNotExist(err) {
		return -1
	}
	if err != nil {
		t.Fatal(err)
	}
	var es []struct {
		Releases []series.Release `json:"releases"`
	}
	if err := json.Unmarshal(b, &es); err != nil {
		t.Fatal(err)
	}
	k := 0
	for _, e := range es {
		k += len(e.Releases)
	}
	return k
}

// TestOrange068RivalsWrittenOnce: the rivals a node takes in a burst are
// written to versions.json once, after VersionsWriteDelay, not once each;
// Close writes what is not written yet, and a start takes them all in
// again, as before ORANGE-068.
func TestOrange068RivalsWrittenOnce(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 6, func(uint64) uint64 { return 1 })
	y := testutil.ChainReleases(p, 5, func(uint64) uint64 { return 2 })
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id, h := s.ID(), s.Hash()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id})
	})
	defer func(d time.Duration) { node.VersionsWriteDelay = d }(node.VersionsWriteDelay)

	// A write that is not due by Close: Close writes every rival.
	node.VersionsWriteDelay = time.Hour
	n := f.open()
	for _, r := range y[:3] {
		if res, err := n.AddRelease(r); err != nil || !res.Rival || !res.Added {
			t.Fatalf("rival batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	if k := keptRivals(t, f.dir); k != -1 {
		t.Fatalf("versions.json written before its delay (%d releases)", k)
	}
	n.Close()
	if k := keptRivals(t, f.dir); k != 3 {
		t.Fatalf("Close wrote %d rival releases, not 3", k)
	}

	// A write that is due while the node runs: it holds every rival taken
	// before it, and those taken after it are written by the next one.
	node.VersionsWriteDelay = 20 * time.Millisecond
	n = f.open()
	defer n.Close()
	hd, _ := n.Engine().Versions(id)
	for _, r := range y[:3] {
		if !hd.Has(r.Batch.ID(h)) {
			t.Fatalf("rival batch %d not taken in again on start", r.Batch.Serial)
		}
	}
	for _, r := range y[3:] {
		if res, err := n.AddRelease(r); err != nil || !res.Added {
			t.Fatalf("rival batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for keptRivals(t, f.dir) != len(y) {
		if time.Now().After(deadline) {
			t.Fatalf("versions.json keeps %d rival releases, not %d", keptRivals(t, f.dir), len(y))
		}
		time.Sleep(5 * time.Millisecond)
	}
	// A rival already held marks nothing: no write is due.
	if res, err := n.AddRelease(y[4]); err != nil || res.Added {
		t.Fatalf("rival batch 4 again: %+v %v", res, err)
	}
}
