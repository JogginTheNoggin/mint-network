package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// D219: poon init -testnet writes a node policy named testnet that follows
// only the testnet series, on its own ports, and leaves a real node's
// policy alone.
func TestInitTestnet(t *testing.T) {
	root := t.TempDir()
	cli(t, nil, "init", "-root", root)
	out := runOut(t, "init", "-testnet", "-root", root)
	if !strings.Contains(out, "the built-in testnet series (the default series' rules as a test series): its coins are worth nothing") {
		t.Fatalf("init -testnet: %q", out)
	}
	p, err := nodepolicy.Load(filepath.Join(root, "policies", "testnet", nodepolicy.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Series) != 1 || p.RPC.Listen != nodepolicy.TestnetListen || p.P2P.Listen != nodepolicy.TestnetP2PListen {
		t.Fatalf("testnet policy: %d series, rpc %s, p2p %s", len(p.Series), p.RPC.Listen, p.P2P.Listen)
	}
	s, _ := series.New(p.Series[0].Params)
	if !series.IsTestnet(s.ID()) {
		t.Fatalf("follows %s", s.ID())
	}
	real, err := nodepolicy.Load(filepath.Join(root, "policies", "default", nodepolicy.FileName))
	if err != nil || len(real.Series) != 1 || real.P2P.Listen != nodepolicy.DefaultP2PListen {
		t.Fatalf("the real node's policy changed: %v %+v", err, real.P2P)
	}
	rs, _ := series.New(real.Series[0].Params)
	if !series.IsReserve(rs.ID()) {
		t.Fatal("the real node no longer follows the default series")
	}
	for _, bad := range [][]string{{"-default-series"}, {"-no-series"}} {
		if _, err := runErr(append([]string{"init", "-testnet", "-force", "-root", root}, bad...)...); err == nil {
			t.Fatalf("-testnet %v accepted", bad)
		}
	}
	// The key options of the testnet series are the default series' (D221).
	var list struct {
		Options []keyOption `json:"key_options"`
	}
	cli(t, &list, "keygen", "-alg", "list", "-root", root, "-policy", "testnet")
	if len(list.Options) != len(series.Reserve().KeyAlgs) {
		t.Fatalf("testnet key options %d", len(list.Options))
	}
	var info struct{ Builtin string }
	f := filepath.Join(t.TempDir(), "s.json")
	b, _ := json.Marshal(series.Testnet())
	os.WriteFile(f, b, 0o600)
	cli(t, &info, "series", "info", f)
	if info.Builtin != "testnet" {
		t.Fatalf("series info builtin %q", info.Builtin)
	}
}

// A real node does not keep a test node as a peer: they follow no series
// in common. A second test node connects to the same test node, so the
// test node was reachable.
func TestTestnetAndRealNodesStayApart(t *testing.T) {
	tn, tn2, rn := t.TempDir(), t.TempDir(), t.TempDir()
	tAddr := freeAddr(t)
	cli(t, nil, "init", "-testnet", "-listen", "127.0.0.1:0", "-p2p", tAddr, "-root", tn)
	cli(t, nil, "init", "-testnet", "-listen", "127.0.0.1:0", "-p2p", freeAddr(t), "-peer", tAddr, "-root", tn2)
	cli(t, nil, "init", "-listen", "127.0.0.1:0", "-p2p", freeAddr(t), "-peer", tAddr, "-root", rn)
	for _, d := range []string{filepath.Join(tn, "policies", "testnet"), filepath.Join(tn2, "policies", "testnet"), filepath.Join(rn, "policies", "default")} {
		editPolicy(t, d, func(p *nodepolicy.Policy) { p.P2P.AllowLocalPeers = true })
		defer startNode(t, d)()
	}
	type peers struct {
		Peers []struct {
			Addr     string            `json:"addr"`
			Coverage []json.RawMessage `json:"coverage"`
		}
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		var ps peers
		cli(t, &ps, "peers", "-root", tn2)
		if len(ps.Peers) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the second test node never connected to the first")
		}
		time.Sleep(200 * time.Millisecond)
	}
	// A connection may show while it is being asked what it follows, but
	// it never covers any of the real node's series, so it is never a
	// contact for them, and an outbound one with nothing in common is
	// closed.
	for i := 0; i < 10; i++ {
		var ps peers
		cli(t, &ps, "peers", "-root", rn)
		for _, p := range ps.Peers {
			if len(p.Coverage) != 0 {
				t.Fatalf("the real node uses a test node as a contact: %s", runOut(t, "peers", "-root", rn))
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
}
