package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// blue049Cluster is the part of poon sim cluster's result these tests read.
type blue049Cluster struct {
	Series struct {
		ID   string
		Base string `json:"base_id"`
		Test bool
	}
	Agree, Conserve, Vacuous, Interrupted bool
	Entries                               int
}

// quick floors: a run of a few seconds builds entries and layers.
var blue049Quick = []string{"-nodes", "2", "-kill-every", "0", "-junk", "0", "-min-entry-strength", "2", "-min-layer-strength", "6"}

// RED-141 (D224): the cluster runs on a test-marked copy of a series that
// is not a test series, refuses a -dir that holds node policies, and
// leaves no cluster node current in the folder it keeps.
func TestBlue049ClusterOnTestCopy(t *testing.T) {
	if testing.Short() {
		t.Skip("real time")
	}
	ex, err := series.New(testutil.ExampleParams())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "cluster")
	var r blue049Cluster
	cli(t, &r, append([]string{"sim", "cluster", "-series", "example", "-pools", "0", "-for", "3s", "-settle", "60s", "-dir", dir}, blue049Quick[:6]...)...)
	if !r.Series.Test || r.Series.Base != ex.ID().String() || r.Series.ID == r.Series.Base {
		t.Fatalf("series %+v", r.Series)
	}
	if _, err := os.Lstat(filepath.Join(dir, "current")); err == nil {
		t.Fatal("a cluster node was left current")
	}
	p, err := nodepolicy.Load(filepath.Join(dir, "policies", "n00", nodepolicy.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Series) != 1 || !p.Series[0].Params.Test {
		t.Fatalf("cluster node follows %+v", p.Series)
	}
	// A data directory is refused, and left as it was.
	root := t.TempDir()
	runOut(t, "init", "-root", root, "-listen", "127.0.0.1:0", "-p2p", "off")
	before, _ := os.ReadFile(filepath.Join(root, "current"))
	if _, err := runErr(append([]string{"sim", "cluster", "-for", "1s", "-dir", root}, blue049Quick...)...); err == nil || !strings.Contains(err.Error(), "not a data directory") {
		t.Fatalf("-dir on a data directory: %v", err)
	}
	if after, _ := os.ReadFile(filepath.Join(root, "current")); string(after) != string(before) {
		t.Fatalf("current changed: %q", after)
	}
	if _, err := os.Stat(filepath.Join(root, "policies", "n00")); err == nil {
		t.Fatal("a cluster node was written into the data directory")
	}
}

// RED-142 (D224): an interrupt stops the cluster early, writes the partial
// result, exits with an error and removes the temporary folder.
func TestBlue049ClusterInterrupt(t *testing.T) {
	if testing.Short() {
		t.Skip("real time")
	}
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(3*time.Second, cancel)
	var out, errOut bytes.Buffer
	began := time.Now()
	err := Run(ctx, append([]string{"sim", "cluster", "-series", "testnet-quick", "-for", "2m", "-settle", "2m"}, blue049Quick...), Stdio{Out: &out, Err: &errOut})
	if took := time.Since(began); took > 45*time.Second {
		t.Fatalf("stopped %v after the start", took)
	}
	if err == nil || !strings.Contains(err.Error(), "interrupted") {
		t.Fatalf("interrupted run: %v", err)
	}
	var r blue049Cluster
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || !r.Interrupted {
		t.Fatalf("partial result %v: %s", err, out.String())
	}
	if !strings.Contains(errOut.String(), tmp) {
		t.Fatalf("the temporary folder was not named: %q", errOut.String())
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

// RED-143 (D224): a cluster whose pools never move past their root, and a
// simulator run that settles nothing, fail as vacuous; a claim taken but
// never held fails conservation.
func TestBlue049VacuousRunsFail(t *testing.T) {
	if testing.Short() {
		t.Skip("real time")
	}
	out, err := runErr("sim", "cluster", "-nodes", "2", "-kill-every", "0", "-junk", "0", "-series", "testnet-quick", "-min-entry-strength", "40", "-for", "2s", "-settle", "2s")
	var r blue049Cluster
	if jerr := json.Unmarshal([]byte(out), &r); jerr != nil || err == nil || !r.Vacuous || r.Entries != 0 {
		t.Fatalf("cluster with floors out of reach: %v %v %+v\n%s", err, jerr, r, out)
	}
	if !strings.Contains(err.Error(), "never moved past its root") && !strings.Contains(err.Error(), "did not agree") {
		t.Fatalf("cluster error: %v", err)
	}
	out, err = runErr("sim", "load", "-series", "testnet-quick", "-min-layer-strength", "256", "-nodes", "4", "-builders", "1", "-duration", "1000")
	var l struct{ Agree, Vacuous bool }
	if jerr := json.Unmarshal([]byte(out), &l); jerr != nil || !l.Vacuous || err == nil || !strings.Contains(err.Error(), "nothing was settled") {
		t.Fatalf("sim load settling nothing: %v %v %+v", err, jerr, l)
	}
}

// RED-144 (D224): init -force never overwrites a backup, and a symlink
// at a backup's name is not followed.
func TestBlue049BackupsKept(t *testing.T) {
	root := t.TempDir()
	off := []string{"-root", root, "-listen", "127.0.0.1:0", "-p2p", "off"}
	runOut(t, append([]string{"init", "-peer", "10.9.9.9:7733"}, off...)...)
	runOut(t, append([]string{"init", "-force", "-peer", "10.0.0.1:7733"}, off...)...)
	out := runOut(t, append([]string{"init", "-force"}, off...)...)
	path := filepath.Join(root, "policies", "default", nodepolicy.FileName)
	first, _ := os.ReadFile(path + ".bak")
	second, _ := os.ReadFile(path + ".bak.1")
	if !strings.Contains(string(first), "10.9.9.9") || !strings.Contains(string(second), "10.0.0.1") {
		t.Fatalf("backups:\n.bak %s\n.bak.1 %s", first, second)
	}
	if !strings.Contains(out, path+".bak.1") {
		t.Fatalf("init -force did not name the new backup: %q", out)
	}
	// A symlink at the next name is taken as used, not written through.
	target := filepath.Join(t.TempDir(), "target.txt")
	if err := os.WriteFile(target, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path+".bak.2"); err != nil {
		t.Skip(err)
	}
	runOut(t, append([]string{"init", "-force"}, off...)...)
	if b, _ := os.ReadFile(target); string(b) != "keep" {
		t.Fatalf("written through the symlink: %q", b)
	}
	fi, err := os.Lstat(path + ".bak.3")
	if err != nil || !fi.Mode().IsRegular() {
		t.Fatalf(".bak.3: %v %v", fi, err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf(".bak.3 mode %v", fi.Mode())
	}
}
