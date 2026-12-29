package engine_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The worked examples of the Credit-series documents as tests (S9-15,
// G26.5; D437): TE 7, a pool of two credits, and PP 11, a pool of four
// with a rival. TE 6 is credit.TestWorkedHistoryOneCredit and SB 9 is
// series.TestExplicitChainSB9.
//
// The documents give weights as small whole numbers. Here one unit is
// 2^wkUnit: a weight of n is made of layers of exactly the strengths of
// n's binary digits, from wkUnit up (3 is a layer of strength wkUnit+1
// and one of wkUnit). Every real entry hash still weighs 2^its strength
// on top (G3.6), far below one unit; each expected weight adds those
// hashes exactly (wkHashes), so the checks are exact, not rounded.

const wkUnit = 14

// worked is one engine following one pool of a series, with the tools
// the worked examples use.
type worked struct {
	t     *testing.T
	s     *series.Series
	h     hash.Func
	id    hash.Hash
	k     uint64 // the pool followed
	pid   hash.Hash
	e     *engine.Engine
	keys  *testutil.Keys
	nonce map[layer.Level]map[hash.Hash]uint64 // the next nonce to try per target
}

func newWorked(t *testing.T, s *series.Series, k uint64) *worked {
	t.Helper()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowPool(s.ID(), k); err != nil {
		t.Fatal(err)
	}
	return &worked{t: t, s: s, h: s.Hash(), id: s.ID(), k: k, pid: s.PoolID(k), e: e, keys: testutil.NewKeys(s),
		nonce: map[layer.Level]map[hash.Hash]uint64{}}
}

func (w *worked) cp() *creditpool.Series {
	w.t.Helper()
	cp, ok := w.e.CreditPools(w.id)
	if !ok {
		w.t.Fatal("no credit pools")
	}
	return cp
}

// credit builds and takes in the credit entry of serial after prev
// holding txs.
func (w *worked) credit(serial uint64, prev hash.Hash, txs ...*tx.Tx) (*credit.Entry, hash.Hash) {
	w.t.Helper()
	ce, ch, err := credit.Build(context.Background(), w.s, serial, prev, txs, 0, 1)
	if err != nil {
		w.t.Fatal(err)
	}
	if _, err := w.e.AddCreditEntry(w.id, ce, creditpool.Sender{}); err != nil {
		w.t.Fatal(err)
	}
	return ce, ch
}

// root is a credit's credit_root.
func (w *worked) root(serial uint64) hash.Hash { return credit.Root(w.h, w.pid, serial) }

// heads is a head table: each credit's head after some pool entry.
type heads map[uint64]hash.Hash

// pool builds and takes in the pool entry after prev, at heads, that
// includes ces; it returns the entry, its hash and the heads after it.
func (w *worked) pool(at heads, prev hash.Hash, ces ...*credit.Entry) (*poolentry.Entry, hash.Hash, heads) {
	w.t.Helper()
	ht, err := poolentry.HeadsOf(w.s, w.k)
	if err != nil {
		w.t.Fatal(err)
	}
	for serial, head := range at {
		ht.Set(serial, head)
	}
	pe, ph, err := poolentry.Build(context.Background(), w.s, ht, prev, ces, 0, 1)
	if err != nil {
		w.t.Fatal(err)
	}
	rs, err := w.e.AddPoolPage(w.id, []*poolentry.Entry{pe}, creditpool.Sender{})
	if err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		w.t.Fatalf("pool entry: %+v %v", rs, err)
	}
	next := heads{}
	for serial, head := range at {
		next[serial] = head
	}
	for _, ce := range ces {
		next[ce.Serial] = ce.Hash(w.s)
	}
	return pe, ph, next
}

