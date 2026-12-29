package p2p_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C46 (Black, CREDIT-ROUND-77D; S9-25, D445 to D447): every credit-path
// pull and answer covers an implied series (one version of each batch,
// its credit pools in the engine, D254: the default, testnet and quick
// testnet series) exactly as a series with batch versions. Before, each
// read Engine().Versions only, so for an implied series only pushes
// carried the credit path, and a node that missed them never took the
// heavier history its peers held. Each path moved has its test here on
// an implied series; the C43, C44 and S8-19 catch-up tests also run on
// one, and join the whole-step test on both kinds (creditKinds).

// creditKind is one kind of series the credit-path catch-up tests run
// on. series returns a creditSeries of at least batches batches, its pool
// items built on batch 1's pool. The joins of the whole-step test (step
// 8's, and S9-24's after it) run once per kind, the kind's suffix on
// each name.
type creditKind struct {
	suffix string
	series func(t *testing.T, batches int) *creditSeries
	// swept is the kind's series for a case that waits for the regular
	// check's sweep to come back to a pool turned away (C44 path 2): on
	// an implied series, the small copy, whose sweep walks 32 pools, not
	// 1,024 (D474). Nil: series.
	swept func(t *testing.T, batches int) *creditSeries
}

// creditKinds: a series with batch versions (an open explicit chain of
// one-pool batches, as before), and an implied series (a test copy of
// the testnet series, C46.2).
var creditKinds = []creditKind{
	{suffix: "", series: newCreditSeriesN},
	{suffix: "/implied", series: func(t *testing.T, batches int) *creditSeries {
		cs := newImpliedCreditSeries(t)
		if n := cs.run.Batches(); uint64(batches) > n {
			t.Fatalf("the implied series has %d batches, %d asked", n, batches)
		}
		return cs
	}, swept: func(t *testing.T, batches int) *creditSeries {
		cs := newSmallImpliedCreditSeries(t)
		if n := cs.run.Batches(); uint64(batches) > n {
			t.Fatalf("the small implied series has %d batches, %d asked", n, batches)
		}
		return cs
	}},
}

// sweptSeries is kind's series for a case that waits for the sweep.
func (k creditKind) sweptSeries(t *testing.T, batches int) *creditSeries {
	if k.swept != nil {
		return k.swept(t, batches)
	}
	return k.series(t, batches)
}

// impliedParams is a test copy of the testnet series: its shape (32
// batches of 32 pools of 32 credits, every batch's fields following, so
// no releases and no batch versions), with its floors lowered so a test
// builds entries and grinds layers at once. Only the floors differ, and
// they are in the id, so it is its own series.
func impliedParams() series.Params {
	p := series.Testnet()
	p.MinLayerStrength, p.MinEntryStrength = 0, 0
	return p
}

// smallImpliedParams is impliedParams with 8 batches of 4 pools (32
// pools of 32 credits, not 1,024 pools): still implied, every batch's
// fields following, so no releases and no batch versions, and its pools
// in the engine's credit pools. C44's turned-away case runs on it
// (D474): the pool turned away is taken only by the regular check's
// sweep, which walks every pool of an implied series at the ask pace
// (D446), so on the testnet's shape the test waited about 2 minutes for
// the sweep to come round, and checked nothing more by it.
func smallImpliedParams() series.Params {
	p := impliedParams()
	p.MinPools, p.MaxPools, p.MaxBatches = 4, 4, 8
	return p
}

// newImpliedCreditSeries is newCreditSeries on the implied series
// impliedParams, its pool items built on batch 1's pool.
func newImpliedCreditSeries(t *testing.T) *creditSeries {
	t.Helper()
	return newImpliedCreditSeriesOf(t, impliedParams())
}

// newSmallImpliedCreditSeries is newImpliedCreditSeries on
// smallImpliedParams.
func newSmallImpliedCreditSeries(t *testing.T) *creditSeries {
	t.Helper()
	return newImpliedCreditSeriesOf(t, smallImpliedParams())
}

