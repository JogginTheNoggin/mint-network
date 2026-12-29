package engine_test

import (
	"fmt"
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

// PP 6.2's last row (S9-13, D451): a displaced transaction in a pool of a
// replaced batch version is void, since every tid names its pool_id,
// which covers the batch_id. A replaced version stays held as a rival
// (its pools still take entries and layers, for its weight), so the
// case is a pool switch inside one of its pools after the batch versions
// selected another chain.

// replaced is an engine following batch 0 of an open explicit chain whose
// batch 0 (one pool) is replaced by the issuer's rival batch 0 (two
// pools). In batch 0's pool, P1 claims credits 0 and 1; the old history
// O1 holds t0 (credit 0, a to x) and t1 (credit 1, b to y), and O2, when
// asked for, holds u (credit 1, y to z); the rival R1 holds r0 (credit 0,
// a to eve). The old history is selected; then the rival chain is.
type replaced struct {
	e         *engine.Engine
	s         *series.Series
	id, pid   hash.Hash
	old, tip  hash.Hash // batch 0's id on the replaced and the rival chain
	rival     *poolentry.Entry
	t0, t1, u *tx.Tx
}

// newReplaced builds the scenario. With withO2, u is in O2; without, u
// is held pending at O1's head instead.
func newReplaced(t *testing.T, withO2 bool) *replaced {
	t.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 1 })
	rs := testutil.MustSeries(p)
	b, err := rs.NextBatch(2, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	y := testutil.SignBatch(rs, b, "issuer")
	s := testutil.MustSeries(p)
	if _, err := s.AddRelease(x[0]); err != nil {
		t.Fatal(err)
	}
	h, id := s.Hash(), s.ID()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowBatch(id, 0, engine.MaxSections); err != nil {
		t.Fatal(err)
	}
	k := testutil.NewKeys(s)
	P := testutil.P
	pid := s.PoolID(0)
	rp := &replaced{e: e, s: s, id: id, pid: pid, old: x[0].Batch.ID(h), tip: y.Batch.ID(h)}
	c0, c1 := k.Claim(0, P("a", 100)), k.Claim(1, P("b", 100))
	m0 := propCredit(t, s, 0, credit.Root(h, pid, 0), 0, c0)
	m1 := propCredit(t, s, 1, credit.Root(h, pid, 1), 0, c1)
	rp.t0 = k.Spend(0, []testutil.In{k.Out(c0, 0, "a")}, P("x", 100))
	rp.t1 = k.Spend(1, []testutil.In{k.Out(c1, 0, "b")}, P("y", 100))
	rp.u = k.Spend(1, []testutil.In{k.Out(rp.t1, 0, "y")}, P("z", 100))
	r0 := k.Spend(0, []testutil.In{k.Out(c0, 0, "a")}, P("eve", 100))
	o0 := propCredit(t, s, 0, m0.Hash(s), 0, rp.t0)
	o1 := propCredit(t, s, 1, m1.Hash(s), 0, rp.t1)
	ou := propCredit(t, s, 1, o1.Hash(s), 0, rp.u)
	rc := propCredit(t, s, 0, m0.Hash(s), 0, r0)

	p1, at1 := propPool(t, s, heads{}, poolentry.Root(h, pid), m0, m1)
	po1, atO := propPool(t, s, at1, p1.Hash(h), o0, o1)
	pes := []*poolentry.Entry{p1, po1}
	ces := []*credit.Entry{m0, m1, o0, o1, rc}
	if withO2 {
		po2, _ := propPool(t, s, atO, po1.Hash(h), ou)
		pes, ces = append(pes, po2), append(ces, ou)
	}
	rp.rival, _ = propPool(t, s, at1, p1.Hash(h), rc)
	pes = append(pes, rp.rival)
	for _, ce := range ces {
		if _, err := e.AddCreditEntry(id, ce, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
	}
	for _, pe := range pes {
		if _, err := e.AddPoolPage(id, []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
	}
	if !withO2 {
		// O1 alone ties R1: a layer on it keeps the old history selected,
		// below the rival's later layer.
		if _, _, err := e.AddLayer(id, pid, propLayer(t, h, layer.LevelPoolEntry, po1.Hash(h), 13)); err != nil {
			t.Fatal(err)
		}
	}
	cp := rp.oldPools(t)
	if tip, _, _ := cp.Selected(0); tip != pes[len(pes)-2].Hash(h) {
		t.Fatal("the old history is not selected")
	}
	if !withO2 {
		if _, err := e.HoldCreditTx(id, rp.u, false); err != nil {
			t.Fatalf("u is not held pending: %v", err)
		}
	}
	// The rival batch, with a batch layer heavy enough that it is
	// selected and no pool layer below selects the replaced batch again.
	hd, _ := e.Versions(id)
	if _, err := hd.AddRelease(y); err != nil {
		t.Fatal(err)
	}
	if counted, _, err := hd.AddBatchLayer(propLayer(t, h, layer.LevelBatch, rp.tip, 22)); err != nil || !counted {
		t.Fatalf("batch layer: %v %v", counted, err)
	}
	if hd.Tip() != rp.tip {
		t.Fatal("the rival batch is not selected")
	}
	return rp
}

// oldPools is the credit pools of the replaced batch 0.
func (rp *replaced) oldPools(t *testing.T) *creditpool.Series {
	t.Helper()
	hd, _ := rp.e.Versions(rp.id)
	cp, ok := hd.Pools(rp.old)
	if !ok {
		t.Fatal("the replaced batch version is not held")
	}
	return cp
}

// switchRival makes the rival history of batch 0's pool heavier, a pool
// switch inside the replaced version's pool, and returns the switch.
func (rp *replaced) switchRival(t *testing.T) *poolhist.Switch {
	t.Helper()
	h := rp.s.Hash()
	r, _, err := rp.e.AddLayer(rp.id, rp.pid, propLayer(t, h, layer.LevelPoolEntry, rp.rival.Hash(h), 16))
	if err != nil {
		t.Fatal(err)
	}
	hd, _ := rp.e.Versions(rp.id)
	if hd.Tip() != rp.tip {
		t.Fatal("the pool layer selected the replaced batch again")
	}
	if tip, _, _ := rp.oldPools(t).Selected(0); tip != rp.rival.Hash(h) {
		t.Fatal("the rival history is not selected in the replaced version's pool")
	}
	if r.Pool.Switch == nil {
		t.Fatal("no switch")
	}
	return r.Pool.Switch
}

// replacedVoid checks the property: after a pool switch inside a pool of
// a replaced batch version, every displaced transaction is void, in the
// old order, and nothing of that pool is left pending (the pending u is
// let go too, and nothing is carried back into the pending set).
func replacedVoid(t *testing.T, sort classify) error {
	t.Helper()
	rp := newReplaced(t, true)
	h := rp.s.Hash()
	sw := rp.switchRival(t)
	var displaced []hash.Hash
	for _, ce := range sw.Displaced {
		for _, x := range ce.Txs {
			displaced = append(displaced, x.TID(h))
		}
	}
	want := []hash.Hash{rp.t0.TID(h), rp.t1.TID(h), rp.u.TID(h)}
	if !slices.Equal(displaced, want) {
		t.Fatalf("displaced %v, want t0, t1 and u", displaced)
	}
	carried, void := sort(t, rp.s, rp.oldPools(t), sw)
	if len(carried) != 0 || !slices.Equal(void, want) {
		return fmt.Errorf("carried %d and void %d of the 3 displaced in a replaced batch version's pool; PP 6.2 says all void", len(carried), len(void))
	}
	if n := rp.e.CreditPendingLen(rp.id); n != 0 {
		return fmt.Errorf("%d transactions of the replaced batch version's pool are pending after its switch", n)
	}
	return nil
}

func TestPropertyAReplacedBatchVersionsDisplacedTransactionsAreVoid(t *testing.T) {
	if err := replacedVoid(t, engineSorted); err != nil {
		t.Fatal(err)
	}
	// headOnlySorted sorts by the pool's head alone, as if the replaced
	// version were still the one the series runs: t1 spends a portion
	// the rival left alone, so it would be carried.
	err := replacedVoid(t, headOnlySorted)
	if err == nil {
		t.Fatal("the check passes a sort that carries a replaced batch version's transactions: it would not catch one")
	}
	t.Logf("the broken copy is caught: %v", err)
}

// The node's switch and the engine's sort agree (D451): u comes out void
// both ways. Held pending when the batch versions select the rival
// chain, u is what the node's switch lets go of and tells watchers is
// void (DropBatchPending, then emitVoid; applyVoid sets the pool's store
// aside at reload), and offering it back as displaced holds nothing.
// Included in O2 instead, u is in the Void of the later pool switch
// inside the replaced version's pool.
func TestReplacedBatchVersionNodeSwitchAndEngineSortAgree(t *testing.T) {
	a := newReplaced(t, false)
	h := a.s.Hash()
	u := a.u.TID(h)
	dropped := a.e.DropBatchPending(a.id, []hash.Hash{a.old})
	if len(dropped) != 1 || dropped[0].TID(h) != u {
		t.Fatalf("the node's switch lets go of %d pending, want u", len(dropped))
	}
	if got := a.e.RecheckCredits(a.id, nil, []*tx.Tx{a.u}); len(got) != 0 {
		t.Fatalf("offering u back dropped %d", len(got))
	}
	if n := a.e.CreditPendingLen(a.id); n != 0 {
		t.Fatalf("u is pending again after it was offered back (%d pending)", n)
	}

	b := newReplaced(t, true)
	sw := b.switchRival(t)
	if !slices.Contains(sw.Void, u) || slices.Contains(sw.Carried, u) {
		t.Fatalf("the engine's sort: u void %v, carried %v", slices.Contains(sw.Void, u), slices.Contains(sw.Carried, u))
	}
	if n := b.e.CreditPendingLen(b.id); n != 0 {
		t.Fatalf("%d pending after the engine's sort", n)
	}
}

// On the selected chain nothing changes: the same pool switch before the
// batch versions select the rival chain carries t1 and u (PP 6.2's
// carried rows) and voids t0. This is the control for the test above:
// the void comes from the replaced version, not from the scenario.
func TestReplacedBatchVersionControlOnTheSelectedChain(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 1 })
	s := testutil.MustSeries(p)
	if _, err := s.AddRelease(x[0]); err != nil {
		t.Fatal(err)
	}
	h, id := s.Hash(), s.ID()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowBatch(id, 0, engine.MaxSections); err != nil {
		t.Fatal(err)
	}
	k := testutil.NewKeys(s)
	P := testutil.P
	pid := s.PoolID(0)
	c0, c1 := k.Claim(0, P("a", 100)), k.Claim(1, P("b", 100))
	m0 := propCredit(t, s, 0, credit.Root(h, pid, 0), 0, c0)
	m1 := propCredit(t, s, 1, credit.Root(h, pid, 1), 0, c1)
	t0 := k.Spend(0, []testutil.In{k.Out(c0, 0, "a")}, P("x", 100))
	t1 := k.Spend(1, []testutil.In{k.Out(c1, 0, "b")}, P("y", 100))
	u := k.Spend(1, []testutil.In{k.Out(t1, 0, "y")}, P("z", 100))
	r0 := k.Spend(0, []testutil.In{k.Out(c0, 0, "a")}, P("eve", 100))
	o0 := propCredit(t, s, 0, m0.Hash(s), 0, t0)
	o1 := propCredit(t, s, 1, m1.Hash(s), 0, t1)
	ou := propCredit(t, s, 1, o1.Hash(s), 0, u)
	rc := propCredit(t, s, 0, m0.Hash(s), 0, r0)
	p1, at1 := propPool(t, s, heads{}, poolentry.Root(h, pid), m0, m1)
	po1, atO := propPool(t, s, at1, p1.Hash(h), o0, o1)
	po2, _ := propPool(t, s, atO, po1.Hash(h), ou)
	rv, _ := propPool(t, s, at1, p1.Hash(h), rc)
	for _, ce := range []*credit.Entry{m0, m1, o0, o1, ou, rc} {
		if _, err := e.AddCreditEntry(id, ce, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
	}
	for _, pe := range []*poolentry.Entry{p1, po1, po2, rv} {
		if _, err := e.AddPoolPage(id, []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
			t.Fatal(err)
		}
	}
	r, _, err := e.AddLayer(id, pid, propLayer(t, h, layer.LevelPoolEntry, rv.Hash(h), 16))
	if err != nil {
		t.Fatal(err)
	}
	sw := r.Pool.Switch
	if sw == nil {
		t.Fatal("no switch")
	}
	if want := []hash.Hash{t1.TID(h), u.TID(h)}; !slices.Equal(sw.Carried, want) {
		t.Fatalf("carried %v, want t1 and u", sw.Carried)
	}
	if want := []hash.Hash{t0.TID(h)}; !slices.Equal(sw.Void, want) {
		t.Fatalf("void %v, want t0", sw.Void)
	}
}
