package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S9-28 (D522, D523): a rival claim on the credit path reaches every
// node by push and by ask, at the default, with no pool-wide type sent.
//
// a, b and c are at the default, in a line a-b-c, and hold the same
// history of three pool entries, the first naming the claim of credit
// first to alice. No regular check runs (an hour off), so only a push
// carries anything. a builds the rival claim (node.BuildCreditOn): the
// claim of first to mallory, a credit entry on the credit's root, and a
// pool entry on the pool root naming it. b takes both pushed from a and c
// takes both passed on by b; all keep alice's history, the heavier (Black
// term 3: kept when lighter). a then adds layers at level (the rival
// claim's pool entry, or its credit entry, which count in the pool
// entries naming it, G3.6) until it is selected at a: b and c take the
// layers pushed and passed on, and select the rival claim at a's weight
// (term 3: selected when heavier). Then d, a fresh node, and e, which
// holds only alice's history, connect to c: each takes the rival claim's
// history by asking (a connect tip, D447's layered ask) and selects it
// at a's weight. No node sends a pool-wide push or request (D513's
// counter stays 0, term 2).
func s928RivalClaimReachesEveryNode(t *testing.T, cs *creditSeries, level layer.Level, edit func(*p2p.Config)) {
	t.Helper()
	ctx := context.Background()
	slow := func(c *p2p.Config) {
		if edit != nil {
			edit(c)
		}
		c.CheckEvery = time.Hour
	}
	a, b, c := cs.node(t, "a", slow), cs.node(t, "b", slow), cs.node(t, "c", slow)
	items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
	for _, tn := range []*tnode{a, b, c} {
		cs.feed(t, tn, items, tip)
	}
	b.connect(a)
	c.connect(b)
	// A push reaches only a peer verified for the series: wait for the
	// line to stand before anything is built.
	linked(t, cs, [2]*tnode{a, b}, [2]*tnode{b, c})

	root := poolentry.Root(cs.h, cs.pid)
	if par, err := a.n.Engine().BeforeClaim(cs.id, cs.run.Credit(cs.first)); err != nil || par != root {
		t.Fatalf("before alice's claim: %v (%v), want the pool root", par, err)
	}
	claim := cs.keys.Claim(cs.first, testutil.P("mallory", cs.p.Supply))
	built, err := a.n.BuildCreditOn(ctx, cs.id, cs.first, root, []*tx.Tx{claim}, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	rce, rph := built.Credit.Hash(cs.run), built.Pool.Hash(cs.h)
	for _, tn := range []*tnode{b, c} {
		deadline := time.Now().Add(15 * time.Second)
		for !holdsCreditItems(tn, cs, rce, rph) {
			if time.Now().After(deadline) {
				for _, x := range []*tnode{a, b, c} {
					ce, pe := holdsEach(x, cs, rce, rph)
					t.Logf("%s holds the credit entry %v, the pool entry %v", x.name, ce, pe)
				}
				t.Fatalf("timed out waiting for %s to take the rival claim pushed, before any check", tn.name)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	for _, tn := range []*tnode{a, b, c} {
		if got := cs.selected(tn); got != tip {
			t.Fatalf("%s selects %v, not alice's history, while the rival claim is lighter", tn.name, got)
		}
	}

	target := rph
	if level == layer.LevelCreditEntry {
		target = rce
	}
	var start uint64
	for i := 0; cs.selected(a) != rph; i++ {
		if i == 200 {
			t.Fatal("two hundred layers did not make the rival claim heavier at a")
		}
		l, _, err := a.n.WorkLeveled(ctx, cs.id, cs.pid, level, target, start, 1<<16, engine.Grind{})
		if err != nil {
			t.Fatal(err)
		}
		start = l.Nonce + 1
	}
	want := cs.poolWeightOf(a)
	for _, tn := range []*tnode{b, c} {
		eventuallyFor(t, 30*time.Second, tn.name+" to select the rival claim at a's weight, before any check", func() bool {
			return cs.selected(tn) == rph && cs.poolWeightOf(tn).Cmp(want) == 0
		}, a, b, c)
	}

	d := cs.node(t, "d", slow)
	e := cs.node(t, "e", slow)
	cs.feed(t, e, items, tip)
	d.connect(c)
	e.connect(c)
	linked(t, cs, [2]*tnode{c, d}, [2]*tnode{c, e})
	for _, tn := range []*tnode{d, e} {
		eventuallyFor(t, 30*time.Second, tn.name+" to take the rival claim by asking and select it at a's weight", func() bool {
			return cs.selected(tn) == rph && cs.poolWeightOf(tn).Cmp(want) == 0
		}, c, d, e)
		if !holdsCreditItems(tn, cs, rce, rph) {
			t.Fatalf("%s selects the rival claim but does not hold it", tn.name)
		}
	}
}

// linked waits until each pair of nodes given is connected and each
// side has verified the other for cs's series, so a push reaches it.
func linked(t *testing.T, cs *creditSeries, pairs ...[2]*tnode) {
	t.Helper()
	linkedFor(t, cs.sec, pairs...)
}

// linkedFor is linked for section sec (CO-15: in place of a fixed sleep
// after connecting, before a push).
func linkedFor(t *testing.T, sec wire.Section, pairs ...[2]*tnode) {
	t.Helper()
	var nodes []*tnode
	for _, pr := range pairs {
		nodes = append(nodes, pr[0], pr[1])
	}
	eventuallyFor(t, 15*time.Second, "the peers to be verified for the series", func() bool {
		for _, pr := range pairs {
			if !pr[0].h.Covers(pr[1].h.ID(), sec) || !pr[1].h.Covers(pr[0].h.ID(), sec) {
				return false
			}
		}
		return true
	}, nodes...)
}

// holdsCreditItems reports whether tn holds credit entry m and pool entry
// ph of cs's pool.
func holdsCreditItems(tn *tnode, cs *creditSeries, m, ph hash.Hash) bool {
	ce, pe := holdsEach(tn, cs, m, ph)
	return ce && pe
}

// holdsEach reports whether tn holds credit entry m, and pool entry ph,
// of cs's pool.
func holdsEach(tn *tnode, cs *creditSeries, m, ph hash.Hash) (bool, bool) {
	at, ok := tn.n.Engine().PoolsHolding(cs.id, cs.pid)
	if !ok {
		return false, false
	}
	_, held := at.Pools.CreditEntry(m)
	return held, at.Pools.HoldsPool(at.Index, ph)
}

// S9-28's push and ask, on both kinds of series (C46.2), with layers at
// the pool entry level and at the credit entry level.
func TestS928ARivalClaimReachesEveryNodeOnTheCreditPath(t *testing.T) {
	t.Parallel()
	for _, kind := range creditKinds {
		for _, level := range []layer.Level{layer.LevelPoolEntry, layer.LevelCreditEntry} {
			kind, level := kind, level
			t.Run("kind"+kind.suffix+"/"+level.String(), func(t *testing.T) {
				t.Parallel()
				creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
					s928RivalClaimReachesEveryNode(t, kind.series(t, 2), level, edit)
				})
			})
		}
	}
}

// S9-28 joins the whole-step test (Black term 4): on both kinds, at the
// floors and the ceilings, where
// runNode checks D513's counter for every node at the default.
func init() {
	for _, kind := range creditKinds {
		kind := kind
		step8Joins = append(step8Joins, step8Join{name: "S9-28/rival-claim-on-the-credit-path" + kind.suffix, run: func(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
			cs := kind.series(t, 2)
			cs.at = at
			var edit func(*p2p.Config)
			s928RivalClaimReachesEveryNode(t, cs, layer.LevelPoolEntry, edit)
		}})
	}
}

// S9-28 (Black term 5; C5, C7, C9): a rival claim a node pruned is
// fetched again, with its layers, on the credit path only. b holds, in
// pool 1 of the example series, alice's claim and two pool entries after
// it, eight lighter one-entry rivals from the pool root with a layer
// each, and the rival claim r (mallory's claim of the same credit, on the
// pool root) with none; two Prunes drop r past DefaultKeepInactive. a
// built r itself (node.BuildCreditOn) and counts layers on it until it is
// heavier than anything b holds. They connect, and nothing is pushed by
// hand: b fetches r again, with its credit entry and layers, and selects
// it at a's weight. At the default; no
// pool-wide message is sent or taken.
func TestS928APrunedRivalClaimIsFetchedAgainWithItsLayers(t *testing.T) {
	t.Parallel()
	s928Pruned(t)
}

func s928Pruned(t *testing.T) {
	s := exSeries
	id, h := s.ID(), s.Hash()
	const k = 1
	pid := s.PoolID(k)
	serial, _ := s.PoolRange(k)
	ctx := context.Background()
	whole := nodepolicy.Follow{Series: &id}
	edit := func(c *p2p.Config) {
		c.CheckEvery = 300 * time.Millisecond
	}
	a := startNodeWith(t, "a", s, whole, edit)
	b := startNodeWith(t, "b", s, whole, edit)
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	root := poolentry.Root(h, pid)
	var local creditpool.Sender
	takeCredit := func(tn *tnode, ce *credit.Entry) {
		t.Helper()
		if res, err := tn.n.AddCreditEntry(id, ce, local); err != nil || res.Results[0].Unknown {
			t.Fatalf("%s: credit entry: %+v %v", tn.name, res, err)
		}
	}
	take := func(tn *tnode, pes ...*poolentry.Entry) {
		t.Helper()
		for _, pe := range pes {
			if res, err := tn.n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil || res.Results[0].Unknown || res.Results[0].Pool.Missing {
				t.Fatalf("%s: pool entry: %+v %v", tn.name, res, err)
			}
		}
	}
	grind := func(tn *tnode, target hash.Hash, start uint64) uint64 {
		t.Helper()
		l, err := tn.n.Engine().GrindLeveled(ctx, id, layer.LevelPoolEntry, target, start, 1<<16, engine.Grind{})
		if err != nil {
			t.Fatal(err)
		}
		if res, err := tn.n.AddLayer(id, pid, l); err != nil || !res.Counted {
			t.Fatalf("%s: layer: %+v %v", tn.name, res, err)
		}
		return l.Nonce + 1
	}

	// Alice's claim and two pool entries after it: the selected history.
	m, _, err := credit.Build(ctx, s, serial, credit.Root(h, pid, serial), []*tx.Tx{exKeys.Claim(serial, P("alice", 100))}, 0, 1<<20)
	must(t, err)
	var sel []*poolentry.Entry
	prev := root
	for i := range 3 {
		var ces []*credit.Entry
		if i == 0 {
			ces = []*credit.Entry{m}
		}
		pe, _, err := poolentry.Build(ctx, s, heads, prev, ces, uint64(i+1)<<40, 1<<20)
		must(t, err)
		if i == 0 {
			heads.Set(serial, m.Hash(s))
		}
		sel = append(sel, pe)
		prev = pe.Hash(h)
	}
	for _, tn := range []*tnode{a, b} {
		takeCredit(tn, m)
		take(tn, sel...)
	}

	// The rival claim, built by a on the pool root (before alice's
	// claim), and taken by b as it would be pushed.
	before, err := a.n.Engine().BeforeClaim(id, s.Credit(serial))
	if err != nil || before != root {
		t.Fatalf("before alice's claim: %v (%v)", before, err)
	}
	built, err := a.n.BuildCreditOn(ctx, id, serial, root, []*tx.Tx{exKeys.Claim(serial, P("mallory", 100))}, 1<<20)
	must(t, err)
	r := built.Pool.Hash(h)
	takeCredit(b, built.Credit)
	take(b, built.Pool)

	// Eight lighter rivals with a layer each, so two Prunes drop r.
	empty, err := poolentry.HeadsOf(s, k)
	must(t, err)
	for i := range 8 {
		pe, _, err := poolentry.Build(ctx, s, empty, root, nil, uint64(100+i)<<40, 1<<20)
		must(t, err)
		take(b, pe)
		grind(b, pe.Hash(h), 0)
	}
	cp, ok := b.n.Engine().CreditPools(id)
	if !ok {
		t.Fatal("b has no credit pools")
	}
	cp.Prune() // every entry taken since the last Prune is kept once (C7)
	cp.Prune()
	if cp.HoldsPool(k, r) {
		t.Fatal("b still holds the rival claim after two Prunes: the test proves nothing")
	}

	_, bw0 := impliedTip(b, id, k)
	var start uint64
	for i := 0; ; i++ {
		if tip, w := impliedTip(a, id, k); tip == r && w.Cmp(bw0) > 0 {
			break
		}
		if i == 200 {
			t.Fatal("two hundred layers did not make the rival claim heavier at a than b's history")
		}
		start = grind(a, r, start)
	}

	b.connect(a)
	eventuallyFor(t, 2*time.Minute, "b to fetch the rival claim again and select it at a's weight", func() bool {
		at, aw := impliedTip(a, id, k)
		bt, bw := impliedTip(b, id, k)
		return at == r && bt == at && bw.Cmp(aw) == 0
	}, a, b)
	if !cp.HoldsPool(k, r) {
		t.Fatal("b selects the rival claim but does not hold it")
	}
	if _, held := cp.CreditEntry(built.Credit.Hash(s)); !held {
		t.Fatal("b selects the rival claim but does not hold its credit entry")
	}
}
