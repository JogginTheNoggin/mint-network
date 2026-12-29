package engine_test

import (
	"context"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Property tests on the credit path (S9-13, G26.3; D436). Each property
// is a check that takes the code under test as a function, run on the
// real code (it must hold) and on a deliberately broken copy (it must
// fail), so the check is shown to catch what it is for. The head root's
// properties are in pkg/poolentry.

// poolOfEight is a series of 8 credits in one pool.
func poolOfEight(t *testing.T) *series.Series {
	t.Helper()
	p := testutil.ExampleParams()
	p.PoolSize, p.MinPools, p.MaxPools = 8, 1, 1
	return testutil.MustSeries(p)
}

// propCredit builds the credit entry of serial after prev holding txs,
// varying the nonce from start.
func propCredit(t *testing.T, s *series.Series, serial uint64, prev hash.Hash, start uint64, txs ...*tx.Tx) *credit.Entry {
	t.Helper()
	ce, _, err := credit.Build(context.Background(), s, serial, prev, txs, start, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	return ce
}

// propPool builds the pool entry after prev, at the heads given, that
// includes ces, and returns it with the heads after it.
func propPool(t *testing.T, s *series.Series, at heads, prev hash.Hash, ces ...*credit.Entry) (*poolentry.Entry, heads) {
	t.Helper()
	ht, err := poolentry.HeadsOf(s, 0)
	if err != nil {
		t.Fatal(err)
	}
	next := heads{}
	for serial, head := range at {
		ht.Set(serial, head)
		next[serial] = head
	}
	pe, _, err := poolentry.Build(context.Background(), s, ht, prev, ces, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	for _, ce := range ces {
		next[ce.Serial] = ce.Hash(s)
	}
	return pe, next
}

// propLayer is a layer of exactly strength on target at level v.
func propLayer(t *testing.T, h hash.Func, v layer.Level, target hash.Hash, strength int) layer.Leveled {
	t.Helper()
	for start := uint64(0); ; {
		l, ok := layer.GrindLeveled(h, v, target, start, strength, 1<<30)
		if !ok {
			t.Fatal("no layer")
		}
		if l.Strength(h) == strength {
			return l
		}
		start = l.Nonce + 1
	}
}

// propItem is one object a node can be given: a credit entry, a pool entry or
// a layer. A propItem not taken is false when the engine did
// not take it in for want of what it needs (C7: Missing, or a layer on a
// target it does not hold yet), so it can be given again later.
type propItem struct {
	name string
	ce   *credit.Entry
	pe   *poolentry.Entry
	l    *layer.Leveled
}

// deliver is a way of giving a node a set of objects in one order.
type deliver func(t *testing.T, s *series.Series, items []propItem) outcome

// outcome is what a node ends with: its selected tip, the weight of that
// history, every credit's head and the unspent portions of each claimed
// credit.
type outcome struct {
	tip, weight string
	heads       [8]hash.Hash
	holdings    [8]string
}

func propOutcome(t *testing.T, s *series.Series, cp *creditpool.Series) outcome {
	t.Helper()
	var o outcome
	tip, _, err := cp.Selected(0)
	if err != nil {
		t.Fatal(err)
	}
	w, _ := cp.WeightOf(tip)
	o.tip, o.weight = tip.String(), w.String()
	for serial := uint64(0); serial < 8; serial++ {
		o.heads[serial], _ = cp.Head(serial)
		hs, _ := cp.Holdings(serial)
		o.holdings[serial] = fmt.Sprint(hs)
	}
	return o
}

// takeAll gives each object once, in order, and gives again what was not
// taken until a whole pass takes nothing more: a node that keeps (or asks
// again for) what arrived before what it needs, as the chase does (C7).
func takeAll(t *testing.T, s *series.Series, items []propItem) outcome {
	return propDeliver(t, s, items, true)
}

// takeOnce is a broken copy: it gives each object once and drops what the
// node could not take yet, as a node that threw away early arrivals for
// good would.
func takeOnce(t *testing.T, s *series.Series, items []propItem) outcome {
	return propDeliver(t, s, items, false)
}

func propDeliver(t *testing.T, s *series.Series, items []propItem, again bool) outcome {
	t.Helper()
	e := newEngineFor(t, s)
	id := s.ID()
	left := slices.Clone(items)
	for {
		var next []propItem
		for _, it := range left {
			taken := false
			switch {
			case it.ce != nil:
				r, err := e.AddCreditEntry(id, it.ce, creditpool.Sender{})
				taken = err == nil && !r.Pool.Missing && !r.Unknown
			case it.pe != nil:
				rs, err := e.AddPoolPage(id, []*poolentry.Entry{it.pe}, creditpool.Sender{})
				taken = err == nil && len(rs) == 1 && !rs[0].Pool.Missing && !rs[0].Unknown
			case it.l != nil:
				_, counted, err := e.AddLayer(id, s.PoolID(0), *it.l)
				taken = err == nil && counted
			}
			if !taken {
				next = append(next, it)
			}
		}
		if !again || len(next) == len(left) {
			break
		}
		left = next
	}
	cp, _ := e.CreditPools(id)
	return propOutcome(t, s, cp)
}

// selectionScenario is the objects of a pool history and a heavier rival
// on the credit path, with layers at every level: P1 claims credits 0 to
// 2; P2 spends 0 and 1; P3 spends 2. The rival R2 on P1 spends 0
// otherwise and copies credit 1's spend; R3 on R2 is empty and carries
// the rival's weight. There are layers on P2, on credit 0's spend, on
// credit 2's spend's transaction, and on R3, and every history weighs
// differently, so no tie decides anything.
func selectionScenario(t *testing.T, s *series.Series) []propItem {
	t.Helper()
	h := s.Hash()
	k := testutil.NewKeys(s)
	pool := s.PoolID(0)
	root := func(serial uint64) hash.Hash { return credit.Root(h, pool, serial) }
	var claims, spends []*tx.Tx
	var mc, ms []*credit.Entry
	for serial := uint64(0); serial < 3; serial++ {
		owner := fmt.Sprint("owner ", serial)
		c := k.Claim(serial, testutil.P(owner, 100))
		sp := k.Spend(serial, []testutil.In{k.Out(c, 0, owner)}, testutil.P(fmt.Sprint("payee ", serial), 60), testutil.P(owner+" change", 40))
		claims, spends = append(claims, c), append(spends, sp)
		mc = append(mc, propCredit(t, s, serial, root(serial), 0, c))
		ms = append(ms, propCredit(t, s, serial, mc[serial].Hash(s), 0, sp))
	}
	rivalTx := k.Spend(0, []testutil.In{k.Out(claims[0], 0, "owner 0")}, testutil.P("rival payee", 100))
	r0 := propCredit(t, s, 0, mc[0].Hash(s), 0, rivalTx)

	p1, at1 := propPool(t, s, heads{}, poolentry.Root(h, pool), mc...)
	p2, at2 := propPool(t, s, at1, p1.Hash(h), ms[0], ms[1])
	p3, _ := propPool(t, s, at2, p2.Hash(h), ms[2])
	r2, atR := propPool(t, s, at1, p1.Hash(h), r0, ms[1])
	r3, _ := propPool(t, s, atR, r2.Hash(h))

	lay := func(v layer.Level, target hash.Hash, strength int) propItem {
		l := propLayer(t, h, v, target, strength)
		return propItem{name: fmt.Sprintf("layer %d on %v", v, target), l: &l}
	}
	items := []propItem{
		lay(layer.LevelPoolEntry, p2.Hash(h), 12),
		lay(layer.LevelCreditEntry, ms[0].Hash(s), 11),
		lay(layer.LevelTx, spends[2].TID(h), 10),
		lay(layer.LevelPoolEntry, r3.Hash(h), 14),
	}
	for i, ce := range append(append(slices.Clone(mc), ms...), r0) {
		items = append(items, propItem{name: fmt.Sprint("credit entry ", i), ce: ce})
	}
	for i, pe := range []*poolentry.Entry{p1, p2, p3, r2, r3} {
		items = append(items, propItem{name: fmt.Sprint("pool entry ", i), pe: pe})
	}
	return items
}

// sameSelectionInAnyOrder checks the property: a node given the same
// objects in any order selects the same history, with the same weight,
// heads and owners. The reference is the objects given oldest first.
func sameSelectionInAnyOrder(t *testing.T, s *series.Series, items []propItem, d deliver) error {
	t.Helper()
	inOrder := slices.Clone(items[4:])      // the entries, oldest first,
	inOrder = append(inOrder, items[:4]...) // then the layers
	want := d(t, s, inOrder)
	r := rand.New(rand.NewSource(9_13_4))
	for try := 0; try < 30; try++ {
		order := slices.Clone(items)
		r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		if got := d(t, s, order); got != want {
			return fmt.Errorf("order %d (%v first): selected %s weighing %s, want %s weighing %s", try, order[0].name, got.tip, got.weight, want.tip, want.weight)
		}
	}
	return nil
}

func TestPropertySameSelectionFromTheSameObjectsInAnyOrder(t *testing.T) {
	s := poolOfEight(t)
	items := selectionScenario(t, s)
	if err := sameSelectionInAnyOrder(t, s, items, takeAll); err != nil {
		t.Fatal(err)
	}
	// The rival is the one selected: the property is not met by a node
	// that never switches.
	o := takeAll(t, s, items)
	if r3 := items[len(items)-1].pe.Hash(s.Hash()); o.tip != r3.String() {
		t.Fatalf("selected %s, not the heavier rival", o.tip)
	}
	err := sameSelectionInAnyOrder(t, s, items, takeOnce)
	if err == nil {
		t.Fatal("the check passes a node that drops what arrives early: it would not catch one")
	}
	t.Logf("the broken copy is caught: %v", err)
}

// newEngineFor is an engine following pool 0 of s.
func newEngineFor(t *testing.T, s *series.Series) *engine.Engine {
	t.Helper()
	return newWorked(t, s, 0).e
}

// classify is a way of sorting the displaced transactions of a switch:
// it returns the carried and the void ones in their old order; the rest
// are unchanged.
type classify func(t *testing.T, s *series.Series, cp *creditpool.Series, sw *poolhist.Switch) (carried, void []hash.Hash)

// engineSorted is what the engine sorted (S8-11, D381).
func engineSorted(t *testing.T, s *series.Series, cp *creditpool.Series, sw *poolhist.Switch) ([]hash.Hash, []hash.Hash) {
	return sw.Carried, sw.Void
}

// headOnlySorted is a broken copy: it carries a displaced transaction
// only when it is valid at its credit's new head on its own, forgetting
// that a transaction spending a portion a carried one made is carried
// too.
func headOnlySorted(t *testing.T, s *series.Series, cp *creditpool.Series, sw *poolhist.Switch) (carried, void []hash.Hash) {
	h := s.Hash()
	valid := func(x *tx.Tx) bool {
		ok := false
		if err := cp.AtHead(x.Credit.Serial, func(v tx.View) {
			if x.IsClaim() {
				ok = !v.Claimed(x.Credit.Serial)
				return
			}
			ok = true
			for _, in := range x.Inputs {
				if _, held := v.Unspent(in); !held {
					ok = false
				}
			}
		}); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	for _, x := range poolhist.Sort(h, sw.Displaced, func(tid hash.Hash) bool { return sw.Included[tid] }, valid) {
		switch x.Class {
		case poolhist.Carried:
			carried = append(carried, x.Tx.TID(h))
		case poolhist.Void:
			void = append(void, x.Tx.TID(h))
		}
	}
	return carried, void
}

// pp62 is the reference: PP 6.2's table applied to the displaced
// transactions in their old order (PP 6.1). A transaction is unchanged
// when the new history holds its tid (in a credit entry it copied, or in
// another of its credit entries); void when it claims a credit the new
// history claimed, spends a portion the new history spent, or spends a
// portion a void transaction made; carried otherwise, including when it
// spends a portion a carried transaction made.
func pp62(h hash.Func, displaced []*tx.Tx, newTIDs map[hash.Hash]bool, newSpent map[tx.Input]bool, newClaimed map[uint64]bool) (unchanged, carried, void []hash.Hash) {
	isVoid := map[hash.Hash]bool{}
	for _, x := range displaced {
		tid := x.TID(h)
		bad := x.IsClaim() && newClaimed[x.Credit.Serial]
		for _, in := range x.Inputs {
			bad = bad || newSpent[in] || isVoid[in.TID]
		}
		switch {
		case newTIDs[tid]:
			unchanged = append(unchanged, tid)
		case bad:
			isVoid[tid] = true
			void = append(void, tid)
		default:
			carried = append(carried, tid)
		}
	}
	return unchanged, carried, void
}

// switchScenario is a selected history and a heavier rival after their
// shared P1 that between them meet every row of PP 6.2 but the last (a
// replaced batch version, which this does not build). P1 claims credits
// 0 to 3 (credit 0 in two portions, a1 and a2). The old history: O1 holds t0a (a1 to
// x) and t0b (a2 to y) on credit 0, t1, t2 and t3 paying on credits 1 to
// 3, and c4, a claim of credit 4; O2 holds t0c (x on) and t0d (y on).
// The rival R1 holds t0a' (a1 to eve), t1 in a credit entry of its own,
// credit 2's entry copied, and c4', another claim of credit 4.
type switchScenario struct {
	s                          *series.Series
	shared, old, rival         []*poolentry.Entry
	entries                    []*credit.Entry
	t0a, t0b, t1, t2, t3, c4   *tx.Tx
	t0c, t0d                   *tx.Tx
	newTIDs                    map[hash.Hash]bool
	newSpent                   map[tx.Input]bool
	newClaimed                 map[uint64]bool
	wantUnchanged, wantCarried []*tx.Tx
	wantVoid                   []*tx.Tx
}

func newSwitchScenario(t *testing.T) *switchScenario {
	t.Helper()
	s := poolOfEight(t)
	h := s.Hash()
	k := testutil.NewKeys(s)
	P := testutil.P
	pool := s.PoolID(0)
	root := func(serial uint64) hash.Hash { return credit.Root(h, pool, serial) }
	sc := &switchScenario{s: s}
	c0 := k.Claim(0, P("alice a1", 50), P("alice a2", 50))
	c1 := k.Claim(1, P("bob", 100))
	c2 := k.Claim(2, P("carol", 100))
	c3 := k.Claim(3, P("dave", 100))
	var mc []*credit.Entry
	for i, c := range []*tx.Tx{c0, c1, c2, c3} {
		mc = append(mc, propCredit(t, s, uint64(i), root(uint64(i)), 0, c))
	}
	sc.t0a = k.Spend(0, []testutil.In{k.Out(c0, 0, "alice a1")}, P("x", 50))
	sc.t0b = k.Spend(0, []testutil.In{k.Out(c0, 1, "alice a2")}, P("y", 50))
	sc.t1 = k.Spend(1, []testutil.In{k.Out(c1, 0, "bob")}, P("gina", 100))
	sc.t2 = k.Spend(2, []testutil.In{k.Out(c2, 0, "carol")}, P("frank", 100))
	sc.t3 = k.Spend(3, []testutil.In{k.Out(c3, 0, "dave")}, P("hank", 100))
	sc.c4 = k.Claim(4, P("erin", 100))
	sc.t0c = k.Spend(0, []testutil.In{k.Out(sc.t0a, 0, "x")}, P("z", 50))
	sc.t0d = k.Spend(0, []testutil.In{k.Out(sc.t0b, 0, "y")}, P("w", 50))
	t0r := k.Spend(0, []testutil.In{k.Out(c0, 0, "alice a1")}, P("eve", 50))
	c4r := k.Claim(4, P("ivan", 100))

	m0 := propCredit(t, s, 0, mc[0].Hash(s), 0, wkByTID(h, sc.t0a, sc.t0b)...)
	m1 := propCredit(t, s, 1, mc[1].Hash(s), 0, sc.t1)
	m2 := propCredit(t, s, 2, mc[2].Hash(s), 0, sc.t2)
	m3 := propCredit(t, s, 3, mc[3].Hash(s), 0, sc.t3)
	m4 := propCredit(t, s, 4, root(4), 0, sc.c4)
	m0b := propCredit(t, s, 0, m0.Hash(s), 0, wkByTID(h, sc.t0c, sc.t0d)...)
	r0 := propCredit(t, s, 0, mc[0].Hash(s), 0, t0r)
	r1 := propCredit(t, s, 1, mc[1].Hash(s), 1000, sc.t1) // the same transaction, another credit entry
	if r1.Hash(s) == m1.Hash(s) {
		t.Fatal("the rival's credit entry of t1 is the old one")
	}
	r4 := propCredit(t, s, 4, root(4), 0, c4r)
	sc.entries = append(mc, m0, m1, m2, m3, m4, m0b, r0, r1, r4)

	p1, at1 := propPool(t, s, heads{}, poolentry.Root(h, pool), mc...)
	o1, atO := propPool(t, s, at1, p1.Hash(h), m0, m1, m2, m3, m4)
	o2, _ := propPool(t, s, atO, o1.Hash(h), m0b)
	rv, _ := propPool(t, s, at1, p1.Hash(h), r0, r1, m2, r4)
	sc.shared, sc.old, sc.rival = []*poolentry.Entry{p1}, []*poolentry.Entry{o1, o2}, []*poolentry.Entry{rv}

	sc.newTIDs, sc.newSpent, sc.newClaimed = map[hash.Hash]bool{}, map[tx.Input]bool{}, map[uint64]bool{}
	for _, x := range []*tx.Tx{t0r, sc.t1, sc.t2, c4r} {
		sc.newTIDs[x.TID(h)] = true
		for _, in := range x.Inputs {
			sc.newSpent[in] = true
		}
		if x.IsClaim() {
			sc.newClaimed[x.Credit.Serial] = true
		}
	}
	// PP 6.2, row by row.
	// t2's credit entry is in both histories, so it is not displaced at
	// all (unchanged, row 1); t1 is displaced and unchanged (row 2).
	sc.wantUnchanged = []*tx.Tx{sc.t1}
	sc.wantCarried = []*tx.Tx{sc.t0b, sc.t3, sc.t0d} // other portion of a touched credit; untouched credit; after a carried one
	sc.wantVoid = []*tx.Tx{sc.t0a, sc.c4, sc.t0c}    // portion spent otherwise; claimed otherwise; after a void one
	return sc
}

// switchAsPP62 checks the property: after a switch, every displaced
// transaction is unchanged, carried or void exactly as PP 6.2 says, in
// the old order. It plays the scenario into an engine, makes the rival
// heavier and compares how sort sorted the switch's displaced
// transactions with the reference, which must itself give the table's
// rows.
func switchAsPP62(t *testing.T, sc *switchScenario, sort classify) error {
	t.Helper()
	s, h := sc.s, sc.s.Hash()
	e := newEngineFor(t, s)
	id := s.ID()
	for _, ce := range sc.entries {
		if _, err := e.AddCreditEntry(id, ce, creditpool.Sender{}); err != nil {
			return err
		}
	}
	for _, pe := range append(append(slices.Clone(sc.shared), sc.old...), sc.rival...) {
		if _, err := e.AddPoolPage(id, []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
			return err
		}
	}
	cp, _ := e.CreditPools(id)
	if tip, _, _ := cp.Selected(0); tip != sc.old[len(sc.old)-1].Hash(h) {
		return fmt.Errorf("the old history is not selected before the rival's layer")
	}
	r, _, err := e.AddLayer(id, s.PoolID(0), propLayer(t, h, layer.LevelPoolEntry, sc.rival[0].Hash(h), 16))
	if err != nil {
		return err
	}
	sw := r.Pool.Switch
	if sw == nil {
		return fmt.Errorf("no switch")
	}
	var displaced []*tx.Tx
	for _, ce := range sw.Displaced {
		for _, x := range ce.Txs {
			if x.TID(h) == sc.t2.TID(h) {
				return fmt.Errorf("t2, in a credit entry the rival copied, is displaced")
			}
		}
		displaced = append(displaced, ce.Txs...)
	}
	unchanged, carried, void := pp62(h, displaced, sc.newTIDs, sc.newSpent, sc.newClaimed)
	tids := func(txs []*tx.Tx) []hash.Hash {
		var out []hash.Hash
		for _, x := range txs {
			out = append(out, x.TID(h))
		}
		return out
	}
	if !slices.Equal(unchanged, tids(sc.wantUnchanged)) || !slices.Equal(carried, tids(sc.wantCarried)) || !slices.Equal(void, tids(sc.wantVoid)) {
		t.Fatalf("the reference does not give PP 6.2's rows: unchanged %v, carried %v, void %v", unchanged, carried, void)
	}
	gotCarried, gotVoid := sort(t, s, cp, sw)
	if !slices.Equal(gotCarried, carried) || !slices.Equal(gotVoid, void) {
		return fmt.Errorf("carried %v and void %v, PP 6.2 says carried %v and void %v", gotCarried, gotVoid, carried, void)
	}
	for _, tid := range unchanged {
		if !sw.Included[tid] {
			return fmt.Errorf("%v is not unchanged", tid)
		}
	}
	return nil
}

func TestPropertyASwitchSortsEachDisplacedTransactionAsPP62Says(t *testing.T) {
	sc := newSwitchScenario(t)
	if err := switchAsPP62(t, sc, engineSorted); err != nil {
		t.Fatal(err)
	}
	err := switchAsPP62(t, sc, headOnlySorted)
	if err == nil {
		t.Fatal("the check passes a sort that voids what spends a carried transaction's portion: it would not catch one")
	}
	t.Logf("the broken copy is caught: %v", err)
}
