package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

func runErr(args ...string) (string, error) {
	var out bytes.Buffer
	err := run(args, &out)
	return out.String(), err
}

// issuerKey writes a seed file and returns it with its 1-of-1 address.
func issuerKey(t *testing.T, dir, hex string) (string, string) {
	t.Helper()
	seedFile := filepath.Join(dir, "seed-"+hex[:2])
	if err := os.WriteFile(seedFile, []byte(strings.Repeat(hex, 32)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var key struct{ Address string }
	cli(t, &key, "keygen", "-seed-file", seedFile)
	return seedFile, key.Address
}

type batchRowOut struct {
	Batch     uint64
	First     uint64 `json:"start_credit_serial_id"`
	Last      uint64 `json:"end_credit_serial_id"`
	FirstPool uint64 `json:"start_pool_serial_id"`
	LastPool  uint64 `json:"end_pool_serial_id"`
	Units     string
	ID        string `json:"batch_id"`
	Issuer    string
	Claim     string `json:"claim_address"`
	Exists    bool
}

// D235: an issuer makes a series whose batches follow from it, signs it,
// lists its batches and releases batch 2; the release checks, an edited
// one does not, and a node policy that lists the series follows batch 0.
func TestSeriesReleaseCLI(t *testing.T) {
	dir := t.TempDir()
	seedFile, addr := issuerKey(t, dir, "ab")
	// B1.4: with no issuer every batch must be implied.
	if out, err := runErr("series", "new", "-max-batches", "none"); err == nil || !strings.Contains(err.Error(), "every batch implied") {
		t.Fatalf("no issuer and no batch limit: %v %s", err, out)
	}
	if _, err := runErr("series", "new", "-rotation"); err == nil {
		t.Fatal("-rotation without -issuer")
	}
	file := filepath.Join(dir, "series.json")
	out := runOut(t, "series", "new", "-min-pools", "1", "-max-pools", "1", "-pool-size", "4", "-max-batches", "3", "-issuer", addr)
	if err := os.WriteFile(file, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"allow_issuer": true`) || !strings.Contains(out, `"max_batches": 3`) {
		t.Fatalf("series new:\n%s", out)
	}
	var batches struct {
		ID      string `json:"series_id"`
		Batches uint64
		Rows    []batchRowOut
	}
	cli(t, &batches, "batch", "list", file)
	if r := batches.Rows; batches.Batches != 1 || len(r) != 3 || !r[0].Exists || r[1].Exists || r[1].First != 4 || r[1].Last != 7 ||
		r[2].Last != 11 || r[2].Units != "400" || r[1].Issuer != addr || r[1].Claim != "" {
		t.Fatalf("batches: %+v", batches)
	}

	var signed struct {
		Witness string `json:"issuer_witness"`
	}
	cli(t, &signed, "series", "sign", file, "-seed-file", seedFile)

	rel := filepath.Join(dir, "batch2.json")
	out = runOut(t, "batch", "sign", file, "-batch", "2", "-seed-file", seedFile)
	if err := os.WriteFile(rel, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
	var check struct {
		Valid   bool
		Batch   uint64
		BatchID string `json:"batch_id"`
		Last    uint64 `json:"end_credit_serial_id"`
	}
	cli(t, &check, "batch", "check", file, rel)
	if !check.Valid || check.Batch != 2 || check.BatchID != batches.Rows[2].ID || check.Last != 11 {
		t.Fatalf("check: %+v", check)
	}
	// -check - reads the release from standard input (GUI-027).
	var piped bytes.Buffer
	b, _ := os.ReadFile(rel)
	if err := run([]string{"batch", "check", file, "-"}, &stdio{Writer: &piped, in: bufio.NewReader(bytes.NewReader(b))}); err != nil || !strings.Contains(piped.String(), `"valid": true`) {
		t.Fatalf("-check -: %v\n%s", err, piped.String())
	}
	// A changed batch fails: its fields no longer follow, or its witness
	// no longer signs it.
	bad := filepath.Join(dir, "bad.json")
	for _, edit := range [][2]string{{`"batch_serial_id": 2`, `"batch_serial_id": 1`}, {`"end_credit_serial_id": 11`, `"end_credit_serial_id": 12`}} {
		if !strings.Contains(out, edit[0]) {
			t.Fatalf("no %s in\n%s", edit[0], out)
		}
		if err := os.WriteFile(bad, []byte(strings.Replace(out, edit[0], edit[1], 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := runErr("batch", "check", file, bad); err == nil {
			t.Fatalf("an edited release checked: %s", edit[1])
		}
	}
	for _, args := range [][]string{
		{"batch", "sign", file, "-batch", "3", "-seed-file", seedFile},
	} {
		if _, err := runErr(args...); err == nil {
			t.Fatalf("%v was released", args)
		}
	}
	if _, err := signNext(t, file, seedFile, "-pools", "1"); err == nil {
		t.Fatal("-next was released on a series whose batches follow from it")
	}
	other, _ := issuerKey(t, dir, "cd")
	if _, err := runErr("batch", "sign", file, "-batch", "2", "-seed-file", other); err == nil || !strings.Contains(err.Error(), "not the issuer in force") {
		t.Fatalf("another key released: %v", err)
	}
	fixed := filepath.Join(dir, "fixed.json")
	if err := os.WriteFile(fixed, []byte(runOut(t, "series", "example")), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runErr("batch", "sign", fixed, "-batch", "1"); err == nil || !strings.Contains(err.Error(), "every batch implied") {
		t.Fatalf("a release on a fixed series: %v", err)
	}

	// A node policy that lists it with its issuer witness follows batch 0.
	s, err := readSeriesFile(file)
	if err != nil {
		t.Fatal(err)
	}
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: s.Params(), IssuerWitness: signed.Witness}}
	if acc, ref := pol.Accepted(); len(acc) != 1 || len(ref) != 0 || acc[0].Series.Batches() != 1 {
		t.Fatalf("accepted %d, refused %v", len(acc), ref)
	}
	if w, err := nodepolicy.DecodeWitness(signed.Witness); err != nil || s.CheckIssuer(w) != nil {
		t.Fatalf("issuer witness: %v", err)
	}
}

// SB 9: a series whose batches name their own fields. The issuer builds
// each next batch on the releases so far (-releases), rotates to a new
// issuer, and the new issuer signs the batch after.
func TestSeriesReleaseExplicitCLI(t *testing.T) {
	dir := t.TempDir()
	seedA, a := issuerKey(t, dir, "a1")
	seedB, b := issuerKey(t, dir, "b2")
	_, x := issuerKey(t, dir, "c3")
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-pool-size", "100", "-min-pools", "2", "-max-pools", "10",
		"-max-batches", "none", "-closed", "-rotation", "-issuer", a)), 0o600))
	if _, err := runErr("batch", "sign", file, "-batch", "1", "-seed-file", seedA); err == nil {
		t.Fatal("-batch on a series whose batches name their fields")
	}
	list := filepath.Join(dir, "releases.json")
	var kept []json.RawMessage
	release := func(seed string, args ...string) {
		t.Helper()
		if len(kept) > 0 {
			b, _ := json.Marshal(kept)
			must(t, os.WriteFile(list, b, 0o600))
			args = append(args, "-releases", list)
		}
		out, err := signNext(t, file, seed, args...)
		must(t, err)
		kept = append(kept, json.RawMessage(out))
	}
	release(seedA, "-pools", "4", "-claim", x)
	release(seedA, "-pools", "2")
	release(seedA, "-pools", "10", "-new-issuer", b)
	// A cannot sign after the rotation; B can.
	bs, _ := json.Marshal(kept)
	must(t, os.WriteFile(list, bs, 0o600))
	if _, err := signNext(t, file, seedA, "-pools", "2", "-releases", list); err == nil || !strings.Contains(err.Error(), "not the issuer in force") {
		t.Fatalf("A after the rotation: %v", err)
	}
	release(seedB, "-pools", "2")
	bs, _ = json.Marshal(kept)
	must(t, os.WriteFile(list, bs, 0o600))
	var batches struct {
		Batches uint64
		Rows    []batchRowOut
	}
	cli(t, &batches, "batch", "list", file, "-releases", list)
	r := batches.Rows
	if batches.Batches != 4 || len(r) != 4 || r[0].Claim != x || r[0].Last != 399 || r[1].First != 400 || r[1].Claim != "" ||
		r[2].FirstPool != 6 || r[2].LastPool != 15 || r[2].Issuer != b || r[3].First != 1600 || !r[3].Exists {
		t.Fatalf("batches: %+v", batches)
	}
	// Out of order, the list is refused.
	bs, _ = json.Marshal([]json.RawMessage{kept[1], kept[0]})
	must(t, os.WriteFile(list, bs, 0o600))
	if _, err := runErr("batch", "list", file, "-releases", list); err == nil {
		t.Fatal("releases out of order were taken")
	}
}

// series info, the signed release and its check print a batch's serials
// and pools as ranges, never lists (GUI ORANGE-018, ORANGE-034).
func TestSeriesBatchesAsRanges(t *testing.T) {
	dir := t.TempDir()
	seedFile, addr := issuerKey(t, dir, "cd")
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-pool-size", "4", "-min-pools", "250000", "-max-pools", "250000",
		"-max-batches", "none", "-issuer", addr)), 0o600))
	var info struct {
		Supply  string
		Ceiling string
		Pools   []struct{ Index uint64 }
		Batches []batchRowOut
	}
	out := runOut(t, "series", "info", file)
	cli(t, &info, "series", "info", file)
	if info.Supply != "grows" || info.Ceiling != "none" || len(info.Pools) != 1000 || len(info.Batches) != 10 {
		t.Fatalf("series info:\n%.2000s", out)
	}
	if p := info.Batches[1]; p.Batch != 1 || p.First != 1000000 || p.Last != 1999999 || p.FirstPool != 250000 || p.LastPool != 499999 || p.Units != "100000000" || p.Exists {
		t.Fatalf("batch 1: %+v", p)
	}
	var rows struct{ Rows []batchRowOut }
	cli(t, &rows, "batch", "list", file, "-from", "1", "-to", "1")
	if len(rows.Rows) != 1 || rows.Rows[0] != info.Batches[1] {
		t.Fatalf("series batches %+v, series info %+v", rows.Rows, info.Batches[1])
	}
	rel := filepath.Join(dir, "batch1.json")
	out = runOut(t, "batch", "sign", file, "-batch", "1", "-seed-file", seedFile)
	must(t, os.WriteFile(rel, []byte(out), 0o600))
	var r struct {
		Batch   series.Batch
		Witness string
		BatchID string `json:"batch_id"`
		Units   string
	}
	must(t, json.Unmarshal([]byte(out), &r))
	if r.Witness == "" || r.BatchID != info.Batches[1].ID || r.Units != "100000000" || r.Batch.EndCredit != 1999999 {
		t.Fatalf("release:\n%s", out)
	}
	var check struct {
		Valid    bool
		First    uint64 `json:"start_credit_serial_id"`
		LastPool uint64 `json:"end_pool_serial_id"`
		Summary  string
	}
	cli(t, &check, "batch", "check", file, rel)
	if !check.Valid || check.First != 1000000 || check.LastPool != 499999 || !strings.Contains(check.Summary, "batch 1") {
		t.Fatalf("check: %+v", check)
	}
	// CU-09: batch list, series info's batch rows and batch check print
	// only the new range names.
	for _, args := range [][]string{{"batch", "check", file, rel}, {"batch", "list", file, "-from", "1", "-to", "1"}} {
		got := runOut(t, args...)
		for _, old := range []string{"first_serial", "last_serial", "first_pool", "last_pool"} {
			if strings.Contains(got, `"`+old+`"`) {
				t.Fatalf("%v prints %s:\n%s", args, old, got)
			}
		}
	}
	infoOut := runOut(t, "series", "info", file)
	for _, old := range []string{"first_serial", "last_serial", "first_pool", "last_pool"} {
		if strings.Contains(infoOut, `"`+old+`"`) {
			t.Fatalf("series info prints %s:\n%.2000s", old, infoOut)
		}
	}
	if !strings.Contains(infoOut, `"start_credit_serial_id"`) {
		t.Fatalf("series info's pools lack start_credit_serial_id:\n%.2000s", infoOut)
	}
	fixed := filepath.Join(dir, "fixed.json")
	must(t, os.WriteFile(fixed, []byte(runOut(t, "series", "new")), 0o600))
	if out := runOut(t, "series", "info", fixed); !strings.Contains(out, `"supply": "fixed"`) || !strings.Contains(out, `"ceiling": "8"`) {
		t.Fatalf("fixed series info:\n%s", out)
	}
}

// A node follows a series signed by its issuer whose batches follow from
// it. A claim in batch 1 waits until the issuer's release of batch 1 is
// added; add-release keeps it in node.json and the running node follows
// batch 1's pools at once (D168).
func TestSeriesBatchesOnANode(t *testing.T) {
	dir := t.TempDir()
	issuerSeed, addr := issuerKey(t, dir, "5e")
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-pool-size", "4", "-min-pools", "1", "-max-pools", "1", "-max-batches", "none", "-issuer", addr)), 0o600))
	signed := filepath.Join(dir, "signed.json")
	must(t, os.WriteFile(signed, []byte(runOut(t, "series", "sign", file, "-seed-file", issuerSeed)), 0o600))
	// poon series info reads the signed file too; -h is help, not a file
	// (GUI-GREEN-051).
	if a, b := runOut(t, "series", "info", signed), runOut(t, "series", "info", file); a != b || !strings.Contains(a, `"supply": "grows"`) {
		t.Fatalf("series info of the signed file:\n%s\nof the params file:\n%s", a, b)
	}
	if out := runOut(t, "series", "info", "-h"); !strings.Contains(out, "usage: poon series info") {
		t.Fatalf("series info -h: %s", out)
	}
	rel := filepath.Join(dir, "batch1.json")
	must(t, os.WriteFile(rel, []byte(runOut(t, "batch", "sign", file, "-batch", "1", "-seed-file", issuerSeed)), 0o600))

	root := t.TempDir()
	r := []string{"-root", root}
	if out := runOut(t, append([]string{"init", "-series", signed, "-listen", "127.0.0.1:0", "-p2p", "off"}, r...)...); strings.Contains(out, "note:") {
		t.Fatalf("init of a signed series:\n%s", out)
	}
	stop := startNode(t, filepath.Join(root, "policies", "default"))
	defer stop()
	alice := seedFile(t, strings.Repeat("a1", 32))
	cli(t, nil, append([]string{"claim", "-seed-file", alice, "-serial", "2"}, r...)...)
	if _, err := runErr(append([]string{"claim", "-seed-file", alice, "-serial", "5"}, r...)...); err == nil || !strings.Contains(err.Error(), "waiting for a batch") || !strings.Contains(err.Error(), "poon batch add FILE") || ExitCode(err) != ExitWaiting {
		t.Fatalf("a claim in batch 1 before its release: %v (exit %d)", err, ExitCode(err))
	}
	var followed struct{ Series []rpc.SeriesInfo }
	cli(t, &followed, append([]string{"series", "followed"}, r...)...)
	if len(followed.Series) != 1 || followed.Series[0].Batches == nil || followed.Series[0].Batches.Batches != 1 || *followed.Series[0].Batches.NextBatch != 1 {
		t.Fatalf("series followed before the release: %+v", followed)
	}
	var added rpc.ReleaseReply
	cli(t, &added, append([]string{"batch", "add", rel}, r...)...)
	if !added.Added || !added.Saved || added.Reloading || !added.InPlace || added.Batches != 2 || added.Credits != 8 {
		t.Fatalf("add-release: %+v", added)
	}
	var err error
	for i := 0; i < 100; i++ {
		if _, err = runErr(append([]string{"claim", "-seed-file", alice, "-serial", "5"}, r...)...); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("a claim in batch 1 after its release: %v", err)
	}
	cli(t, &followed, append([]string{"series", "followed"}, r...)...)
	if v := followed.Series[0].Batches; v == nil || v.Batches != 2 || *v.NextBatch != 2 || v.Credits != 8 || v.Units == "" || len(v.Releases) != 1 || v.Releases[0].Batch.Serial != 1 {
		t.Fatalf("series followed after the release: %+v", v)
	}
	// GREEN-050: a release that changes nothing says why.
	var note struct {
		Added bool
		Note  string
	}
	cli(t, &note, append([]string{"batch", "add", rel}, r...)...)
	if note.Added || !strings.Contains(note.Note, "already held") {
		t.Errorf("the same release again: %+v", note)
	}
	rel3 := filepath.Join(dir, "batch3.json")
	must(t, os.WriteFile(rel3, []byte(runOut(t, "batch", "sign", file, "-batch", "3", "-seed-file", issuerSeed)), 0o600))
	cli(t, nil, append([]string{"batch", "add", rel3}, r...)...)
	var table string
	for i := 0; i < 100; i++ {
		if table, _ = runErr(append([]string{"series", "followed", "-o", "table"}, r...)...); strings.Contains(table, "16") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(table, "SUPPLY") || !strings.Contains(table, "grows") || !strings.Contains(table, "NEXT_BATCH") || strings.Contains(table, "{") {
		t.Errorf("series followed -o table:\n%s", table)
	}
	p, err := nodepolicy.Load(filepath.Join(root, "policies", "default", nodepolicy.FileName))
	if err != nil || len(p.Series[0].Releases) == 0 || p.Series[0].Releases[len(p.Series[0].Releases)-1].Batch.Serial != 3 {
		t.Fatalf("node.json keeps %+v: %v", p.Series, err)
	}
}

// A node keeps a series with no batch yet listed: poon init says what it
// needs (GREEN-049), and poon series batches past the last batch is empty.
func TestSeriesWithNoBatchNotes(t *testing.T) {
	dir := t.TempDir()
	addr := strings.Repeat("9d", 32)
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-max-pools", "4", "-max-batches", "3", "-issuer", addr)), 0o600))
	var rows struct{ Rows []batchRowOut }
	cli(t, &rows, "batch", "list", file, "-from", "5")
	if len(rows.Rows) != 0 {
		t.Errorf("batches past the last: %+v", rows)
	}
	node := filepath.Join(dir, "node")
	os.MkdirAll(node, 0o700)
	init := runOut(t, "init", "-dir", node, "-p2p", "off", "-series", file)
	if !strings.Contains(init, "has no batch yet") || !strings.Contains(init, "poon batch add") {
		t.Errorf("init:\n%s", init)
	}
	c := checkNamed(doctor(io.Discard, node), "series")
	if strings.Contains(c.Fix, "correct or remove") {
		t.Errorf("doctor series: %+v", c)
	}
	// With an implied series beside it, init says nothing extra.
	fixed := runOut(t, "init", "-dir", t.TempDir(), "-p2p", "off", "-example")
	if strings.Contains(fixed, "note:") {
		t.Errorf("init of a fixed series:\n%s", fixed)
	}
}

// poon series batches -o table lists one row per batch (GREEN-049's idea).
func TestSeriesBatchesTable(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "series.json")
	must(t, os.WriteFile(file, []byte(runOut(t, "series", "new", "-max-batches", "3")), 0o600))
	out := runOut(t, "batch", "list", file, "-o", "table")
	if strings.HasPrefix(strings.TrimSpace(out), "{") || !strings.Contains(out, "BATCH_ID") || !strings.Contains(out, "\n2 ") {
		t.Fatalf("series batches -o table:\n%s", out)
	}
	if _, err := runErr("batch", "list", file, "-o", "yaml"); err == nil {
		t.Fatal("-o yaml was taken")
	}
}

// A refusal only for a batch not yet released exits 3, from the node's
// 409 waiting or a check made here, so the GUI need not read the message;
// anything else that fails exits 1 (GUI Grey, R26).
func TestExitCodeWaiting(t *testing.T) {
	for _, c := range []struct {
		err  error
		want int
	}{
		{nil, 0},
		{errors.New("no"), ExitFailed},
		{fmt.Errorf("serial 9: %w", series.ErrWaiting), ExitWaiting},
		{&rpc.Error{Code: rpc.CodeWaiting, Message: "waiting"}, ExitWaiting},
		{fmt.Errorf("claim: %w", &rpc.Error{Code: rpc.CodeWaiting}), ExitWaiting},
		{&rpc.Error{Code: rpc.CodeInvalid}, ExitFailed},
	} {
		if got := ExitCode(c.err); got != c.want {
			t.Errorf("%v: exit %d, want %d", c.err, got, c.want)
		}
	}
}

// signNext is poon batch new FILE -next ARGS, then poon batch sign of
// what it printed (with ARGS' -releases), as the issuer of seed: the
// release poon series release -next made before S9-03.
func signNext(t *testing.T, file, seed string, args ...string) (string, error) {
	t.Helper()
	unsigned, err := runErr(append([]string{"batch", "new", file, "-next"}, args...)...)
	if err != nil {
		return "", err
	}
	bf := filepath.Join(t.TempDir(), "batch.json")
	must(t, os.WriteFile(bf, []byte(unsigned), 0o600))
	sign := []string{"batch", "sign", file, bf, "-seed-file", seed}
	for i, a := range args {
		if a == "-releases" && i+1 < len(args) {
			sign = append(sign, a, args[i+1])
		}
	}
	return runErr(sign...)
}
