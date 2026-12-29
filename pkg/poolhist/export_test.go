package poolhist

import (
	"slices"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// SettleWalk is the walk Settle replaced, for tests to compare against
// (RED-212).
func (p *Pool) SettleWalk(serial uint64, tid hash.Hash) (Settle, bool) {
	return p.settleWalk(serial, tid)
}

// AtTip reports whether the head table stands at the selected tip, so the
// next Heads() rolls nothing (RED-214).
func (p *Pool) AtTip() bool { return p.cur == p.tip }

// RivalPairs is the margin's rival as D393 first read it, pairing every
// conflicting spend with every held tip: the reference the branch lookup
// is tested against (RED-216). It returns the rival's tip, its spend and
// the count.
func (p *Pool) RivalPairs(serial uint64, tid hash.Hash) (tip, spend hash.Hash, count int, ok bool) {
	at, _, found := p.selectedHolding(serial, layer.LevelTx, tid)
	if !found {
		return hash.Hash{}, hash.Hash{}, 0, false
	}
	var t *tx.Tx
	for i, ce := range at.entries {
		if ce.Serial != serial {
			continue
		}
		if j := slices.Index(at.credits[i].TIDs, tid); j >= 0 {
			t = ce.Txs[j]
		}
	}
	var conflicts []spender
	for _, k := range spendKeys(serial, t) {
		for s := range p.spends[k] {
			if s.tid != tid && !s.n.sel {
				conflicts = append(conflicts, s)
			}
		}
	}
	var best *node
	var bestW weight.Weight
	var bestSpend hash.Hash
	for n := range p.leaves {
		if n == p.tip {
			continue
		}
		var sp *hash.Hash
		for i, c := range conflicts {
			if descends(n, c.n) && (sp == nil || c.tid.Compare(*sp) < 0) {
				sp = &conflicts[i].tid
			}
		}
		if sp == nil {
			continue
		}
		count++
		w := cum(n)
		if best == nil || w.Greater(bestW) || (w.Cmp(bestW) == 0 && n.hash.Compare(best.hash) < 0) {
			best, bestW, bestSpend = n, w, *sp
		}
	}
	if best == nil {
		return hash.Hash{}, hash.Hash{}, 0, true
	}
	return best.hash, bestSpend, count, true
}

// SpendersOf counts the spends index's entries, for tests that a drop
// leaves none behind (RED-216).
func (p *Pool) SpendersOf() int {
	n := 0
	for _, ss := range p.spends {
		n += len(ss)
	}
	return n
}
