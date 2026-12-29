package creditpool_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// fixture is pool 0 of the example series (credits 0 to 3): C1 and C2 on
// credit 1, D1 on credit 2, and E1, a rival claim of credit 2.
type fixture struct {
	s              *series.Series
	h              hash.Func
	pool, root     hash.Hash
	cs             *creditpool.Series
	c1, c2, d1, e1 *credit.Entry
}

func newFixture(t *testing.T, cfg creditpool.Config) *fixture {
	t.Helper()
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	pool := s.PoolID(0)
	mk := func(serial uint64, prev hash.Hash, txs ...*tx.Tx) *credit.Entry {
		e, _, err := credit.Build(context.Background(), s, serial, prev, txs, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	f := &fixture{s: s, h: h, pool: pool, root: poolentry.Root(h, pool)}
	f.cs = creditpool.New(s, cfg, func(uint64) bool { return true })
	claim := k.Claim(1, testutil.P("alice", 100))
	f.c1 = mk(1, credit.Root(h, pool, 1), claim)
	f.c2 = mk(1, f.c1.Hash(s), k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 30), testutil.P("alice2", 70)))
	f.d1 = mk(2, credit.Root(h, pool, 2), k.Claim(2, testutil.P("carol", 100)))
	f.e1 = mk(2, credit.Root(h, pool, 2), k.Claim(2, testutil.P("dave", 100)))
	return f
}

