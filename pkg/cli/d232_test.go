package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// D232: poon sim sandbox keeps its nodes running until interrupted and
// prints how to join; a node of one's own set up with the printed command
// catches up with the sandbox and receives the -pay-to payments; an
// interrupt stops the sandbox cleanly.
func TestSandboxJoinAndPayTo(t *testing.T) {
	if testing.Short() {
		t.Skip("real time")
	}
	sb := filepath.Join(t.TempDir(), "sandbox")
	me := testutil.NewKeys(testutil.ExampleSeries()).Addr("me") // the same hash as the example series' copy
	ctx, cancel := context.WithCancel(context.Background())
	var out, errOut syncBuf
	done := make(chan error, 1)
	stopped := false
	defer func() {
		cancel()
		if !stopped {
			<-done
		}
	}()
	go func() {
		done <- Run(ctx, []string{"sim", "sandbox", "-nodes", "3", "-series", "example", "-min-entry-strength", "0", "-min-layer-strength", "0",
			"-pay-every", "100ms", "-pay-to", me.String(), "-pay-to-every", "2", "-nice", "0", "-status-every", "0", "-dir", sb}, Stdio{Out: &out, Err: &errOut})
	}()
	var info SandboxInfo
	deadline := time.Now().Add(60 * time.Second)
	for !strings.Contains(out.String(), `"run"`) {
		select {
		case err := <-done:
			stopped = true
			t.Fatalf("sandbox ended: %v\n%s\n%s", err, out.String(), errOut.String())
		case <-time.After(100 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			t.Fatalf("no join information: %s", errOut.String())
		}
	}
	if err := json.Unmarshal([]byte(out.String()), &info); err != nil {
		t.Fatalf("join information: %v\n%s", err, out.String())
	}
	if !info.Series.Test || len(info.Nodes) != 3 || len(info.Unclaimed) == 0 || !strings.HasPrefix(info.Join, "poon init -testnet -series "+info.SeriesFile) {
		t.Fatalf("join information: %+v", info)
	}
	// Three peers, so the joined node keeps one when a sandbox node is
	// down (ORANGE-056); the ports are below the ephemeral range.
	for _, n := range info.Nodes {
		if !strings.Contains(info.Join, " -peer "+n.P2P) {
			t.Errorf("join %q lacks node %d's address", info.Join, n.Node)
		}
		var port int
		fmt.Sscanf(n.P2P[strings.LastIndex(n.P2P, ":")+1:], "%d", &port)
		if port < clusterPortLow || port >= clusterPortHigh {
			t.Errorf("node %d's port %d outside %d-%d", n.Node, port, clusterPortLow, clusterPortHigh)
		}
	}
	// Set up and run a node of one's own as the printed command says, on
	// ports of its own.
	mine := t.TempDir()
	args := strings.Fields(strings.ReplaceAll(info.Join, "YOUR_FOLDER", mine))[1:]
	args = append(args, "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0")
	runOut(t, args...)
	dir := filepath.Join(mine, "policies", "testnet")
	stop := startNode(t, dir)
	defer stop()
	cl, err := rpc.Dial(dir)
	must(t, err)
	sid, err := hash.Parse(info.Series.ID)
	must(t, err)
	// The sandbox builds on the credit path alone by default (S9-27,
	// D505), so its reads are the credit path's: pool 0's credit-path
	// history and what the address holds by credit (D510).
	until := time.Now().Add(90 * time.Second)
	for {
		ps, perr := cl.PoolHistory(sid, 0, rpc.PoolHistoryQuery{Limit: 1})
		a, aerr := cl.CreditAddress(rpc.CreditAddressQuery{Series: &sid, Address: me})
		if perr == nil && aerr == nil && ps.Height > 0 && a.Balance > 0 {
			break
		}
		if time.Now().After(until) {
			t.Fatalf("own node never caught up or was paid: %+v %v / %+v %v", ps, perr, a, aerr)
		}
		time.Sleep(500 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		stopped = true
		if err != nil {
			t.Fatalf("sandbox stopped with %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the sandbox did not stop on an interrupt")
	}
}
