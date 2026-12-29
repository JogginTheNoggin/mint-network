package watch_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
)

// S8-11 (G21.4, D374): the credit path's watch kinds. A credit entry and
// a pool entry the node builds are each told once as credit-entry and
// pool-entry; a rival pool history from another node, taken in and made
// heavier with layers, is told as pool-entry and then history-switch,
// once, naming the pool entries in and out. -kind and -pool filter them.
func TestS811CreditPathWatchKinds(t *testing.T) {
	a, b := newFixture(t), newFixture(t)
	hub := watch.NewHub(a.n)
	defer hub.Close()
	all := hub.Subscribe(filter.Filter{}, 0)
	pools := hub.Subscribe(filter.Filter{Kinds: []filter.Kind{filter.KindPoolEntry}}, 0)
	other := hub.Subscribe(filter.Filter{Pools: []uint64{0}}, 0)
	ctx := context.Background()
	id, h := a.s.ID(), a.s.Hash()

	claim := a.k.Claim(5, P("alice", 100))
	if _, err := a.n.HandleTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	ce, _, err := a.n.BuildCredit(ctx, id, 5, 1<<20)
	must(t, err)
	pe, _, err := a.n.BuildPool(ctx, id, 1, 1<<20)
	must(t, err)
	evs := drain(all)
	if k := kinds(evs); k[filter.KindCreditEntry] != 1 || k[filter.KindPoolEntry] != 1 || k[filter.KindHistorySwitch] != 0 {
		t.Fatalf("own builds: %v", k)
	}
	for _, e := range evs {
		switch e.Kind {
		case filter.KindCreditEntry:
			if e.Credit == nil || e.Credit.Hash != ce.Hash(a.s) || e.Credit.Serial != 5 || len(e.Credit.TIDs) != 1 || e.Pool != 1 || e.PoolID == nil {
				t.Fatalf("credit-entry %+v %+v", e, e.Credit)
			}
		case filter.KindPoolEntry:
			if e.PoolEntry == nil || e.PoolEntry.Hash != pe.Hash(h) || e.PoolEntry.Outcome != "extended" || len(e.PoolEntry.Credits) != 1 {
				t.Fatalf("pool-entry %+v %+v", e, e.PoolEntry)
			}
		}
	}

	// b builds a rival on the pool root, for credit 6.
	c6 := b.k.Claim(6, P("bob", 100))
	if _, err := b.n.HandleTx(c6, engine.Local); err != nil {
		t.Fatal(err)
	}
	rce, _, err := b.n.BuildCredit(ctx, id, 6, 1<<20)
	must(t, err)
	rpe, _, err := b.n.BuildPool(ctx, id, 1, 1<<20)
	must(t, err)
	_, err = a.n.AddCreditEntry(id, rce, creditpool.Sender{})
	must(t, err)
	_, err = a.n.AddPoolPage(id, []*poolentry.Entry{rpe}, creditpool.Sender{})
	must(t, err)
	switched := func(evs []watch.Event) int { return kinds(evs)[filter.KindHistorySwitch] }
	evs = drain(all)
	for i := uint64(0); i < 64 && switched(evs) == 0; i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, rpe.Hash(h), i<<20, a.s.MinLayerStrength()+2, 1<<20)
		if !ok {
			continue
		}
		_, err := a.n.AddLayer(id, a.s.PoolID(1), l)
		must(t, err)
		evs = append(evs, drain(all)...)
	}
	if switched(evs) != 1 {
		t.Fatalf("history switches told: %v", kinds(evs))
	}
	for _, e := range evs {
		if e.Kind == filter.KindHistorySwitch && (e.History == nil || len(e.History.In) != 1 || e.History.In[0] != rpe.Hash(h) || len(e.History.Out) != 1 || e.History.Out[0] != pe.Hash(h)) {
			t.Fatalf("history-switch %+v", e.History)
		}
	}
	if k := kinds(drain(pools)); len(k) != 1 || k[filter.KindPoolEntry] != 2 {
		t.Fatalf("-kind pool-entry got %v", k)
	}
	if got := drain(other); len(got) != 0 {
		t.Fatalf("-pool 0 got %d events", len(got))
	}
}
