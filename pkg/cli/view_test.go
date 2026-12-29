package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func TestViewFollowAndWatch(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	stop := startNode(t, root+"/policies/default")
	defer stop()
	id := testutil.ExampleSeries().ID().String()

	// A watcher of credit 5's transactions, stopped by cancelling it.
	ctx, cancel := context.WithCancel(context.Background())
	var events syncBuf
	wdone := make(chan error, 1)
	go func() {
		wdone <- Run(ctx, append([]string{"watch", "-notices", "-serial", "5", "-kind", "tx,credit-entry"}, r...), Stdio{Out: &events, Err: &events})
	}()
	// seen lists the kinds and tids printed so far, pings left out.
	seen := func() (out []string) {
		for _, l := range strings.Split(strings.TrimSpace(events.String()), "\n") {
			var ev struct{ Kind, TID string }
			if json.Unmarshal([]byte(l), &ev) == nil && ev.Kind != "ping" {
				out = append(out, ev.Kind+" "+ev.TID)
			}
		}
		return out
	}
	waitFor := func(n int) []string {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) && len(seen()) < n {
			time.Sleep(20 * time.Millisecond)
		}
		got := seen()
		if len(got) != n {
			t.Fatalf("watch printed %d lines, want %d:\n%s", len(got), n, events.String())
		}
		return got
	}
	waitFor(1) // hello: connected

	alice := strings.Repeat("a1", 32)
	var claim struct{ TID string }
	cli(t, &claim, append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "5"}, r...)...)
	var pend []struct{ TID string }
	cli(t, &pend, append([]string{"pending", "-serial", "5"}, r...)...)
	if len(pend) != 1 || pend[0].TID != claim.TID {
		t.Fatalf("pending %+v", pend)
	}
	var pp struct{ Count int }
	cli(t, &pp, append([]string{"pending", "-pool", "0"}, r...)...)
	if pp.Count != 0 {
		t.Fatalf("pending in pool 0 %+v", pp)
	}
	// Built on the credit path, which every view reads (CO-12a).
	var built struct {
		Pool *struct{ Hash string } `json:"pool_entry"`
	}
	cli(t, &built, append([]string{"build", "-pool", "1"}, r...)...)
	cli(t, nil, append([]string{"work", "-pool", "1", "-tries", "4000"}, r...)...)

	var lp struct {
		Entries []struct{ Hash string } `json:"entries"`
	}
	cli(t, &lp, append([]string{"history", "-pool", "1"}, r...)...)
	if len(lp.Entries) != 1 || built.Pool == nil || lp.Entries[0].Hash != built.Pool.Hash {
		t.Fatalf("history %+v, built %+v", lp, built.Pool)
	}
	var ts struct {
		Selected bool
		Tx       struct{ Outputs []struct{ Address string } }
	}
	cli(t, &ts, append(append([]string{"tx"}, r...), claim.TID)...)
	if !ts.Selected {
		t.Fatalf("tx %+v", ts)
	}
	addr := ts.Tx.Outputs[0].Address
	var a struct{ Balance uint64 }
	cli(t, &a, append(append([]string{"address"}, r...), addr)...)
	if a.Balance != 100 {
		t.Fatalf("address %+v", a)
	}
	var un []struct{ Amount uint64 }
	cli(t, &un, append([]string{"unspent", "-serial", "5"}, r...)...)
	if len(un) != 1 {
		t.Fatalf("unspent %+v", un)
	}

	// The watcher saw the claim arrive and go into credit 5's credit entry
	// (the credit path's event since CO-12a; the pool-wide "selected" goes
	// with the pool-wide intake, CO-12c).
	got := waitFor(3)
	if got[1] != "tx "+claim.TID || got[2] != "credit-entry " {
		t.Fatalf("watch printed %v", got)
	}

	// Unfollow pool 0 on the running node; the watcher reconnects.
	var fr struct {
		Pools []struct{ Pool uint64 }
	}
	cli(t, &fr, append([]string{"unfollow", "-series", id, "-pool", "0"}, r...)...)
	if len(fr.Pools) != 1 || fr.Pools[0].Pool != 1 {
		t.Fatalf("after unfollow %+v", fr)
	}
	cli(t, &fr, append([]string{"follow"}, r...)...)
	if len(fr.Pools) != 1 {
		t.Fatalf("follow shows %+v", fr)
	}
	var b bytes.Buffer
	if err := run(append([]string{"claim", "-seed-file", seedFile(t, alice), "-serial", "1"}, r...), &b); err == nil {
		t.Fatal("claim in an unfollowed pool accepted")
	}
	// The stream ended for the reload and came back: end, hello. Events
	// while the node reloaded are not replayed; nothing of credit 5 happened.
	got = waitFor(5)
	if got[3] != "end " || got[4] != "hello " {
		t.Fatalf("around the reload: %v", got)
	}
	var pay struct{ TID string }
	cli(t, &pay, append([]string{"pay", "-seed-file", seedFile(t, alice), "-serial", "5", "-to", addr, "-amount", "10"}, r...)...)
	if got = waitFor(6); got[5] != "tx "+pay.TID {
		t.Fatalf("after the reload: %v", got)
	}
	cancel()
	if err := <-wdone; err != nil {
		t.Fatalf("watch: %v", err)
	}
	cli(t, nil, append([]string{"reload"}, r...)...)
	for _, bad := range [][]string{{"history"}, {"tx"}, {"unfollow"}, {"pending", "-kind", "x"}, {"pending", "-kind", "tx"}, {"follow", "-series", "zz"}} {
		if err := run(append(bad, r...), &b); err == nil {
			t.Fatalf("%v accepted", bad)
		}
	}
}

// The views do not offer -kind, which selects events and so only watch
// reads; their help used to list it while they refused it (GREEN-041).
func TestKindOnlyOnWatch(t *testing.T) {
	for _, name := range []string{"pools", "pending", "unspent", "history", "tx", "address"} {
		var help strings.Builder
		_ = Run(context.Background(), []string{name, "-h"}, Stdio{Out: &help, Err: &help})
		if strings.Contains(help.String(), "-kind") {
			t.Errorf("poon %s -h lists -kind:\n%s", name, help.String())
		}
	}
	var help strings.Builder
	_ = Run(context.Background(), []string{"watch", "-h"}, Stdio{Out: &help, Err: &help})
	if !strings.Contains(help.String(), "-kind") {
		t.Errorf("poon watch -h lacks -kind:\n%s", help.String())
	}
	// The same slip in grind: run listed -lease and refused it.
	for cmd, want := range map[string]bool{"start": true, "run": false} {
		help.Reset()
		_ = Run(context.Background(), []string{"grind", cmd, "-h"}, Stdio{Out: &help, Err: &help})
		if strings.Contains(help.String(), "-lease") != want {
			t.Errorf("poon grind %s -h lists -lease: %v, want %v", cmd, !want, want)
		}
		// A job with no -series grinds every followed series (GREEN-042).
		if !strings.Contains(help.String(), "every followed series") || strings.Contains(help.String(), "default: the only followed series") {
			t.Errorf("poon grind %s -h misdescribes -series:\n%s", cmd, help.String())
		}
	}
}
