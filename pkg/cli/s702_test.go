package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S7-02 (G17.2a, D353): manual import is an outside batch source node
// policy may turn off. With batch_sources.no_import set, poon series
// add-release is refused on a running node and on node.json alike, and
// node.json keeps no release; turned on again, the same release is
// checked and taken. (A peer's release never comes this way: see
// node.TestS702APeerReleaseIsTakenWithImportOff.)
func TestS702ImportOffRefusesAddRelease(t *testing.T) {
	dir := t.TempDir()
	issuerSeed, addr := issuerKey(t, dir, "5f")
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-pool-size", "4", "-min-pools", "1", "-max-pools", "1", "-max-batches", "none", "-issuer", addr)), 0o600))
	signed := filepath.Join(dir, "signed.json")
	must(t, os.WriteFile(signed, []byte(runOut(t, "series", "sign", file, "-seed-file", issuerSeed)), 0o600))
	rel := filepath.Join(dir, "batch1.json")
	must(t, os.WriteFile(rel, []byte(runOut(t, "batch", "sign", file, "-batch", "1", "-seed-file", issuerSeed)), 0o600))

	root := t.TempDir()
	r := []string{"-root", root}
	runOut(t, append([]string{"init", "-series", signed, "-listen", "127.0.0.1:0", "-p2p", "off"}, r...)...)
	path := filepath.Join(root, "policies", "default", nodepolicy.FileName)
	setImport := func(off bool) {
		t.Helper()
		p, err := nodepolicy.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		p.BatchSources.NoImport = off
		must(t, nodepolicy.Save(path, p))
	}
	releases := func() int {
		t.Helper()
		p, err := nodepolicy.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		return len(p.Series[0].Releases)
	}
	setImport(true)

	// On node.json, with no node running.
	if _, err := runErr(append([]string{"batch", "add", rel}, r...)...); !errors.Is(err, nodepolicy.ErrSourceOff) || !strings.Contains(err.Error(), "no_import") {
		t.Fatalf("add-release on node.json with import off: %v", err)
	}
	if n := releases(); n != 0 {
		t.Fatalf("node.json keeps %d releases", n)
	}

	// On a running node: refused at once, no reload needed.
	stop := startNode(t, filepath.Join(root, "policies", "default"))
	defer stop()
	if _, err := runErr(append([]string{"batch", "add", rel}, r...)...); err == nil || !strings.Contains(err.Error(), "no_import") {
		t.Fatalf("add-release on a running node with import off: %v", err)
	}
	if n := releases(); n != 0 {
		t.Fatalf("node.json keeps %d releases", n)
	}
	setImport(false)
	var added rpc.ReleaseReply
	cli(t, &added, append([]string{"batch", "add", rel}, r...)...)
	if !added.Added || !added.InPlace || added.Batches != 2 {
		t.Fatalf("add-release with import on: %+v", added)
	}
	if n := releases(); n != 1 {
		t.Fatalf("node.json keeps %d releases, want 1", n)
	}
}
