package watch_test

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
)

var P = testutil.P

type fixture struct {
	t   *testing.T
	n   *node.Node
	s   *series.Series
	k   *testutil.Keys
	key engine.PoolKey
}

// newFixture opens a node that follows the whole example series.
func newFixture(tb testing.TB) *fixture {
	tb.Helper()
	t, _ := tb.(*testing.T) // nil for a benchmark
	s := testutil.ExampleSeries()
	id := s.ID()
	p := nodepolicy.Default()
	p.Series = []nodepolicy.SeriesInfo{{Params: s.Params()}}
	p.Follow = []nodepolicy.Follow{{Series: &id}}
	p.RPC.Listen = "off"
	dir := tb.TempDir()
	must(tb, nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), p))
	n, err := node.Open(dir, node.Options{})
	must(tb, err)
	tb.Cleanup(func() { n.Close() })
	return &fixture{t: t, n: n, s: s, k: testutil.NewKeys(s), key: engine.PoolKey{Series: id, Index: 1}}
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func drain(s *watch.Sub) []watch.Event {
	var out []watch.Event
	for {
		select {
		case e := <-s.C:
			out = append(out, e)
		default:
			return out
		}
	}
}

func kinds(evs []watch.Event) map[filter.Kind]int {
	m := map[filter.Kind]int{}
	for _, e := range evs {
		m[e.Kind]++
	}
	return m
}

func parse(t *testing.T, args ...string) filter.Filter {
	t.Helper()
	var b filter.Builder
	for i := 0; i < len(args); i += 2 {
		must(t, b.Add(args[i], args[i+1]))
	}
	return b.Filter()
}

// A claim and a spend of it: every watcher sees what its filter selects,
// in order. Since CO-12c (D619) the node reports a transaction it takes
// (tx) and the credit path's items; the pool-wide entry, layer, switch,
// selected and reverted events went with the pool-wide intake, and the
// credit path's switches are told as history-switch, carried and void
// (TestS811CarriedAndVoid).
func TestWatchAndViews(t *testing.T) {
	f := newFixture(t)
	n, s, k := f.n, f.s, f.k
	hub := watch.NewHub(n)
	all := hub.Subscribe(filter.Filter{}, 0)
	alice := hub.Subscribe(parse(t, "address", k.Addr("alice").String()), 0)
	dave := hub.Subscribe(parse(t, "address", k.Addr("dave").String()), 0)
	other := hub.Subscribe(parse(t, "pool", "0"), 0)
	txs := hub.Subscribe(parse(t, "kind", "tx"), 0)
	defer hub.Close()

	ctx := context.Background()
	c4 := k.Claim(4, P("alice", 100))
	_, err := n.HandleTx(c4, engine.Local)
	must(t, err)
	_, _, err = n.BuildCredit(ctx, s.ID(), 4, 1<<20)
	must(t, err)
	_, _, err = n.BuildPool(ctx, s.ID(), 1, 1<<20)
	must(t, err)
	spend := k.Spend(4, []testutil.In{k.Out(c4, 0, "alice")}, P("dave", 30), P("alice2", 70))
	_, err = n.HandleTx(spend, engine.Local)
	must(t, err)

	evs := drain(all)
	got := kinds(evs)
	if got[filter.KindTx] != 2 || got[filter.KindCreditEntry] != 1 || got[filter.KindPoolEntry] != 1 {
		t.Fatalf("all: %v", got)
	}
	for i := 1; i < len(evs); i++ {
		if evs[i].Seq <= evs[i-1].Seq {
			t.Fatal("events out of order")
		}
	}
	for _, e := range evs {
		if e.Kind == filter.KindTx && (e.Tx == nil || e.TID == nil || e.Pool != 1 || e.Origin != "local") {
			t.Fatalf("tx event %+v", e)
		}
	}
	// Alice is in both transactions; dave only in the spend.
	if got := kinds(drain(alice)); got[filter.KindTx] != 2 {
		t.Fatalf("alice: %v", got)
	}
	if got := drain(dave); len(got) != 1 || got[0].Kind != filter.KindTx || *got[0].TID != spend.TID(s.Hash()) {
		t.Fatalf("dave: %v", kinds(got))
	}
	if evs := drain(other); len(evs) != 0 {
		t.Fatalf("pool 0 watcher got %d events", len(evs))
	}
	if got := drain(txs); len(got) != 2 {
		t.Fatalf("-kind tx got %v", kinds(got))
	}
	// Every event is JSON.
	if _, err := json.Marshal(evs); err != nil {
		t.Fatal(err)
	}

	eng := n.Engine()
	if ps := watch.Pools(eng, parse(t, "serial", "5")); len(ps) != 1 || ps[0].Pool != 1 {
		t.Fatalf("pools of serial 5 %+v", ps)
	}
}

