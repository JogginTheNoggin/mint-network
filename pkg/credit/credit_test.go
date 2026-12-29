package credit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/state"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// view is one credit's state after some credit entry: its claim and its
// unspent portions (TE 2.9).
type view struct {
	claimed bool
	unspent map[tx.Input]tx.Portion
}

func (v *view) Unspent(in tx.Input) (tx.Portion, bool) { p, ok := v.unspent[in]; return p, ok }
func (v *view) Claimed(uint64) bool                    { return v.claimed }

// apply returns the state after e, which must be valid after v.
func (v *view) apply(h hash.Func, e *credit.Entry) *view {
	n := &view{claimed: v.claimed, unspent: map[tx.Input]tx.Portion{}}
	for in, p := range v.unspent {
		n.unspent[in] = p
	}
	for _, t := range e.Txs {
		if t.IsClaim() {
			n.claimed = true
		}
		for _, in := range t.Inputs {
			delete(n.unspent, in)
		}
		tid := t.TID(h)
		for i, o := range t.Outputs {
			n.unspent[tx.Input{TID: tid, Index: uint32(i)}] = tx.Portion{Serial: t.Credit.Serial, Address: o.Address, Amount: o.Amount}
		}
	}
	return n
}

// oneCredit is the series of TE 6: S = 100, pool size 1.
func oneCredit() *series.Series {
	p := testutil.ExampleParams()
	p.PoolSize, p.MinPools, p.MaxPools = 1, 8, 8
	return testutil.MustSeries(p)
}

