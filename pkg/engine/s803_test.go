package engine_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// named returns the credit entry e's plan of pool 0 names under rule.
func named(t *testing.T, e *engine.Engine, s *series.Series, rule creditpool.Rule) hash.Hash {
	t.Helper()
	pe, _, err := e.BuildPoolEntryBy(context.Background(), s.ID(), s.PoolID(0), rule, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if len(pe.Credits) != 1 {
		t.Fatalf("plan names %d credit entries", len(pe.Credits))
	}
	return pe.Credits[0]
}

// layerOn counts credit-entry layers on m in e until its counted weight
// is at least one layer at the series' floor.
func layerOn(t *testing.T, e *engine.Engine, s *series.Series, m hash.Hash) {
	t.Helper()
	l, ok := layer.GrindLeveled(s.Hash(), layer.LevelCreditEntry, m, 0, s.MinLayerStrength(), 1<<20)
	if !ok {
		t.Fatal("no layer")
	}
	if r, counted, err := e.AddLayer(s.ID(), s.PoolID(0), l); err != nil || !counted {
		t.Fatalf("layer: %+v %v %v", r, counted, err)
	}
}

// S8-03 (NP 10, D367): the building choice among rival credit entries on
// one head. With nothing held: transactions names the entry with more
// transactions, first-seen the one kept first, and weight the one with
// more counted layer weight (transactions breaking a tie). Once the node
// holds the first entry's payment, every rule names it, even when the
// rival carries more transactions and more weight (RED-211, D366: no rule
// lets an entry leave out a held payment). A stated weight is never read
// (RK6.3): only layers the node counted move the weight rule.
func TestS803RivalRulesRankHeldFirst(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	setup := func() (e *engine.Engine, first, second hash.Hash, pay *tx.Tx) {
		e, claim := shared(t, s, k)
		head := headOf(t, e, s, m)
		pay = k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 50))
		self := []*tx.Tx{
			k.Spend(1, []testutil.In{k.Out(claim, 1, "mallory")}, testutil.P("mallory3", 25)),
			k.Spend(1, []testutil.In{k.Out(claim, 2, "mallory2")}, testutil.P("mallory4", 25)),
		}
		a := creditOn(t, e, s, m, head, []*tx.Tx{pay}, 0, peerSender)
		b := creditOn(t, e, s, m, head, self, 0, peerSender)
		return e, a.Hash(s), b.Hash(s), pay
	}

	e, first, second, _ := setup()
	for _, c := range []struct {
		rule creditpool.Rule
		want hash.Hash
	}{
		{creditpool.RuleTransactions, second},
		{"", second}, // the default
		{creditpool.RuleFirstSeen, first},
		{creditpool.RuleWeight, second}, // no layers: transactions break the tie
	} {
		if got := named(t, e, s, c.rule); got != c.want {
			t.Errorf("rule %q named %v, want %v", c.rule, got.Short(), c.want.Short())
		}
	}
	layerOn(t, e, s, first)
	if got := named(t, e, s, creditpool.RuleWeight); got != first {
		t.Errorf("weight named %v after a counted layer on the first", got.Short())
	}
	if got := named(t, e, s, creditpool.RuleTransactions); got != second {
		t.Error("a layer moved the transactions rule")
	}

	// Held first under every rule: the rival has more transactions and
	// now the most weight.
	e, first, second, pay := setup()
	layerOn(t, e, s, second)
	layerOn(t, e, s, second)
	if _, err := e.HoldCreditTx(s.ID(), pay, false); err != nil {
		t.Fatal(err)
	}
	for _, rule := range creditpool.Rules {
		if got := named(t, e, s, rule); got != first {
			t.Errorf("rule %q named %v over the entry with the held payment", rule, got.Short())
		}
	}

	if _, _, err := e.BuildPoolEntryBy(context.Background(), s.ID(), s.PoolID(0), "heaviest", 0, 1<<20); err == nil {
		t.Error("an unknown rule was used")
	}
}

// S8-03, C9: a rule chooses only what the node builds. A node whose rule
// names the first-seen entry still takes and selects a heavier peer
// history naming the rival.
func TestS803ARuleNeverOutweighsAHeavierPeerHistory(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	a, claim := shared(t, s, k)
	b, _ := shared(t, s, k)
	head := headOf(t, a, s, m)
	pay := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 50))
	other := k.Spend(1, []testutil.In{k.Out(claim, 1, "mallory")}, testutil.P("carol", 25))

	// a names the entry with other; b's rule (first-seen) names pay's.
	peer := creditOn(t, a, s, m, head, []*tx.Tx{other}, 0, peerSender)
	peerPE := buildPool(t, a, s)
	mine := creditOn(t, b, s, m, head, []*tx.Tx{pay}, 0, creditpool.Sender{})
	creditOn(t, b, s, m, head, []*tx.Tx{other}, 0, peerSender)
	if got := named(t, b, s, creditpool.RuleFirstSeen); got != mine.Hash(s) {
		t.Fatal("b's rule does not name its first seen")
	}
	if rs, err := b.AddPoolPage(s.ID(), []*poolentry.Entry{peerPE}, peerSender); err != nil || len(rs) != 1 || rs[0].Pool.Missing {
		t.Fatalf("peer's pool entry: %+v %v", rs, err)
	}
	for i, start := 0, uint64(0); i < 64 && selected(t, b, s) != peerPE.Hash(h); i++ {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, peerPE.Hash(h), start, s.MinLayerStrength(), 1<<20)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if _, _, err := b.AddLayer(s.ID(), s.PoolID(0), l); err != nil {
			t.Fatal(err)
		}
	}
	if selected(t, b, s) != peerPE.Hash(h) || headOf(t, b, s, m) != peer.Hash(s) {
		t.Fatal("b did not select the heavier history its rule would not name")
	}
}
