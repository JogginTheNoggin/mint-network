package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// RED-235 and W-79 (BLUE-113, D622): poon doctor's open file need is the
// pool item logs the data directory holds plus room, as the node counts
// it, not one store per followed pool; and an older build's pools/ is a
// warning whose fix is to remove it, with nothing in it read or changed.
func TestBlue113DoctorCountsItemLogsAndNamesOldPools(t *testing.T) {
	dir := t.TempDir()
	os.Chmod(dir, 0o700)
	cli(t, nil, "init", "-example", "-dir", dir, "-p2p", "off")
	r := doctor(io.Discard, dir)
	if c := checkNamed(r, "open-files"); c.Result == checkOK && !strings.Contains(c.Detail, fmt.Sprintf("need at most %d", nodepolicy.FileRoom)) {
		t.Fatalf("open-files counts more than the item logs and room: %+v", c)
	}
	if c := checkNamed(r, "old-pools"); c.Name != "" {
		t.Fatalf("old-pools with no pools/: %+v", c)
	}

	old := filepath.Join(dir, "pools", "x", "3.log.snap")
	if err := os.MkdirAll(filepath.Dir(old), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := checkNamed(doctor(io.Discard, dir), "old-pools")
	if c.Result != checkWarn || c.Fix != "remove "+filepath.Join(dir, "pools") || !strings.Contains(c.Detail, "3 bytes") {
		t.Fatalf("old-pools: %+v", c)
	}
	if b, err := os.ReadFile(old); err != nil || string(b) != "old" {
		t.Fatalf("pools/ was changed: %q %v", b, err)
	}
}

// RED-235 (BLUE-113, D622): every line the troubleshooting guide's doctor
// table explains is one poon doctor can print, so a removed check (bodies,
// snapshots) is not described again.
func TestBlue113GuideDoctorLinesAreDoctorChecks(t *testing.T) {
	src, err := os.ReadFile("doctor.go")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, m := range regexp.MustCompile(`Name: "([a-z0-9-]+)"`).FindAllStringSubmatch(string(src), -1) {
		names[m[1]] = true
	}
	guide, err := os.ReadFile(filepath.Join("..", "..", "docs", "guide", "headless", "7-troubleshooting.md"))
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile("(?m)^\\| `([a-z0-9-]+)` \\|").FindAllStringSubmatch(string(guide), -1)
	if len(rows) == 0 {
		t.Fatal("the guide has no doctor lines")
	}
	for _, m := range rows {
		if !names[m[1]] {
			t.Errorf("the guide explains doctor line %q, which poon doctor does not print", m[1])
		}
	}
}
