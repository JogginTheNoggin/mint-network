package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestDocsNameRealCommands checks that every poon command line in the docs
// names a command the tool has and only flags that command defines, so
// the docs cannot drift from the code (GREEN-010). Proposals are left
// out: they describe commands that do not exist yet, and typos on
// purpose. A section whose heading says "(a record)" is left out too, as
// TestDocsPrintBuiltIDs leaves it: it runs to the next heading of the
// same or a higher level. A subcommand or flag poon dropped (droppedSubs,
// droppedFlags, droppedCommands) may be named only in a record (docRecords).
// thirdLevel lists the commands that take a word after their subcommand.
var thirdLevel = map[string][]string{"grind schedule": {"add", "remove", "set"}}

// renamed maps command and flag names that the Credit-series renames
// (grey-to-change.md G1) replaced to their new names. Records written
// before the renames (decisions, round notes) keep the old words; they
// are checked under the new ones.
// droppedSubs are the subcommands poon dropped, by command: the old
// names of poon batch new|sign|check, list and add (S9-03, D481), and the
// pool-wide history's export and import (D613).
var droppedSubs = map[string][]string{"series": {"release", "batches", "add-release"}, "history": {"export", "import"}}

// droppedFlags are the flags poon dropped, by command path, which only a
// record may name: bounty post's pool-wide -entry (S9-03, D481) and
// layers' pool-wide -entry (S9-03, D501).
var droppedFlags = map[string][]string{"bounty post": {"-entry"}, "layers": {"-entry"},
	// Credit-series only (D602).
	"sim cluster": {"-pool-wide"}, "sim sandbox": {"-pool-wide"}, "grind start": {"-pool-wide", "-until-from"},
	// The pool-wide reads (CO-12a, D610).
	"address": {"-credit-path", "-below"}, "pay": {"-credit-path"}, "history": {"-below", "-credit-path"}, "tx": {"-in-serial", "-credit-path"},
	// The true-only -credit-path of the reads (S2, D613).
	"pools": {"-credit-path"}, "unspent": {"-credit-path"}, "pending": {"-credit-path"},
	// The pool-wide build, claim and work, and the entry and layer hex
	// nothing takes since poon submit went (CO-04, CO-14, D613).
	"build": {"-pool-wide", "-parent", "-bytes"}, "work": {"-pool-wide", "-entry", "-bytes"}, "claim": {"-pool-wide"},
	"grind schedule add": {"-until-from"},
	// The pool logs' snapshots and status rows, and the pool-wide layer
	// floor (CO-12d, D621).
	"status": {"-counts"}, "node": {"-reverify"}, "grind schedule set": {"-layer-floor", "-layer-rate"}}

// droppedCommands are the commands poon dropped, which only a record may
// name: the pool-wide reads of a payment and a credit's holdings (CO-12a,
// D610; poon settlement and poon unspent -serial N read them), and poon
// submit, whose pool-wide entries and layers went with CO-04 (CO-14, D613).
var droppedCommands = []string{"payment", "holdings", "submit"}

// droppedRoute matches a route the pool-wide reads used (CO-12a, D610),
// written as `GET /path` or as a quoted `/path` (with or without /v1):
// /payment, /holdings, /pools, /history, /pending, /unspent, /tx/{tid}
// and /address/{addr}; and since CO-14 and S1 (D613) the pool-wide
// /entry, /layer, /history/export and /history/import, also as POST.
// The credit-path routes (/credit/pools, /pool/history, /batch/layer and
// the like) do not match. Only a record may name one (RED-229, D611).
var droppedRoute = regexp.MustCompile("(?:GET |POST |`)(?:/v1)?/(?:payment|holdings|pools|history|history/export|history/import|entry|layer|pending|unspent|tx/\\{tid\\}|address/\\{addr\\})(?:[ `?]|$)")

// docRecords are the paths, from the repository root, that keep the
// commands of their time, as pkg/vectors' records do for ids.
var docRecords = []string{"CHANGELOG.md", "docs/archive/", "docs/backlog/", "docs/consensus/", "docs/decisions.md",
	"docs/milestones/", "docs/team-system/", "docs/white/", "security/"}

func isDocRecord(rel string) bool {
	rel = filepath.ToSlash(rel)
	for _, r := range docRecords {
		if rel == r || (strings.HasSuffix(r, "/") && strings.HasPrefix(rel, r)) {
			return true
		}
	}
	return false
}

