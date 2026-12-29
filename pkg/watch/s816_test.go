package watch_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
)

// S8-11 (G21.4, D380): a batch release the node takes in is told once as
// batch, on the running chain and as another version (rival), and not
// again when it comes again. -kind, -pool and -serial select it by the
// batch's ranges; a filter on addresses selects no batch.
func TestS811BatchKind(t *testing.T) {
	p := testutil.OpenChainParams()
	// Batch 1 holds pools 1 and 2; rival batch 0 pools 0 and 1.
	x := testutil.ChainReleases(p, 2, func(k uint64) uint64 { return k + 1 })
	y := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 2 })
	s, err := series.New(p)
	must(t, err)
	id, h := s.ID(), s.Hash()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x[:1]}}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	pol.RPC.Listen = "off"
	pol.NoSync = true
	dir := t.TempDir()
	must(t, nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol))
	n, err := node.Open(dir, node.Options{})
	must(t, err)
	defer n.Close()
	hub := watch.NewHub(n)
	defer hub.Close()
	all := hub.Subscribe(filter.Filter{}, 0)
	batches := hub.Subscribe(filter.Filter{Kinds: []filter.Kind{filter.KindBatch}}, 0)
	b1 := x[1].Batch
	inPool := hub.Subscribe(filter.Filter{Pools: []uint64{b1.EndPool}}, 0)
	inSerial := hub.Subscribe(filter.Filter{Serials: []uint64{b1.EndCredit}}, 0)
	addr := hub.Subscribe(filter.Filter{Addresses: []hash.Hash{b1.ClaimAddress}}, 0)
	entries := hub.Subscribe(filter.Filter{Kinds: []filter.Kind{filter.KindPoolEntry}}, 0)

	if res, err := n.AddRelease(x[1]); err != nil || !res.Added || res.Rival {
		t.Fatalf("batch 1: %+v %v", res, err)
	}
	if res, err := n.AddRelease(y[0]); err != nil || !res.Added || !res.Rival {
		t.Fatalf("rival batch 0: %+v %v", res, err)
	}
	if res, err := n.AddRelease(x[1]); err != nil || res.Added {
		t.Fatalf("batch 1 again: %+v %v", res, err)
	}
	evs := drain(all)
	if len(evs) != 2 || evs[0].Kind != filter.KindBatch || evs[1].Kind != filter.KindBatch {
		t.Fatalf("told %v", kinds(evs))
	}
	if e := evs[0]; e.Release == nil || e.Release.Rival || e.Release.Serial != 1 || e.Batch == nil || *e.Batch != b1.ID(h) || e.Series != id {
		t.Fatalf("batch 1 event %+v %+v", e, e.Release)
	}
	if e := evs[1]; e.Release == nil || !e.Release.Rival || e.Release.Serial != 0 || *e.Batch != y[0].Batch.ID(h) {
		t.Fatalf("rival event %+v %+v", e, e.Release)
	}
	if got := drain(batches); len(got) != 2 {
		t.Fatalf("-kind batch got %d", len(got))
	}
	// Batch 1 holds its own pools and credits only; rival batch 0 does not.
	for name, sub := range map[string]*watch.Sub{"-pool": inPool, "-serial": inSerial} {
		if got := drain(sub); len(got) != 1 || got[0].Release.Serial != 1 {
			t.Fatalf("%s in batch 1 got %v", name, kinds(got))
		}
	}
	if got := drain(addr); len(got) != 0 {
		t.Fatalf("-address got %d", len(got))
	}
	if got := drain(entries); len(got) != 0 {
		t.Fatalf("-kind pool-entry got %d", len(got))
	}
	// Every event is JSON, the release's fields under a batch file's names.
	b, err := json.Marshal(evs[0])
	must(t, err)
	var m struct {
		Release map[string]any `json:"release"`
	}
	must(t, json.Unmarshal(b, &m))
	if r := m.Release; r["batch_serial_id"] != float64(1) || r["rival"] != false {
		t.Fatalf("release JSON %s", b)
	}
}