// newImpliedCreditSeriesOf is newCreditSeries on the implied series p.
func newImpliedCreditSeriesOf(t *testing.T, p series.Params) *creditSeries {
	t.Helper()
	run, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	cs := &creditSeries{p: p, run: run, id: run.ID(), h: run.Hash(), sec: wire.SeriesSection(p.Issuer, run.ID())}
	cs.keys = testutil.NewKeys(run)
	return cs.inBatch(1)
}

// The built-in series and the test copy are implied: a node holds their
// credit pools and no batch versions (what Black checked for S9-25), so
// the tests below run on the kind the built-in series are.
func TestC46TheBuiltInSeriesAndTheTestCopyAreImplied(t *testing.T) {
	for _, c := range []struct {
		name string
		p    series.Params
	}{
		{"default", series.Reserve()},
		{"testnet", series.Testnet()},
		{"quick testnet", series.QuickTestnet()},
		{"test copy", impliedParams()},
		{"small test copy", smallImpliedParams()},
	} {
		s := testutil.MustSeries(c.p)
		e := engine.New(engine.DefaultConfig())
		e.AddSeries(s)
		if _, ok := e.Versions(s.ID()); ok {
			t.Errorf("%s: has batch versions", c.name)
		}
		if _, ok := e.CreditPools(s.ID()); !ok {
			t.Errorf("%s: has no credit pools", c.name)
		}
		home, ok := e.PoolHome(s.ID())
		if !ok {
			t.Fatalf("%s: no pool home", c.name)
		}
		if _, ok := home.Versions(); ok {
			t.Errorf("%s: the pool home has versions", c.name)
		}
		second := c.p.MaxPools + 1 // batch 1's second pool (every batch has MaxPools)
		pid := s.PoolID(second)
		at, ok := e.PoolsHolding(s.ID(), pid)
		b1, _ := s.BatchID(1)
		if !ok || at.Index != second || at.Batch != b1 {
			t.Errorf("%s: pool %d held at %d of batch %s (%v), want %d of batch 1 (%s)", c.name, second, at.Index, at.Batch.Short(), ok, second, b1.Short())
		}
		rs := home.Ranges()
		if len(rs) != 1 || rs[0].Start != 0 || rs[0].Count != s.PoolCount() {
			t.Errorf("%s: ranges %+v, want one of every pool (%d)", c.name, rs, s.PoolCount())
		}
		if id, ok := home.PoolID(rs[0], second); !ok || id != pid {
			t.Errorf("%s: pool %d's id from the range is %s", c.name, second, id.Short())
		}
	}
}

// featsC46 lists weight asks and extensions, and no stated entry
// weights, so items come as their own types, not as stated items.
var featsC46 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.WeightAskVersion}}

// impliedHolder starts node a following the implied series whole and
// feeds it a history of n pool entries, each with a credit entry, in
// batch 1's pool. It returns a, the history's items and its tip.
func impliedHolder(t *testing.T, n int, edit func(*p2p.Config)) (*creditSeries, *tnode, []item, hash.Hash) {
	t.Helper()
	cs := newImpliedCreditSeries(t)
	a := cs.node(t, "a", edit)
	items, tip := cs.chain(t, cs.first, "alice", n, true, 1)
	cs.feed(t, a, items, tip)
	return cs, a, items, tip
}