var renamed = map[string]string{
	"ledger":       "history",
	"-mint-policy": "-scope",
	"-mints":       "-credits",
	"-mint":        "-credit",
	// Step 2 (D235): parts became batches, and a series that grows is
	// one with an issuer whose batches follow (-max-batches none).
	"parts":              "batches",
	"-part":              "-batch",
	"-part-size":         "-pool-size",
	"-max-parts":         "-max-batches",
	"-variable":          "-issuer",
	"-credits":           "-max-pools",
	"-supply":            "-supply-per-credit",
	"-entry-hash-weight": "-min-entry-strength",
}

func TestDocsNameRealCommands(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{"README.md", "CONTRIBUTING.md", "SECURITY.md", "AGENTS.md"}
	filepath.WalkDir(filepath.Join(root, "docs"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "proposals" {
			return filepath.SkipDir
		}
		// White's proposals (docs/white/<layer>/WHITE-NNN-*.md) are
		// proposals too.
		if strings.HasSuffix(p, ".md") && !strings.HasPrefix(d.Name(), "WHITE-") {
			rel, _ := filepath.Rel(root, p)
			files = append(files, rel)
		}
		return nil
	})
	line := regexp.MustCompile("(?:^|`|\\$ |\\./|\\s)poon ([a-z][^`|\\n#]*)")
	flagWord := regexp.MustCompile(`^-[a-z][a-z0-9-]*$`)
	names := commandNames()
	cache := map[string]map[string]bool{}
	checked := 0
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue
		}
		record := 0 // the heading level of a record section, while in one
		for i, text := range strings.Split(string(b), "\n") {
			if lvl := len(text) - len(strings.TrimLeft(text, "#")); lvl > 0 && strings.HasPrefix(text[lvl:], " ") {
				switch {
				case strings.Contains(text, "(a record)"):
					record = lvl
				case record > 0 && lvl <= record:
					record = 0
				}
			}
			if record > 0 {
				continue
			}
			if r := droppedRoute.FindString(text); r != "" && !isDocRecord(f) {
				t.Errorf("%s:%d: %s: a pool-wide route, removed (CO-12a, or D613)", f, i+1, strings.Trim(r, "` "))
			}
			for _, m := range line.FindAllStringSubmatch(text, -1) {
				words := strings.Fields(m[1])
				for j, w := range words {
					if n, ok := renamed[w]; ok && (j <= 1 || strings.HasPrefix(w, "-")) {
						words[j] = n
					}
				}
				if len(words) > 1 && slices.Contains(droppedSubs[words[0]], words[1]) {
					if !isDocRecord(f) {
						t.Errorf("%s:%d: poon %s %s: dropped (S9-03, or Credit-series only)", f, i+1, words[0], words[1])
					}
					continue
				}
				if slices.Contains(droppedCommands, words[0]) {
					if !isDocRecord(f) {
						t.Errorf("%s:%d: poon %s: dropped (CO-12a, or CO-14)", f, i+1, words[0])
					}
					continue
				}
				if !slices.Contains(names, words[0]) {
					t.Errorf("%s:%d: poon %s: no such command", f, i+1, words[0])
					continue
				}
				path := []string{words[0]}
				if len(words) > 1 && slices.Contains(subcommands(words[0]), words[1]) {
					path = append(path, words[1])
					// A third level, such as poon grind schedule add.
					if len(words) > 2 && slices.Contains(thirdLevel[strings.Join(path, " ")], words[2]) {
						path = append(path, words[2])
					}
				}
				key := strings.Join(path, " ")
				if cache[key] == nil {
					cache[key] = map[string]bool{"-h": true}
					for n := range commandFlags(path) {
						cache[key]["-"+n] = true
					}
				}
				for _, w := range words[len(path):] {
					if flagWord.MatchString(w) && !cache[key][w] && slices.Contains(droppedFlags[key], w) {
						if !isDocRecord(f) {
							t.Errorf("%s:%d: poon %s %s: dropped (S9-03, or Credit-series only)", f, i+1, key, w)
						}
						continue
					}
					if flagWord.MatchString(w) && !cache[key][w] {
						t.Errorf("%s:%d: poon %s: no flag %s", f, i+1, key, w)
					}
				}
				checked++
			}
		}
	}
	if checked < 50 {
		t.Fatalf("only %d command lines found; is the pattern right?", checked)
	}
}
