package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S9-28 (D522): poon claim -parent builds a rival claim on the credit
// path: a credit entry holding the claim on the credit's root, and a pool
// entry naming it on the parent (before-claim: the parent of the selected
// pool entry that names the credit's claim; root: the pool root; or a pool
// entry hash). No pool-wide entry is made. It is kept while lighter, and
// layers on its pool entry make it selected: the credit is then the
// rival's on the credit path. -pool-wide is the older style.
func TestS928ClaimParentBuildsARivalClaimOnTheCreditPath(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "off"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()
	alice, bob := strings.Repeat("a1", 32), strings.Repeat("b2", 32)
	var bobKey struct {
		Address string `json:"address_sha256"`
	}
	cli(t, &bobKey, "keygen", "-seed", bob)

	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "5"}, r...)...)
	var built rpc.PendingBuildReply
	cli(t, &built, append([]string{"build", "-serial", "5", "-work", "4000"}, r...)...)
	if built.Pool == nil || !built.Pool.Selected {
		t.Fatalf("alice's claim: %+v", built)
	}
	// More layers on alice's pool entry, so the one-entry rival is the
	// lighter whatever its hash.
	for i := range 3 {
		cli(t, nil, append([]string{"work", "-pool", "1", "-start", itoa((i + 100) * 20000), "-tries", "20000"}, r...)...)
	}
	type reply struct {
		rpc.PendingBuildReply
		Layer *rpc.LeveledReply `json:"layer"`
		Next  string            `json:"next"`
	}
	var rival reply
	cli(t, &rival, append([]string{"claim", "-seed-file", seedFile(t, bob), "-serial", "5", "-parent", "before-claim"}, r...)...)
	if len(rival.Credits) != 1 || *rival.Credits[0].Serial != 5 || rival.Credits[0].Txs != 1 ||
		rival.Pool == nil || rival.Pool.Credits != 1 || rival.Pool.Selected ||
		!strings.Contains(rival.Next, "-level pool-entry -target "+rival.Pool.Hash.String()) {
		t.Fatalf("rival claim: %+v", rival)
	}
	if rival.Credits[0].Hash == built.Credits[0].Hash {
		t.Fatal("the rival claim is alice's")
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
			t.Fatalf("a rival claim on the credit path made a pool-wide entry: %+v", pools)
		}
	}
	switched := false
	for i := 0; i < 50 && !switched; i++ {
		var l rpc.LeveledReply
		cli(t, &l, append([]string{"work", "-pool", "1", "-level", "pool-entry", "-target", rival.Pool.Hash.String(), "-start", itoa(i * 20000), "-tries", "20000"}, r...)...)
		switched = l.Switched
	}
	if !switched {
		t.Fatal("the rival claim was not selected")
	}
	var hs []struct{ Address string }
	cli(t, &hs, append([]string{"unspent", "-serial", "5"}, r...)...)
	if len(hs) != 1 || hs[0].Address != bobKey.Address {
		t.Fatalf("credit 5 is held by %+v on the credit path, want bob %s", hs, bobKey.Address)
	}

	// -parent root, with -work: a layer on the pool entry built.
	carol := strings.Repeat("c3", 32)
	cli(t, &rival, append([]string{"claim", "-seed-file", seedFile(t, carol), "-serial", "5", "-parent", "root", "-work", "4000"}, r...)...)
	if rival.Pool == nil || rival.Layer == nil || rival.Layer.Level != "pool-entry" || rival.Layer.Target != rival.Pool.Hash {
		t.Fatalf("claim -parent root -work: %+v", rival)
	}

	var out bytes.Buffer
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"claim", "-seed-file", seedFile(t, carol), "-serial", "5", "-pool-wide"}, "flag provided but not defined"},
		{[]string{"claim", "-seed-file", seedFile(t, carol), "-serial", "5", "-parent", strings.Repeat("ab", 32)}, "not a held pool entry"},
		{[]string{"claim", "-seed-file", seedFile(t, carol), "-serial", "6", "-parent", "before-claim"}, "holds no claim"},
	} {
		if err := run(append(c.args, r...), &out); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v, want %q", c.args, err, c.want)
		}
	}
}
