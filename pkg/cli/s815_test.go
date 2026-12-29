package cli

import (
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S8-15 (G22.4, D368): poon build credit and poon build pool make the
// items the credit-path builder makes (S8-02) and print their hashes;
// poon work -level -target grinds a layer at that level on the credit
// path. Bad flag sets are refused before the node is asked.
func TestS815BuildCreditAndPoolAndWorkAtALevel(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()

	alice := strings.Repeat("a1", 32)
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "5"}, r...)...)

	var ce rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	if ce.Kind != "credit-entry" || ce.Serial == nil || *ce.Serial != 5 || ce.Txs != 1 || ce.Pool != 1 || ce.Known {
		t.Fatalf("build credit: %+v", ce)
	}
	var pe rpc.BuiltReply
	cli(t, &pe, append([]string{"build", "pool", "-serial", "5"}, r...)...)
	if pe.Kind != "pool-entry" || pe.Credits != 1 || pe.Pool != 1 || pe.PoolID != ce.PoolID || !pe.Selected {
		t.Fatalf("build pool: %+v", pe)
	}
	// Built again with nothing new pending: nothing to build.
	if _, err := runErr(append([]string{"build", "pool", "-pool", "1"}, r...)...); err == nil || !strings.Contains(err.Error(), "nothing") {
		t.Fatalf("second pool build: %v", err)
	}

	for _, c := range []struct{ level, target string }{
		{"pool-entry", pe.Hash.String()},
		{"credit-entry", ce.Hash.String()},
	} {
		var l rpc.LeveledReply
		cli(t, &l, append([]string{"work", "-pool", "1", "-level", c.level, "-target", c.target, "-tries", "4000"}, r...)...)
		if l.Level != c.level || l.Target.String() != c.target || l.Strength < 1 {
			t.Fatalf("work -level %s: %+v", c.level, l)
		}
	}

	h := strings.Repeat("ab", 32)
	for _, bad := range [][]string{
		{"build", "credit"},
		{"build", "pool"},
		{"build", "credit", "-serial", "5", "extra"},
		{"work", "-pool", "1", "-level", "credit-entry"},
		{"work", "-pool", "1", "-target", h},
		{"work", "-pool", "1", "-level", "batch", "-target", h},
		// A batch layer names no pool and has no tip (D527); the example
		// series is implied, so it has no batch versions to grind on.
		{"work", "-serial", "5", "-level", "batch", "-target", h},
		{"work", "-level", "batch"},
		{"work", "-level", "batch", "-target", "tip"},
		{"work", "-level", "batch", "-target", "zz"},
		{"work", "-level", "batch", "-target", h, "-tries", "10"},
		{"work", "-pool", "1", "-level", "credit-entry", "-target", h, "-entry", h},
		// A target the node does not hold is not ground (S8-08).
		{"work", "-pool", "1", "-level", "credit-entry", "-target", h, "-tries", "10"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