// worth adds layers at level v on target weighing exactly n units, and
// returns the history switch the last of them made, if any.
func (w *worked) worth(v layer.Level, target hash.Hash, n uint64) *poolhist.Switch {
	w.t.Helper()
	if w.nonce[v] == nil {
		w.nonce[v] = map[hash.Hash]uint64{}
	}
	var sw *poolhist.Switch
	for bit := 0; n>>bit != 0; bit++ {
		if n>>bit&1 == 0 {
			continue
		}
		want := wkUnit + bit
		for {
			l, ok := layer.GrindLeveled(w.h, v, target, w.nonce[v][target], want, 1<<30)
			if !ok {
				w.t.Fatal("no layer")
			}
			w.nonce[v][target] = l.Nonce + 1
			if l.Strength(w.h) != want {
				continue // stronger than asked: it would weigh more than its digit
			}
			r, counted, err := w.e.AddLayer(w.id, w.pid, l)
			if err != nil || !counted {
				w.t.Fatalf("layer of strength %d: counted %v, %v", want, counted, err)
			}
			if r.Pool.Switch != nil {
				sw = r.Pool.Switch
			}
			break
		}
	}
	return sw
}

// units is n units plus the weight of the entry hashes hs.
func units(n uint64, hs ...hash.Hash) weight.Weight {
	return weight.OfStrength(wkUnit).MulUint64(n).Add(wkHashes(hs...))
}

// wkHashes is the weight the entry hashes hs carry of their own.
func wkHashes(hs ...hash.Hash) weight.Weight {
	sum := weight.Zero
	for _, h := range hs {
		sum = sum.Add(weight.OfStrength(h.Strength()))
	}
	return sum
}

func (w *worked) tip() hash.Hash {
	w.t.Helper()
	tip, _, err := w.cp().Selected(w.k)
	if err != nil {
		w.t.Fatal(err)
	}
	return tip
}

// weighs checks the computed weight of the history ending at ph.
func (w *worked) weighs(what string, ph hash.Hash, want weight.Weight) {
	w.t.Helper()
	got, ok := w.cp().WeightOf(ph)
	if !ok || got.Cmp(want) != 0 {
		w.t.Fatalf("%s weighs %s, want %s", what, got, want)
	}
}

// own checks own(p) of pool entry ph.
func (w *worked) own(what string, ph hash.Hash, want weight.Weight) {
	w.t.Helper()
	got, _, ok := w.cp().PoolStat(ph)
	if !ok || got.Cmp(want) != 0 {
		w.t.Fatalf("own(%s) = %s, want %s", what, got, want)
	}
}

// holds checks the unspent portions of a credit at its head, by owner
// label.
func (w *worked) holds(serial uint64, want map[string]uint64) {
	w.t.Helper()
	hs, err := w.cp().Holdings(serial)
	if err != nil {
		w.t.Fatal(err)
	}
	got := map[hash.Hash]uint64{}
	for _, x := range hs {
		got[x.Portion.Address] += x.Portion.Amount
	}
	if len(got) != len(want) {
		w.t.Fatalf("credit %d: %d owners, want %d (%v)", serial, len(got), len(want), want)
	}
	for label, amount := range want {
		if got[w.keys.Addr(label)] != amount {
			w.t.Fatalf("credit %d: %s holds %d, want %d", serial, label, got[w.keys.Addr(label)], amount)
		}
	}
}

// tids is the tids of txs.
func (w *worked) tids(txs ...*tx.Tx) []hash.Hash {
	var out []hash.Hash
	for _, t := range txs {
		out = append(out, t.TID(w.h))
	}
	return out
}

// sorted checks how a switch sorted its displaced transactions: carried
// and void in their old order, the rest unchanged (TE 5.4, PP 6.2).
func (w *worked) sorted(sw *poolhist.Switch, unchanged, carried, void []*tx.Tx) {
	w.t.Helper()
	if sw == nil {
		w.t.Fatal("no switch")
	}
	if !slices.Equal(sw.Carried, w.tids(carried...)) {
		w.t.Fatalf("carried %v, want %v", sw.Carried, w.tids(carried...))
	}
	if !slices.Equal(sw.Void, w.tids(void...)) {
		w.t.Fatalf("void %v, want %v", sw.Void, w.tids(void...))
	}
	for _, t := range unchanged {
		if !sw.Included[t.TID(w.h)] {
			w.t.Fatalf("%v is not unchanged", t.TID(w.h))
		}
	}
}

