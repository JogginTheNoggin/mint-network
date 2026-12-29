package poolhist_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// fixture is pool 0 of the example series (credits 0 to 3) with the
// objects of entries.json: C1 and C2 on credit 1, D1 on credit 2, and a
// rival claim E1 of credit 2.
type fixture struct {
	s          *series.Series
	h          hash.Func
	pool       hash.Hash
	t          *tally.Tally
	ph         *poolhist.Pool
	claim      *tx.Tx
	c1, c2, d1 *credit.Entry
	e1         *credit.Entry
	k          *testutil.Keys
}

func newFixture(t *testing.T) *fixture {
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
	f := &fixture{s: s, h: h, pool: pool, t: tally.New(h, 0), k: k}
	f.claim = k.Claim(1, testutil.P("alice", 100))
	f.c1 = mk(1, credit.Root(h, pool, 1), f.claim)
	f.c2 = mk(1, f.c1.Hash(s), k.Spend(1, []testutil.In{k.Out(f.claim, 0, "alice")}, testutil.P("bob", 30), testutil.P("alice2", 70)))
	f.d1 = mk(2, credit.Root(h, pool, 2), k.Claim(2, testutil.P("carol", 100)))
	f.e1 = mk(2, credit.Root(h, pool, 2), k.Claim(2, testutil.P("dave", 100)))
	var err error
	if f.ph, err = poolhist.New(s, 0, f.t); err != nil {
		t.Fatal(err)
	}
	return f
}

