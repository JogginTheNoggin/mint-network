package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// GREEN-070: with -quick a node follows two series, and -series takes a
// built-in name, the tables' short form or a start of an id; a command
// that needs -series and has none lists the names it takes.
func TestSeriesShortNames(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-testnet", "-quick", "-listen", "127.0.0.1:0", "-p2p", "off"}, r...)...)
	key := filepath.Join(t.TempDir(), "k")
	if _, err := runErr(append([]string{"keygen", "-out", key}, r...)...); err == nil || !strings.Contains(err.Error(), "-series testnet") || !strings.Contains(err.Error(), "-series testnet-quick") {
		t.Fatalf("keygen with two series and no -series: %v", err)
	}
	q := series.QuickTestnetID
	for i, v := range []string{"testnet-quick", "TESTNET-QUICK", q[:8], q[:8] + ".." + q[60:], q} {
		var k struct {
			Alg string `json:"alg"`
		}
		cli(t, &k, append([]string{"keygen", "-series", v, "-out", key + string(rune('a'+i))}, r...)...)
		if k.Alg != "ecdsa-p256-sha256" {
			t.Fatalf("-series %s: alg %q, not the quick series' option 0", v, k.Alg)
		}
	}
	var k struct {
		Alg string `json:"alg"`
	}
	cli(t, &k, append([]string{"keygen", "-series=testnet", "-out", key + "t"}, r...)...)
	if k.Alg != "ed25519" {
		t.Fatalf("-series=testnet: alg %q", k.Alg)
	}

	// With a node: claim, build and work take the short forms too.
	defer startNode(t, filepath.Join(root, "policies", "testnet"))()
	if _, err := runErr(append([]string{"build", "-serial", "1"}, r...)...); err == nil || !strings.Contains(err.Error(), "-series testnet") || !strings.Contains(err.Error(), "-series testnet-quick") {
		t.Fatalf("build with two series and no -series: %v", err)
	}
	cli(t, nil, append([]string{"claim", "-series", q[:8], "-seed-file", key + "a", "-alg", "ecdsa-p256-sha256", "-serial", "5"}, r...)...)
	cli(t, nil, append([]string{"build", "-series", "testnet-quick", "-serial", "5"}, r...)...)
	// -tries 2^20: the default, 2^(floor+2), meets the floor only about 98%
	// of the time.
	cli(t, nil, append([]string{"work", "-series", "testnet-quick", "-serial", "5", "-tries", "1048576"}, r...)...)
}

// GREEN-070: init prints the id of a series it follows from a file, with
// the -series to give, so "Try your own series" shows its id; and a start
// of an id that names two series is refused.
func TestInitPrintsOwnSeries(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "my.json")
	out := runOut(t, "series", "new", "-testnet", "-min-pools", "64", "-max-pools", "64", "-max-batches", "1", "-pool-size", "16", "-algs", "ml-dsa-44,ed25519")
	if err := os.WriteFile(file, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	got := runOut(t, "init", "-testnet", "-series", file, "-policy", "mytest", "-root", root, "-listen", "127.0.0.1:0", "-p2p", "off")
	if !strings.Contains(got, "a test series (give -series ") {
		t.Fatalf("init with my.json:\n%s", got)
	}
	if _, err := expandSeriesID("abcdef01", []string{"abcdef01" + strings.Repeat("1", 56), "abcdef01" + strings.Repeat("2", 56)}); err == nil {
		t.Fatal("a start that names two series was taken")
	}
	if v, _ := expandSeriesID("1234", nil); v != "1234" {
		t.Fatalf("a short value was changed to %q", v)
	}
}
