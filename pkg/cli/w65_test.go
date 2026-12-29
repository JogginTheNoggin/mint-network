package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// forOfSize returns a -for value whose build section is exactly n bytes
// compacted.
func forOfSize(t *testing.T, s hash.Hash, n int) (string, []uint64) {
	t.Helper()
	size := func(p []uint64) int {
		return nodepolicy.Build{For: []nodepolicy.BuildFor{{Series: s, Pools: p}}}.Size()
	}
	const big = uint64(1000000000000000000)
	pools := []uint64{1}
	cur := size(pools)
	for cur+20 <= n {
		pools = append(pools, big)
		cur += 20
	}
	switch r := n - cur; {
	case r == 1:
		pools[len(pools)-1] = 10 * big
	case r >= 2:
		v := uint64(1)
		for range r - 2 {
			v *= 10
		}
		pools = append(pools, v)
	}
	if got := size(pools); got != n {
		t.Fatalf("built %d bytes, want %d", got, n)
	}
	vals := make([]string, len(pools))
	for i, p := range pools {
		vals[i] = fmt.Sprint(p)
	}
	return s.String() + "/pools=" + strings.Join(vals, ","), pools
}

func doctorPolicyNotes(t *testing.T, dir string) []Check {
	t.Helper()
	var out bytes.Buffer
	_ = run([]string{"doctor", "-dir", dir, "-json"}, &out)
	var rep DoctorReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("doctor: %v\n%s", err, out.String())
	}
	var notes []Check
	for _, c := range rep.Checks {
		if c.Name == "policy" && strings.HasPrefix(c.Detail, "build") {
			notes = append(notes, c)
		}
	}
	return notes
}

// W-65 (D585): poon policy build, in node.json and through a running node
// (POST /v1/policy/build), takes a build section just under and at
// MaxKeptBytes compacted and refuses one just over; a hand-written one
// loads, the node starts, and poon doctor names it.
func TestW65PolicyBuildRefusesAnOversizedSection(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	dir := filepath.Join(root, "policies", "default")
	s := hash.MustParse(strings.Repeat("6e", 32))
	try := func(where string, n int, ok bool) {
		t.Helper()
		f, pools := forOfSize(t, s, n)
		var br rpc.BuildPolicyReply
		var out bytes.Buffer
		err := run(append([]string{"policy", "build", "-for", f}, r...), &out)
		if ok != (err == nil) {
			t.Fatalf("%s, %d bytes: %v", where, n, err)
		}
		if err != nil {
			if !strings.Contains(err.Error(), "older release would drop it") {
				t.Fatalf("%s, %d bytes: %v", where, n, err)
			}
			return
		}
		if json.Unmarshal(out.Bytes(), &br) != nil || len(br.Build.For) != 1 || len(br.Build.For[0].Pools) != len(pools) {
			t.Fatalf("%s, %d bytes: %s", where, n, out.String())
		}
	}
	for _, where := range []string{"node.json", "running node"} {
		var stop func()
		if where == "running node" {
			stop = startNode(t, dir)
		}
		try(where, nodepolicy.MaxKeptBytes+1, false)
		try(where, nodepolicy.MaxKeptBytes-1, true)
		try(where, nodepolicy.MaxKeptBytes, true)
		try(where, nodepolicy.MaxKeptBytes+1, false)
		if stop != nil {
			stop()
		}
	}
	if n := doctorPolicyNotes(t, dir); len(n) != 0 {
		t.Fatalf("doctor notes a section at the limit: %+v", n)
	}

	// A hand-written section over the limit: the node starts, doctor names it.
	path := filepath.Join(dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	_, pools := forOfSize(t, s, nodepolicy.MaxKeptBytes+1)
	p.Build.For = []nodepolicy.BuildFor{{Series: s, Pools: pools}}
	if err := nodepolicy.Save(path, p); err != nil {
		t.Fatal(err)
	}
	stop := startNode(t, dir)
	defer stop()
	n := doctorPolicyNotes(t, dir)
	if len(n) != 1 || n[0].Result != checkWarn || !strings.Contains(n[0].Detail, "65537 bytes") {
		t.Fatalf("doctor: %+v", n)
	}
}

// W-66 (D586): a well-formed rivals name this release does not know
// loads, the node starts and builds by the default, and poon doctor names
// it; poon policy build -rivals and POST /v1/policy/build refuse it.
func TestW66UnknownRivalsLoadsAndIsNamed(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	dir := filepath.Join(root, "policies", "default")
	path := filepath.Join(dir, nodepolicy.FileName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m["build"] = map[string]any{"rivals": "later-rule"}
	b, _ = json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(append([]string{"policy", "build", "-rivals", "later-rule"}, r...), &bytes.Buffer{}); err == nil {
		t.Fatal("poon policy build -rivals took an unknown rule")
	}
	stop := startNode(t, dir)
	defer stop()
	var br rpc.BuildPolicyReply
	cli(t, &br, append([]string{"policy", "build"}, r...)...)
	if br.Build.Rivals != "transactions" {
		t.Fatalf("rule in use: %+v", br.Build)
	}
	n := doctorPolicyNotes(t, dir)
	if len(n) != 1 || n[0].Result != checkWarn || !strings.Contains(n[0].Detail, `"later-rule"`) || !strings.Contains(n[0].Detail, "default, transactions") {
		t.Fatalf("doctor: %+v", n)
	}
	// The RPC refuses it too.
	cl, err := rpc.Dial(dir)
	if err != nil {
		t.Fatal(err)
	}
	rule := "later-rule"
	if _, err := cl.SetBuildPolicy(rpc.BuildPolicyRequest{Change: nodepolicy.BuildChange{Rivals: &rule}, NoReload: true}); err == nil {
		t.Fatal("POST /v1/policy/build took an unknown rule")
	}
	if got, _ := nodepolicy.Load(path); got.Build.Rivals != "later-rule" {
		t.Fatalf("node.json's rule changed: %+v", got.Build)
	}
}
