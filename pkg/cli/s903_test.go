package cli

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S9-03 (D478, D479): the credit-path reads the GUI shows, each printing
// the RPC's reply as is: the pool history (poon history), the
// layers counted at a level (poon layers -level), a payment's settlement
// (poon settlement), a credit's chain (poon credit chain), and the batch
// holding a credit (poon credit batch). Bad flag sets are refused before
// the node is asked.
func TestS903CreditPathReads(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()

	var claim rpc.TxReply
	cli(t, &claim, append([]string{"claim", "-seed-file", seedFile(t, strings.Repeat("a1", 32)), "-serial", "5"}, r...)...)
	var ce, pe rpc.BuiltReply
	cli(t, &ce, append([]string{"build", "credit", "-serial", "5"}, r...)...)
	cli(t, &pe, append([]string{"build", "pool", "-serial", "5"}, r...)...)
	var lr rpc.LeveledReply
	cli(t, &lr, append([]string{"work", "-pool", "1", "-level", "credit-entry", "-target", ce.Hash.String(), "-tries", "4000"}, r...)...)

	var ph rpc.PoolHistoryReply
	cli(t, &ph, append([]string{"history", "-pool", "1", "-heads", "4", "-heads-from", "1"}, r...)...)
	if ph.Pool != 1 || ph.Tip != pe.Hash || len(ph.Entries) != 1 || ph.Entries[0].Hash != pe.Hash || ph.Entries[0].HeadRoot.IsZero() || len(ph.Heads) == 0 {
		t.Fatalf("history -credit-path: %+v", ph)
	}
	var after rpc.PoolHistoryReply
	cli(t, &after, append([]string{"history", "-pool", "1", "-after", pe.Hash.String(), "-limit", "1"}, r...)...)
	if len(after.Entries) != 0 || !after.OnPath {
		t.Fatalf("history -credit-path -after the tip: %+v", after)
	}

	var ll rpc.LevelLayersReply
	cli(t, &ll, append([]string{"layers", "-level", "credit-entry", "-target", ce.Hash.String(), "-pool", "1"}, r...)...)
	if !ll.Held || ll.Level != "credit-entry" || ll.Target != ce.Hash || ll.Count != 1 || len(ll.Nonces) != 1 {
		t.Fatalf("layers -level: %+v", ll)
	}

	var st rpc.SettlementReply
	cli(t, &st, append([]string{"settlement", "-serial", "5", "-tid", claim.TID.String(), "-at", "pool-entry", "-threshold", "0"}, r...)...)
	if st.TID != claim.TID || !st.Selected || st.PoolEntry == nil || *st.PoolEntry != pe.Hash || st.CreditEntry == nil || *st.CreditEntry != ce.Hash || st.Settled == nil || !*st.Settled {
		t.Fatalf("settlement: %+v", st)
	}

	var ch rpc.CreditChainReply
	cli(t, &ch, append([]string{"credit", "chain", "-serial", "5"}, r...)...)
	if ch.Head != ce.Hash || ch.Length != 1 || len(ch.Entries) != 1 || ch.More {
		t.Fatalf("credit chain: %+v", ch)
	}

	var cb creditBatchOut
	cli(t, &cb, append([]string{"credit", "batch", "-serial", "5"}, r...)...)
	if !cb.Held || cb.Pool != 1 || cb.Batch == nil || *cb.Batch != 0 || cb.Kind != "open" || cb.ClaimAddress != nil || cb.BatchID == nil || cb.StartCredit > 5 || cb.EndCredit < 5 {
		t.Fatalf("credit batch: %+v", cb)
	}

	h := strings.Repeat("ab", 32)
	for _, bad := range [][]string{
		{"history"},
		{"history", "-pool", "1", "-below", "3"},
		{"history", "-pool", "1", "-serial", "5"},
		{"history", "-pool", "1", "-heads-from", "2"},
		{"history", "-pool", "1", "-limit", "100000"},
		// -credit-path went with S2 (D613): an unknown flag.
		{"history", "-credit-path", "-pool", "1"},
		{"layers", "-level", "credit-entry", "-target", h},
		{"layers", "-level", "batch", "-target", h, "-pool", "1"},
		{"layers", "-level", "weight", "-target", h, "-pool", "1"},
		{"layers", "-level", "credit-entry", "-target", h, "-pool", "1", "-entry", h},
		{"layers", "-entry", h, "-target", h},
		{"settlement", "-serial", "5"},
		{"settlement", "-tid", h},
		{"settlement", "-serial", "5", "-tid", h, "-at", "pool-entry"},
		{"settlement", "-serial", "5", "-tid", h, "-at", "ledger", "-threshold", "1"},
		{"credit"},
		{"credit", "head", "-serial", "5"},
		{"credit", "chain"},
		{"credit", "chain", "-serial", "5", "-limit", "100000"},
		{"credit", "batch"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

// S9-03 (D480): poon policy build prints every building choice spelled
// out, on a node.json with no build section too, and changes them:
// through the running node, which saves and reloads, and in node.json
// when no node runs. A change is refused in view-only mode, and a value
// out of range is refused with nothing saved.
func TestS903PolicyBuild(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	dir := filepath.Join(root, "policies", "default")

	var fresh rpc.BuildPolicyReply
	cli(t, &fresh, append([]string{"policy", "build"}, r...)...)
	b := fresh.Build
	if b.Off || b.NoCreditEntries || b.NoPoolEntries || b.Rivals != "transactions" || len(b.RivalRules) != 3 || b.For == nil || len(b.For) != 0 ||
		b.MaxFor != nodepolicy.MaxBuildScopes || b.MaxList != nodepolicy.MaxBuildList || fresh.Saved {
		t.Fatalf("a fresh node's build: %+v", fresh)
	}
	if out := runOut(t, append([]string{"policy", "build"}, r...)...); !strings.Contains(out, `"for": []`) || !strings.Contains(out, `"no_pool_entries": false`) {
		t.Fatalf("not every choice is printed:\n%s", out)
	}

	p, err := nodepolicy.Load(filepath.Join(dir, nodepolicy.FileName))
	must(t, err)
	acc, _ := p.Accepted()
	id := acc[0].Series.ID().String()

	stop := startNode(t, dir)
	var set rpc.BuildPolicyReply
	cli(t, &set, append([]string{"policy", "build", "-rivals", "weight", "-pool-entries", "off", "-for", id + "/pools=1,2/credits=5"}, r...)...)
	if !set.Saved || !set.Reloading || set.Build.Rivals != "weight" || !set.Build.NoPoolEntries || set.Build.NoCreditEntries ||
		len(set.Build.For) != 1 || len(set.Build.For[0].Pools) != 2 || len(set.Build.For[0].Credits) != 1 {
		t.Fatalf("set through the node: %+v", set)
	}
	waitBack(&stdio{Writer: &strings.Builder{}}, dir)
	// The same change again saves nothing.
	var again rpc.BuildPolicyReply
	cli(t, &again, append([]string{"policy", "build", "-rivals", "weight"}, r...)...)
	if again.Saved || again.Reloading {
		t.Fatalf("an unchanged build saved: %+v", again)
	}
	// Out of range: refused, node.json unchanged.
	many := []string{"policy", "build"}
	for range nodepolicy.MaxBuildScopes + 1 {
		many = append(many, "-for", strings.Repeat("ab", 32))
	}
	if _, err := runErr(append(many, r...)...); err == nil {
		t.Fatal("a for list past its bound was taken")
	}
	var vo strings.Builder
	if err := Run(context.Background(), append([]string{"-view-only", "policy", "build", "-off", "on"}, r...), Stdio{Out: &vo, Err: &vo}); !errors.Is(err, ErrViewOnly) {
		t.Fatalf("view-only change: %v", err)
	}
	stop()

	// With no node running, node.json is changed under its lock.
	var off rpc.BuildPolicyReply
	cli(t, &off, append([]string{"policy", "build", "-off", "on", "-pool-entries", "on", "-rivals", "transactions", "-for", "all"}, r...)...)
	if !off.Saved || off.Reloading || !off.Build.Off || off.Build.NoPoolEntries || off.Build.Rivals != "transactions" || len(off.Build.For) != 0 {
		t.Fatalf("set in node.json: %+v", off)
	}
	p, err = nodepolicy.Load(filepath.Join(dir, nodepolicy.FileName))
	must(t, err)
	if !p.Build.Off || p.Build.Rivals != "" || p.Build.For != nil || p.Build.NoPoolEntries {
		t.Fatalf("node.json build: %+v", p.Build)
	}
	// settings export carries the section once it is set.
	if out := runOut(t, append([]string{"settings", "export"}, r...)...); !strings.Contains(out, `"build"`) {
		t.Fatalf("settings export has no build section:\n%s", out)
	}

	for _, bad := range [][]string{
		{"policy", "build", "-off", "maybe"},
		{"policy", "build", "-rivals", "loudest"},
		{"policy", "build", "-rivals", ""},
		{"policy", "build", "-for", "nothex"},
		{"policy", "build", "-for", id + "/pools=x"},
		{"policy", "build", "-for", id + "/heads=1"},
		{"policy", "build", "-for", id + "/pools=1/pools=2"},
		{"policy", "build", "-for", id, "-for", id},
		{"policy", "build", "extra"},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