// poolOfTwo is the series of TE 7: S = 100, pool size 2.
func poolOfTwo(t *testing.T) *series.Series {
	t.Helper()
	p := testutil.ExampleParams()
	p.PoolSize, p.MinPools, p.MaxPools = 2, 4, 4
	return testutil.MustSeries(p)
}

// TE 7, worked history of a pool of two credits: X0 and X1 share one pool
// chain and keep their own credit chains. Alice's second spend of her
// claim, U5, goes into a rival Q2x that copies Pat's W2 unchanged; the
// rival overtakes, U3 is void, U4 never leaves the selected history, and
// U6's credit entry W3 can be included as it is on the rival.
func TestWorkedHistoryPoolOfTwoCreditsTE7(t *testing.T) {
	w := newWorked(t, poolOfTwo(t), 0)
	k, P := w.keys, testutil.P
	u1 := k.Claim(0, P("A", 100))
	u2 := k.Claim(1, P("P", 100))
	u3 := k.Spend(0, []testutil.In{k.Out(u1, 0, "A")}, P("B", 60), P("A2", 40))
	u4 := k.Spend(1, []testutil.In{k.Out(u2, 0, "P")}, P("Q", 30), P("P2", 70))
	u5 := k.Spend(0, []testutil.In{k.Out(u1, 0, "A")}, P("E", 100))
	u6 := k.Spend(1, []testutil.In{k.Out(u4, 0, "Q")}, P("R", 30))
	cr, lp := layer.LevelCreditEntry, layer.LevelPoolEntry

	// Q1: m1 and w1, in ascending credit_serial_id order; 3 pool + 1
	// credit (Alice's on m1).
	m1e, m1 := w.credit(0, w.root(0), u1)
	w1e, w1 := w.credit(1, w.root(1), u2)
	q1e, q1, at1 := w.pool(heads{}, poolentry.Root(w.h, w.pid), w1e, m1e)
	if !slices.Equal(q1e.Credits, []hash.Hash{m1, w1}) {
		t.Fatal("Q1 does not hold m1 then w1")
	}
	w.worth(lp, q1, 3)
	w.worth(cr, m1, 1)
	w.own("Q1", q1, units(4, q1, m1, w1))
	if w.tip() != q1 {
		t.Fatal("Q1 not selected")
	}
	w.weighs("Q1", q1, units(4, q1, m1, w1))
	w.holds(0, map[string]uint64{"A": 100})
	w.holds(1, map[string]uint64{"P": 100})

	// Q2: m2 and w2; 2 pool + 1 credit (Quinn's on w2).
	m2e, m2 := w.credit(0, m1, u3)
	w2e, w2 := w.credit(1, w1, u4)
	w.worth(cr, w2, 1)
	_, q2, at2 := w.pool(at1, q1, m2e, w2e)
	w.worth(lp, q2, 2)
	w.own("Q2", q2, units(3, q2, m2, w2))
	w.weighs("Q1, Q2", q2, units(7, q1, m1, w1, q2, m2, w2))
	w.holds(0, map[string]uint64{"B": 60, "A2": 40})
	w.holds(1, map[string]uint64{"Q": 30, "P2": 70})

	// U5 spends what U3 spends in the selected history: not held.
	if _, err := w.e.HoldCreditTx(w.id, u5, false); !errors.Is(err, mempool.ErrInvalid) {
		t.Fatalf("U5 after Q2: %v", err)
	}

	// Q3: w3 alone (U6 spends what U4 made, so it waited); 0 pool + 1
	// credit (Rae's on w3).
	w3e, w3 := w.credit(1, w2, u6)
	w.worth(cr, w3, 1)
	_, q3, _ := w.pool(at2, q2, w3e)
	w.own("Q3", q3, units(1, q3, w3))
	selected := units(8, q1, m1, w1, q2, m2, w2, q3, w3)
	w.weighs("Q1 to Q3", q3, selected)
	w.holds(1, map[string]uint64{"P2": 70, "R": 30})

	// The rival Q2x on q1 holds Eve's spend on X0 and copies W2: w2's
	// credit layer counts for it too. 4 + 1 = 5 against 8.
	m2xe, m2x := w.credit(0, m1, u5)
	_, q2x, at2x := w.pool(at1, q1, m2xe, w2e)
	w.own("Q2x", q2x, units(1, q2x, m2x, w2))
	w.weighs("the rival", q2x, units(5, q1, m1, w1, q2x, m2x, w2))
	if w.tip() != q3 {
		t.Fatal("the lighter rival was selected")
	}

	// Pool layers worth 4 on q2x: 9 against 8, so N switches.
	sw := w.worth(lp, q2x, 4)
	if w.tip() != q2x {
		t.Fatal("the heavier rival was not selected")
	}
	w.weighs("the rival", q2x, units(9, q1, m1, w1, q2x, m2x, w2))
	// TE 7.4: U3 is void (it conflicts with U5); U4 is unchanged (W2 is in
	// Q2x); U6 goes back to waiting, valid at X1's head.
	w.sorted(sw, []*tx.Tx{u4}, []*tx.Tx{u6}, []*tx.Tx{u3})
	w.holds(0, map[string]uint64{"E": 100})
	w.holds(1, map[string]uint64{"Q": 30, "P2": 70})
	// W3's previous is still X1's head, so W3 is included as it is, with
	// Rae's credit layer, in the next pool entry on q2x; only its pool
	// level weight starts again.
	_, q4, _ := w.pool(at2x, q2x, w3e)
	if w.tip() != q4 {
		t.Fatal("W3 unchanged on q2x does not extend the rival")
	}
	w.own("the pool entry on q2x holding W3", q4, units(1, q4, w3))
	w.holds(1, map[string]uint64{"P2": 70, "R": 30})
}

