package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// fixRow is a fix index row: the fix and its Fixes column.
var fixRow = regexp.MustCompile(`^\| \[(BLUE-[0-9]+)\]\([^)]+\) \| ([^|]*) \|`)

// redID is a Red finding named in a fix row.
var redID = regexp.MustCompile(`\bRED-[0-9]+\b`)

// findingRow is a findings index row: the linked finding file and the
// row's last column, its status.
var findingRow = regexp.MustCompile(`^\| \[([A-Z]+-[0-9]+)\]\(([^)]+\.md)\) \|.*\| ([^|]*) \|$`)

// RED-238 (BLUE-116): every row of Source's findings index links a file
// that is there, and the two agree on whether the finding is open: a file
// whose Status is open has a row that reads open, and the reverse, so a
// fixed finding cannot read open in one place and fixed in the other. A
// finding that a fix index row names as fixed reads open in neither.
// GUI's findings keep their own layout and are GUI's to check.
func TestBlue116FindingsIndexMatchesItsFiles(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, team := range []string{"source"} {
		dir := filepath.Join(root, "security", team, "findings")
		b, err := os.ReadFile(filepath.Join(dir, "README.md"))
		if err != nil {
			t.Fatal(err)
		}
		fixed := map[string]string{} // finding -> the fix that names it
		if fb, err := os.ReadFile(filepath.Join(root, "security", team, "fixes", "README.md")); err != nil {
			t.Fatal(err)
		} else {
			for _, l := range strings.Split(string(fb), "\n") {
				if m := fixRow.FindStringSubmatch(l); m != nil {
					for _, id := range redID.FindAllString(m[2], -1) {
						fixed[id] = m[1]
					}
				}
			}
		}
		if len(fixed) == 0 {
			t.Errorf("%s: no fix rows read", team)
		}
		rows := 0
		for _, l := range strings.Split(string(b), "\n") {
			m := findingRow.FindStringSubmatch(strings.TrimRight(l, " "))
			if m == nil {
				continue
			}
			rows++
			f, err := os.ReadFile(filepath.Join(dir, m[2]))
			if err != nil {
				t.Errorf("%s: %s links %s: %v", team, m[1], m[2], err)
				continue
			}
			status, ok := statusOf(string(f))
			if !ok {
				t.Errorf("%s: %s has no Status line", team, m[1])
				continue
			}
			fileOpen, rowOpen := isOpen(status), isOpen(m[3])
			if fileOpen != rowOpen {
				t.Errorf("%s: %s reads %q in its file but %q in the index", team, m[1], status, strings.TrimSpace(m[3]))
			}
			if by, ok := fixed[m[1]]; ok && (fileOpen || rowOpen) {
				t.Errorf("%s: %s reads open, but %s's row says it fixes it", team, m[1], by)
			}
		}
		if rows == 0 {
			t.Errorf("%s: no finding rows read", team)
		}
	}
}

// statusOf returns a finding file's Status, from its table.
func statusOf(s string) (string, bool) {
	for _, l := range strings.Split(s, "\n") {
		if rest, ok := strings.CutPrefix(l, "| Status |"); ok {
			return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), "|")), true
		}
	}
	return "", false
}

func isOpen(s string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "open")
}
