package p2p_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
)

// TestCheckSecondsNeverOff is Black's B7 as node policy (D153): no
// check_seconds turns the weight check off. -1 and values over the most
// are read as the longest interval, so TestBlackCheckFindsLaterHeavier's
// path (a check finds a heavier history a no-notices peer holds) is always
// there; Black's own test of it with -1 would wait an hour.
func TestCheckSecondsNeverOff(t *testing.T) {
	for _, c := range []struct {
		set  int
		want time.Duration
	}{{-1, time.Hour}, {nodepolicy.MaxCheckSeconds + 1, time.Hour}, {1 << 30, time.Hour}, {30, 30 * time.Second}, {0, 0}} { // 0: New takes the default
		p := nodepolicy.Default()
		p.P2P.CheckSeconds = c.set
		if got := p2p.FromPolicy(p).CheckEvery; got != c.want {
			t.Errorf("check_seconds %d: CheckEvery %v, want %v", c.set, got, c.want)
		}
	}
	// Load reads it so too, and says so.
	dir := t.TempDir()
	p := nodepolicy.Default()
	p.P2P.CheckSeconds = -1
	must(t, nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), p))
	got, err := nodepolicy.Load(filepath.Join(dir, nodepolicy.FileName))
	must(t, err)
	if got.P2P.CheckSeconds != nodepolicy.MaxCheckSeconds || len(got.Lowered) != 1 || got.Lowered[0].Field != "p2p.check_seconds" {
		t.Fatalf("loaded: %d, %+v", got.P2P.CheckSeconds, got.Lowered)
	}
}

func startNodePolKeep(t *testing.T, name string, edit func(*nodepolicy.Policy)) *tnode {
	t.Helper()
	s := exSeries
	id := s.ID()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: s.Params()}}
	pol.Follow = []nodepolicy.Follow{{Series: &id, Pools: []uint64{1}}}
	pol.RPC.Listen = "off"
	pol.NoSync = true
	edit(&pol)
	dir := t.TempDir()
	must(t, nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol))
	n, err := node.Open(dir, node.Options{})
	must(t, err)
	tn := &tnode{t: t, name: name, n: n, done: make(chan struct{}), log: &syncBuf{}, key: engine.PoolKey{Series: id, Index: 1}}
	addr := freeAddr(t)
	cfg := p2p.FromPolicy(pol)
	cfg.Listen, cfg.Advertise, cfg.AllowLocalPeers = addr, addr, true
	cfg.ManageEvery = -1
	cfg.FollowTimeout, cfg.Log = 500*time.Millisecond, tn.log
	cfg.RequestPace = -1
	tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRevert: 1}}, "")
	must(t, err)
	cfg.Tracker = tr
	h, err := p2p.New(n, cfg)
	must(t, err)
	tn.h = h
	ctx, cancel := context.WithCancel(context.Background())
	tn.cancel = cancel
	ready := make(chan struct{})
	go func() {
		defer close(tn.done)
		if err := h.Run(ctx, func() { close(ready) }); err != nil {
			t.Error(err)
			close(ready)
		}
	}()
	<-ready
	t.Cleanup(func() {
		tn.stop()
		n.Close()
		if t.Failed() {
			t.Logf("%s log:\n%s", name, tn.log)
		}
	})
	return tn
}
