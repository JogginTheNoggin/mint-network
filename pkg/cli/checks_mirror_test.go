package cli_test

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// ciRunSteps reads the named run steps of a GitHub Actions workflow: each
// step's name and the lines of its run command, trimmed, without blank and
// comment lines. It reads only the shape ci.yml uses (`- name:` followed by
// `run: |` and an indented block, or `run: <command>`), which is enough to
// compare the two files without a YAML library.
func ciRunSteps(t *testing.T, path string) (names []string, runs map[string][]string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	nameRe := regexp.MustCompile(`^(\s*)- name:\s*(.+?)\s*$`)
	runRe := regexp.MustCompile(`^(\s*)run:\s*(.*?)\s*$`)
	runs = map[string][]string{}
	var cur string
	block, blockIndent := false, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		trimmed := strings.TrimSpace(line)
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if block {
			if trimmed == "" {
				continue
			}
			if indent > blockIndent {
				if !strings.HasPrefix(trimmed, "#") {
					runs[cur] = append(runs[cur], trimmed)
				}
				continue
			}
			block = false
		}
		if m := nameRe.FindStringSubmatch(line); m != nil {
			cur = strings.Trim(m[2], `"'`)
			continue
		}
		if m := runRe.FindStringSubmatch(line); m != nil && cur != "" {
			if _, dup := runs[cur]; dup {
				t.Fatalf("%s: two run steps named %q", path, cur)
			}
			names = append(names, cur)
			runs[cur] = nil
			if m[2] == "|" || m[2] == "|-" {
				block, blockIndent = true, len(m[1])
			} else {
				runs[cur] = append(runs[cur], m[2])
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return names, runs
}

// checksSteps reads scripts/checks.sh's steps: each `step NAME [long] <<'EOF'`
// heredoc and its lines, trimmed.
func checksSteps(t *testing.T, path string) (names []string, lines map[string]map[string]bool, long map[string]bool) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	startRe := regexp.MustCompile(`^step ("([^"]+)"|(\S+))( long)? <<'EOF'$`)
	lines = map[string]map[string]bool{}
	long = map[string]bool{}
	cur := ""
	for _, line := range strings.Split(string(b), "\n") {
		if cur != "" {
			if line == "EOF" {
				cur = ""
				continue
			}
			lines[cur][strings.TrimSpace(line)] = true
			continue
		}
		if m := startRe.FindStringSubmatch(line); m != nil {
			cur = m[2] + m[3]
			if _, dup := lines[cur]; dup {
				t.Fatalf("%s: two steps named %q", path, cur)
			}
			names = append(names, cur)
			lines[cur] = map[string]bool{}
			long[cur] = m[4] != ""
		}
	}
	if cur != "" {
		t.Fatalf("%s: step %q has no closing EOF", path, cur)
	}
	return names, lines, long
}

// TestDocsChecksScriptMirrorsCI holds scripts/checks.sh to
// .github/workflows/ci.yml (CU-05): every run step in ci.yml has a step of
// the same name in checks.sh, in the same order, holding every line of the
// step's command, and checks.sh has no step ci.yml lacks. Only the step
// that sets the long-run switches (C43_BARE, S924_ALL) is marked long.
func TestDocsChecksScriptMirrorsCI(t *testing.T) {
	root := filepath.Join("..", "..")
	ciNames, ciRuns := ciRunSteps(t, filepath.Join(root, ".github", "workflows", "ci.yml"))
	shNames, shLines, shLong := checksSteps(t, filepath.Join(root, "scripts", "checks.sh"))
	if len(ciNames) == 0 || len(shNames) == 0 {
		t.Fatalf("read %d ci.yml run steps and %d checks.sh steps", len(ciNames), len(shNames))
	}
	for _, name := range ciNames {
		have, ok := shLines[name]
		if !ok {
			t.Errorf("ci.yml step %q has no step in scripts/checks.sh", name)
			continue
		}
		for _, l := range ciRuns[name] {
			if !have[l] {
				t.Errorf("scripts/checks.sh step %q lacks ci.yml's line: %s", name, l)
			}
		}
		isLong := false
		for _, l := range ciRuns[name] {
			if strings.Contains(l, "C43_BARE=") || strings.Contains(l, "S924_ALL=") {
				isLong = true
			}
		}
		if shLong[name] != isLong {
			t.Errorf("scripts/checks.sh step %q: marked long %v, want %v", name, shLong[name], isLong)
		}
	}
	for _, name := range shNames {
		if _, ok := ciRuns[name]; !ok {
			t.Errorf("scripts/checks.sh step %q is not a ci.yml run step", name)
		}
	}
	if strings.Join(ciNames, "\n") != strings.Join(shNames, "\n") {
		t.Errorf("step order differs:\nci.yml:    %q\nchecks.sh: %q", ciNames, shNames)
	}
}
