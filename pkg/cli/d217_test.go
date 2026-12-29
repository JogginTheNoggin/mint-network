package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// D217: -alg picks a key by its id in the series' key options (their
// names in alphabetical order, from 0) or by name; 0 is the default;
// -alg list and -alg info show the options and make no key; anything the
// series does not allow is refused before a key is made; no algorithm
// number is shown or taken.
func TestKeyOptionsByPosition(t *testing.T) {
	root := t.TempDir() // no node policy: the built-in default series
	seed := seedFile(t, strings.Repeat("ab", 32))
	var list struct {
		Series  string      `json:"series"`
		Options []keyOption `json:"key_options"`
	}
	cli(t, &list, "keygen", "-alg", "list", "-root", root)
	want := []string{"ed25519", "ml-dsa-65", "ml-dsa-87", "slh-dsa-sha2-128s", "slh-dsa-sha2-256s"}
	if len(list.Options) != len(want) {
		t.Fatalf("options %+v", list.Options)
	}
	for i, o := range list.Options {
		if o.ID != i || o.Name != want[i] || o.QuantumSafe != (i > 0) {
			t.Fatalf("option %d: %+v", i, o)
		}
	}
	var info keyOption
	cli(t, &info, "keygen", "-alg", "info", "1", "-root", root)
	if info.Name != "ml-dsa-65" || info.ID != 1 || info.PublicKey != 1952 {
		t.Fatalf("info 1: %+v", info)
	}
	cli(t, &info, "keygen", "-alg", "info=ml-dsa-87", "-root", root)
	if info.ID != 2 {
		t.Fatalf("info by name: %+v", info)
	}
	key := func(args ...string) map[string]any {
		var m map[string]any
		cli(t, &m, append([]string{"keygen", "-seed-file", seed, "-root", root}, args...)...)
		return m
	}
	if a := key()["alg"]; a != "ed25519" {
		t.Fatalf("default key is %v, want option 0", a)
	}
	if a, b := key("-alg", "1"), key("-alg", "ml-dsa-65"); a["alg"] != "ml-dsa-65" || a["address"] != b["address"] {
		t.Fatalf("-alg 1 %v, -alg ml-dsa-65 %v", a["alg"], b["alg"])
	}
	// Refused before any key is made: an id past the end, an algorithm
	// number, a name the series does not allow.
	keyOut := filepath.Join(t.TempDir(), "k")
	for _, bad := range []string{"5", "8", "99", "ecdsa-p256-sha256", "rsa"} {
		out, err := runErr("keygen", "-alg", bad, "-out", keyOut, "-root", root)
		if err == nil || out != "" {
			t.Fatalf("-alg %s: %v %q", bad, err, out)
		}
		if _, err := os.Stat(keyOut); err == nil {
			t.Fatalf("-alg %s wrote a key", bad)
		}
	}
	if _, err := runErr("keygen", "-alg", "5", "-root", root); err == nil || !strings.Contains(err.Error(), "key options 0 to 4") {
		t.Fatalf("id past the end: %v", err)
	}
	// poon crypto shows the options by id and no algorithm numbers.
	out := runOut(t, "crypto", "-root", root)
	var c struct {
		Algs []map[string]any `json:"key_algs"`
		Opts []keyOption      `json:"key_options"`
	}
	if err := json.Unmarshal([]byte(out), &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Opts) != 5 || c.Opts[1].Name != "ml-dsa-65" {
		t.Fatalf("crypto key_options %+v", c.Opts)
	}
	for _, a := range c.Algs {
		if _, ok := a["id"]; ok {
			t.Fatalf("crypto shows an algorithm number: %v", a)
		}
	}
	if len(c.Algs) != len(policy.Default().Algs()) {
		t.Fatalf("crypto lists %d algorithms", len(c.Algs))
	}
}

// A wallet takes the series' option 0 by default and the worked example
// series, which allows only Ed25519, has one option.
func TestWalletKeyOptions(t *testing.T) {
	createIterations = 1
	defer func() { createIterations = 0 }()
	t.Setenv("POON_PASSPHRASE", "pass")
	root := t.TempDir()
	cli(t, nil, "init", "-example", "-p2p", "off", "-root", root)
	var list struct {
		Options []keyOption `json:"key_options"`
	}
	cli(t, &list, "wallet", "create", "-alg", "list", "-root", root, "-wallet", filepath.Join(root, "w.json"))
	if len(list.Options) != 1 || list.Options[0].Name != "ed25519" {
		t.Fatalf("example series options %+v", list.Options)
	}
	if _, err := os.Stat(filepath.Join(root, "w.json")); err == nil {
		t.Fatal("-alg list wrote a wallet")
	}
	// The seed commands answer it too, with no node and no seed.
	list.Options = nil
	cli(t, &list, "claim", "-alg", "list", "-serial", "1", "-root", root)
	if len(list.Options) != 1 {
		t.Fatalf("claim -alg list %+v", list.Options)
	}
	if _, err := runErr("wallet", "create", "-alg", "1", "-root", root, "-wallet", filepath.Join(root, "w.json")); err == nil || !strings.Contains(err.Error(), "key options 0 to 0") {
		t.Fatalf("-alg 1 on a one-option series: %v", err)
	}
	out := runOut(t, "wallet", "create", "-root", root, "-wallet", filepath.Join(root, "w.json"))
	if !strings.Contains(out, "keys: ed25519") {
		t.Fatalf("wallet create: %q", out)
	}
}