// PP 11, worked example: pool 1 (credits 4 to 7) of the example series
// (S = 100, P = 4, batch 0 of 2 pools). The document counts each credit
// entry's hash as weighing 1 and each pool part as its layers and own hash
// together; here each such 1 is a credit entry layer worth 1 and each pool
// part is pool layers of its worth (real hashes add their own small
// weight on top, counted exactly).
func TestWorkedExamplePoolOfFourWithARivalPP11(t *testing.T) {
	s := testutil.ExampleSeries()
	if s.PoolSize() != 4 || s.PoolCount() != 2 {
		t.Fatalf("the example series has pools of %d, %d pools", s.PoolSize(), s.PoolCount())
	}
	w := newWorked(t, s, 1)
	if first, last := s.PoolRange(1); first != 4 || last != 7 {
		t.Fatalf("pool 1 holds %d to %d", first, last)
	}
	k, P := w.keys, testutil.P
	t1 := k.Claim(4, P("alice", 100))
	t2 := k.Claim(5, P("bob", 100))
	t3 := k.Spend(4, []testutil.In{k.Out(t1, 0, "alice")}, P("carol", 30), P("alice2", 70))
	t4 := k.Spend(5, []testutil.In{k.Out(t2, 0, "bob")}, P("dan", 40), P("bob2", 60))
	t5 := k.Spend(4, []testutil.In{k.Out(t3, 0, "carol")}, P("erin", 30))
	t6 := k.Spend(5, []testutil.In{k.Out(t4, 0, "dan")}, P("frank", 15), P("dan2", 25))
	t7 := k.Spend(5, []testutil.In{k.Out(t6, 0, "frank")}, P("gina", 15))
	t3r := k.Spend(4, []testutil.In{k.Out(t1, 0, "alice")}, P("alice-own", 100))
	cr, lp := layer.LevelCreditEntry, layer.LevelPoolEntry
	ce := func(serial uint64, prev hash.Hash, txs ...*tx.Tx) (*credit.Entry, hash.Hash) {
		e, eh := w.credit(serial, prev, txs...)
		w.worth(cr, eh, 1) // the document's credit entry hash, worth 1
		return e, eh
	}

	// 11.2: P1 {m4.1, m5.1}, pool part 16: own 18.
	m41e, m41 := ce(4, w.root(4), t1)
	m51e, m51 := ce(5, w.root(5), t2)
	p1e, p1, at1 := w.pool(heads{}, poolentry.Root(w.h, w.pid), m51e, m41e)
	if !slices.Equal(p1e.Credits, []hash.Hash{m41, m51}) {
		t.Fatal("P1 does not hold m4.1 then m5.1")
	}
	w.worth(lp, p1, 16)
	w.own("P1", p1, units(18, p1, m41, m51))
	w.holds(4, map[string]uint64{"alice": 100})
	w.holds(5, map[string]uint64{"bob": 100})

	// P2 {m4.2, m5.2}: Carol's layer worth 4 on m4.2 (own 5); pool part
	// 8: own 14.
	m42e, m42 := ce(4, m41, t3)
	w.worth(cr, m42, 4)
	m52e, m52 := ce(5, m51, t4)
	_, p2, at2 := w.pool(at1, p1, m42e, m52e)
	w.worth(lp, p2, 8)
	w.own("P2", p2, units(14, p2, m42, m52))
	w.holds(4, map[string]uint64{"alice2": 70, "carol": 30})
	w.holds(5, map[string]uint64{"bob2": 60, "dan": 40})

	// P3 {m4.3, m5.3}: T7 spends what T6 makes, so it cannot share m5.3;
	// pool part 4: own 6.
	m43e, m43 := ce(4, m42, t5)
	if _, _, err := credit.CheckForm(s, &credit.Entry{Pool: w.pid, Serial: 5, Previous: m52, Txs: wkByTID(w.h, t6, t7)}); !errors.Is(err, credit.ErrDependent) {
		t.Fatalf("T6 and T7 in one credit entry: %v", err)
	}
	m53e, m53 := ce(5, m52, t6)
	_, p3, at3 := w.pool(at2, p2, m43e, m53e)
	w.worth(lp, p3, 4)
	w.own("P3", p3, units(6, p3, m43, m53))
	w.holds(4, map[string]uint64{"alice2": 70, "erin": 30})
	w.holds(5, map[string]uint64{"bob2": 60, "dan2": 25, "frank": 15})

	// P4 {m5.4}: pool part 2: own 3. The history weighs 41.
	m54e, m54 := ce(5, m53, t7)
	_, p4, _ := w.pool(at3, p3, m54e)
	w.worth(lp, p4, 2)
	w.own("P4", p4, units(3, p4, m54))
	if w.tip() != p4 {
		t.Fatal("P4 not selected")
	}
	all := []hash.Hash{p1, m41, m51, p2, m42, m52, p3, m43, m53, p4, m54}
	w.weighs("P1 to P4", p4, units(41, all...))
	w.holds(5, map[string]uint64{"bob2": 60, "dan2": 25, "gina": 15})
	cp := w.cp()
	for serial, want := range map[uint64]hash.Hash{4: m43, 5: m54, 6: w.root(6), 7: w.root(7)} {
		if got, err := cp.Head(serial); err != nil || got != want {
			t.Fatalf("credit %d's head %v, want %v (%v)", serial, got, want, err)
		}
	}

	// 11.3: what each receiver sees, from(p) and the bar for its credit.
	for _, c := range []struct {
		name      string
		t         *tx.Tx
		pool, ent hash.Hash
		from, bar weight.Weight
	}{
		{"T3, Alice to Carol", t3, p2, m42, units(23, p2, m42, m52, p3, m43, m53, p4, m54), units(20, p2, p3, p4, m42, m43)},
		{"T4, Bob to Dan", t4, p2, m52, units(23, p2, m42, m52, p3, m43, m53, p4, m54), units(17, p2, p3, p4, m52, m53, m54)},
		{"T5, Carol to Erin", t5, p3, m43, units(9, p3, m43, m53, p4, m54), units(7, p3, p4, m43)},
		{"T6, Dan to Frank", t6, p3, m53, units(9, p3, m43, m53, p4, m54), units(8, p3, p4, m53, m54)},
		{"T7, Frank to Gina", t7, p4, m54, units(3, p4, m54), units(3, p4, m54)},
	} {
		st, err := cp.Settlement(c.t.Credit.Serial, c.t.TID(w.h))
		if err != nil || !st.Selected || st.Pool != c.pool || st.Credit != c.ent {
			t.Fatalf("%s: %+v %v", c.name, st, err)
		}
		if st.From.Cmp(c.from) != 0 || st.Bar.Cmp(c.bar) != 0 {
			t.Fatalf("%s: from %s bar %s, want %s and %s", c.name, st.From, st.Bar, c.from, c.bar)
		}
	}

	// 11.4: the rival R2 on P1 holds r4.2 (T3') alone. Its pool part
	// grows to 24 in steps: at 16 it is lighter, at 20 its 21 is past the
	// bar for credit 4 (20) but not the 23 after P1, so nothing switches;
	// at 24 its 25 beats 23.
	r42e, r42 := ce(4, m41, t3r)
	_, r2, atR2 := w.pool(at1, p1, r42e)
	for _, step := range []uint64{16, 4} {
		if sw := w.worth(lp, r2, step); sw != nil || w.tip() != p4 {
			t.Fatalf("the rival switched at pool part %d", step)
		}
	}
	w.own("R2 at a pool part of 20", r2, units(21, r2, r42))
	sw := w.worth(lp, r2, 4)
	if w.tip() != r2 {
		t.Fatal("the rival at 25 against 23 was not selected")
	}
	w.own("R2", r2, units(25, r2, r42))
	w.weighs("P1, R2", r2, units(43, p1, m41, m51, r2, r42))

	// 11.5: T3 and T5 are void, T4, T6 and T7 carried, in their old order.
	w.sorted(sw, nil, []*tx.Tx{t4, t6, t7}, []*tx.Tx{t3, t5})
	w.holds(4, map[string]uint64{"alice-own": 100})
	w.holds(5, map[string]uint64{"bob": 100})

	// 11.6: R3, R4 and R5 put m5.2, m5.3 and m5.4 back, unchanged, one
	// pool entry each.
	_, r3, atR3 := w.pool(atR2, r2, m52e)
	_, r4, atR4 := w.pool(atR3, r3, m53e)
	_, r5, _ := w.pool(atR4, r4, m54e)
	if w.tip() != r5 {
		t.Fatal("R3 to R5 do not extend the rival")
	}
	w.holds(4, map[string]uint64{"alice-own": 100})
	w.holds(5, map[string]uint64{"bob2": 60, "dan2": 25, "gina": 15})
	// Gina's bar is R5's pool part (no layers yet) plus own(m5.4), 1.
	st, err := cp.Settlement(5, t7.TID(w.h))
	if err != nil || !st.Selected || st.Pool != r5 || st.Credit != m54 || st.Bar.Cmp(units(1, r5, m54)) != 0 {
		t.Fatalf("Gina after R5: %+v %v", st, err)
	}
}

// wkByTID is txs in ascending tid order, as a credit entry holds them.
func wkByTID(h hash.Func, txs ...*tx.Tx) []*tx.Tx {
	out := slices.Clone(txs)
	slices.SortFunc(out, func(a, b *tx.Tx) int { return a.TID(h).Compare(b.TID(h)) })
	return out
}
