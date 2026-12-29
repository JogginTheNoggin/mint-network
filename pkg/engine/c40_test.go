package engine_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// C40 (Black R66 D, D369): under every rival rule an empty credit entry
// never beats a paying one, even when no rival includes a payment the
// node holds. For each rule a stranger's empty entry arrives first, and
// then carries more counted weight; the paying entry is named both times.
// Held still comes first (TestS803RivalRulesRankHeldFirst).
func TestC40AnEmptyEntryNeverBeatsAPayingOneUnderAnyRule(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	m := s.Credit(1)
	for _, rule := range creditpool.Rules {
		e, claim := shared(t, s, k)
		head := headOf(t, e, s, m)
		empty := creditOn(t, e, s, m, head, nil, 0, peerSender)
		pay := k.Spend(1, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 50))
		paying := creditOn(t, e, s, m, head, []*tx.Tx{pay}, 0, peerSender)
		if got := named(t, e, s, rule); got != paying.Hash(s) {
			t.Errorf("rule %q: the empty entry seen first was named", rule)
		}
		layerOn(t, e, s, empty.Hash(s))
		layerOn(t, e, s, empty.Hash(s))
		if got := named(t, e, s, rule); got != paying.Hash(s) {
			t.Errorf("rule %q: the empty entry with more counted weight was named", rule)
		}
	}
}
