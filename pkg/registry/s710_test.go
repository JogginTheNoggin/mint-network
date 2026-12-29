package registry_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/registry"
	cseries "github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S7-10 (G18.2, AR 8, D353): the registry format stays open. Today's
// address format is kept, and batches go in a separate, optional batch
// file the registry names. A registry without one reads as before; one
// with it serves batches from that file only; a reader from before D353
// still gets every address of a registry that names one.
func TestS710TheBatchFileIsSeparateAndOptional(t *testing.T) {
	p := testutil.OpenChainParams()
	rels := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	entries := []registry.Entry{{Addr: "203.0.113.5:7733", Follows: []wire.Section{series1}}}
	plain, err := registry.Encode(entries)
	if err != nil {
		t.Fatal(err)
	}
	withFile, err := registry.EncodeWithBatches(entries, "batches.json")
	if err != nil {
		t.Fatal(err)
	}
	batches, err := registry.EncodeBatches(rels[1:])
	if err != nil {
		t.Fatal(err)
	}
	// A registry that lists releases inline names no batch file: batches
	// are never read from the registry itself.
	inline := bytes.Replace(plain, []byte(`"format": 1,`), []byte(`"format": 1, "releases": `+string(mustReleasesJSON(t, rels[1:]))+`,`), 1)
	if bytes.Equal(inline, plain) {
		t.Fatal("inline releases not written")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/plain.json":
			w.Write(plain)
		case "/reg/with.json":
			w.Write(withFile)
		case "/reg/batches.json":
			w.Write(batches)
		case "/inline.json":
			w.Write(inline)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	ctx := context.Background()

	for _, path := range []string{"/plain.json", "/inline.json"} {
		reg, err := registry.FetchRegistry(ctx, srv.Client(), srv.URL+path)
		if err != nil || len(reg.Entries) != 1 || reg.Batches != "" {
			t.Fatalf("%s: %+v %v", path, reg, err)
		}
	}
	reg, err := registry.FetchRegistry(ctx, srv.Client(), srv.URL+"/reg/with.json")
	if err != nil || len(reg.Entries) != 1 || reg.Entries[0].Addr != "203.0.113.5:7733" || reg.Batches != srv.URL+"/reg/batches.json" {
		t.Fatalf("registry with a batch file: %+v %v", reg, err)
	}
	got, err := registry.FetchBatches(ctx, srv.Client(), reg.Batches)
	if err != nil || len(got) != 2 {
		t.Fatalf("batch file: %d releases, %v", len(got), err)
	}
	for i, r := range got {
		if !bytes.Equal(r.Encode(), rels[i+1].Encode()) {
			t.Fatalf("release %d read back changed", i)
		}
	}
	// A reader from before D353 (Parse, Fetch) reads the same addresses.
	if es, err := registry.Parse(withFile); err != nil || len(es) != 1 || es[0].Follows[0] != series1 {
		t.Fatalf("old reader: %+v %v", es, err)
	}
	if es, err := registry.Fetch(ctx, srv.Client(), srv.URL+"/reg/with.json"); err != nil || len(es) != 1 {
		t.Fatalf("Fetch: %+v %v", es, err)
	}
	// The registry document is not a batch file, nor the reverse.
	if _, err := registry.ParseBatches([]byte(`{"format":2,"releases":[]}`)); !errors.Is(err, registry.ErrFormat) {
		t.Fatalf("batch file format 2: %v", err)
	}
	if _, err := registry.Parse(batches); err != nil {
		// A batch file has format 1 and no nodes: an empty registry.
		t.Fatalf("batch file read as a registry: %v", err)
	}

	// A file registry names its batch file relative to its own folder.
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "reg.json"), withFile, 0o600))
	must(t, os.WriteFile(filepath.Join(dir, "batches.json"), batches, 0o600))
	for _, loc := range []string{filepath.Join(dir, "reg.json"), "file://" + filepath.Join(dir, "reg.json")} {
		reg, err := registry.FetchRegistry(ctx, nil, loc)
		if err != nil || reg.Batches != filepath.Join(dir, "batches.json") {
			t.Fatalf("%s: %+v %v", loc, reg, err)
		}
		if got, err := registry.FetchBatches(ctx, nil, reg.Batches); err != nil || len(got) != 2 {
			t.Fatalf("%s: batch file: %d, %v", loc, len(got), err)
		}
	}
}

