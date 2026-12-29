package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S8-13 (G22.2, D358): poon batch new, sign, info, check and list
// round-trip a batch and its release, and the release is the one poon
// series release signs; poon batch add takes it with the full check and
// keeps the no_import rule (S7-02); the old subcommands name the new ones.
func TestS813BatchRoundTripsAReleaseImplied(t *testing.T) {
	dir := t.TempDir()
	issuerSeed, addr := issuerKey(t, dir, "5f")
	otherSeed, _ := issuerKey(t, dir, "6a")
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-pool-size", "4", "-min-pools", "1", "-max-pools", "1", "-max-batches", "none", "-issuer", addr)), 0o600))
	signed := filepath.Join(dir, "signed.json")
	must(t, os.WriteFile(signed, []byte(runOut(t, "series", "sign", file, "-seed-file", issuerSeed)), 0o600))

	unsigned := filepath.Join(dir, "batch1.json")
	must(t, os.WriteFile(unsigned, []byte(runOut(t, "batch", "new", file, "-batch", "1")), 0o600))
	var nb struct {
		Batch struct {
			Serial uint64 `json:"batch_serial_id"`
		} `json:"batch"`
		ID string `json:"batch_id"`
	}
	cli(t, &nb, "batch", "info", file, unsigned)
	if nb.Batch.Serial != 1 || nb.ID == "" {
		t.Fatalf("info of the unsigned batch: %+v", nb)
	}
	var unsignedInfo struct{ Signed bool }
	cli(t, &unsignedInfo, "batch", "info", file, unsigned)
	if unsignedInfo.Signed {
		t.Fatal("an unsigned batch shows as signed")
	}
	if _, err := runErr("batch", "check", file, unsigned); err == nil {
		t.Fatal("an unsigned batch passed the check")
	}
	// Only the issuer in force signs.
	if _, err := runErr("batch", "sign", file, unsigned, "-seed-file", otherSeed); err == nil || !strings.Contains(err.Error(), "not the issuer in force") {
		t.Fatalf("another key signed: %v", err)
	}
	rel := filepath.Join(dir, "release1.json")
	out := runOut(t, "batch", "sign", file, unsigned, "-seed-file", issuerSeed)
	must(t, os.WriteFile(rel, []byte(out), 0o600))
	if old := runOut(t, "batch", "sign", file, "-batch", "1", "-seed-file", issuerSeed); old != out {
		t.Fatalf("poon batch new + sign differs from poon batch sign -batch:\n%s\n%s", out, old)
	}
	var checked struct {
		Valid bool
		Batch uint64
		ID    string `json:"batch_id"`
	}
	cli(t, &checked, "batch", "check", file, rel)
	if !checked.Valid || checked.Batch != 1 || checked.ID != nb.ID {
		t.Fatalf("check: %+v", checked)
	}
	list := filepath.Join(dir, "releases.json")
	b, _ := json.Marshal([]json.RawMessage{json.RawMessage(out)})
	must(t, os.WriteFile(list, b, 0o600))
	var batches struct {
		Batches uint64
		Rows    []batchRowOut
	}
	cli(t, &batches, "batch", "list", file, "-releases", list, "-to", "1")
	if batches.Batches != 2 || len(batches.Rows) != 2 || !batches.Rows[1].Exists {
		t.Fatalf("list: %+v", batches)
	}

	// batch add: the no_import rule, then the release taken.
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
	setImport(true)
	if _, err := runErr(append([]string{"batch", "add", rel}, r...)...); !errors.Is(err, nodepolicy.ErrSourceOff) {
		t.Fatalf("batch add with import off: %v", err)
	}
	setImport(false)
	if _, err := runErr(append([]string{"batch", "add", unsigned}, r...)...); err == nil {
		t.Fatal("batch add took an unsigned batch")
	}
	var added rpc.ReleaseReply
	cli(t, &added, append([]string{"batch", "add", rel}, r...)...)
	if !added.Added || !added.Saved {
		t.Fatalf("batch add: %+v", added)
	}

	// The old subcommands are gone (S9-03); poon series names poon batch.
	for _, sub := range []string{"release", "batches", "add-release"} {
		if _, err := runErr("series", sub, file); err == nil || !strings.Contains(err.Error(), "unknown series subcommand") {
			t.Errorf("series %s: %v", sub, err)
		}
	}
	if _, err := runErr("series"); err == nil || !strings.Contains(err.Error(), "poon batch") || strings.Contains(err.Error(), "release") {
		t.Errorf("series alone: %v", err)
	}
}

// S8-13 on a series whose batches name their own fields: batch new -next
// builds each, the issuer in force signs it, and after a rotation only
// the new issuer can.
func TestS813BatchNextAndRotation(t *testing.T) {
	dir := t.TempDir()
	seedA, a := issuerKey(t, dir, "a1")
	seedB, bAddr := issuerKey(t, dir, "b2")
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-pool-size", "100", "-min-pools", "2", "-max-pools", "10",
		"-max-batches", "none", "-closed", "-rotation", "-issuer", a)), 0o600))
	list := filepath.Join(dir, "releases.json")
	var kept []json.RawMessage
	step := func(seed string, args ...string) error {
		t.Helper()
		extra := []string{}
		if len(kept) > 0 {
			b, _ := json.Marshal(kept)
			must(t, os.WriteFile(list, b, 0o600))
			extra = []string{"-releases", list}
		}
		unsigned := filepath.Join(dir, "next.json")
		must(t, os.WriteFile(unsigned, []byte(runOut(t, append(append([]string{"batch", "new", file, "-next"}, args...), extra...)...)), 0o600))
		out, err := runErr(append([]string{"batch", "sign", file, unsigned, "-seed-file", seed}, extra...)...)
		if err != nil {
			return err
		}
		kept = append(kept, json.RawMessage(out))
		return nil
	}
	must(t, step(seedA, "-pools", "4"))
	must(t, step(seedA, "-pools", "10", "-new-issuer", bAddr))
	if err := step(seedA, "-pools", "2"); err == nil || !strings.Contains(err.Error(), "not the issuer in force") {
		t.Fatalf("the old issuer signed after the rotation: %v", err)
	}
	must(t, step(seedB, "-pools", "2"))
	b, _ := json.Marshal(kept)
	must(t, os.WriteFile(list, b, 0o600))
	var batches struct {
		Batches uint64
		Rows    []batchRowOut
	}
	cli(t, &batches, "batch", "list", file, "-releases", list)
	if batches.Batches != 3 || batches.Rows[1].Issuer != bAddr || !batches.Rows[2].Exists {
		t.Fatalf("list: %+v", batches)
	}
}