// chain builds pool entries from the root, each including the credit
// entries of its step, against a head table of its own.
func (f *fixture) chain(t *testing.T, steps ...[]*credit.Entry) []*poolentry.Entry {
	t.Helper()
	heads, err := poolentry.HeadsOf(f.s, 0)
	if err != nil {
		t.Fatal(err)
	}
	prev := f.root
	var out []*poolentry.Entry
	for _, ces := range steps {
		e, eh, err := poolentry.Build(context.Background(), f.s, heads, prev, ces, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := poolentry.Check(f.s, heads, prev, e, ces); err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
		prev = eh
	}
	return out
}

func (f *fixture) credit(t *testing.T, from creditpool.Sender, es ...*credit.Entry) {
	t.Helper()
	for _, e := range es {
		r, err := f.cs.AddCreditEntry(e, from)
		if err != nil || r.Missing || r.Deferred {
			t.Fatalf("credit entry: %+v %v", r, err)
		}
	}
}

func (f *fixture) poolEntry(t *testing.T, from creditpool.Sender, e *poolentry.Entry) creditpool.Result {
	t.Helper()
	r, err := f.cs.AddPoolEntry(0, e, from)
	if err != nil {
		t.Fatalf("pool entry: %v", err)
	}
	return r
}

func (f *fixture) layer(t *testing.T, v layer.Level, target hash.Hash, min int) layer.Leveled {
	t.Helper()
	l, ok := layer.GrindLeveled(f.h, v, target, 0, min, 1<<24)
	if !ok {
		t.Fatal("no layer")
	}
	return l
}

func (f *fixture) tip(t *testing.T) hash.Hash {
	t.Helper()
	tip, _, err := f.cs.Selected(0)
	if err != nil {
		t.Fatal(err)
	}
	return tip
}

var local creditpool.Sender

// The selected history the C6 tests start from: P1 {C1, D1}, P2 {C2},
// taken in locally, so the head table stands two pool entries from the
// root and each credit's state stands at its last entry.
func (f *fixture) selected(t *testing.T) {
	t.Helper()
	f.credit(t, local, f.c1, f.d1, f.c2)
	for _, e := range f.chain(t, []*credit.Entry{f.c1, f.d1}, []*credit.Entry{f.c2}) {
		if r := f.poolEntry(t, local, e); r.Outcome != poolhist.Extended {
			t.Fatalf("selected: %+v", r)
		}
	}
}

// peer is one address's revert budget in a tracker, on a clock the test
// moves.
type peer struct {
	tr   *tracking.Tracker
	addr string
	now  time.Time
	w    time.Duration
}

func newPeer(t *testing.T, budget int) *peer {
	t.Helper()
	cfg := tracking.DefaultConfig()
	cfg.Budgets = map[string]int{tracking.KindRevert: budget}
	tr, err := tracking.New(cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	return &peer{tr: tr, addr: "10.0.0.1:1", now: time.Unix(1_800_000_000, 0), w: cfg.Windows.Budget}
}

func (p *peer) sender() creditpool.Sender {
	return creditpool.Sender{Spend: func(n uint64) bool {
		ok, _ := p.tr.Spend(p.addr, tracking.KindRevert, n, p.now)
		return ok
	}}
}

// C6 test 1: a heavier rival forking at the pool root, pushed from a peer
// whose budget (1 step) is smaller than any roll cost on the way, is taken
// in and selected: a spend larger than the whole budget passes in an empty
// window, and over the budget an item only waits, never refused.
func TestC6HeavierRootRivalFromAnEmptyBudget(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	f.selected(t)
	p := newPeer(t, 1)
	from := p.sender()
	// The rival: R1 {C1, E1}, R2 {C2}, R3 {}, heavier by a layer on R3.
	rival := f.chain(t, []*credit.Entry{f.c1, f.e1}, []*credit.Entry{f.c2}, nil)
	deliver := func(add func() (creditpool.Result, error)) creditpool.Result {
		for i := 0; ; i++ {
			r, err := add()
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if !r.Deferred {
				return r
			}
			if i > 3 {
				t.Fatal("still deferred after empty windows")
			}
			p.now = p.now.Add(2 * p.w) // the chase asks again later
		}
	}
	deliver(func() (creditpool.Result, error) { return f.cs.AddCreditEntry(f.e1, from) })
	for i, e := range rival {
		r := deliver(func() (creditpool.Result, error) { return f.cs.AddPoolEntry(0, e, from) })
		if r.Missing || r.Outcome == poolhist.Known {
			t.Fatalf("rival %d: %+v", i, r)
		}
	}
	r3 := rival[2].Hash(f.h)
	if _, counted, err := f.cs.AddLayer(0, f.layer(t, layer.LevelPoolEntry, r3, 20)); err != nil || !counted {
		t.Fatalf("layer: %v %v", counted, err)
	}
	if f.tip(t) != r3 {
		t.Fatal("the heavier root rival was not selected")
	}
}

// C6 test 2: a deep pool entry pushed over the budget is Deferred (held
// nowhere, not invalid), and the same pool entry fetched by the chase
// after its work is checked, which is never charged, is taken and
// selected.
func TestC6OverBudgetWaitsForTheChase(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	f.selected(t)
	p := newPeer(t, 1)
	from := p.sender()
	if ok, _ := p.tr.Spend(p.addr, tracking.KindRevert, 1, p.now); !ok {
		t.Fatal("first spend")
	}
	f.credit(t, local, f.e1)
	r1 := f.chain(t, []*credit.Entry{f.c1, f.e1})[0]
	r, err := f.cs.AddPoolEntry(0, r1, from)
	if err != nil || creditpool.Invalid(err) || !r.Deferred || f.cs.HoldsPool(0, r1.Hash(f.h)) {
		t.Fatalf("pushed over budget: %+v %v", r, err)
	}
	// The chase checks its work (here, a strong layer the peer states),
	// then fetches it: not charged.
	fetched := creditpool.Sender{}
	if r = f.poolEntry(t, fetched, r1); r.Deferred || r.Missing || !f.cs.HoldsPool(0, r1.Hash(f.h)) {
		t.Fatalf("fetched: %+v", r)
	}
	if _, counted, err := f.cs.AddLayer(0, f.layer(t, layer.LevelPoolEntry, r1.Hash(f.h), 20)); err != nil || !counted {
		t.Fatalf("layer: %v %v", counted, err)
	}
	if f.tip(t) != r1.Hash(f.h) {
		t.Fatal("the fetched rival was not selected")
	}
}

// C7 parts 1 and 2: a pool entry naming a credit entry not held, a credit
// entry whose previous is not held and a pool entry whose previous is not
// held are each Missing, with what to fetch, never an error; given again
// after the fetch, each is taken.
func TestC7MissingDataIsFetchedNotRefused(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	ps := f.chain(t, []*credit.Entry{f.c1, f.d1}, []*credit.Entry{f.c2})
	want := func(r creditpool.Result, kind creditpool.WantKind, h hash.Hash) {
		t.Helper()
		if !r.Missing {
			t.Fatalf("not missing: %+v", r)
		}
		for _, w := range r.Want {
			if w.Kind == kind && w.Hash == h {
				return
			}
		}
		t.Fatalf("want %v %s not in %+v", kind, h.Short(), r.Want)
	}
	// A credit orphan.
	r, err := f.cs.AddCreditEntry(f.c2, local)
	if err != nil {
		t.Fatal(err)
	}
	want(r, creditpool.WantCreditEntry, f.c1.Hash(f.s))
	// A pool entry whose credit entries are not held.
	f.credit(t, local, f.c1)
	r = f.poolEntry(t, local, ps[0])
	want(r, creditpool.WantCreditEntry, f.d1.Hash(f.s))
	if f.cs.HoldsPool(0, r.Hash) {
		t.Fatal("a pool entry with missing credit entries was held")
	}
	// A pool orphan.
	f.credit(t, local, f.d1, f.c2)
	r = f.poolEntry(t, local, ps[1])
	want(r, creditpool.WantPoolEntry, ps[0].Hash(f.h))
	// Each is taken once what it waited for is held.
	for _, e := range ps {
		if r := f.poolEntry(t, local, e); r.Missing || r.Outcome != poolhist.Extended {
			t.Fatalf("after the fetch: %+v", r)
		}
	}
}

// C7 parts 3 and 5: a rival credit entry and its layers are pruned; a pool
// history heavier only because it includes that entry and those layers
// arrives; the node asks for the entry, then for its layers, and selects
// that history.
func TestC7PrunedRivalIsFetchedAgainWithItsLayers(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	m := f.e1.Hash(f.s)
	strong := f.layer(t, layer.LevelCreditEntry, m, 20)
	// Selected: P1 {C1, D1}. E1, a rival claim of credit 2, is pending
	// with a strong layer.
	f.credit(t, local, f.c1, f.d1, f.e1)
	p1 := f.chain(t, []*credit.Entry{f.c1, f.d1})[0]
	if r := f.poolEntry(t, local, p1); r.Outcome != poolhist.Extended {
		t.Fatalf("p1: %+v", r)
	}
	if _, counted, err := f.cs.AddLayer(0, strong); err != nil || !counted {
		t.Fatalf("layer on pending E1: %v %v", counted, err)
	}
	// D1 is now credit 2's head, so E1 no longer builds on it: Prune drops
	// it, and the tally forgets its layer.
	// C1 and D1 left the pending set when P1 was selected (D415), and P1
	// holds them, so only E1 leaves credit 2's chain.
	if pr := f.cs.Prune(); pr.Pending != 1 || pr.CreditEntries != 1 || pr.PoolEntries != 0 {
		t.Fatalf("pruned %+v", pr)
	}
	if f.cs.HoldsCredit(0, m) || !f.cs.Tally().Layers(layer.LevelCreditEntry, m).IsZero() {
		t.Fatal("E1 or its layer still held after Prune")
	}
	// A layer on E1 now is dropped: its target is not held (G9.2).
	if _, counted, _ := f.cs.AddLayer(0, strong); counted {
		t.Fatal("a layer on an unheld target counted")
	}
	// The rival R1 {C1, E1} arrives: it waits for E1.
	r1 := f.chain(t, []*credit.Entry{f.c1, f.e1})[0]
	r := f.poolEntry(t, local, r1)
	if !r.Missing || len(r.Want) != 1 || r.Want[0] != (creditpool.Want{Kind: creditpool.WantCreditEntry, Hash: m}) {
		t.Fatalf("rival before E1: %+v", r)
	}
	// E1 fetched: its layers are asked for again.
	cr, err := f.cs.AddCreditEntry(f.e1, creditpool.Sender{})
	if err != nil {
		t.Fatal(err)
	}
	asked := false
	for _, w := range cr.Want {
		if w == (creditpool.Want{Kind: creditpool.WantLayers, Level: layer.LevelCreditEntry, Hash: m}) {
			asked = true
		}
	}
	if !asked {
		t.Fatalf("E1's layers not asked for again: %+v", cr.Want)
	}
	// The rival is taken in, and the asked-for layer arrives: the rival is
	// heavier and selected. A Prune in between spares it.
	if r = f.poolEntry(t, local, r1); r.Missing {
		t.Fatalf("rival after E1: %+v", r)
	}
	f.cs.Prune()
	if !f.cs.HoldsPool(0, r1.Hash(f.h)) || !f.cs.HoldsCredit(0, m) {
		t.Fatal("Prune dropped the rival before its layers arrived")
	}
	if _, counted, err := f.cs.AddLayer(0, strong); err != nil || !counted {
		t.Fatalf("E1's layer again: %v %v", counted, err)
	}
	if f.tip(t) != r1.Hash(f.h) {
		t.Fatal("the rival heavier by E1's layers was not selected")
	}
}

// AtHead gives one view of a credit at its head in the selected history.
func TestAtHead(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	f.selected(t)
	bob := f.c2.Txs[0].TID(f.h)
	err := f.cs.AtHead(1, func(v tx.View) {
		if _, ok := v.Unspent(tx.Input{TID: bob, Index: 0}); !ok {
			t.Error("bob's portion missing at credit 1's head")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
}
