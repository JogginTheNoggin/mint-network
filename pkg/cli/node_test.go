package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/daemon"
)

// startNode runs the node of root's current policy until the returned stop
// function is called.
func startNode(t *testing.T, dir string) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	done := make(chan error, 1)
	var log bytes.Buffer
	go func() { done <- runNode(ctx, dir, &log, func(string) { close(ready) }, daemon.Options{}) }()
	select {
	case <-ready:
	case err := <-done:
		t.Fatalf("node did not start: %v\n%s", err, log.String())
	case <-time.After(10 * time.Second):
		t.Fatal("node did not start")
	}
	return func() {
		cancel()
		if err := <-done; err != nil {
			t.Fatalf("node: %v\n%s", err, log.String())
		}
	}
}

func cli(t *testing.T, v any, args ...string) {
	t.Helper()
	var out bytes.Buffer
	if err := run(args, &out); err != nil {
		t.Fatalf("poon %s: %v\n%s", strings.Join(args, " "), err, out.String())
	}
	if v != nil {
		if err := json.Unmarshal(out.Bytes(), v); err != nil {
			t.Fatalf("poon %s: %v\n%s", strings.Join(args, " "), err, out.String())
		}
	}
}

func TestNodeEndToEnd(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	dir := root + "/policies/default"
	stop := startNode(t, dir)

	alice := strings.Repeat("a1", 32)
	bob := strings.Repeat("b2", 32)
	var bobKey struct {
		Address string `json:"address_sha256"`
	}
	cli(t, &bobKey, "keygen", "-seed", bob)

	var claim struct{ TID string }
	cli(t, &claim, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "5"}, r...)...)
	// Built and worked on the credit path, the only one (CO-04, D613).
	var built struct {
		rpc.PendingBuildReply
		Layer *rpc.LeveledReply `json:"layer"`
	}
	cli(t, &built, append([]string{"build", "-pool", "1"}, r...)...)
	// Its own hash weighs (G3.6), so it is selected with no layer.
	if built.Pool == nil || !built.Pool.Selected || len(built.Credits) != 1 {
		t.Fatalf("a new pool entry on the selected tip was not selected: %+v", built)
	}
	var worked rpc.LeveledReply
	cli(t, &worked, append([]string{"work", "-pool", "1", "-tries", "4000"}, r...)...)
	if worked.Strength < 6 || worked.Target != built.Pool.Hash {
		t.Fatalf("work %+v", worked)
	}
	// More work on the selected pool entry, the default target.
	cli(t, &worked, append([]string{"work", "-pool", "1", "-start", "4000", "-tries", "100"}, r...)...)
	var pay struct{ TID string }
	cli(t, &pay, append([]string{"pay", "-seed-file", seedFile(t, alice), "-serial", "5", "-to", bobKey.Address, "-amount", "30"}, r...)...)
	built.Layer = nil
	cli(t, &built, append([]string{"build", "-pool", "1", "-work", "4000"}, r...)...)
	if built.Pool == nil || built.Layer == nil || (!built.Pool.Selected && !built.Layer.Switched) {
		t.Fatalf("build -work did not select the new pool entry: %+v", built)
	}
	var payment struct {
		Selected bool
		From     *string
	}
	cli(t, &payment, append([]string{"settlement", "-serial", "5", "-tid", pay.TID}, r...)...)
	if !payment.Selected || payment.From == nil || *payment.From == "0" {
		t.Fatalf("payment %+v", payment)
	}
	stop()

	// Restart: everything comes back from the store.
	stop = startNode(t, dir)
	defer stop()
	var hs []struct {
		Address string
		Amount  uint64
	}
	cli(t, &hs, append([]string{"unspent", "-serial", "5"}, r...)...)
	got := map[string]uint64{}
	for _, h := range hs {
		got[h.Address] = h.Amount
	}
	if len(hs) != 2 || got[bobKey.Address] != 30 {
		t.Fatalf("holdings after restart %+v", hs)
	}
	var st struct {
		Series []struct {
			Pending int
		}
	}
	cli(t, &st, append([]string{"status"}, r...)...)
	// status names each followed series and its pending count; the pool
	// rows and replay block went with the pool logs (CO-12d, D621).
	if len(st.Series) != 1 {
		t.Fatalf("status %+v", st)
	}
	var pools struct {
		Rows []struct {
			Pool   uint64
			Height uint64
		}
	}
	cli(t, &pools, append([]string{"pools"}, r...)...)
	if len(pools.Rows) < 2 || pools.Rows[1].Pool != 1 || pools.Rows[1].Height != 2 {
		t.Fatalf("pools after restart %+v", pools)
	}
	// Paying more than the key holds fails before anything is sent.
	var out bytes.Buffer
	if err := run(append([]string{"pay", "-seed-file", seedFile(t, alice), "-serial", "5", "-to", bobKey.Address, "-amount", "71"}, r...), &out); err == nil {
		t.Fatal("overspend accepted")
	}
}