// A watcher that falls behind loses events and is told how many.
func TestSlowWatcherMisses(t *testing.T) {
	f := newFixture(t)
	hub := watch.NewHub(f.n)
	slow := hub.Subscribe(filter.Filter{}, 1)
	for serial := uint64(4); serial < 7; serial++ {
		_, err := f.n.HandleTx(f.k.Claim(serial, P("a", 100)), engine.Local)
		must(t, err)
	}
	if got := len(drain(slow)); got != 1 {
		t.Fatalf("%d events", got)
	}
	if m := slow.Missed(); m != 2 {
		t.Fatalf("missed %d", m)
	}
	slow.Close()
	slow.Close()
	if _, ok := <-slow.C; ok {
		t.Fatal("closed subscriber still open")
	}
}

func hexOf(b []byte) string { return hex.EncodeToString(b) }

// TestSubscribeAfterClose: a subscriber that arrives after the hub closed,
// as a watch request racing a reload can, is closed at once instead of
// waiting forever (and holding the interface's shutdown open).
func TestSubscribeAfterClose(t *testing.T) {
	f := newFixture(t)
	hub := watch.NewHub(f.n)
	hub.Close()
	s := hub.Subscribe(filter.Filter{}, 0)
	select {
	case _, ok := <-s.C:
		if ok {
			t.Fatal("an event on a closed hub")
		}
	case <-time.After(time.Second):
		t.Fatal("a subscriber of a closed hub stays open")
	}
	s.Close() // and closing it again is fine
}

// TestGrindJobEvents: job-wide grind events (start, end) have no pool and
// still reach a watcher of a series or pool the job works on, and not one
// of another series (GREEN-017).
func TestGrindJobEvents(t *testing.T) {
	f := newFixture(t)
	hub := watch.NewHub(f.n)
	sid, other := f.s.ID(), hash.Hash{7}
	mine := hub.Subscribe(parse(t, "series", sid.String(), "kind", "grind"), 0)
	pool1 := hub.Subscribe(parse(t, "pool", "1"), 0)
	elsewhere := hub.Subscribe(parse(t, "series", other.String()), 0)
	addr := hub.Subscribe(parse(t, "address", f.k.Addr("alice").String()), 0)
	any := grind.Spec{Target: grind.TargetTip}
	pool2 := grind.Spec{Target: grind.TargetTip, Pools: []uint64{2}}
	hub.PublishGrind(grind.Event{Job: 1, Kind: "start", Scope: &any})
	hub.PublishGrind(grind.Event{Job: 1, Kind: "progress", Series: sid, Pool: 1})
	hub.PublishGrind(grind.Event{Job: 1, Kind: "end", Scope: &any})
	hub.PublishGrind(grind.Event{Job: 2, Kind: "end", Scope: &pool2})
	count := func(s *watch.Sub) int { return len(drain(s)) }
	if n := count(mine); n != 4 {
		t.Fatalf("series watcher got %d", n)
	}
	if n := count(pool1); n != 3 {
		t.Fatalf("pool 1 watcher got %d", n)
	}
	if n := count(elsewhere); n != 3 {
		t.Fatalf("other series watcher got %d (job-wide events of any series pass)", n)
	}
	if n := count(addr); n != 0 {
		t.Fatalf("address watcher got %d", n)
	}
}
