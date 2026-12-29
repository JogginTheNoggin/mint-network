package node_test

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
)

// RED-209 (D359, Black C37 path 4): on an open node the aging timer lets
// a pending transaction per credit go once it is past
// credit.pending_age_seconds, with no call from the test. Since CO-12d
// (D621, shared list S18) the pool observers are told it was dropped, by
// tid.
func TestBlue094TheTimerLetsAgedPendingTransactionsGo(t *testing.T) {
	var mu sync.Mutex
	now := time.Unix(1_800_000_000, 0)
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	t.Cleanup(node.SetVersionsConfig(seriesver.Config{Pools: creditpool.Config{Now: clock}}))
	t.Cleanup(node.SetAgingEvery(10 * time.Millisecond))
	f := newFixture(t, func(p *nodepolicy.Policy) { p.Credit.PendingAgeSeconds = 600 })
	n := f.open()
	defer n.Close()
	var dropped []hash.Hash
	n.ObservePools(func(ev node.PoolEvent) {
		mu.Lock()
		defer mu.Unlock()
		dropped = append(dropped, ev.Dropped...)
	})
	c4 := f.k.Claim(4, P("alice", 100))
	if _, err := n.HandleTx(c4, engine.Pushed); err != nil {
		t.Fatalf("claim: %v", err)
	}
	id := f.s.ID()
	if got := n.Engine().CreditPendingLen(id); got != 1 {
		t.Fatalf("held per credit %d, want 1", got)
	}
	mu.Lock()
	now = now.Add(9 * time.Minute)
	mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	if got := n.Engine().CreditPendingLen(id); got != 1 {
		t.Fatalf("young: held per credit %d, want 1", got)
	}
	mu.Lock()
	now = now.Add(2 * time.Minute)
	mu.Unlock()
	for deadline := time.Now().Add(5 * time.Second); n.Engine().CreditPendingLen(id) != 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the timer did not let the aged transaction go within 5 s")
		}
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		mu.Lock()
		got := slices.Clone(dropped)
		mu.Unlock()
		if len(got) == 1 && got[0] == c4.TID(f.s.Hash()) {
			break
		}
		if len(got) > 1 || time.Now().After(deadline) {
			t.Fatalf("dropped told %v, want the claim's tid once", got)
		}
	}
}