// S8-11 (G21.4, D381): after a credit-path history switch every displaced
// transaction is unchanged, carried or void (TE 5.4). Node a selects a
// pool entry holding claims of credits 5 and 7; b's rival holds claims of
// credits 6 and 7 (another owner) and is made heavier. On a, credit 5's
// claim is carried (pending again at its credit), a's claim of credit 7
// is void (b's claimed it), each told once as its own kind and listed on
// the history-switch.
func TestS811CarriedAndVoid(t *testing.T) {
	a, b := newFixture(t), newFixture(t)
	first, last := a.s.PoolRange(1)
	if first > 5 || last < 7 {
		t.Fatalf("pool 1 holds %d to %d", first, last)
	}
	hub := watch.NewHub(a.n)
	defer hub.Close()
	all := hub.Subscribe(filter.Filter{}, 0)
	onlyVoid := hub.Subscribe(filter.Filter{Kinds: []filter.Kind{filter.KindVoid}}, 0)
	ctx := context.Background()
	id, h := a.s.ID(), a.s.Hash()

	build := func(f *fixture, claims ...*tx.Tx) *poolentry.Entry {
		t.Helper()
		var serials []uint64
		for _, c := range claims {
			_, err := f.n.HandleTx(c, engine.Local)
			must(t, err)
			serials = append(serials, c.Credit.Serial)
		}
		for _, n := range serials {
			ce, _, err := f.n.BuildCredit(ctx, id, n, 1<<20)
			must(t, err)
			if f == b {
				_, err = a.n.AddCreditEntry(id, ce, creditpool.Sender{})
				must(t, err)
			}
		}
		pe, _, err := f.n.BuildPool(ctx, id, 1, 1<<20)
		must(t, err)
		return pe
	}
	c5, c7a := a.k.Claim(5, P("alice", 100)), a.k.Claim(7, P("alice", 100))
	pe := build(a, c5, c7a)
	if len(pe.Credits) != 2 {
		t.Fatalf("a's pool entry holds %d credit entries", len(pe.Credits))
	}
	c6, c7b := b.k.Claim(6, P("bob", 100)), b.k.Claim(7, P("bob", 100))
	rpe := build(b, c6, c7b)
	_, err := a.n.AddPoolPage(id, []*poolentry.Entry{rpe}, creditpool.Sender{})
	must(t, err)
	evs := drain(all)
	switched := func() bool { return kinds(evs)[filter.KindHistorySwitch] > 0 }
	for i := uint64(0); i < 64 && !switched(); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, rpe.Hash(h), i<<20, a.s.MinLayerStrength()+2, 1<<20)
		if !ok {
			continue
		}
		_, err := a.n.AddLayer(id, a.s.PoolID(1), l)
		must(t, err)
		evs = append(evs, drain(all)...)
	}
	k := kinds(evs)
	if k[filter.KindHistorySwitch] != 1 || k[filter.KindCarried] != 1 || k[filter.KindVoid] != 1 {
		t.Fatalf("told %v", k)
	}
	t5, t7 := c5.TID(h), c7a.TID(h)
	for _, e := range evs {
		switch e.Kind {
		case filter.KindHistorySwitch:
			if hs := e.History; hs == nil || !slices.Equal(hs.Carried, []hash.Hash{t5}) || !slices.Equal(hs.Void, []hash.Hash{t7}) || len(hs.Displaced) != 2 {
				t.Fatalf("history-switch %+v", e.History)
			}
		case filter.KindCarried:
			if e.TID == nil || *e.TID != t5 || e.Tx == nil || e.Tx.Serial != 5 || e.DisplacedFrom == nil || e.Pool != 1 {
				t.Fatalf("carried %+v", e)
			}
		case filter.KindVoid:
			if e.TID == nil || *e.TID != t7 || e.Tx == nil || e.DisplacedFrom == nil {
				t.Fatalf("void %+v", e)
			}
		}
	}
	if got := drain(onlyVoid); len(got) != 1 || *got[0].TID != t7 {
		t.Fatalf("-kind void got %v", kinds(got))
	}
	// The carried claim is pending again at credit 5; the void one is not.
	pending := func(n uint64) []hash.Hash {
		var out []hash.Hash
		for _, it := range a.n.Engine().CreditPending(id, a.s.Credit(n)) {
			out = append(out, it.TID)
		}
		return out
	}
	if got := pending(5); !slices.Contains(got, t5) {
		t.Fatalf("credit 5 pending %v", got)
	}
	if got := pending(7); slices.Contains(got, t7) {
		t.Fatalf("credit 7 pending %v", got)
	}
}

