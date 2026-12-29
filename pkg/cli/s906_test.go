package cli

import (
	"context"
	"os"
	"testing"
	"time"
)

// S9-06 (G24.2, D439): a cluster of three real nodes on the credit path
// only. The builders build credit entries and pool entries and add
// pool-entry layers through the step 8 RPC (the commands poon build
// credit, poon build pool and poon work leveled use); payments spend the
// credit chains' holdings; every node ends on one pool history with every
// claimed credit's supply, payments are included, and the stop ends within
// its limit.
func TestS906ClusterOfThreeOnTheCreditPath(t *testing.T) {
	if testing.Short() {
		t.Skip("real time")
	}
	var r ClusterReport
	start := time.Now()
	cli(t, &r, "sim", "cluster", "-nodes", "3", "-for", "8s", "-kill-every", "0", "-junk", "0",
		"-series", "testnet-quick", "-min-entry-strength", "2", "-min-layer-strength", "6", "-settle", "60s", "-stop-limit", "20s")
	took := time.Since(start)
	if !r.Agree || !r.Conserve || r.Vacuous {
		t.Fatalf("cluster %+v", r)
	}
	if r.CreditEntries == 0 || r.PoolEntries == 0 || r.LeveledLayers == 0 || r.Sent == 0 || r.CreditSettled == 0 {
		t.Fatalf("nothing built or settled on the credit path: %+v", r)
	}
	for k, tips := range r.CreditTips {
		if len(tips) != 1 {
			t.Fatalf("pool %s: credit tips %v", k, tips)
		}
	}
	if len(r.NotStopped) != 0 || r.StopLimit != 20 {
		t.Fatalf("stop: %v within %v s", r.NotStopped, r.StopLimit)
	}
	// The run ends within its parts' limits: -for, -settle, the start
	// and link waits (30 s each) and one stop limit.
	if limit := (8 + 60 + 60 + 20) * time.Second; took > limit {
		t.Fatalf("the run took %s, past %s", took, limit)
	}
	t.Logf("%.1fs: %d credit entries, %d pool entries, %d leveled layers, %d sent, %d settled", r.Seconds, r.CreditEntries, r.PoolEntries, r.LeveledLayers, r.Sent, r.CreditSettled)
}

// S9-06, ORANGE-061 P5 (D440): a node that does not stop holds the stop
// no longer than the limit; it is reported as not stopped and never
// started again, and -stop-limit has a floor and a ceiling.
func TestS906StopEndsWithinItsLimit(t *testing.T) {
	logf, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	rep := newClusterReport(simSeries{}, 2, time.Second)
	r := &clusterRun{ctx: context.Background(), rep: rep, errSeen: map[string]int{}, stopLimit: time.Second}
	stuck := &clusterNode{id: 1, up: true, cancel: func() {}, done: make(chan error), log: logf} // never answers
	done := make(chan error, 1)
	done <- nil
	fine := &clusterNode{id: 0, up: true, cancel: func() {}, done: done, log: logf}
	r.nodes = []*clusterNode{fine, stuck}
	start := time.Now()
	r.stopAll()
	if took := time.Since(start); took > 3*time.Second {
		t.Fatalf("stop took %s with a 1s limit", took)
	}
	if len(rep.NotStopped) != 1 || rep.NotStopped[0] != 1 {
		t.Fatalf("not stopped: %v", rep.NotStopped)
	}
	if err := r.start(stuck); err == nil {
		t.Fatal("a node that did not stop was started again")
	}
	for _, d := range []time.Duration{0, MinClusterStopLimit - 1, MaxClusterStopLimit + 1} {
		if checkStopLimit(d) == nil {
			t.Fatalf("-stop-limit %s accepted", d)
		}
	}
	for _, d := range []time.Duration{MinClusterStopLimit, DefaultClusterStopLimit, MaxClusterStopLimit} {
		if err := checkStopLimit(d); err != nil {
			t.Fatalf("-stop-limit %s: %v", d, err)
		}
	}
	for _, cmd := range []string{"cluster", "sandbox"} {
		if _, err := runErr("sim", cmd, "-stop-limit", "500ms"); err == nil {
			t.Fatalf("sim %s -stop-limit 500ms accepted", cmd)
		}
	}
}
