package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// S8-08 (G20.3, D395): poon build credit and poon build pool take -work
// N or auto, which adds a layer on the built item at its own level after
// the build; auto sizes against the series' minimum layer strength, the
// same at every level. A -work too small for the floor is refused before
// anything is built, so no item is left built with its hash shown nowhere.
func TestS808BuildAtALevelWithWorkAuto(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()

	alice := strings.Repeat("a1", 32)
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "5"}, r...)...)

	type built struct {
		rpc.BuiltReply
		Layer *rpc.LeveledReply `json:"layer"`
	}
	var ce built
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5", "-work", "auto"}, r...)...)
	if ce.Kind != "credit-entry" || ce.Layer == nil {
		t.Fatalf("build credit -work auto: %+v", ce)
	}
	if l := ce.Layer; l.Level != "credit-entry" || l.Target != ce.Hash || l.Strength < 1 || l.Grind == nil || l.Grind.Tries == 0 {
		t.Fatalf("build credit -work auto: layer %+v", *l)
	}
	var pe built
	cli(t, &pe, append([]string{"build", "pool", "-pool", "1", "-work", "4000"}, r...)...)
	if pe.Kind != "pool-entry" || pe.Layer == nil {
		t.Fatalf("build pool -work 4000: %+v", pe)
	}
	if l := pe.Layer; l.Level != "pool-entry" || l.Target != pe.Hash || l.Grind == nil || l.Grind.Tries != 4000 {
		t.Fatalf("build pool -work 4000: layer %+v", *l)
	}
	// Without -work no layer is ground.
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "6"}, r...)...)
	var plain built
	cli(t, &plain, append([]string{"build", "credit", "-serial", "6"}, r...)...)
	if plain.Layer != nil {
		t.Fatalf("build credit without -work ground a layer: %+v", plain.Layer)
	}

	for _, bad := range [][]string{
		{"build", "credit", "-serial", "6", "-work", "lots"},
		{"build", "pool", "-pool", "1", "-work", "-1"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

// D395: on a series with a layer floor (the quick testnet's 16), a -work
// below 2^floor on build credit or build pool is refused before the node
// builds anything: the credit entry is still there to build afterwards.
func TestS808BuildWorkTooFewRefusedBeforeBuilding(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root, "-series", series.QuickTestnetID}
	cli(t, nil, "init", "-testnet", "-quick", "-listen", "127.0.0.1:0", "-p2p", "off", "-root", root)
	defer startNode(t, filepath.Join(root, "policies", "testnet"))()
	keyFile := filepath.Join(t.TempDir(), "k")
	var k struct {
		Alg string `json:"alg"`
	}
	cli(t, &k, append([]string{"keygen", "-out", keyFile}, r...)...)
	cli(t, nil, append([]string{"claim", "-serial", "5", "-seed-file", keyFile, "-alg", k.Alg}, r...)...)

	for _, bad := range [][]string{
		{"build", "credit", "-serial", "5", "-work", "1000"},
		{"build", "pool", "-serial", "5", "-work", "1000"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil || !strings.Contains(err.Error(), "-work auto") {
			t.Fatalf("%v: %v", bad, err)
		}
	}
	var ce rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	if ce.Kind != "credit-entry" || ce.Txs != 1 || ce.Known {
		t.Fatalf("build credit after the refused -work: %+v", ce)
	}
}
