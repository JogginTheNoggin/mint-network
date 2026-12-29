package cli

import (
	"bytes"
	"strings"
	"testing"
)

// -set through the running node saves and applies the book's limit in
// place (D168), and one that needs it reloads. The pool-wide rival claim
// this test began with went with CO-04 (D613); its credit-path form is
// TestS928ClaimParentBuildsARivalClaimOnTheCreditPath.
func TestPolicyLimitsSetThroughNode(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "off"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()
	var set struct {
		Saved, Reloading bool
		InPlace          bool `json:"in_place"`
	}
	cli(t, &set, append([]string{"policy", "limits", "-set", "p2p.max_book=8192"}, r...)...)
	if !set.Saved || set.Reloading || !set.InPlace {
		t.Fatalf("set through the node in place: %+v", set)
	}
	set.InPlace = false
	cli(t, &set, append([]string{"policy", "limits", "-set", "max_pending=4096"}, r...)...)
	if !set.Saved || !set.Reloading || set.InPlace {
		t.Fatalf("set through the node with a reload: %+v", set)
	}
}

// poon policy limits -set changes node.json with the node stopped, checked
// whole, and a bad value changes nothing.
func TestPolicyLimitsSet(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-p2p", "off"}, r...)...)
	var rep struct {
		Saved  bool
		Limits []struct {
			Name string
			Set  int
			Used int
		}
	}
	cli(t, &rep, append([]string{"policy", "limits", "-set", "p2p.max_book=8192", "-set", "tracking.log_size=512"}, r...)...)
	used := map[string]int{}
	for _, l := range rep.Limits {
		used[l.Name] = l.Used
	}
	if !rep.Saved || used["p2p.max_book"] != 8192 || used["tracking.log_size"] != 512 {
		t.Fatalf("set: %+v", rep)
	}
	var out bytes.Buffer
	for _, bad := range []string{"p2p.max_book=10", "p2p.nope=1", "p2p.max_book"} {
		if err := run(append([]string{"policy", "limits", "-set", bad}, r...), &out); err == nil {
			t.Errorf("-set %s taken", bad)
		}
	}
	var after []struct {
		Name string
		Used int
	}
	cli(t, &after, append([]string{"policy", "limits", "-o", "json"}, r...)...)
	for _, l := range after {
		if l.Name == "p2p.max_book" && l.Used != 8192 {
			t.Fatalf("a refused -set changed max_book: %+v", l)
		}
	}
	if err := run(append([]string{"-view-only", "policy", "limits", "-set", "p2p.max_book=0"}, r...), &out); err == nil {
		t.Error("view-only -set taken")
	}
}

// A -set name without its section, or misspelt, is refused with the
// limit it most likely meant (GREEN-048).
func TestLimitsSetSuggests(t *testing.T) {
	root := t.TempDir()
	cli(t, nil, "init", "-p2p", "off", "-root", root)
	for kv, want := range map[string]string{"max_book=300": "did you mean p2p.max_book?", "p2p.max_bok=300": "did you mean p2p.max_book?", "log_size=20": "did you mean tracking.log_size?"} {
		err := run([]string{"policy", "limits", "-set", kv, "-root", root}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("-set %s: %v", kv, err)
		}
	}
	if limitHint("p2p.max_book") != "" || limitHint("zzz") != "" {
		t.Error("a hint for a real limit, or for a name near none")
	}
}

// An explicitly empty -parent is refused before anything is sent, instead
// of reading as -parent left out and submitting the claim (GUI/Blue, R23).
func TestEmptyParentRefused(t *testing.T) {
	for _, args := range [][]string{
		{"claim", "-serial", "0", "-parent", ""},
		{"claim", "-serial", "0", "-parent="},
	} {
		var o bytes.Buffer
		err := run(append(args, "-root", t.TempDir()), &o)
		if err == nil || !strings.Contains(err.Error(), "-parent was given empty") {
			t.Fatalf("%v: %v", args, err)
		}
	}
}
