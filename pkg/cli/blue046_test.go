package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// blue046Root makes a data directory whose node policy follows a series
// allowing algs; more adds further series to the policy.
func blue046Root(t *testing.T, algs string, more ...string) (root string, ids []string) {
	t.Helper()
	dir := t.TempDir()
	root = filepath.Join(dir, "root")
	newSeries := func(a string) series.Params {
		var p series.Params
		if err := json.Unmarshal([]byte(runOut(t, "series", "new", "-algs", a)), &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	first := newSeries(algs)
	file := filepath.Join(dir, "s.json")
	b, _ := json.Marshal(first)
	if err := os.WriteFile(file, b, 0o600); err != nil {
		t.Fatal(err)
	}
	runOut(t, "init", "-series", file, "-any-ceiling", "-root", root, "-p2p", "off")
	path := filepath.Join(root, "policies", "default", nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range more {
		p.Series = append(p.Series, nodepolicy.SeriesInfo{Params: newSeries(a)})
	}
	if err := nodepolicy.Save(path, p); err != nil {
		t.Fatal(err)
	}
	accepted, refused := p.Accepted()
	if len(accepted) != 1+len(more) {
		t.Fatalf("setup: %d series accepted, refused %+v", len(accepted), refused)
	}
	for _, a := range accepted {
		ids = append(ids, a.Series.ID().String())
	}
	return root, ids
}

// RED-132 (D218): a seed given with no -alg is refused when the series'
// option 0 is not Ed25519, before any wallet or key is made; with -alg it
// is taken, and a new random key still takes option 0.
func TestBlue046GivenSeedNeedsAlg(t *testing.T) {
	createIterations = 1
	defer func() { createIterations = 0 }()
	t.Setenv("POON_PASSPHRASE", "pass")
	root, _ := blue046Root(t, "ecdsa-p256-sha256,ed25519")
	seedHex := strings.Repeat("ab", 32)
	seed := seedFile(t, seedHex)
	w := filepath.Join(t.TempDir(), "w.json")
	if _, err := runErr("wallet", "create", "-restore", seedHex, "-root", root, "-wallet", w); err == nil || !strings.Contains(err.Error(), "give -alg") {
		t.Fatalf("restore with no -alg: %v", err)
	}
	if _, err := os.Stat(w); err == nil {
		t.Fatal("a wallet was written")
	}
	for _, args := range [][]string{
		{"keygen", "-seed-file", seed},
		{"keygen", "-seed", seedHex},
		{"claim", "-seed-file", seed, "-serial", "1"},
		{"pay", "-seed-file", seed, "-serial", "1", "-to", strings.Repeat("00", 32), "-amount", "1"},
	} {
		if _, err := runErr(append(args, "-root", root)...); err == nil || !strings.Contains(err.Error(), "give -alg") {
			t.Fatalf("%v: %v", args, err)
		}
	}
	var k struct{ Alg string }
	cli(t, &k, "keygen", "-seed-file", seed, "-alg", "ed25519", "-root", root)
	if k.Alg != "ed25519" {
		t.Fatalf("-alg ed25519: %+v", k)
	}
	cli(t, &k, "keygen", "-root", root) // a new random key: option 0
	if k.Alg != "ecdsa-p256-sha256" {
		t.Fatalf("a random key: %+v", k)
	}
	out := runOut(t, "wallet", "create", "-restore", seedHex, "-alg", "1", "-root", root, "-wallet", w)
	if !strings.Contains(out, "keys: ed25519") {
		t.Fatalf("restore with -alg 1: %q", out)
	}
	// Where option 0 is Ed25519 a seed needs no -alg, and the notice
	// comes before the file is written.
	root2, _ := blue046Root(t, "ed25519,ml-dsa-65")
	w2 := filepath.Join(t.TempDir(), "w.json")
	out = runOut(t, "wallet", "create", "-restore", seedHex, "-root", root2, "-wallet", w2)
	if i, j := strings.Index(out, "restoring with ed25519"), strings.Index(out, "wrote "); i < 0 || j < 0 || i > j {
		t.Fatalf("notice not before the write: %q", out)
	}
}

// RED-133 (D218): a node policy that exists but does not load is an
// error naming it, not the built-in default series' options; the
// built-in default series can still be named with -series.
func TestBlue046BrokenPolicyIsAnError(t *testing.T) {
	root, _ := blue046Root(t, "ml-dsa-65,schnorr-secp256k1-bip340")
	path := filepath.Join(root, "policies", "default", nodepolicy.FileName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b[:len(b)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"keygen", "-alg", "list"}, {"keygen"}, {"keygen", "-alg", "ed25519"}} {
		if _, err := runErr(append(args, "-root", root)...); err == nil || !strings.Contains(err.Error(), "does not load") {
			t.Fatalf("%v: %v", args, err)
		}
	}
	def, err := series.New(series.Reserve())
	if err != nil {
		t.Fatal(err)
	}
	var k struct{ Alg string }
	cli(t, &k, "keygen", "-series", def.ID().String(), "-root", root)
	if k.Alg != "ed25519" {
		t.Fatalf("the default series named: %+v", k)
	}
}

// RED-134 (D218): with two series and no -series, a name one of them
// allows makes a key and a name neither allows is refused.
func TestBlue046NameNoSeriesAllows(t *testing.T) {
	root, _ := blue046Root(t, "ecdsa-p256-sha256,ed25519", "ml-dsa-65,schnorr-secp256k1-bip340")
	var k struct{ Alg string }
	cli(t, &k, "keygen", "-alg", "ml-dsa-65", "-root", root)
	if k.Alg != "ml-dsa-65" {
		t.Fatalf("a name the second series allows: %+v", k)
	}
	if _, err := runErr("keygen", "-alg", "slh-dsa-sha2-256s", "-root", root); err == nil || !strings.Contains(err.Error(), "none of the node policy's 2 series") {
		t.Fatalf("a name neither allows: %v", err)
	}
}
