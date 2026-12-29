package watch_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
)

// creditPathEvents records the credit-path events a node hands its
// watchers (node.PoolEvent) while it builds credit and pool entries for
// four credits, then takes in a rival pool history that its layers make
// heavier: credit-entry, pool-entry and one history-switch.
func creditPathEvents(b *testing.B) (*fixture, []node.PoolEvent) {
	b.Helper()
	a, r := newFixture(b), newFixture(b)
	var evs []node.PoolEvent
	a.n.ObservePools(func(ev node.PoolEvent) { evs = append(evs, ev) })
	ctx := context.Background()
	id, h := a.s.ID(), a.s.Hash()
	prev := map[uint64]*tx.Tx{}
	for i := 0; i < 32; i++ {
		m := 4 + uint64(i%4)
		t := a.k.Claim(m, P("alice", 100))
		if p, ok := prev[m]; ok {
			t = a.k.Spend(m, []testutil.In{a.k.Out(p, 0, "alice")}, P("alice", 100))
		}
		if _, err := a.n.SubmitTx(t); err != nil {
			b.Fatal(err)
		}
		_, _, err := a.n.BuildCredit(ctx, id, m, 1<<20)
		must(b, err)
		_, _, err = a.n.BuildPool(ctx, id, 1, 1<<20)
		must(b, err)
		prev[m] = t
	}
	// A rival on the pool root, made heavier with layers: history-switch.
	if _, err := r.n.SubmitTx(r.k.Claim(6, P("bob", 100))); err != nil {
		b.Fatal(err)
	}
	rce, _, err := r.n.BuildCredit(ctx, id, 6, 1<<20)
	must(b, err)
	rpe, _, err := r.n.BuildPool(ctx, id, 1, 1<<20)
	must(b, err)
	_, err = a.n.AddCreditEntry(id, rce, creditpool.Sender{})
	must(b, err)
	_, err = a.n.AddPoolPage(id, []*poolentry.Entry{rpe}, creditpool.Sender{})
	must(b, err)
	switched := func() bool {
		for _, ev := range evs {
			if ev.Switch != nil {
				return true
			}
		}
		return false
	}
	for i := uint64(0); i < 4096 && !switched(); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, rpe.Hash(h), i<<20, a.s.MinLayerStrength()+4, 1<<20)
		if !ok {
			continue
		}
		_, err := a.n.AddLayer(id, a.s.PoolID(1), l)
		must(b, err)
	}
	if !switched() {
		b.Fatal("no history switch")
	}
	return a, evs
}

// O12.2 (S8-11, D407): what telling the credit-path kinds to watchers
// costs the node. A hub is handed recorded credit-path events (credit
// entries, pool entries, a history switch with its carried and void
// events) as the node hands them, synchronously on its taking path, with
// 0 to 64 watchers draining their streams: a quarter take everything, a
// quarter -kind pool-entry, a quarter -serial 5 and a quarter -pool 0 (no
// match). ns/op is the node's cost per item taken; pct-at-1k is the share
// of one core 1,000 items a second would take.
//
//	go test ./pkg/watch -run '^$' -bench O122WatchFanOut
func BenchmarkO122WatchFanOut(b *testing.B) {
	a, evs := creditPathEvents(b)
	filters := []filter.Filter{
		{},
		{Kinds: []filter.Kind{filter.KindPoolEntry}},
		{Serials: []uint64{5}},
		{Pools: []uint64{0}},
	}
	for _, subs := range []int{0, 1, 16, 64} {
		b.Run(fmt.Sprintf("watchers=%d", subs), func(b *testing.B) {
			hub := watch.NewHub(a.n)
			defer hub.Close()
			var wg sync.WaitGroup
			for i := 0; i < subs; i++ {
				s := hub.Subscribe(filters[i%len(filters)], 0)
				wg.Add(1)
				go func() {
					defer wg.Done()
					for range s.C {
					}
				}()
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				hub.ObservePools(evs[i%len(evs)])
			}
			b.StopTimer()
			ns := float64(b.Elapsed().Nanoseconds()) / float64(b.N)
			b.ReportMetric(ns*1000/1e9*100, "pct-at-1k")
			hub.Close()
			wg.Wait()
		})
	}
}
