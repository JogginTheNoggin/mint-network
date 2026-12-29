package cli

import (
	"runtime/debug"
	"testing"
)

// A dev build reports its VCS revision as the release commit, marked when
// its tree was modified; -X Commit wins (GREEN-059).
func TestVCSCommit(t *testing.T) {
	set := func(kv ...string) []debug.BuildSetting {
		var out []debug.BuildSetting
		for i := 0; i < len(kv); i += 2 {
			out = append(out, debug.BuildSetting{Key: kv[i], Value: kv[i+1]})
		}
		return out
	}
	if got := vcsCommit(set("vcs.revision", "abc", "vcs.modified", "false")); got != "abc" {
		t.Fatalf("clean: %q", got)
	}
	if got := vcsCommit(set("vcs.revision", "abc", "vcs.modified", "true")); got != "abc+modified" {
		t.Fatalf("modified: %q", got)
	}
	if got := vcsCommit(set("vcs.modified", "true")); got != "" {
		t.Fatalf("no revision: %q", got)
	}
	old := Commit
	defer func() { Commit = old }()
	Commit = "release-commit"
	if got := releaseCommit(); got != "release-commit" {
		t.Fatalf("-X Commit: %q", got)
	}
}
