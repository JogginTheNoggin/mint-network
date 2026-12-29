package vectors

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// records are the paths, from the repository root, that print ids as a
// record of their time: decisions, round notes, reviews, findings,
// proposals, the changelog and the superseded byte forms. They keep the
// ids they were written with. Every other doc, guide and GUI file is
// checked, except a section whose heading says "(a record)", such as
// format version 2's record folded into encoding.md (S9-17, D482): it
// runs to the next heading of the same or a higher level.
var records = []string{
	"CHANGELOG.md",
	"docs/archive/",
	"docs/backlog/",
	"docs/consensus/",
	"docs/decisions.md",
	"docs/milestones/",
	"docs/proposals/",
	"docs/team-system/",
	"docs/white/",
	"docs/protocol/encoding-v1.md",
	"security/",
}

var (
	fullID  = regexp.MustCompile(`\b[0-9a-f]{64}\b`)
	shortID = regexp.MustCompile(`\b([0-9a-f]{8})(?:…|\.\.\.)([0-9a-f]{4,8})\b`)
)

// builtIDs returns every id and hash a build makes for the docs to print:
// the built-in series ids and every hash in the three golden files,
// computed now rather than read from the files.
func builtIDs(t *testing.T) map[string]bool {
	ids := map[string]bool{series.ReserveID: true, series.TestnetID: true, series.QuickTestnetID: true}
	for _, s := range []*series.Series{mustNew(t, series.Reserve()), mustNew(t, series.Testnet()), mustNew(t, series.QuickTestnet())} {
		ids[s.ID().String()] = true
	}
	for _, v := range []any{Compute(), ComputeBatches(), ComputeEntries()} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range fullID.FindAllString(string(b), -1) {
			ids[h] = true
		}
	}
	return ids
}

func mustNew(t *testing.T, p series.Params) *series.Series {
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// S9-10 (G25.4, D443): every id the docs, guides and the GUI print, in
// full or shortened (`f4e267b2…a241`), is one a build makes, so a pin
// typed by hand, or left behind when an id changes, fails here. Records
// (above) are left as written.
func TestDocsPrintBuiltIDs(t *testing.T) {
	ids := builtIDs(t)
	root := filepath.Join("..", "..")
	checked := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			for _, r := range records {
				if strings.HasSuffix(r, "/") && rel+"/" == r {
					return filepath.SkipDir
				}
			}
			return nil
		}
		for _, r := range records {
			if rel == r {
				return nil
			}
		}
		gui := strings.HasPrefix(rel, "gui/web/") && (strings.HasSuffix(rel, ".js") || strings.HasSuffix(rel, ".html"))
		if !strings.HasSuffix(rel, ".md") && !gui {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		checked++
		record := 0 // the heading level of a record section, while in one
		for i, line := range strings.Split(string(b), "\n") {
			if lvl := len(line) - len(strings.TrimLeft(line, "#")); lvl > 0 && strings.HasPrefix(line[lvl:], " ") {
				switch {
				case strings.Contains(line, "(a record)"):
					record = lvl
				case record > 0 && lvl <= record:
					record = 0
				}
			}
			if record > 0 {
				continue
			}
			for _, h := range fullID.FindAllString(line, -1) {
				if !ids[h] {
					t.Errorf("%s:%d: %s is no id a build makes (rebuild it with go test ./pkg/vectors -update, never by hand)", rel, i+1, h)
				}
			}
			for _, m := range shortID.FindAllStringSubmatch(line, -1) {
				found := false
				for id := range ids {
					if strings.HasPrefix(id, m[1]) && strings.HasSuffix(id, m[2]) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("%s:%d: %s is no id a build makes", rel, i+1, m[0])
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked < 20 {
		t.Fatalf("only %d files checked: the walk missed the docs", checked)
	}
}

// The check catches a typed pin: a changed digit, a stale id and a short
// form of no built id all fail.
func TestDocsPrintBuiltIDsCatchesTypedPins(t *testing.T) {
	ids := builtIDs(t)
	good := series.ReserveID
	bad := good[:63] + string("0123456789abcdef"[(strings.IndexByte("0123456789abcdef", good[63])+1)%16])
	if !ids[good] || ids[bad] {
		t.Fatal("the built set does not tell a changed digit")
	}
	if ids["45772e75"+strings.Repeat("0", 50)+"66f4c5"] {
		t.Fatal("a stale id is in the built set")
	}
	m := shortID.FindStringSubmatch("the default `f4e267b2…a241`")
	if m == nil || !strings.HasPrefix(good, m[1]) || !strings.HasSuffix(good, m[2]) {
		t.Fatalf("short form not read: %v", m)
	}
}
