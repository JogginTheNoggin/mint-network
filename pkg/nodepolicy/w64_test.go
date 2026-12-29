package nodepolicy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// W-64, W-72 (D584): a grind job with a key this build does not know, or a
// level it does not know, is refused alone; the other jobs load, and the
// refused entry is written back in place, byte for byte, on every save.
func TestW64RefusedGrindJobIsKeptByteForByte(t *testing.T) {
	unknownKey := `{"target": "tip",   "later_setting": {"b": [1, 2]}, "hours": "0-23"}`
	unknownLevel := `{
        "target": "tip",
        "level":  "batch-entry"
      }`
	for _, tc := range []struct{ name, entry, reason string }{
		{"unknown key", unknownKey, "unknown key later_setting"},
		{"unknown level", unknownLevel, `unknown level "batch-entry"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, FileName)
			file := `{
  "format": 1,
  "grind": {
    "jobs": [
      {
        "target": "pending",
        "hours": "0-23"
      },
      ` + tc.entry + `
    ]
  }
}
`
			if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
				t.Fatal(err)
			}
			p, err := Load(path)
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			jobs := p.Grind.Jobs
			if len(jobs) != 2 || jobs[0].Refused() != "" || jobs[0].Target != "pending" {
				t.Fatalf("good job: %+v", jobs)
			}
			if jobs[1].Refused() != tc.reason || jobs[1].RefusedNote() != "refused: "+tc.reason+" (from another release, or misspelt)" || jobs[1].Target != "tip" {
				t.Fatalf("refused job: %q %q %+v", jobs[1].Refused(), jobs[1].RefusedNote(), jobs[1])
			}
			if r := p.RefusedJobs(); len(r) != 1 || r[0] != "grind.jobs[1]: refused: "+tc.reason+" (from another release, or misspelt)" {
				t.Fatalf("RefusedJobs: %q", r)
			}
			// Not named as a setting the next save drops: it is kept.
			for _, d := range p.UnknownDropped() {
				if strings.Contains(d, "later_setting") {
					t.Fatalf("named as dropped: %q", p.UnknownDropped())
				}
			}
			// A save of a changed policy, and of a clone, keeps the entry.
			p.Grind.Threads = 1
			q := clone(p)
			for _, s := range []Policy{p, q} {
				if err := Save(path, s); err != nil {
					t.Fatalf("save: %v", err)
				}
				b, _ := os.ReadFile(path)
				if !strings.Contains(string(b), tc.entry) || !strings.Contains(string(b), `"threads": 1`) {
					t.Fatalf("saved file lost the refused entry:\n%s", b)
				}
				back, err := Load(path)
				if err != nil || len(back.Grind.Jobs) != 2 || back.Grind.Jobs[1].Refused() != tc.reason {
					t.Fatalf("reload: %v %+v", err, back.Grind)
				}
			}
			// A shared export leaves it out.
			s := Strip(p)
			if s.Grind != nil && slices.ContainsFunc(s.Grind.Jobs, func(j GrindJob) bool { return j.Refused() != "" }) {
				t.Fatalf("stripped export keeps a refused job: %+v", s.Grind)
			}
			// A write may keep it but never add one.
			// A section sent back by a client, compacted on the way, takes
			// the held bytes again.
			var sent Grind
			if b, err := json.Marshal(*p.Grind); err != nil || json.Unmarshal(b, &sent) != nil {
				t.Fatalf("copy: %v", err)
			}
			if sent.Jobs[1].raw == tc.entry {
				t.Fatal("the copy was not compacted; the test checks nothing")
			}
			if err := CheckReplaced(*p.Grind, &sent); err != nil || sent.Jobs[1].raw != tc.entry {
				t.Fatalf("keep: %v %q", err, sent.Jobs[1].raw)
			}
			if err := CheckReplaced(Grind{}, &sent); err == nil {
				t.Fatal("a refused job added by a write was accepted")
			}
		})
	}
}