// build makes the pool entry after prev, given the head table at prev,
// that includes ces, from nonce start.
func (f *fixture) build(t *testing.T, heads *poolentry.Heads, prev hash.Hash, start uint64, ces ...*credit.Entry) *poolentry.Entry {
	t.Helper()
	e, _, err := poolentry.Build(context.Background(), f.s, heads, prev, ces, start, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func (f *fixture) fresh(t *testing.T) *poolentry.Heads {
	t.Helper()
	heads, err := poolentry.HeadsOf(f.s, 0)
	if err != nil {
		t.Fatal(err)
	}
	return heads
}

func (f *fixture) add(t *testing.T, e *poolentry.Entry, ces []*credit.Entry, want poolhist.Outcome) *poolhist.Switch {
	t.Helper()
	got, sw, err := f.ph.Add(e, ces)
	if err != nil || got != want {
		t.Fatalf("add: %v %v, want %v", got, err, want)
	}
	return sw
}

// layerOn grinds a layer of at least strength min on target at level v,
// adds it and tells the pool.
func (f *fixture) layerOn(t *testing.T, v layer.Level, target hash.Hash, min int) {
	t.Helper()
	l, ok := layer.GrindLeveled(f.h, v, target, 0, min, 1<<24)
	if !ok {
		t.Fatal("no layer")
	}
	if _, err := f.t.Add(l); err != nil {
		t.Fatal(err)
	}
	f.ph.Touch(v, target)
}

func (f *fixture) pool1(t *testing.T) (p1, p2 *poolentry.Entry) {
	t.Helper()
	heads := f.fresh(t)
	root := poolentry.Root(f.h, f.pool)
	p1 = f.build(t, heads, root, 0, f.c1)
	if _, _, err := poolentry.Check(f.s, heads, root, p1, []*credit.Entry{f.c1}); err != nil {
		t.Fatal(err)
	}
	p2 = f.build(t, heads, p1.Hash(f.h), 0, f.c2, f.d1)
	return p1, p2
}

func credits(f *fixture, ces ...*credit.Entry) []tally.Credit {
	var out []tally.Credit
	for _, ce := range ces {
		out = append(out, tally.Credit{Hash: ce.Hash(f.s), TIDs: ce.TIDs(f.h)})
	}
	return out
}

// Extending the selected history keeps the head table at its tip and its
// weight equal to the sum of own(p).
func TestExtend(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Known)
	if f.ph.Tip() != p2.Hash(f.h) || f.ph.Height() != 2 || f.ph.Heads().Root() != p2.HeadRoot {
		t.Fatal("tip or head table")
	}
	f.layerOn(t, layer.LevelTx, f.claim.TID(f.h), 4)
	want := f.t.History([]tally.Pool{
		{Hash: p1.Hash(f.h), Credits: credits(f, f.c1)},
		{Hash: p2.Hash(f.h), Credits: credits(f, f.c2, f.d1)},
	})
	if got := f.ph.Weight(); got.Cmp(want) != 0 {
		t.Fatalf("weight %v, want %v", got, want)
	}
}

// A rival forking at the pool root stays inactive until it is strictly
// heavier after the fork, then is selected; the head table follows each
// switch, and the displaced transactions are sorted in old order.
func TestSwitchAtTheRoot(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	root := poolentry.Root(f.h, f.pool)
	r1 := f.build(t, f.fresh(t), root, 0, f.e1)
	f.layerOn(t, layer.LevelPoolEntry, p2.Hash(f.h), 12) // the selected history is well ahead
	f.add(t, r1, []*credit.Entry{f.e1}, poolhist.Inactive)
	if f.ph.Reselect() != nil {
		t.Fatal("a lighter rival was selected")
	}
	f.layerOn(t, layer.LevelPoolEntry, r1.Hash(f.h), 20)
	sw := f.ph.Reselect()
	if sw == nil {
		t.Fatal("a heavier rival was not selected")
	}
	if f.ph.Tip() != r1.Hash(f.h) || f.ph.Heads().Root() != r1.HeadRoot {
		t.Fatal("tip or head table after the switch")
	}
	if sw.Fork != root || len(sw.Out) != 2 || sw.Out[0] != p2.Hash(f.h) || len(sw.In) != 1 {
		t.Fatalf("switch %+v", sw)
	}
	if len(sw.Displaced) != 3 || sw.Displaced[0] != f.c1 || sw.Displaced[1] != f.c2 || sw.Displaced[2] != f.d1 {
		t.Fatalf("displaced %d", len(sw.Displaced))
	}
	carol := f.d1.Txs[0].TID(f.h)
	sorted := poolhist.Sort(f.h, sw.Displaced,
		func(hash.Hash) bool { return false },
		func(x *tx.Tx) bool { return x.TID(f.h) != carol }) // carol's claim of credit 2 conflicts with dave's
	if len(sorted) != 3 || sorted[0].Class != poolhist.Carried || sorted[1].Class != poolhist.Carried || sorted[2].Class != poolhist.Void {
		t.Fatalf("sorted %+v", sorted)
	}
	// And back: more work on P2's history selects it again.
	f.layerOn(t, layer.LevelCreditEntry, f.c2.Hash(f.s), 22)
	if sw := f.ph.Reselect(); sw == nil || f.ph.Tip() != p2.Hash(f.h) || f.ph.Heads().Root() != p2.HeadRoot {
		t.Fatal("switch back")
	}
}

// A rival that does not extend the heads after its previous pool entry is
// refused, an unknown previous is an orphan, and neither changes anything.
func TestRefusals(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	if _, _, err := f.ph.Add(p2, []*credit.Entry{f.c2, f.d1}); err != nil {
		t.Fatal(err)
	}
	// After P1, credit 1's head is C1; an entry naming C1 again at the root
	// branch's P1 position is a rival of P2 that re-includes C1.
	heads := f.fresh(t)
	root := poolentry.Root(f.h, f.pool)
	if _, _, err := poolentry.Check(f.s, heads, root, p1, []*credit.Entry{f.c1}); err != nil {
		t.Fatal(err)
	}
	bad := f.build(t, heads, p1.Hash(f.h), 0, f.e1)
	bad.Credits[0] = f.c1.Hash(f.s) // claims C1 again: not on credit 1's head
	beforeRoot := f.ph.Heads().Root()
	if _, _, err := f.ph.Add(bad, []*credit.Entry{f.c1}); err == nil {
		t.Fatal("a pool entry off the head was taken")
	}
	if f.ph.Heads().Root() != beforeRoot || f.ph.Len() != 2 {
		t.Fatal("a refusal changed the pool")
	}
	orphan := f.build(t, f.fresh(t), f.h([]byte("unknown")), 0)
	if _, _, err := f.ph.Add(orphan, nil); !errors.Is(err, poolhist.ErrOrphan) {
		t.Fatalf("orphan: %v", err)
	}
}

// Black's C5, first test: a tid whose pending copy goes away keeps its
// layers while a kept history's credit entry still includes it.
func TestPendingTidKeepsLayersWhileIncluded(t *testing.T) {
	f := newFixture(t)
	p1, _ := f.pool1(t)
	tid := f.claim.TID(f.h)
	f.t.Hold(layer.LevelTx, tid) // pending
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.layerOn(t, layer.LevelTx, tid, 8)
	before := f.ph.Weight()
	if f.t.Release(layer.LevelTx, tid) { // the pending copy expires
		t.Fatal("forgot a tid a kept history includes")
	}
	f.ph.Touch(layer.LevelTx, tid)
	if got := f.ph.Weight(); got.Cmp(before) != 0 || f.t.Layers(layer.LevelTx, tid).IsZero() {
		t.Fatalf("weight %v, want %v", got, before)
	}
}

// Black's C5, second test: a credit entry copied into a rival history
// keeps its layers when the rival is pruned.
func TestCopiedCreditEntryKeepsLayersWhenRivalPruned(t *testing.T) {
	f := newFixture(t)
	p1, _ := f.pool1(t)
	root := poolentry.Root(f.h, f.pool)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.layerOn(t, layer.LevelPoolEntry, p1.Hash(f.h), 12)
	// A rival pool entry from the root with the same credit entry C1.
	var r1 *poolentry.Entry
	for start := uint64(1); ; start++ {
		r1 = f.build(t, f.fresh(t), root, start, f.c1)
		if r1.Hash(f.h) != p1.Hash(f.h) {
			break
		}
	}
	f.add(t, r1, []*credit.Entry{f.c1}, poolhist.Inactive)
	c1 := f.c1.Hash(f.s)
	f.layerOn(t, layer.LevelCreditEntry, c1, 8)
	if n := f.t.Holders(layer.LevelCreditEntry, c1); n != 2 {
		t.Fatalf("holders %d", n)
	}
	before := f.ph.Weight()
	if n := f.ph.Prune(0); n != 1 {
		t.Fatalf("pruned %d", n)
	}
	if f.t.Holders(layer.LevelCreditEntry, c1) != 1 || f.t.Layers(layer.LevelCreditEntry, c1).IsZero() {
		t.Fatal("C1 lost its layers when the rival was pruned")
	}
	if got := f.ph.Weight(); got.Cmp(before) != 0 {
		t.Fatalf("weight %v, want %v", got, before)
	}
	// The rival's own pool entry had one holder and is forgotten.
	if f.t.Holders(layer.LevelPoolEntry, r1.Hash(f.h)) != 0 {
		t.Fatal("pruned pool entry still held")
	}
}

// On equal weight after the fork the held history stays.
func TestTieKeepsTheHeldHistory(t *testing.T) {
	f := newFixture(t)
	root := poolentry.Root(f.h, f.pool)
	// Two empty pool entries from the root whose hashes have the same
	// strength weigh the same.
	a := f.build(t, f.fresh(t), root, 0)
	var b *poolentry.Entry
	for start := uint64(1); ; start++ {
		b = f.build(t, f.fresh(t), root, start)
		if b.Hash(f.h) != a.Hash(f.h) && b.Hash(f.h).Strength() == a.Hash(f.h).Strength() {
			break
		}
	}
	f.add(t, a, nil, poolhist.Extended)
	f.add(t, b, nil, poolhist.Inactive)
	if f.ph.Reselect() != nil || f.ph.Tip() != a.Hash(f.h) {
		t.Fatal("a tie switched")
	}
}

// Prune never drops a history heavier after its fork than the selected
// one, even with keep 0 and before Reselect has run (CREDIT-ROUND-6D).
func TestPruneKeepsAHeavierRival(t *testing.T) {
	f := newFixture(t)
	p1, _ := f.pool1(t)
	root := poolentry.Root(f.h, f.pool)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.layerOn(t, layer.LevelPoolEntry, p1.Hash(f.h), 10)
	r1 := f.build(t, f.fresh(t), root, 0, f.e1)
	f.add(t, r1, []*credit.Entry{f.e1}, poolhist.Inactive)
	f.layerOn(t, layer.LevelPoolEntry, r1.Hash(f.h), 20) // now heavier, not yet reselected
	if n := f.ph.Prune(0); n != 0 || !f.ph.Has(r1.Hash(f.h)) {
		t.Fatalf("pruned %d, a heavier rival dropped", n)
	}
	if sw := f.ph.Reselect(); sw == nil || f.ph.Tip() != r1.Hash(f.h) {
		t.Fatal("the heavier rival was not selected")
	}
}

// PruneSparing keeps a lighter rival it is told to spare, and the next
// Prune, sparing nothing, drops it (Black's C7, D254).
func TestPruneSparesWhatItIsTold(t *testing.T) {
	f := newFixture(t)
	p1, _ := f.pool1(t)
	root := poolentry.Root(f.h, f.pool)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.layerOn(t, layer.LevelPoolEntry, p1.Hash(f.h), 20)
	r1 := f.build(t, f.fresh(t), root, 0, f.e1)
	f.add(t, r1, []*credit.Entry{f.e1}, poolhist.Inactive)
	rh := r1.Hash(f.h)
	if n := f.ph.PruneSparing(0, func(ph hash.Hash) bool { return ph == rh }); n != 0 || !f.ph.Has(rh) {
		t.Fatalf("pruned %d, a spared rival dropped", n)
	}
	if n := f.ph.Prune(0); n != 1 || f.ph.Has(rh) {
		t.Fatalf("pruned %d, want the lighter rival dropped", n)
	}
}

// AddPaying asks for the roll cost before the check, and over the budget
// holds nothing and leaves the table where it stood; free again, the same
// pool entry is taken (Black's C6).
func TestAddPayingDefersOverBudget(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	root := poolentry.Root(f.h, f.pool)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	r1 := f.build(t, f.fresh(t), root, 0, f.e1)
	var asked uint64
	refuse := func(c uint64) bool { asked = c; return false }
	if _, _, err := f.ph.AddPaying(r1, []*credit.Entry{f.e1}, refuse); !errors.Is(err, poolhist.ErrOverBudget) {
		t.Fatalf("over budget: %v", err)
	}
	// Back over p2 and p1: a step for each and for each of their three
	// credit entries (ORANGE-083).
	if asked != 5 || f.ph.Has(r1.Hash(f.h)) || f.ph.RollCost(root) != 5 {
		t.Fatalf("asked %d, held %v", asked, f.ph.Has(r1.Hash(f.h)))
	}
	if out, _, err := f.ph.AddPaying(r1, []*credit.Entry{f.e1}, nil); err != nil || out != poolhist.Inactive {
		t.Fatalf("free: %v %v", out, err)
	}
}

// S8-11 (D381): a switch names the tids the new history's credit entries
// hold for the displaced credits, so a displaced transaction the rival
// holds in another credit entry is unchanged, not void.
func TestSwitchNamesTheIncludedTIDs(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	// The same claim of credit 1 in another credit entry (another nonce).
	c1, _, err := credit.Build(context.Background(), f.s, 1, credit.Root(f.h, f.pool, 1), f.c1.Txs, 1<<30, 1<<16)
	if err != nil || c1.Hash(f.s) == f.c1.Hash(f.s) {
		t.Fatalf("another credit entry: %v", err)
	}
	r1 := f.build(t, f.fresh(t), poolentry.Root(f.h, f.pool), 0, c1, f.e1)
	f.add(t, r1, []*credit.Entry{c1, f.e1}, poolhist.Inactive)
	f.layerOn(t, layer.LevelPoolEntry, r1.Hash(f.h), 20)
	sw := f.ph.Reselect()
	if sw == nil || len(sw.Displaced) != 3 {
		t.Fatalf("switch %+v", sw)
	}
	claim, spend, carol, dave := f.claim.TID(f.h), f.c2.Txs[0].TID(f.h), f.d1.Txs[0].TID(f.h), f.e1.Txs[0].TID(f.h)
	if !sw.Included[claim] || !sw.Included[dave] || sw.Included[spend] || sw.Included[carol] || len(sw.Included) != 2 {
		t.Fatalf("included %v", sw.Included)
	}
	if len(sw.Carried) != 0 || len(sw.Void) != 0 {
		t.Fatal("poolhist sorts nothing itself")
	}
}
