package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// RED-135 (D220): poon init -testnet next to another node's current
// policy writes the testnet policy but leaves the current one, and says
// how to run the test node; on a fresh root the testnet becomes current.
func TestBlue047TestnetKeepsCurrent(t *testing.T) {
	root := t.TempDir()
	off := []string{"-listen", "127.0.0.1:0", "-p2p", "off"}
	runOut(t, append([]string{"init", "-root", root}, off...)...)
	out := runOut(t, append([]string{"init", "-testnet", "-root", root}, off...)...)
	if !strings.Contains(out, `still "default"`) || !strings.Contains(out, "poon node -policy testnet") {
		t.Fatalf("init -testnet output: %q", out)
	}
	if out := runOut(t, "policy", "list", "-root", root); !strings.Contains(out, "* default") {
		t.Fatalf("current after init -testnet: %q", out)
	}
	if _, err := os.Stat(filepath.Join(root, "policies", "testnet", "node.json")); err != nil {
		t.Fatal(err)
	}
	fresh := t.TempDir()
	runOut(t, append([]string{"init", "-testnet", "-root", fresh}, off...)...)
	if out := runOut(t, "policy", "list", "-root", fresh); !strings.Contains(out, "* testnet") {
		t.Fatalf("a first init -testnet: %q", out)
	}
}

// RED-136 (D220): init -testnet -force does not replace a node policy
// for another series, nor one that does not load; it still replaces a
// test node's own.
func TestBlue047TestnetForceKeepsRealPolicy(t *testing.T) {
	root := t.TempDir()
	off := []string{"-listen", "127.0.0.1:0", "-p2p", "off"}
	runOut(t, append([]string{"init", "-root", root, "-peer", "198.51.100.7:7733"}, off...)...)
	path := filepath.Join(root, "policies", "default", "node.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runErr(append([]string{"init", "-testnet", "-policy", "default", "-force", "-root", root}, off...)...); err == nil || !strings.Contains(err.Error(), "does not replace it") {
		t.Fatalf("-testnet -force onto the real policy: %v", err)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("the real policy was changed")
	}
	if err := os.WriteFile(path, before[:len(before)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runErr(append([]string{"init", "-testnet", "-policy", "default", "-force", "-root", root}, off...)...); err == nil || !strings.Contains(err.Error(), "does not load") {
		t.Fatalf("-testnet -force onto a policy that does not load: %v", err)
	}
	runOut(t, append([]string{"init", "-testnet", "-root", root}, off...)...)
	runOut(t, append([]string{"init", "-testnet", "-policy", "testnet", "-force", "-root", root}, off...)...)
	// Since RED-140 the policy named testnet is checked too: holding a
	// real series, it is not replaced.
	tp := filepath.Join(root, "policies", "testnet", "node.json")
	if err := os.WriteFile(tp, before, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runErr(append([]string{"init", "-testnet", "-force", "-root", root}, off...)...); err == nil {
		t.Fatal("a real series in the policy named testnet was replaced")
	}
}