// Answers (weightask.go, extension.go, creditask.go): a node holding a
// history of an implied series answers a weight ask with its stated
// weight and top tip, an extension ask from the pool root with the whole
// history, and a credit ask for a pool entry and a credit entry with
// them. Before, each answered "not held" or nothing.
func TestC46AnImpliedSeriesIsAnswered(t *testing.T) {
	t.Parallel()
	cs, a, items, tip := impliedHolder(t, 4, func(c *p2p.Config) { c.TopK = 2 })
	r := dialRawWith(t, a, []wire.Section{cs.sec}, featsC46)
	verified(t, a, r)

	// A weight ask.
	body := wire.WeightAsk{K: 2, Pool: cs.pid}.Encode()
	rid := wire.RequestID(wire.TypeWeightAsk, cs.sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightAsk, Section: cs.sec, RequestID: rid}, Body: body})
	var rep wire.WeightReply
	for deadline := time.Now().Add(10 * time.Second); ; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no weight reply: %v", err)
		}
		if m.Type == wire.TypeWeightReply && m.RequestID == rid {
			if rep, err = wire.DecodeWeightReply(m.Body); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	stated, _ := weight.FromBytes(rep.Stated)
	if rep.Status != wire.WeightHeld || stated.IsZero() {
		t.Fatalf("weight reply %d stating %s, want held and above zero", rep.Status, stated)
	}

	// An extension ask from the pool root.
	pes, ces, _, xr := askExt(t, r, cs.sec, wire.ExtensionAsk{Variant: wire.ExtWithCredits, Pool: cs.pid, Anchor: poolentry.Root(cs.h, cs.pid)})
	if xr.Status != wire.ExtFollows || len(pes) != 4 || ces != 4 {
		t.Fatalf("extension reply %d with %d pool entries and %d credit entries, want the 4 and 4 of the history", xr.Status, len(pes), ces)
	}
	if last, err := poolentry.Decode(pes[len(pes)-1]); err != nil || last.Hash(cs.h) != tip {
		t.Fatalf("the extension does not end at the tip: %v", err)
	}

	// A credit ask for the tip and its credit entry.
	ce, err := credit.Decode(items[len(items)-2].body)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		kind uint8
		x    hash.Hash
		want wire.Type
	}{
		{wire.AskPoolEntries, tip, wire.TypePoolEntry},
		{wire.AskCreditEntries, ce.Hash(cs.run), wire.TypeCreditEntry},
	} {
		body := wire.CreditAsk{Kind: c.kind, Hashes: []hash.Hash{c.x}}.Encode()
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditAsk, Section: cs.sec, RequestID: wire.RequestID(wire.TypeCreditAsk, cs.sec, body)}, Body: body})
		got := false
		for deadline := time.Now().Add(10 * time.Second); !got; {
			m, _, err := r.readUntil(deadline)
			if err != nil {
				t.Fatalf("credit ask kind %d not answered: %v", c.kind, err)
			}
			got = m.Type == c.want
		}
	}
}

// Connect tips (catchup.go, sendTips): a peer that connects to a node
// holding a history of an implied series is sent the pool's tip.
func TestC46AnImpliedSeriesTipIsSentOnConnect(t *testing.T) {
	t.Parallel()
	cs, a, _, tip := impliedHolder(t, 3, nil)
	r := dialRawWith(t, a, []wire.Section{cs.sec}, featsC46)
	for deadline := time.Now().Add(15 * time.Second); ; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no tip sent on connect: %v", err)
		}
		if m.Type != wire.TypePoolEntry {
			continue
		}
		if pe, err := poolentry.Decode(m.Body); err == nil && pe.Hash(cs.h) == tip {
			return
		}
	}
}

// S8-19 catch-up on an implied series (twin of
// TestS819TwoNodesWithoutPoolWideSyncASeries, part 1): a holds four
// pools' histories, in batches 1 to 4, with layers on each tip's credit
// entry. b, empty, connects once with nothing pushed after, and takes
// every history and layer: connect tips, credit asks and layer asks on
// an implied series.
func TestC46AnEmptyNodeTakesAnImpliedSeries(t *testing.T) {
	t.Parallel()
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		impliedSeriesTaken(t, newImpliedCreditSeries(t), edit)
	})
}