func TestPolicyCommands(t *testing.T) {
	root := t.TempDir()
	cli(t, nil, "init", "-root", root, "-policy", "home", "-listen", "off")
	cli(t, nil, "init", "-root", root, "-policy", "shop", "-listen", "off")
	var out bytes.Buffer
	if err := run([]string{"init", "-root", root, "-policy", "shop"}, &out); err == nil {
		t.Fatal("init over an existing policy without -force")
	}
	list := func() string {
		var b bytes.Buffer
		if err := run([]string{"policy", "list", "-root", root}, &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if l := list(); !strings.Contains(l, "* shop") || !strings.Contains(l, "  home") {
		t.Fatalf("list:\n%s", l)
	}
	for _, args := range [][]string{
		{"policy", "use", "-root", root, "home"},
		{"policy", "archive", "-root", root, "shop"},
		{"policy", "unarchive", "-root", root, "-fresh", "shop"},
		{"policy", "delete", "-root", root, "shop"},
	} {
		cli(t, nil, args...)
	}
	if l := list(); !strings.Contains(l, "* home") || strings.Contains(l, "shop") {
		t.Fatalf("list:\n%s", l)
	}
	for _, args := range [][]string{
		{"policy"},
		{"policy", "use", "-root", root},
		{"policy", "frobnicate", "-root", root, "x"},
		{"policy", "delete", "-root", root, "nope"},
		{"status", "-root", root},
		{"claim", "-root", root, "-seed-file", seedFile(t, "00")},
	} {
		if err := run(args, &out); err == nil {
			t.Errorf("poon %v succeeded", args)
		}
	}
}

// Two nodes run by the command: the second lists the first as a peer and
// receives what the first builds.
func TestTwoNodes(t *testing.T) {
	root := t.TempDir()
	one := []string{"-root", root, "-policy", "one"}
	two := []string{"-root", root, "-policy", "two"}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, one...)...)
	defer startNode(t, root+"/policies/one")()
	var peers struct {
		NodeID string `json:"node_id"`
		Listen string
		Peers  []struct{ ID string }
	}
	cli(t, &peers, append([]string{"peers"}, one...)...)
	if peers.Listen == "" || len(peers.Peers) != 0 {
		t.Fatalf("peers of one: %+v", peers)
	}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "off", "-peer", peers.Listen}, two...)...)
	stopTwo := startNode(t, root+"/policies/two")
	defer func() {
		stopTwo()
		// The peer book is saved with the node.
		b, err := os.ReadFile(root + "/policies/two/peers.json")
		if err != nil || !strings.Contains(string(b), peers.Listen) {
			t.Errorf("peer book: %v\n%s", err, b)
		}
	}()
	firstID := peers.NodeID
	waitFor(t, func() bool {
		cli(t, &peers, append([]string{"peers"}, two...)...)
		return len(peers.Peers) == 1 && peers.Peers[0].ID == firstID
	})

	alice := strings.Repeat("a1", 32)
	cli(t, nil, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "5"}, one...)...)
	cli(t, nil, append([]string{"build", "-pool", "1"}, one...)...)
	// The two nodes' credit sync is the p2p tests' (S8-02); the pool-wide
	// status this checked went with CO-02 (D599).

	// The owner's view of the tracker and the disk wait, and acting on
	// a peer: two times one out, which closes the connection.
	var tracked struct{ Tracked map[string]any }
	cli(t, &tracked, append([]string{"tracking"}, two...)...)
	if _, ok := tracked.Tracked[peers.Listen]; !ok {
		t.Fatalf("one is not tracked: %+v", tracked)
	}
	var chases struct{ Groups []any }
	cli(t, &chases, append([]string{"chases"}, two...)...)
	var acted struct {
		Closed int
		Status struct {
			TimedOut bool `json:"timed_out"`
		} `json:"status"`
	}
	cli(t, &acted, append(append([]string{"peer", "timeout"}, two...), "-seconds", "60", peers.Listen)...)
	if acted.Closed != 1 || !acted.Status.TimedOut {
		t.Fatalf("timeout: %+v", acted)
	}
	waitFor(t, func() bool {
		cli(t, &peers, append([]string{"peers"}, two...)...)
		return len(peers.Peers) == 0
	})
	acted.Status.TimedOut = false // omitted when false
	cli(t, &acted, append(append([]string{"peer", "unblock"}, two...), peers.Listen)...)
	if acted.Status.TimedOut {
		t.Fatalf("unblock: %+v", acted)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// seedFile writes a seed in hex to a file only the owner reads, the way
// claim and pay take it.
func seedFile(t *testing.T, seedHex string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "seed")
	if err := os.WriteFile(p, []byte(seedHex+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// RED-005: claim and pay never take the seed from the command line; they
// read it from POON_SEED, a file or standard input.
func TestSeedNotOnCommandLine(t *testing.T) {
	seed := strings.Repeat("ab", 32)
	var out bytes.Buffer
	for _, cmd := range []string{"claim", "pay"} {
		err := run([]string{cmd, "-seed", seed, "-serial", "5"}, &out)
		if err == nil || !strings.Contains(err.Error(), "POON_SEED") {
			t.Errorf("%s -seed: %v", cmd, err)
		}
		t.Setenv("POON_SEED", "")
		if err := run([]string{cmd, "-root", t.TempDir(), "-serial", "5"}, &out); err == nil || !strings.Contains(err.Error(), "seed") {
			t.Errorf("%s with an empty POON_SEED: %v", cmd, err)
		}
	}
	// Every source gives the same key: the signer is read before the node
	// is dialled, so a missing node shows the seed was taken.
	f := &seedFlags{file: new(string), flag: new(string)}
	t.Setenv("POON_SEED", seed)
	if s, err := f.read(&out, true); err != nil || s != seed {
		t.Fatalf("POON_SEED: %q %v", s, err)
	}
	*f.file = seedFile(t, seed)
	if s, err := f.read(&out, true); err != nil || s != seed {
		t.Fatalf("-seed-file: %q %v", s, err)
	}
	*f.file = "-"
	in := &stdio{Writer: &out, in: bufio.NewReader(strings.NewReader(seed + "\n"))}
	if s, err := f.read(in, true); err != nil || s != seed {
		t.Fatalf("standard input: %q %v", s, err)
	}
	// keygen still takes -seed for test vectors, and -seed-file.
	var a, b map[string]string
	cli(t, &a, "keygen", "-seed", seed)
	cli(t, &b, "keygen", "-seed-file", seedFile(t, seed))
	if a["address"] != b["address"] || a["address"] == "" {
		t.Fatalf("keygen: %v vs %v", a, b)
	}
}
