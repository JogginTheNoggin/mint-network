package cli

import (
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S9-27 (D503 to D505): poon build and poon work default to the credit
// path. build makes a credit entry for each credit with pending
// transactions and the pool entry naming them (-work grinds on that pool
// entry), and makes no pool-wide entry; work with no -level and no
// -target grinds a pool-entry layer on the pool's selected tip, and -level
// credit-entry -serial N on that credit's head. -parent and -entry, which
// name pool-wide entries, need -pool-wide, which still builds and grinds
// pool-wide as before; grind start tip and pending take -pool-wide too.
func TestS927BuildAndWorkDefaultToTheCreditPath(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()

	alice := strings.Repeat("a1", 32)
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "5"}, r...)...)
	var b struct {
		rpc.PendingBuildReply
		Layer *rpc.LeveledReply `json:"layer"`
	}
	cli(t, &b, append([]string{"build", "-serial", "5", "-work", "4000"}, r...)...)
	if len(b.Credits) != 1 || *b.Credits[0].Serial != 5 || b.Pool == nil || b.Pool.Credits != 1 || b.Layer == nil || b.Layer.Level != "pool-entry" || b.Layer.Target != b.Pool.Hash {
		t.Fatalf("build: %+v", b)
	}
	var st struct {
		Pools []struct {
			Pool   uint64 `json:"pool"`
			Height uint64 `json:"height"`
		} `json:"pools"`
	}
	cli(t, &st, append([]string{"status"}, r...)...)
	pools := st.Pools
	for _, p := range pools {
		if p.Height != 0 {
			t.Fatalf("the default build made a pool-wide entry: %+v", pools)
		}
	}
	// Nothing pending now: nothing to build.
	if _, err := runErr(append([]string{"build", "-pool", "1"}, r...)...); err == nil || !strings.Contains(err.Error(), "nothing") {
		t.Fatalf("second build: %v", err)
	}

	for _, c := range []struct {
		args   []string
		level  string
		target string
	}{
		{[]string{"work", "-pool", "1", "-tries", "4000"}, "pool-entry", b.Pool.Hash.String()},
		{[]string{"work", "-pool", "1", "-target", "tip", "-tries", "4000"}, "pool-entry", b.Pool.Hash.String()},
		{[]string{"work", "-pool", "1", "-target", b.Pool.Hash.String(), "-tries", "4000"}, "pool-entry", b.Pool.Hash.String()},
		{[]string{"work", "-serial", "5", "-level", "credit-entry", "-tries", "4000"}, "credit-entry", b.Credits[0].Hash.String()},
	} {
		var l rpc.LeveledReply
		cli(t, &l, append(c.args, r...)...)
		if l.Level != c.level || l.Target.String() != c.target {
			t.Fatalf("%v: %+v", c.args, l)
		}
	}

	h := strings.Repeat("ab", 32)
	for _, bad := range [][]string{
		{"build", "-pool", "1", "-parent", "root"},
		{"work", "-pool", "1", "-entry", h},
		{"work", "-pool", "1", "-pool-wide", "-level", "pool-entry"},
		{"work", "-pool", "1", "-level", "transaction"},
		{"work", "-pool", "1", "-level", "credit-entry"},
		{"grind", "start", h, "-pool-wide"},
		{"grind", "start", "tip", "-level", "credit-entry"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil {
			t.Errorf("%v passed", bad)
		}
	}

	// The older style went in CO-04 (D613): build and work have no
	// -pool-wide or -entry, and say so as unknown flags.
	for _, bad := range [][]string{
		{"build", "-pool-wide", "-serial", "5"},
		{"build", "-parent", "root", "-serial", "5"},
		{"work", "-pool-wide", "-serial", "5"},
		{"work", "-entry", strings.Repeat("ab", 32), "-serial", "5"},
		{"claim", "-serial", "6", "-parent", "root", "-pool-wide"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil || !strings.Contains(err.Error(), "flag provided but not defined") {
			t.Errorf("%v: %v", bad, err)
		}
	}
	// The grind job's pool_wide and grind start's -pool-wide were removed
	// in CO-03 (D602): the flag is unknown.
	var j grind.Job
	if _, err := runErr(append([]string{"grind", "start", "tip", "-pool-wide", "-for", "1s"}, r...)...); err == nil {
		t.Error("grind start -pool-wide passed")
	}
	cli(t, &j, append([]string{"grind", "start", "tip", "-level", "pool-entry", "-for", "1s"}, r...)...)
	if j.Spec.Level != "pool-entry" || j.Spec.PoolID != nil || j.Spec.Target != grind.TargetTip {
		t.Fatalf("grind start tip -level pool-entry: %+v", j.Spec)
	}
}
