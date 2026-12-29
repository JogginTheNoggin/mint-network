package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/vectors"
)

// S9-09 (G25.3, D433): poon series example -batches prints the
// multi-batch example (SB 9.1) and -releases its three releases (SB 9.2).
// End to end: the files read back to the batch ids of the published
// vectors, the issuer signs the series, a node starts on it, takes the
// three releases and holds the three batches, 16 pools and 1,600 credits.
func TestS909MultiBatchExampleEndToEnd(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "series.json")
	list := filepath.Join(dir, "releases.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "example", "-batches")), 0o600))
	must(t, os.WriteFile(list, []byte(runOut(t, "series", "example", "-releases")), 0o600))
	// The plain example is unchanged: one implied batch.
	var plain struct{ Batches []batchRowOut }
	ex := filepath.Join(dir, "example.json")
	must(t, os.WriteFile(ex, []byte(runOut(t, "series", "example")), 0o600))
	cli(t, &plain, "series", "info", ex)
	if len(plain.Batches) != 1 {
		t.Fatalf("the plain example has %d batches", len(plain.Batches))
	}

	// The batch rows are SB 9.2's, and the ids are the vectors'.
	var batches struct {
		Batches uint64
		Rows    []batchRowOut
	}
	cli(t, &batches, "batch", "list", file, "-releases", list)
	s := testutil.MultiBatchSeries()
	x, y, b := testutil.NewKey(s, "X").Address.String(), testutil.NewKey(s, "Y").Address.String(), testutil.NewKey(s, "B").Address.String()
	r := batches.Rows
	if batches.Batches != 3 || len(r) != 3 || r[0].Last != 399 || r[0].Claim != x || r[1].FirstPool != 4 || r[1].LastPool != 5 ||
		r[1].Claim != "" || r[2].FirstPool != 6 || r[2].LastPool != 15 || r[2].Claim != y || r[2].Issuer != b || r[2].Last != 1599 {
		t.Fatalf("batches: %+v", batches)
	}
	v := vectors.ComputeBatches()
	for i, row := range r {
		if row.ID != v.Batches[i].ID {
			t.Errorf("batch %d id %s, vectors %s", i, row.ID, v.Batches[i].ID)
		}
	}
	var info struct {
		ID string `json:"series_id"`
	}
	cli(t, &info, "series", "info", file)
	if info.ID != v.SeriesID {
		t.Fatalf("series id %s, vectors %s", info.ID, v.SeriesID)
	}

	// The issuer, key A, signs the series; a node starts on it and takes
	// each release.
	seed := sha256.Sum256([]byte("PoON-test-key:A"))
	seedFile := filepath.Join(dir, "seed-a")
	must(t, os.WriteFile(seedFile, []byte(hex.EncodeToString(seed[:])+"\n"), 0o600))
	signed := filepath.Join(dir, "signed.json")
	must(t, os.WriteFile(signed, []byte(runOut(t, "series", "sign", file, "-seed-file", seedFile)), 0o600))
	root := t.TempDir()
	rt := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-series", signed, "-any-ceiling", "-listen", "127.0.0.1:0", "-p2p", "off"}, rt...)...)
	stop := startNode(t, filepath.Join(root, "policies", "default"))
	defer stop()
	var rels []json.RawMessage
	b2, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	must(t, json.Unmarshal(b2, &rels))
	for i, rel := range rels {
		f := filepath.Join(dir, "release.json")
		must(t, os.WriteFile(f, rel, 0o600))
		var added rpc.ReleaseReply
		cli(t, &added, append([]string{"batch", "add", f}, rt...)...)
		if !added.Added {
			t.Fatalf("release %d: %+v", i, added)
		}
	}
	var fol struct{ Series []rpc.SeriesInfo }
	cli(t, &fol, append([]string{"series", "followed"}, rt...)...)
	followed := fol.Series
	if len(followed) != 1 || followed[0].ID.String() != v.SeriesID || followed[0].Batches == nil ||
		followed[0].Batches.Batches != 3 || followed[0].Batches.Credits != 1600 || followed[0].Pools != 16 {
		t.Fatalf("followed: %+v", followed)
	}
}
