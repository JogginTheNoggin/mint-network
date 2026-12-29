package nodepolicy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// W-73 (D589): a later target keyword or hours form refuses that job, as
// an unknown key does (W-64, W-72); a malformed known form, which no later
// release can mean, still refuses the whole file.
func TestW73LaterTargetAndHoursRefuseTheJob(t *testing.T) {
	write := func(t *testing.T, jobs ...string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), FileName)
		file := "{\n  \"format\": 1,\n  \"grind\": {\n    \"jobs\": [\n      {\n        \"target\": \"pending\",\n        \"hours\": \"0-23\"\n      },\n      " + strings.Join(jobs, ",\n      ") + "\n    ]\n  }\n}\n"
		if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	later := []struct{ entry, reason string }{
		{`{"target": "batch:later",  "hours": "0-23"}`, `unknown target "batch:later"`},
		{`{"target": "next-pool"}`, `unknown target "next-pool"`},
		{`{"target": "credit:` + strings.Repeat("a", 57) + `"}`, `unknown target "credit:` + strings.Repeat("a", 57) + `"`},
		{`{"target": "tip", "hours": "mon-fri 22-06"}`, `unknown hours "mon-fri 22-06"`},
		{`{"target": "pending", "hours": "25-1"}`, `unknown hours "25-1"`},
	}
	for _, tc := range later {
		path := write(t, tc.entry)
		p, err := Load(path)
		if err != nil {
			t.Fatalf("%s: load: %v", tc.entry, err)
		}
		jobs := p.Grind.Jobs
		if len(jobs) != 2 || jobs[0].Refused() != "" || jobs[1].Refused() != tc.reason {
			t.Fatalf("%s: %q %+v", tc.entry, jobs[1].Refused(), jobs)
		}
		if r := p.RefusedJobs(); len(r) != 1 || r[0] != "grind.jobs[1]: refused: "+tc.reason+" (from another release, or misspelt)" {
			t.Fatalf("%s: RefusedJobs %q", tc.entry, r)
		}
		p.Grind.Threads = 1
		if err := Save(path, p); err != nil {
			t.Fatalf("%s: save: %v", tc.entry, err)
		}
		if b, _ := os.ReadFile(path); !strings.Contains(string(b), tc.entry) {
			t.Fatalf("%s: save lost it:\n%s", tc.entry, b)
		}
		// A write never adds one.
		if err := CheckReplaced(Grind{}, p.Grind); err == nil {
			t.Fatalf("%s: added by a write", tc.entry)
		}
		if _, err := (GrindEdit{Add: []GrindJob{jobs[1]}}).Apply(Grind{}); err == nil {
			t.Fatalf("%s: added by an edit", tc.entry)
		}
	}
	// Both later forms at once, beside a good job: both refused, both kept.
	path := write(t, later[0].entry, later[3].entry)
	p, err := Load(path)
	if err != nil || len(p.RefusedJobs()) != 2 {
		t.Fatalf("both: %v %q", err, p.RefusedJobs())
	}

	// Not later forms: the whole file is refused, as before. (A tx:
	// target is refused per job since RED-226, D603: blue104_test.go.)
	for _, entry := range []string{
		`{"target": ""}`,                                       // no target
		`{"target": "Batch:later"}`,                            // upper case
		`{"target": "batch later"}`,                            // a space
		`{"target": "batch:café"}`,                             // not ASCII
		`{"target": "credit:` + strings.Repeat("a", 58) + `"}`, // 65 bytes
	} {
		if _, err := Load(write(t, entry)); err == nil {
			t.Fatalf("%s loaded", entry)
		}
	}
}
