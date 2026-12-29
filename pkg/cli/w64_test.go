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

// W-64, W-72 (D584): node.json holds one good grind job and one with a key
// this release does not know. The good job runs; the other is refused
// alone, listed by poon grind jobs, named by poon doctor, and kept byte for
// byte when poon grind schedule saves the policy.
func TestW64RefusedJobKeptAndGoodJobRuns(t *testing.T) {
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
	entry := `{"target": "pending",  "later_setting": {"x": [1, 2]}, "hours": "0-23"}`
	end := "      }\n    ]"
	if strings.Count(string(b), end) != 1 {
		t.Fatalf("node.json's jobs end not found:\n%s", b)
	}
	file := strings.Replace(string(b), end, "      },\n      "+entry+"\n    ]", 1)
	if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}

	stop := startNode(t, dir)
	defer stop()
	note := "refused: unknown key later_setting (from another release, or misspelt)"
	checkJobs := func(when string) {
		t.Helper()
		var jobs []grind.Job
		cli(t, &jobs, append([]string{"grind", "jobs"}, r...)...)
		running, refused := 0, 0
		for _, j := range jobs {
			switch {
			case j.State == grind.StateRefused:
				if j.ID != 0 || j.Reason != note || j.Spec.Target != "pending" || !j.Done() {
					t.Fatalf("%s: refused job %+v", when, j)
				}
				refused++
			case !j.Done() && j.Spec.Target == "tip":
				running++
			}
		}
		if running != 1 || refused != 1 {
			t.Fatalf("%s: %d good jobs running, %d refused: %+v", when, running, refused, jobs)
		}
	}
	checkJobs("at start")

	// A save through the running node keeps the entry as it was.
	var sr rpc.ScheduleReply
	cli(t, &sr, append([]string{"grind", "schedule", "set", "-threads", "1"}, r...)...)
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(after), entry) || !strings.Contains(string(after), `"threads": 1`) {
		t.Fatalf("poon grind schedule lost the refused entry:\n%s", after)
	}
	checkJobs("after the save")

	// A front end that reads the section and writes it back whole (PUT
	// /v1/grind/schedule) keeps the entry too, though the copy it read
	// was compacted; one that adds a job this release refuses is refused.
	cl, err := rpc.Dial(dir)
	if err != nil {
		t.Fatal(err)
	}
	cur, err := cl.GrindSchedule()
	if err != nil {
		t.Fatal(err)
	}
	cur.Grind.Threads = 2
	if _, err := cl.GrindReplaceSchedule(cur.Grind, cur.Version); err != nil {
		t.Fatalf("write back: %v", err)
	}
	after, _ = os.ReadFile(path)
	if !strings.Contains(string(after), entry) || !strings.Contains(string(after), `"threads": 2`) {
		t.Fatalf("PUT /v1/grind/schedule lost the refused entry:\n%s", after)
	}
	checkJobs("after the write back")
	var typed nodepolicy.Grind
	if err := json.Unmarshal([]byte(`{"jobs":[{"target":"tip","later_setting":1}]}`), &typed); err != nil {
		t.Fatal(err)
	}
	if _, err := cl.GrindSetSchedule(typed); err == nil {
		t.Fatal("a typed job with an unknown key was taken")
	}

	// poon doctor names it.
	var out bytes.Buffer
	_ = run([]string{"doctor", "-dir", dir, "-json"}, &out)
	var rep DoctorReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("doctor: %v\n%s", err, out.String())
	}
	found := false
	for _, c := range rep.Checks {
		if c.Name == "policy" && strings.Contains(c.Detail, "grind.jobs[1]: "+note) {
			found = c.Result == checkWarn
		}
	}
	if !found {
		t.Fatalf("doctor does not name the refused job: %+v", rep.Checks)
	}
}