// oldNames are the JSON fields S8-16 renamed, each with its credit-series
// name (D382). S9-03 dropped the old names once the GUI read only the new
// ones (G9-01). "input" (now "portion") was printed only by the pool-wide
// holdings view, which went in CO-12a.
// "branches" (now "inactive_histories") left the watch package's views
// with watch.Pool's pool-wide numbers (CO-12d, D621); the credit path's
// pool rows print it (pkg/rpc).
var oldNames = map[string]string{
	"first_serial": "start_credit_serial_id",
	"last_serial":  "end_credit_serial_id",
	"parent":       "previous",
	"serial":       "credit_serial_id",
	"reverted":     "out",
	"applied":      "in",
}

// S8-16 (G22.5, D382) and S9-03: the views and the watch stream print each
// renamed field under its credit-series name only. This test fails if an
// old name comes back, or if a new name is printed by no view.
func TestS816NewAndOldNames(t *testing.T) {
	// Since CO-12c (D619) the stream's pool-wide events are gone; the
	// renamed fields are printed by the credit path's (credit-entry,
	// pool-entry, history-switch) and by watch.Pools. A credit-path
	// history switch, as in TestS811CarriedAndVoid, prints all of them.
	a, b := newFixture(t), newFixture(t)
	hub := watch.NewHub(a.n)
	defer hub.Close()
	all := hub.Subscribe(filter.Filter{}, 0)
	ctx := context.Background()
	id, h := a.s.ID(), a.s.Hash()
	build := func(f *fixture, c *tx.Tx) *poolentry.Entry {
		t.Helper()
		_, err := f.n.HandleTx(c, engine.Local)
		must(t, err)
		ce, _, err := f.n.BuildCredit(ctx, id, c.Credit.Serial, 1<<20)
		must(t, err)
		if f == b {
			_, err = a.n.AddCreditEntry(id, ce, creditpool.Sender{})
			must(t, err)
		}
		pe, _, err := f.n.BuildPool(ctx, id, 1, 1<<20)
		must(t, err)
		return pe
	}
	build(a, a.k.Claim(5, P("alice", 100)))
	rpe := build(b, b.k.Claim(6, P("bob", 100)))
	_, err := a.n.AddPoolPage(id, []*poolentry.Entry{rpe}, creditpool.Sender{})
	must(t, err)
	evs := drain(all)
	for i := uint64(0); i < 64 && kinds(evs)[filter.KindHistorySwitch] == 0; i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, rpe.Hash(h), i<<20, a.s.MinLayerStrength()+2, 1<<20)
		if !ok {
			continue
		}
		_, err := a.n.AddLayer(id, a.s.PoolID(1), l)
		must(t, err)
		evs = append(evs, drain(all)...)
	}
	if kinds(evs)[filter.KindHistorySwitch] == 0 {
		t.Fatalf("no history switch: %v", kinds(evs))
	}

	views := []any{watch.Pools(a.n.Engine(), filter.Filter{}), evs}
	seen := map[string]bool{}
	for _, v := range views {
		b, err := json.Marshal(v)
		must(t, err)
		var x any
		must(t, json.Unmarshal(b, &x))
		checkNames(t, x, seen)
	}
	for old, nw := range oldNames {
		if !seen[nw] {
			t.Errorf("%s (was %s) printed by no view", nw, old)
		}
	}
}

// checkNames walks a JSON value: no object that has a renamed field's new
// name has its old name too, and an object with an old name alone is one
// the rename never touched (a credit's "serial" in an input, say).
func checkNames(t *testing.T, x any, seen map[string]bool) {
	t.Helper()
	switch v := x.(type) {
	case []any:
		for _, it := range v {
			checkNames(t, it, seen)
		}
	case map[string]any:
		for old, nw := range oldNames {
			_, hasOld := v[old]
			_, hasNew := v[nw]
			if hasNew {
				seen[nw] = true
				if hasOld {
					t.Errorf("an object prints %s beside %s: %v", old, nw, v)
				}
			}
		}
		for _, it := range v {
			checkNames(t, it, seen)
		}
	}
}
