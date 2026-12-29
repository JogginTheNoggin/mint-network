package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// W-73 (D589): node.json holds one good job, one with a later target
// keyword and one with a later hours form. The node starts, the good job
// runs, both others are listed refused by poon grind jobs and poon doctor,
// and a poon grind schedule save keeps them byte for byte.
func TestW73LaterTargetAndHoursJobsRefusedAndKept(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	cli(t, nil, append([]string{"grind", "schedule", "add", "tip", "-serial", "5", "-hours", "0-23"}, r...)...)
	dir := filepath.Join(root, "policies", "default")
	path := filepath.Join(dir, nodepolicy.FileName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	target := `{"target": "batch:later",  "hours": "0-23"}`
	hours := `{"target": "pending", "hours": "mon-fri 22-06"}`
	end := "      }\n    ]"
	if strings.Count(string(b), end) != 1 {
		t.Fatalf("node.json's jobs end not found:\n%s", b)
	}
	file := strings.Replace(string(b), end, "      },\n      "+target+",\n      "+hours+"\n    ]", 1)
	if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}

	stop := startNode(t, dir)
	defer stop()
	want := map[string]bool{
		`refused: unknown target "batch:later" (from another release, or misspelt)`:  true,
		`refused: unknown hours "mon-fri 22-06" (from another release, or misspelt)`: true,
	}
	checkJobs := func(when string) {
		t.Helper()
		var jobs []grind.Job
		cli(t, &jobs, append([]string{"grind", "jobs"}, r...)...)
		running, refused := 0, map[string]bool{}
		for _, j := range jobs {
			switch {
			case j.State == grind.StateRefused:
				if j.ID != 0 || !want[j.Reason] || !j.Done() {
					t.Fatalf("%s: refused job %+v", when, j)
				}
				refused[j.Reason] = true
			case !j.Done() && j.Spec.Target == "tip":
				running++
			}
		}
		if running != 1 || len(refused) != 2 {
			t.Fatalf("%s: %d good jobs running, refused %v: %+v", when, running, refused, jobs)
		}
	}
	checkJobs("at start")

	var sr rpc.ScheduleReply
	cli(t, &sr, append([]string{"grind", "schedule", "set", "-threads", "1"}, r...)...)
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(after), target) || !strings.Contains(string(after), hours) || !strings.Contains(string(after), `"threads": 1`) {
		t.Fatalf("poon grind schedule lost a refused entry:\n%s", after)
	}
	checkJobs("after the save")

	// Typing either form is still refused.
	for _, bad := range [][]string{
		{"grind", "schedule", "add", "tip", "-hours", "mon-fri 22-06"},
		{"grind", "schedule", "add", "batch:later"},
	} {
		if err := run(append(bad, r...), &bytes.Buffer{}); err == nil {
			t.Fatalf("%v accepted", bad)
		}
	}

	var out bytes.Buffer
	_ = run([]string{"doctor", "-dir", dir, "-json"}, &out)
	var rep DoctorReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("doctor: %v\n%s", err, out.String())
	}
	found := false
	for _, c := range rep.Checks {
		if c.Name == "policy" && c.Result == checkWarn &&
			strings.Contains(c.Detail, `grind.jobs[1]: refused: unknown target "batch:later"`) &&
			strings.Contains(c.Detail, `grind.jobs[2]: refused: unknown hours "mon-fri 22-06"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("doctor does not name both refused jobs: %+v", rep.Checks)
	}
}
