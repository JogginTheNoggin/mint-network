package node_test

import (
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
)

// RED-206 (D352, Black C35): on a running node, ordinary traffic below
// the pending bounds, a pending credit entry past credit.pending_age is
// let go by the timer's work alone, with no Prune asked for; a younger
// one stays. After a restart, an entry logged before it, past its age
// from its logged arrival, is let go at start, and one still young stays.
func TestBlue093PendingAgeOnARunningNodeAndAcrossARestart(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	undo := node.SetVersionsConfig(seriesver.Config{Pools: creditpool.Config{PendingAge: 10 * time.Minute, Now: func() time.Time { return now }}})
	t.Cleanup(undo)
	sf := newSwitchFixture(t)
	sv, err := sf.s.Version(sf.x)
	if err != nil {
		t.Fatal(err)
	}
	old, _ := poolItems(t, sv, sf.x[0].Batch.StartPool)
	young, _ := poolItems(t, sv, sf.x[1].Batch.StartPool)

	n := sf.open()
	if res, err := n.AddCreditEntry(sf.id, old, creditpool.Sender{}); err != nil || !res.Results[0].Pool.Pending {
		t.Fatalf("old: %+v %v", res, err)
	}
	now = now.Add(6 * time.Minute)
	if res, err := n.AddCreditEntry(sf.id, young, creditpool.Sender{}); err != nil || !res.Results[0].Pool.Pending {
		t.Fatalf("young: %+v %v", res, err)
	}
	hd, _ := n.Engine().Versions(sf.id)
	has := func(hd *seriesver.Holder, m hash.Hash) bool { _, ok := hd.CreditEntry(m); return ok }
	oh, yh := old.Hash(sv), young.Hash(sv)
	now = now.Add(5 * time.Minute) // old at 11 minutes, young at 5
	node.PruneAged(n)
	if has(hd, oh) || !has(hd, yh) {
		t.Fatalf("after a tick: old held %v, young held %v; want only young", has(hd, oh), has(hd, yh))
	}
	// Sent again, old is taken as new (C12.3), logged with this arrival.
	now = now.Add(-7 * time.Minute) // arrival 4 minutes after the start
	if res, err := n.AddCreditEntry(sf.id, old, creditpool.Sender{}); err != nil || res.Results[0].Pool.Known || !res.Results[0].Pool.Pending {
		t.Fatalf("old sent again: %+v %v", res, err)
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	// Restart at 17 minutes: young (arrived at 6) and old (arrived again
	// at 4) are past their ages from their logged arrivals and go at
	// start; a restart does not make them young again.
	now = now.Add(13 * time.Minute)
	n = sf.open()
	defer n.Close()
	hd, _ = n.Engine().Versions(sf.id)
	if has(hd, oh) || has(hd, yh) {
		t.Fatalf("after a restart past their ages: old held %v, young held %v", has(hd, oh), has(hd, yh))
	}
}

// RED-206: the timer itself runs the age drop on an open node, with no
// call from the test.
func TestBlue093TheTimerLetsAgedEntriesGo(t *testing.T) {
	var mu sync.Mutex
	now := time.Unix(1_800_000_000, 0)
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	t.Cleanup(node.SetVersionsConfig(seriesver.Config{Pools: creditpool.Config{PendingAge: 10 * time.Minute, Now: clock}}))
	t.Cleanup(node.SetAgingEvery(10 * time.Millisecond))
	sf := newSwitchFixture(t)
	sv, err := sf.s.Version(sf.x)
	if err != nil {
		t.Fatal(err)
	}
	ce, _ := poolItems(t, sv, sf.x[0].Batch.StartPool)
	n := sf.open()
	defer n.Close()
	if res, err := n.AddCreditEntry(sf.id, ce, creditpool.Sender{}); err != nil || !res.Results[0].Pool.Pending {
		t.Fatalf("entry: %+v %v", res, err)
	}
	hd, _ := n.Engine().Versions(sf.id)
	mu.Lock()
	now = now.Add(11 * time.Minute)
	mu.Unlock()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, ok := hd.CreditEntry(ce.Hash(sv)); !ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the timer did not let the aged entry go within 5 s")
		}
	}
}
