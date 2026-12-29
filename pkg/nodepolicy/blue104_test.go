package nodepolicy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// BLUE-104 (RED-226, D603): a node.json grind job whose target is tx:TID,
// or a hash with no level, is refused, that job only (W-64's per-job
// rule): it ground on the pool-wide path, which no peer takes since CO-02
// (D596). The node loads the file, keeps the job as written, and runs the
// rest; a leveled job on a hash still loads; a bundle refuses such a job.
func TestBlue104NoLevelJobsRefusedTheRestLoad(t *testing.T) {
	h := strings.Repeat("ab", 32)
	for _, entry := range []string{
		`{"target": "tx:00"}`,
		`{"target": "tx:` + h + `"}`,
		`{"target": "` + h + `"}`,
	} {
		path := filepath.Join(t.TempDir(), FileName)
		file := `{"format": 1, "grind": {"jobs": [{"target": "pending"}, ` + entry + `, {"target": "` + h + `", "level": "pool-entry", "series": "` + h + `", "pool_id": "` + h + `"}]}}`
		if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
			t.Fatal(err)
		}
		p, err := Load(path)
		if err != nil {
			t.Fatalf("%s: the file did not load: %v", entry, err)
		}
		jobs := p.Grind.Jobs
		if len(jobs) != 3 || jobs[0].Refused() != "" || jobs[2].Refused() != "" || !strings.HasPrefix(jobs[1].Refused(), noLevelRefusal) {
			t.Fatalf("%s: %+v", entry, jobs)
		}
		r := p.RefusedJobs()
		if len(r) != 1 || !strings.Contains(r[0], "pool-wide path") || strings.Contains(r[0], "newer poon") {
			t.Fatalf("%s: RefusedJobs %q", entry, r)
		}
		if err := Save(path, p); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(path); !strings.Contains(string(b), strings.TrimSuffix(strings.TrimPrefix(entry, "{"), "}")) {
			t.Fatalf("%s: save lost it:\n%s", entry, b)
		}
		bd := `{"kind":"poon-node-policies","format":1,"scope":"policy","policies":[{"policy":{"format":1,"grind":{"jobs":[` + entry + `]}}}]}`
		if _, err := ReadBundle(strings.NewReader(bd)); err == nil || !strings.Contains(err.Error(), "pool-wide path") {
			t.Fatalf("%s: bundle: %v", entry, err)
		}
	}
}

// until_from went with the pool-wide targets (CO-04, D613): a job that
// still has it is refused as an unknown key, that job only (W-64).
func TestUntilFromIsAnUnknownKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	file := `{"format": 1, "grind": {"jobs": [{"target": "pending"}, {"target": "tip", "until_from": "1000"}]}}`
	if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if jobs := p.Grind.Jobs; len(jobs) != 2 || jobs[0].Refused() != "" || jobs[1].Refused() != "unknown key until_from" {
		t.Fatalf("%+v", jobs)
	}
}
