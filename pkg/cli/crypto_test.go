package cli

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

func TestCryptoLists(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"crypto"}, &out); err != nil {
		t.Fatal(err)
	}
	type named struct {
		ID   uint32 `json:"id"`
		Name string `json:"name"`
	}
	var v struct {
		Hashes []named `json:"hashes"`
		Algs   []named `json:"key_algs"`
		Types  []named `json:"policy_types"`
	}
	if err := json.Unmarshal(out.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Hashes) != len(hash.IDs()) || len(v.Algs) != len(policy.Default().Algs()) || len(v.Types) != len(policy.Default().Types()) {
		t.Fatalf("lists %s", out.String())
	}
}

// keygen with every algorithm the series allows gives the address a
// series of the chosen hash computes for the key's policy; one the series
// does not allow makes no key (D217).
func TestKeygenEveryAlgorithm(t *testing.T) {
	seed := strings.Repeat("ab", 32)
	def, _ := series.New(series.Reserve())
	for _, a := range policy.Default().Algs() {
		if !def.AllowsKeyAlg(a.ID()) {
			var out bytes.Buffer
			err := run([]string{"keygen", "-seed", seed, "-alg", a.Name()}, &out)
			if err == nil || !strings.Contains(err.Error(), "does not allow "+a.Name()) || out.Len() != 0 {
				t.Fatalf("%s, which the default series does not allow: %v %q", a.Name(), err, out.String())
			}
			continue
		}
		for _, id := range hash.IDs() {
			var out bytes.Buffer
			if err := run([]string{"keygen", "-seed", seed, "-alg", a.Name(), "-hash", id.Name()}, &out); err != nil {
				t.Fatalf("%s %s: %v", a.Name(), id.Name(), err)
			}
			var m map[string]string
			json.Unmarshal(out.Bytes(), &m)
			pub, _ := hex.DecodeString(m["public_key"])
			h, _ := hash.Lookup(id)
			if want := policy.Address(h, policy.SingleKey(a.ID(), pub)).String(); m["address"] != want || m["alg"] != a.Name() {
				t.Fatalf("%s %s: %s", a.Name(), id.Name(), out.String())
			}
			if _, ok := m["address_sha256"]; ok != (id == hash.SHA256) {
				t.Fatalf("address_sha256 under %s", id.Name())
			}
		}
	}
	for _, bad := range [][]string{{"-alg", "rsa"}, {"-alg", "99"}, {"-alg", "5"}, {"-hash", "md5"}} {
		if err := run(append([]string{"keygen"}, bad...), &bytes.Buffer{}); err == nil {
			t.Fatalf("%v accepted", bad)
		}
	}
}

func TestSeriesNew(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"series", "new", "-hash", "blake3", "-algs", "ml-dsa-65, ed25519,ed25519", "-types", "k-of-policies,threshold,hashlock", "-min-pools", "4", "-max-pools", "4"}, &out); err != nil {
		t.Fatal(err)
	}
	var p series.Params
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.HashID != hash.BLAKE3 || p.MinPools != 4 || len(p.KeyAlgs) != 2 || p.KeyAlgs[0] != policy.AlgEd25519 || p.KeyAlgs[1] != policy.AlgMLDSA65 || len(p.PolicyTypes) != 3 {
		t.Fatalf("params %+v", p)
	}
	path := filepath.Join(t.TempDir(), "s.json")
	os.WriteFile(path, out.Bytes(), 0o600)
	if err := run([]string{"series", "info", path}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	// Algorithms go by name: no number is taken, as -alg's ids are
	// key option positions (D217).
	for _, bad := range [][]string{{"-algs", ""}, {"-algs", "1"}, {"-types", "timelock"}, {"-pool-size", "0"}} {
		if err := run(append([]string{"series", "new"}, bad...), &bytes.Buffer{}); err == nil {
			t.Fatalf("%v accepted", bad)
		}
	}
}

func TestWalletCreateAlg(t *testing.T) {
	createIterations = 1
	defer func() { createIterations = 0 }()
	t.Setenv("POON_PASSPHRASE", "pass")
	path := filepath.Join(t.TempDir(), "w.json")
	if err := run([]string{"wallet", "create", "-wallet", path, "-alg", "ml-dsa-87"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	w, err := wallet.Open(path)
	if err != nil || w.KeyAlg() != policy.AlgMLDSA87 {
		t.Fatalf("%v %v", err, w)
	}
	if err := run([]string{"wallet", "create", "-wallet", path + "2", "-alg", "rsa"}, &bytes.Buffer{}); err == nil {
		t.Fatal("unknown algorithm accepted")
	}
	if err := run([]string{"wallet", "create", "-wallet", path + "3", "-alg", "schnorr-secp256k1-bip340"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "does not allow") {
		t.Fatalf("an algorithm the series does not allow: %v", err)
	}
	if _, err := os.Stat(path + "3"); err == nil {
		t.Fatal("a wallet was written for a refused algorithm")
	}
	pk, err := parsePolicyKey("ml-dsa-44:00ff")
	if err != nil || pk.Alg != uint32(policy.AlgMLDSA44) {
		t.Fatalf("%v %+v", err, pk)
	}
}