// impliedSeriesTaken is the test above in series cs.
func impliedSeriesTaken(t *testing.T, cs *creditSeries, edit func(*p2p.Config)) {
	t.Helper()
	const pools, chainN, layersN = 4, 3, 5
	a := cs.node(t, "a", func(c *p2p.Config) {
		c.QueueLimit = 1 << 15
		generous(c)
		if edit != nil {
			edit(c)
		}
	})
	type held struct {
		cs      *creditSeries
		tip, ce hash.Hash
	}
	var hs []held
	for i := 1; i <= pools; i++ {
		pc := cs.inBatch(i)
		items, tip := pc.chain(t, pc.first, fmt.Sprintf("p%d", i), chainN, true, 1)
		pc.feed(t, a, items, tip)
		ce, err := credit.Decode(items[len(items)-2].body)
		if err != nil {
			t.Fatal(err)
		}
		hs = append(hs, held{pc, tip, ce.Hash(cs.run)})
	}
	r := dialRawWith(t, a, []wire.Section{cs.sec}, feats9)
	verified(t, a, r)
	for _, x := range hs {
		var next uint64
		for i := 0; i < layersN; i++ {
			l, ok := layer.GrindLeveled(cs.h, layer.LevelCreditEntry, x.ce, next, max(cs.run.MinLayerStrength(), 1), 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			next = l.Nonce + 1
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: cs.sec}, Body: wire.EncodeLeveled(x.cs.pid, l)})
		}
	}
	for _, x := range hs {
		eventually(t, "a to count every layer", func() bool {
			r.readUntil(time.Now().Add(time.Millisecond))
			return len(counted(a, cs.id, x.cs.pid, layer.LevelCreditEntry, x.ce)) == layersN
		})
	}
	b := cs.node(t, "b", edit)
	b.connect(a)
	for _, x := range hs {
		eventuallyFor(t, time.Minute, "b to take each pool's history", func() bool { return x.cs.selected(b) == x.tip })
		eventuallyFor(t, 30*time.Second, "b to count each tip's layers", func() bool {
			return len(counted(b, cs.id, x.cs.pid, layer.LevelCreditEntry, x.ce)) == layersN
		})
	}
}

// S8-19 rival on an implied series (twin of
// TestS819HeavierPoolHistoryInPartsIsReached, without the parts): b holds
// a lighter history of the pool, a a heavier rival from the pool root.
// b connects to a and selects the rival: the weight ask, the chase from
// b's own tip (ownTip, poolWeight), the step back to the pool root and
// the pages of the extension, on an implied series.
func TestC46AHeavierImpliedRivalIsSelected(t *testing.T) {
	t.Parallel()
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		cs := newImpliedCreditSeries(t)
		a := cs.node(t, "a", edit)
		b := cs.node(t, "b", func(c *p2p.Config) {
			c.CheckEvery = time.Second
			if edit != nil {
				edit(c)
			}
		})
		heavy, heavier := cs.chain(t, cs.first+1, "carol", 6, true, 1)
		light, lighter := cs.chain(t, cs.first, "alice", 3, true, 1)
		cs.feed(t, a, heavy, heavier)
		cs.feed(t, b, light, lighter)
		b.connect(a)
		eventuallyFor(t, time.Minute, "b to select a's heavier rival", func() bool { return cs.selected(b) == heavier })
	})
}

// S8-19 bare run on an implied series (twin of
// TestS819ALongBareRunIsTakenFromThePoolRoot): an empty node takes a run
// of 200 bare pool entries from the pool root.
func TestC46AnImpliedBareRunIsTakenFromThePoolRoot(t *testing.T) {
	t.Parallel()
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		bareRunTakenIn(t, newImpliedCreditSeries(t), 200, time.Minute, edit)
	})
}

// C43 path 1 on an implied series (TestC43PushedTipOfAnUnheldPoolIsTaken):
// a pushed tip 300 entries ahead in a pool d holds nothing of is taken,
// through the unplaced walk, and the pool is dropped from the unplaced
// pools once placed.
func TestC46AnImpliedPushedTipOfAnUnheldPoolIsTaken(t *testing.T) {
	t.Parallel()
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		pushedTipTaken(t, newImpliedCreditSeries(t), 300, 2*time.Minute, edit)
	})
}

// C43 path 2 on an implied series, past the ask bound (as
// TestC43HeavierRivalFromThePoolRootIsSelected, 4,200 entries,
// C43_JOIN). Long: skipped with -short and under the race detector.
func TestC46AnImpliedRivalFromThePoolRootIsSelected(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceOn {
		t.Skip("long: run without -short and -race")
	}
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		rivalSelected(t, newImpliedCreditSeries(t), c43Join(), edit)
	})
}

// C44 path 1 on an implied series (TestC44EveryPoolPastTheConnectTipsIsTaken):
// a holds histories in 4 pools and sends only 2 tips on connect; a fresh
// node connected once takes all 4, the other 2 found by the regular
// check's sweep of an implied series' pools. It lowers its hosts' maxTips
// (a host setting since D592, so it runs in parallel).
func TestC46EveryImpliedPoolPastTheConnectTipsIsTaken(t *testing.T) {
	t.Parallel()
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		everyPoolTaken(t, newImpliedCreditSeries(t), []int{6, 6, 6, 6}, time.Minute, withTipsMax(edit, 2))
	})
}