func build(t *testing.T, s *series.Series, prev hash.Hash, txs ...*tx.Tx) (*credit.Entry, hash.Hash) {
	t.Helper()
	e, eh, err := credit.Build(context.Background(), s, 0, prev, txs, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	return e, eh
}

// TE 6, worked history of one credit: X is claimed by Alice, who pays
// Bob and Carol, Bob pays Dave, and Carol pays Frank; T5, Alice's second
// spend of the same portion, conflicts with T3.
func TestWorkedHistoryOneCredit(t *testing.T) {
	s := oneCredit()
	h := s.Hash()
	k := testutil.NewKeys(s)
	P := testutil.P
	t1 := k.Claim(0, P("A", 100))
	t2 := k.Spend(0, []testutil.In{k.Out(t1, 0, "A")}, P("B", 30), P("A2", 70))
	t3 := k.Spend(0, []testutil.In{k.Out(t2, 1, "A2")}, P("C", 20), P("A3", 50))
	t4 := k.Spend(0, []testutil.In{k.Out(t2, 0, "B")}, P("D", 30))
	t5 := k.Spend(0, []testutil.In{k.Out(t2, 1, "A2")}, P("E", 70))
	t6 := k.Spend(0, []testutil.In{k.Out(t3, 0, "C")}, P("F", 20))

	root := credit.Root(h, s.PoolID(0), 0)
	v := &view{unspent: map[tx.Input]tx.Portion{}}
	step := func(prev hash.Hash, txs ...*tx.Tx) (*credit.Entry, hash.Hash) {
		t.Helper()
		e, eh := build(t, s, prev, txs...)
		got, err := credit.Check(s, v, e)
		if err != nil || got != eh {
			t.Fatalf("entry of %d transactions: %v", len(txs), err)
		}
		v = v.apply(h, e)
		return e, eh
	}
	_, c1 := step(root, t1)
	_, c2 := step(c1, t2)
	before := v
	e3, c3 := step(c2, t3, t4) // independent: both spend T2's outputs
	if e3.Txs[0].TID(h).Compare(e3.Txs[1].TID(h)) >= 0 {
		t.Fatal("not in tid order")
	}
	step(c3, t6)

	// T5 is valid after C2 on its own, so a rival C3' holds it, but never
	// with T3.
	v = before
	step(c2, t5)
	if _, err := credit.Check(s, before, &credit.Entry{Pool: s.PoolID(0), Previous: c2, Txs: sorted(h, t3, t5)}); !errors.Is(err, credit.ErrConflict) {
		t.Fatalf("T3 and T5 together: %v", err)
	}
	// T6 spends what T3 creates, so it waits for the next entry.
	if _, _, err := credit.CheckForm(s, &credit.Entry{Pool: s.PoolID(0), Previous: c2, Txs: sorted(h, t3, t6)}); !errors.Is(err, credit.ErrDependent) {
		t.Fatalf("T3 and T6 together: %v", err)
	}
	if got := credit.Choose(h, []*tx.Tx{t3, t5, t6, t4}); len(got) != 2 || !has(h, got, t3) || !has(h, got, t4) {
		t.Fatalf("Choose kept %d", len(got))
	}
}

func sorted(h hash.Func, txs ...*tx.Tx) []*tx.Tx {
	out := credit.Choose(h, nil)
	out = append(out, txs...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].TID(h).Compare(out[j-1].TID(h)) < 0; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func has(h hash.Func, txs []*tx.Tx, t *tx.Tx) bool {
	for _, x := range txs {
		if x.TID(h) == t.TID(h) {
			return true
		}
	}
	return false
}

// TE 4.1, each rule on its own.
func TestCreditEntryRules(t *testing.T) {
	s := testutil.ExampleSeries() // pools of 4
	h := s.Hash()
	k := testutil.NewKeys(s)
	P := testutil.P
	claim := k.Claim(1, P("A", 100))
	spend := k.Spend(1, []testutil.In{k.Out(claim, 0, "A")}, P("B", 100))
	pool := s.PoolID(0)
	root := credit.Root(h, pool, 1)
	var c1 hash.Hash
	{
		e, eh := build1(t, s, 1, root, claim)
		c1 = eh
		if _, _, err := credit.CheckForm(s, e); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name string
		e    *credit.Entry
		want error
	}{
		{"empty first", &credit.Entry{Pool: pool, Serial: 1, Previous: root}, credit.ErrFirst},
		{"claim and spend first", &credit.Entry{Pool: pool, Serial: 1, Previous: root, Txs: sorted(h, claim, spend)}, credit.ErrFirst},
		{"spend first", &credit.Entry{Pool: pool, Serial: 1, Previous: root, Txs: []*tx.Tx{spend}}, credit.ErrFirst},
		{"claim later", &credit.Entry{Pool: pool, Serial: 1, Previous: c1, Txs: []*tx.Tx{claim}}, credit.ErrLateClaim},
		{"another credit", &credit.Entry{Pool: pool, Serial: 2, Previous: credit.Root(h, pool, 2), Txs: []*tx.Tx{claim}}, credit.ErrOtherCredit},
		{"another pool", &credit.Entry{Pool: s.PoolID(1), Serial: 1, Previous: root, Txs: []*tx.Tx{claim}}, credit.ErrWrongPool},
		{"past the series", &credit.Entry{Pool: pool, Serial: 99, Previous: root}, tx.ErrSerialRange},
	}
	for _, c := range cases {
		if _, _, err := credit.CheckForm(s, c.e); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
		// CheckHashed, given the entry's own hash and tids, refuses the
		// same (ORANGE-063 P2, D254).
		tids := c.e.TIDs(h)
		eh := credit.HashOf(h, c.e.Pool, c.e.Serial, c.e.Previous, tids, c.e.Nonce)
		if err := credit.CheckHashed(s, state.New(), c.e, eh, tids); !errors.Is(err, c.want) {
			t.Errorf("%s, hashed: %v, want %v", c.name, err, c.want)
		}
	}
	// An empty entry after the first is valid.
	if e, _ := build1(t, s, 1, c1); e != nil {
		if _, _, err := credit.CheckForm(s, e); err != nil {
			t.Fatalf("empty later entry: %v", err)
		}
	}
	// Out of tid order.
	a := k.Spend(1, []testutil.In{k.Out(claim, 0, "A")}, P("C", 100))
	two := sorted(h, spend, a)
	two[0], two[1] = two[1], two[0]
	if _, _, err := credit.CheckForm(s, &credit.Entry{Pool: pool, Serial: 1, Previous: c1, Txs: two}); !errors.Is(err, credit.ErrOrder) {
		t.Fatalf("out of order: %v", err)
	}
}

func build1(t *testing.T, s *series.Series, serial uint64, prev hash.Hash, txs ...*tx.Tx) (*credit.Entry, hash.Hash) {
	t.Helper()
	e, eh, err := credit.Build(context.Background(), s, serial, prev, txs, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	return e, eh
}

// The minimum entry strength holds, the nonce is always present, and the
// byte form round-trips with the hash unchanged.
func TestCreditEntryStrengthAndForm(t *testing.T) {
	p := testutil.ExampleParams()
	p.MinEntryStrength = 6
	s := testutil.MustSeries(p)
	k := testutil.NewKeys(s)
	claim := k.Claim(0, testutil.P("A", 100))
	root := credit.Root(s.Hash(), s.PoolID(0), 0)
	e, eh, err := credit.Build(context.Background(), s, 0, root, []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if eh.Strength() < 6 {
		t.Fatalf("strength %d", eh.Strength())
	}
	d, err := credit.Decode(e.Encode())
	if err != nil || d.Hash(s) != eh || len(d.Encode()) != e.Size() {
		t.Fatalf("round trip: %v", err)
	}
	e.Nonce++
	if eh2 := e.Hash(s); eh2.Strength() < 6 {
		if _, _, err := credit.CheckForm(s, e); !errors.Is(err, credit.ErrWeak) {
			t.Fatalf("weak: %v", err)
		}
	}
	// Witnesses are outside the hash.
	e.Nonce--
	e.Txs[0].Witnesses = nil
	if e.Hash(s) != eh {
		t.Fatal("the hash depends on witnesses")
	}
}