// S7-10: a registry on the web never makes a node open a file of its own;
// a releases entry that does not decode is skipped, not the whole file.
func TestS710BatchFileLocationsAndBadEntries(t *testing.T) {
	for _, c := range []struct {
		loc, ref, want string
		bad            bool
	}{
		{"https://r.example/a/reg.json", "b.json", "https://r.example/a/b.json", false},
		{"https://r.example/a/reg.json", "/b.json", "https://r.example/b.json", false},
		{"https://r.example/a/reg.json", "https://other.example/b.json", "https://other.example/b.json", false},
		{"https://r.example/a/reg.json", "file:///etc/passwd", "", true},
		{"https://r.example/a/reg.json", "ftp://r.example/b.json", "", true},
		{"/srv/reg.json", "b.json", filepath.Join("/srv", "b.json"), false},
		{"/srv/reg.json", "file:///srv/b.json", "file:///srv/b.json", false},
		{"/srv/reg.json", "https://r.example/b.json", "https://r.example/b.json", false},
		{"/srv/reg.json", "ftp://r.example/b.json", "", true},
	} {
		got, err := registry.Resolve(c.loc, c.ref)
		if c.bad {
			if !errors.Is(err, registry.ErrBatchLocation) {
				t.Errorf("%s names %s: %q %v, want refused", c.loc, c.ref, got, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s names %s: %q %v, want %q", c.loc, c.ref, got, err, c.want)
		}
	}
	p := testutil.OpenChainParams()
	rels := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	good := string(mustReleasesJSON(t, rels[1:]))
	doc := `{"format":1,"releases":[` + strings.Trim(good, "[]") + `,"nonsense",{"batch":7}]}`
	got, err := registry.ParseBatches([]byte(doc))
	if err != nil || len(got) < 1 || !bytes.Equal(got[0].Encode(), rels[1].Encode()) {
		t.Fatalf("%d releases, %v", len(got), err)
	}
}

var series1 = wire.SeriesSection(testutil.OpenChainParams().Issuer, [32]byte{2})

func mustReleasesJSON(t *testing.T, rs []cseries.Release) []byte {
	t.Helper()
	b, err := registry.EncodeBatches(rs)
	if err != nil {
		t.Fatal(err)
	}
	i, j := bytes.IndexByte(b, '['), bytes.LastIndexByte(b, ']')
	return b[i : j+1]
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// W-59 (White, R59 D): a "batches" value this node will not open costs
// none of the registry's addresses. Fetch does not look at it, and
// FetchRegistry keeps the entries and reports the refusal in BatchErr.
func TestW59ARefusedBatchFileKeepsTheAddresses(t *testing.T) {
	entries := []registry.Entry{{Addr: "203.0.113.5:7733", Follows: []wire.Section{series1}}}
	for _, ref := range []string{"file:///etc/passwd", "ftp://r.example/b.json"} {
		doc, err := registry.EncodeWithBatches(entries, ref)
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(doc) }))
		es, err := registry.Fetch(context.Background(), srv.Client(), srv.URL+"/reg.json")
		if err != nil || len(es) != 1 {
			t.Fatalf("%s: Fetch: %+v %v", ref, es, err)
		}
		reg, err := registry.FetchRegistry(context.Background(), srv.Client(), srv.URL+"/reg.json")
		if err != nil || len(reg.Entries) != 1 || reg.Batches != "" || !errors.Is(reg.BatchErr, registry.ErrBatchLocation) {
			t.Fatalf("%s: FetchRegistry: %+v %v", ref, reg, err)
		}
		srv.Close()
	}
}

// RED-207: a file location that is not a regular file is refused at
// once, never read.
func TestRED207AFileLocationMustBeARegularFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := registry.Fetch(context.Background(), nil, dir); !errors.Is(err, registry.ErrNotRegular) {
		t.Fatalf("a folder: %v", err)
	}
	if _, err := registry.FetchBatches(context.Background(), nil, dir); !errors.Is(err, registry.ErrNotRegular) {
		t.Fatalf("a folder as a batch file: %v", err)
	}
}
