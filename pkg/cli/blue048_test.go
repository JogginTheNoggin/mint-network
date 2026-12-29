package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

var blue048Off = []string{"-listen", "127.0.0.1:0", "-p2p", "off"}

func blue048Init(t *testing.T, args ...string) string {
	t.Helper()
	return runOut(t, append(append([]string{"init"}, args...), blue048Off...)...)
}

func blue048InitErr(args ...string) error {
	_, err := runErr(append(append([]string{"init"}, args...), blue048Off...)...)
	return err
}

// RED-138 (D222): with the test node's policy current, a plain init -force
// is refused, as it would replace the real node's policy; -policy default
// -force replaces it; a plain init with no default yet says what it did.
func TestBlue048PlainForceWithTestnetCurrent(t *testing.T) {
	root := t.TempDir()
	blue048Init(t, "-testnet", "-root", root)
	out := blue048Init(t, "-root", root)
	if !strings.Contains(out, `was "testnet" (a test node)`) {
		t.Fatalf("plain init with the test node current: %q", out)
	}
	cli(t, nil, "policy", "use", "testnet", "-root", root)
	def := filepath.Join(root, "policies", "default", nodepolicy.FileName)
	before, _ := os.ReadFile(def)
	if err := blue048InitErr("-force", "-peer", "10.1.1.1:7733", "-root", root); err == nil || !strings.Contains(err.Error(), "-policy default -force") {
		t.Fatalf("plain init -force: %v", err)
	}
	if after, _ := os.ReadFile(def); string(after) != string(before) {
		t.Fatal("the real node's policy changed")
	}
	blue048Init(t, "-policy", "default", "-force", "-peer", "10.1.1.1:7733", "-root", root)
}

// RED-139 (D222): every init -force keeps the replaced settings in
// node.json.bak and says what it replaced; -testnet -force refuses a
// policy that accepts issuers.
func TestBlue048ForceKeepsACopy(t *testing.T) {
	root := t.TempDir()
	blue048Init(t, "-testnet", "-quick", "-peer", "10.2.2.2:7735", "-root", root)
	out := blue048Init(t, "-testnet", "-force", "-root", root)
	path := filepath.Join(root, "policies", "testnet", nodepolicy.FileName)
	bak, err := os.ReadFile(path + ".bak")
	if err != nil || !strings.Contains(string(bak), "10.2.2.2:7735") {
		t.Fatalf("no copy of the old settings: %v", err)
	}
	if !strings.Contains(out, "2 series, 1 peers") || !strings.Contains(out, path+".bak") {
		t.Fatalf("init -force output: %q", out)
	}
	if fi, err := os.Stat(path + ".bak"); err != nil || fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("copy permissions: %v %v", fi.Mode(), err)
	}

	blue048Init(t, "-no-series", "-policy", "foo", "-root", root)
	foo := filepath.Join(root, "policies", "foo", nodepolicy.FileName)
	p, err := nodepolicy.Load(foo)
	if err != nil {
		t.Fatal(err)
	}
	p.Issuers.Accept = append(p.Issuers.Accept, hash.Hash{7})
	if err := nodepolicy.Save(foo, p); err != nil {
		t.Fatal(err)
	}
	if err := blue048InitErr("-testnet", "-policy", "foo", "-force", "-root", root); err == nil || !strings.Contains(err.Error(), "accepts 1 issuers") {
		t.Fatalf("-testnet -force onto accepted issuers: %v", err)
	}
}

// RED-140 (D222): -testnet takes only test series: a -series file that is
// not one and -example are refused; a test series file is taken.
func TestBlue048TestnetTakesTestSeriesOnly(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, args ...string) string {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, []byte(runOut(t, append([]string{"series", "new", "-min-pools", "100", "-max-pools", "100", "-pool-size", "10"}, args...)...)), 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	real, test := write("r.json"), write("t.json", "-testnet")
	var tp struct{ Test bool }
	b, _ := os.ReadFile(test)
	if json.Unmarshal(b, &tp); !tp.Test {
		t.Fatal("setup: series new -testnet made no test series")
	}
	root := t.TempDir()
	if err := blue048InitErr("-testnet", "-series", real, "-root", root); err == nil || !strings.Contains(err.Error(), "not a test series") {
		t.Fatalf("-testnet -series real: %v", err)
	}
	if err := blue048InitErr("-testnet", "-example", "-root", root); err == nil {
		t.Fatal("-testnet -example taken")
	}
	if _, err := os.Stat(filepath.Join(root, "policies", "testnet")); err == nil {
		t.Fatal("a refused init wrote a policy")
	}
	blue048Init(t, "-testnet", "-series", test, "-any-ceiling", "-root", root)
}
