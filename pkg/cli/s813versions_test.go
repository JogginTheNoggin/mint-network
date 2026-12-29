package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-13 (D383): poon batch list -versions lists every version the
// running node holds of each batch, the selected one and its rivals, from
// the node's versions read; a rival given with poon batch add shows as
// not selected, and the plain list is unchanged.
func TestS813BatchListShowsRivalVersions(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	y := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 2 })
	s := testutil.MustSeries(p)
	id := s.ID()
	dir := t.TempDir()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x}}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	pol.RPC.Listen, pol.P2P.Listen = "127.0.0.1:0", "127.0.0.1:0"
	must(t, nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol))
	stop := startNode(t, dir)
	defer stop()

	files := t.TempDir()
	file := filepath.Join(files, "series.json")
	b, _ := json.Marshal(p)
	must(t, os.WriteFile(file, b, 0o600))
	list := filepath.Join(files, "releases.json")
	b, _ = json.Marshal(x)
	must(t, os.WriteFile(list, b, 0o600))
	for i, r := range y {
		rf := filepath.Join(files, "rival.json")
		b, _ := json.Marshal(r)
		must(t, os.WriteFile(rf, b, 0o600))
		if _, err := runErr("batch", "add", rf, "-dir", dir); err != nil {
			t.Fatalf("rival %d: %v", i, err)
		}
	}

	var out struct {
		Rows     []batchRowOut
		Versions []versionRow
	}
	cli(t, &out, "batch", "list", file, "-releases", list, "-to", "1", "-versions", "-dir", dir)
	if len(out.Rows) != 2 || len(out.Versions) != 4 {
		t.Fatalf("list: %+v", out)
	}
	h := s.Hash()
	for _, v := range out.Versions {
		k := v.Batch
		switch v.ID {
		case x[k].Batch.ID(h).String():
			if !v.Selected || v.Weight == "" || v.From == "" {
				t.Fatalf("running version: %+v", v)
			}
		case y[k].Batch.ID(h).String():
			if v.Selected {
				t.Fatalf("rival listed as selected: %+v", v)
			}
		default:
			t.Fatalf("a version not given: %+v", v)
		}
	}
	if k1 := out.Versions[2:]; k1[0].Batch != 1 || k1[1].Batch != 1 {
		t.Fatalf("versions not by batch: %+v", out.Versions)
	}
	var plain map[string]json.RawMessage
	cli(t, &plain, "batch", "list", file, "-releases", list)
	if _, ok := plain["versions"]; ok {
		t.Fatal("the plain list asked the node")
	}
	if table := runOut(t, "batch", "list", file, "-releases", list, "-to", "1", "-versions", "-dir", dir, "-o", "table"); !strings.Contains(table, "SELECTED") {
		t.Fatalf("table: %s", table)
	}
	for _, args := range [][]string{
		{"batch", "list", file, "-releases", list, "-to", "100", "-versions", "-dir", dir},
		{"batch", "list", file, "-versions"},
	} {
		if _, err := runErr(args...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
}
