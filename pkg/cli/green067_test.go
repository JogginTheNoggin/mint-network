package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Two poon work runs on one entry each add a layer: the second used to
// start at nonce 0 again, find the same layer and be refused as already
// seen (GREEN-067).
func TestWorkTwiceOnOneEntry(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "off"}, r...)...)
	defer startNode(t, filepath.Join(root, "policies", "default"))()
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("a1", 32)), "-serial", "1"}, r...)...)
	// On the credit path since CO-04 (D613): layers on the pool's
	// selected pool entry.
	cli(t, nil, append([]string{"build", "-pool", "0"}, r...)...)
	var a, b struct{ Hash, Target string }
	cli(t, &a, append([]string{"work", "-pool", "0"}, r...)...)
	cli(t, &b, append([]string{"work", "-pool", "0"}, r...)...)
	if a.Hash == "" || a.Hash == b.Hash || a.Target != b.Target {
		t.Fatalf("two runs found the layers %q and %q", a.Hash, b.Hash)
	}
	// -start still picks the first nonce, so a run can be repeated: the
	// same start finds the same layer.
	var c, d struct{ Hash string }
	cli(t, &c, append([]string{"work", "-pool", "0", "-start", "0"}, r...)...)
	if _, err := runErr(append([]string{"work", "-pool", "0", "-start", "0"}, r...)...); err == nil {
		cli(t, &d, append([]string{"work", "-pool", "0", "-start", "0"}, r...)...)
		if c.Hash == "" || c.Hash != d.Hash {
			t.Fatalf("the same -start found %q, then %q", c.Hash, d.Hash)
		}
	}
}

// poon peers shows the features this node lists in its hello, and the
// table prints feature lists by name; with p2p.no_entry_weights the node
// does not list entry-weights, so peers send no stats it would ignore
// (GREEN-067).
func TestPeersShowOwnFeatures(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	dir := filepath.Join(root, "policies", "default")
	stop := startNode(t, dir)
	var rep struct {
		Features []struct {
			Name string `json:"name"`
		} `json:"features"`
	}
	cli(t, &rep, append([]string{"peers"}, r...)...)
	names := func() string {
		var s []string
		for _, f := range rep.Features {
			s = append(s, f.Name)
		}
		return strings.Join(s, ",")
	}
	if !strings.Contains(names(), "entry-weights") || !strings.Contains(names(), "scope-lists") {
		t.Fatalf("features %q", names())
	}
	if out := runOut(t, append([]string{"peers", "-o", "table"}, r...)...); !strings.Contains(out, "entry-weights@2,scope-lists,scope5") {
		t.Fatalf("table:\n%s", out)
	}
	if out := runOut(t, append([]string{"peers", "-counts", "-o", "table"}, r...)...); !strings.Contains(out, "entry-weights@2,scope-lists") {
		t.Fatalf("-counts table:\n%s", out)
	}
	stop()

	file := filepath.Join(dir, "node.json")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	m["p2p"].(map[string]any)["no_entry_weights"] = true
	raw, _ = json.Marshal(m)
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	defer startNode(t, dir)()
	rep.Features = nil
	cli(t, &rep, append([]string{"peers"}, r...)...)
	if strings.Contains(names(), "entry-weights") || !strings.Contains(names(), "scope-lists") {
		t.Fatalf("features with p2p.no_entry_weights: %q", names())
	}
}
