package vectors

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/vectors.json")

func TestGolden(t *testing.T) {
	got, err := json.MarshalIndent(Compute(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", "vectors.json")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run go test ./pkg/vectors -update to create it)", err)
	}
	if string(got) != string(want) {
		t.Fatalf("test vectors changed. An encoding or hash changed, which changes every id.\n"+
			"If this is intended, record it in docs/decisions.md and run go test ./pkg/vectors -update.\n got:\n%s\nwant:\n%s", got, want)
	}
}

// formDigest is the SHA-256 of testdata/vectors.json for the Credit-series
// byte form (format version 3, D235), which replaced byte form v1 before
// any release (D76 is superseded for the form before release; Black's Q1).
// Until the first public tag a step that changes the form records a
// decision and sets this digest with it; from the tag the form is frozen
// as v1 was, and -update cannot get past this test.
const formDigest = "4379674d37d6ffe539c405366e5ee12880fa935c8ebc15eba9cdc715be0ca035"

func TestByteFormDigest(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("testdata", "vectors.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(b)); got != formDigest {
		t.Fatalf("testdata/vectors.json has digest %s, want %s: the byte form changed (docs/protocol/encoding.md, Stability)", got, formDigest)
	}
}

// The Credit-series definition and batch vectors (D235) live in a file of
// their own.
func TestGoldenBatches(t *testing.T) {
	got, err := json.MarshalIndent(ComputeBatches(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", "batches.json")
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run go test ./pkg/vectors -update to create it)", err)
	}
	if string(got) != string(want) {
		t.Fatalf("batch vectors changed; record it in docs/decisions.md and run go test ./pkg/vectors -update.\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestGoldenEntries(t *testing.T) {
	got, err := json.MarshalIndent(ComputeEntries(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", "entries.json")
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run go test ./pkg/vectors -update to create it)", err)
	}
	if string(got) != string(want) {
		t.Fatalf("entry vectors changed; record it in docs/decisions.md and run go test ./pkg/vectors -update.\n got:\n%s\nwant:\n%s", got, want)
	}
}
