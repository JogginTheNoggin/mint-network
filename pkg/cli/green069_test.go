package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// GREEN-069: after poon init -testnet, a plain poon init sets up the real
// node in the default policy, rather than refuse because the test node's
// policy exists (or, with -force, replace it with the default series);
// doctor names the network each policy is for.
func TestInitAfterTestnet(t *testing.T) {
	root := t.TempDir()
	cli(t, nil, "init", "-testnet", "-root", root, "-listen", "127.0.0.1:0", "-p2p", "off")
	out := runOut(t, "init", "-root", root, "-listen", "127.0.0.1:0", "-p2p", "off")
	if !strings.Contains(out, "policies/default") || !strings.Contains(out, "the built-in default series") {
		t.Fatalf("plain init after -testnet: %q", out)
	}
	for name, want := range map[string]func(hash.Hash) bool{"testnet": series.IsTestnet, "default": series.IsReserve} {
		p, err := nodepolicy.Load(filepath.Join(root, "policies", name, nodepolicy.FileName))
		if err != nil || len(p.Series) != 1 {
			t.Fatalf("%s: %v", name, err)
		}
		s, _ := series.New(p.Series[0].Params)
		if !want(s.ID()) {
			t.Fatalf("%s follows %s", name, s.ID())
		}
	}
	if out := runOut(t, "policy", "list", "-root", root); !strings.Contains(out, "* default") {
		t.Fatalf("current after plain init: %q", out)
	}
	// -force without -policy no longer touches the test node's policy;
	// since RED-138 it is refused, as it would replace the real node's.
	cli(t, nil, "policy", "use", "testnet", "-root", root)
	if _, err := runErr("init", "-force", "-root", root, "-listen", "127.0.0.1:0", "-p2p", "off"); err == nil {
		t.Fatal("plain init -force with the test node current was taken")
	}
	p, _ := nodepolicy.Load(filepath.Join(root, "policies", "testnet", nodepolicy.FileName))
	s, _ := series.New(p.Series[0].Params)
	if !series.IsTestnet(s.ID()) {
		t.Fatal("init -force replaced the test node's series")
	}

	var b bytes.Buffer
	_ = run([]string{"doctor", "-root", root, "-policy", "testnet"}, &b)
	if !strings.Contains(b.String(), "1 accepted, the built-in testnet series") {
		t.Fatalf("doctor on the test node:\n%s", b.String())
	}
	b.Reset()
	_ = run([]string{"doctor", "-root", root, "-policy", "default"}, &b)
	if !strings.Contains(b.String(), "1 accepted, the built-in default series") {
		t.Fatalf("doctor on the real node:\n%s", b.String())
	}
}

// GREEN-069: on the quick testnet series a new key is ECDSA P-256 (its
// option 0), so keygen says to give -alg when the seed is used; a pay with
// no -serial says it used credit 0 and which credit the key holds. The quick
// series' low floors keep the claim fast (D221).
func TestTestnetClaimAndPayHints(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root, "-series", series.QuickTestnetID}
	cli(t, nil, "init", "-testnet", "-quick", "-listen", "127.0.0.1:0", "-p2p", "off", "-root", root)
	defer startNode(t, filepath.Join(root, "policies", "testnet"))()
	keyFile := filepath.Join(t.TempDir(), "k")
	var k struct {
		Alg     string `json:"alg"`
		AlgNote string `json:"alg_note"`
	}
	cli(t, &k, append([]string{"keygen", "-out", keyFile}, r...)...)
	if k.Alg != "ecdsa-p256-sha256" || !strings.Contains(k.AlgNote, "give -alg ecdsa-p256-sha256") {
		t.Fatalf("keygen on the testnet: %+v", k)
	}
	alg := []string{"-seed-file", keyFile, "-alg", k.Alg}
	cli(t, nil, append(append([]string{"claim", "-serial", "5"}, alg...), r...)...)
	// On the credit path, which pay reads (CO-12a).
	cli(t, nil, append([]string{"build", "-serial", "5"}, r...)...)
	// -tries 2^20: the default, 2^(floor+2), finds a layer at the floor
	// only about 98% of the time, which failed this test now and then.
	cli(t, nil, append([]string{"work", "-serial", "5", "-tries", "1048576"}, r...)...)
	other := strings.Repeat("ab", 32)
	_, err := runErr(append(append([]string{"pay", "-to", other, "-amount", "10"}, alg...), r...)...)
	if err == nil || !strings.Contains(err.Error(), "no -serial was given, so credit 0") || !strings.Contains(err.Error(), "pay with -serial 5") {
		t.Fatalf("pay with no -serial: %v", err)
	}
	var paid map[string]any
	cli(t, &paid, append(append([]string{"pay", "-serial", "5", "-to", other, "-amount", "10"}, alg...), r...)...)
	if b, _ := json.Marshal(paid); !strings.Contains(string(b), "tid") {
		t.Fatalf("pay -serial 5: %s", b)
	}
	// An Ed25519 key needs no note: a seed is read as Ed25519 by default.
	var ed struct {
		AlgNote string `json:"alg_note"`
	}
	cli(t, &ed, append([]string{"keygen", "-alg", "ed25519", "-out", keyFile + "2"}, r...)...)
	// -work too small for the floor is refused before anything is built.
	if _, err := runErr(append([]string{"build", "-serial", "5", "-work", "1000"}, r...)...); err == nil || !strings.Contains(err.Error(), "-work auto") {
		t.Fatalf("build -work 1000: %v", err)
	}
	if ed.AlgNote != "" {
		t.Fatalf("ed25519 note: %q", ed.AlgNote)
	}
}