// C44 path 2 on an implied series (TestC44PoolTurnedAwayAtMaxUnplacedIsTaken),
// the small copy (D474). Skipped with -short: it feeds 8,400 pool
// entries.
func TestC46AnImpliedPoolTurnedAwayAtMaxUnplacedIsTaken(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("feeds 8,400 pool entries: run without -short")
	}
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		turnedAwayTaken(t, newSmallImpliedCreditSeries(t), edit)
	})
}

// The S8-19 catch-up checks above join the whole-step test on both kinds
// of series (C46.2), beside C43's and C44's.
func init() {
	for _, kind := range creditKinds {
		kind := kind
		step8Joins = append(step8Joins, step8Join{name: "S8-19/empty-node-takes-the-series" + kind.suffix, run: func(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
			cs := kind.series(t, 5)
			cs.at = at
			var edit func(*p2p.Config)
			impliedSeriesTaken(t, cs, edit)
		}}, step8Join{name: "C46/layers-on-a-held-tip" + kind.suffix, run: func(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool) {
			cs := kind.series(t, 2)
			cs.at = at
			var edit func(*p2p.Config)
			sameTipMoreLayers(t, cs, edit)
		}})
	}
}

// poolWeightOf returns tn's computed weight of its selected history of
// cs's pool, for either kind of series.
func (cs *creditSeries) poolWeightOf(tn *tnode) weight.Weight {
	at, ok := tn.n.Engine().PoolsHolding(cs.id, cs.pid)
	if !ok {
		return weight.Zero
	}
	x, err := at.Pools.Extension(at.Index, poolentry.Root(cs.h, cs.pid), 0)
	if err != nil {
		return weight.Zero
	}
	return x.Weight
}

// sameTipMoreLayers is the case the sim lane's cluster showed (D447): a
// and b hold the same history; a then counts layers on the tip while b
// is away. b connects, with nothing pushed after, and reaches a's weight
// on the tip it holds already: no entry is new to it, so only the chase
// can bring the layers.
func sameTipMoreLayers(t *testing.T, cs *creditSeries, edit func(*p2p.Config)) {
	t.Helper()
	a := cs.node(t, "a", edit)
	b := cs.node(t, "b", func(c *p2p.Config) {
		c.CheckEvery = time.Second
		if edit != nil {
			edit(c)
		}
	})
	items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
	cs.feed(t, a, items, tip)
	cs.feed(t, b, items, tip)
	r := dialRawWith(t, a, []wire.Section{cs.sec}, feats9)
	verified(t, a, r)
	var next uint64
	for i := 0; i < 3; i++ {
		l, ok := layer.GrindLeveled(cs.h, layer.LevelPoolEntry, tip, next, max(cs.run.MinLayerStrength(), 1), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		next = l.Nonce + 1
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: cs.sec}, Body: wire.EncodeLeveled(cs.pid, l)})
	}
	eventually(t, "a to count the layers on the tip", func() bool {
		r.readUntil(time.Now().Add(time.Millisecond))
		return len(counted(a, cs.id, cs.pid, layer.LevelPoolEntry, tip)) == 3
	})
	want := cs.poolWeightOf(a)
	if !want.Greater(cs.poolWeightOf(b)) {
		t.Fatal("a's layers added no weight over b's")
	}
	b.connect(a)
	eventuallyFor(t, time.Minute, "b to reach a's weight on the tip it holds", func() bool {
		return cs.selected(b) == tip && cs.poolWeightOf(b).Cmp(want) == 0
	})
}

// D447: on both kinds of series.
func TestC46LayersOnAHeldTipAreTaken(t *testing.T) {
	t.Parallel()
	for _, kind := range creditKinds {
		t.Run("kind"+kind.suffix, func(t *testing.T) {
			creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
				sameTipMoreLayers(t, kind.series(t, 2), edit)
			})
		})
	}
}
