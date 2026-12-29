package poolhist

import (
	"slices"
	"sort"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Settle is what protects a transaction its selected history includes
// (PP 7.2, G10.8, S8-06): the pool entry p that includes the credit entry
// m holding it, with own(m), from(p) and bar_X(p).
type Settle struct {
	Pool   hash.Hash
	Credit hash.Hash
	// Own is own(m): m's hash, its layers and its transactions' layers.
	Own weight.Weight
	// From is from(p): own(q) of p and every pool entry above it on the
	// selected history, the most a rival could have to beat.
	From weight.Weight
	// Bar is bar_X(p): the pool layers and pool entry hashes from p on,
	// plus own(m') of credit X's credit entries from m on, the part of
	// From a rival that drops the transaction cannot copy.
	Bar weight.Weight
	// Rival is the margin against a known rival (PP 7.3, G10.8, S8-06,
	// D393): of the held inactive histories holding a spend that
	// conflicts with the transaction, the heaviest, which is the one with
	// the least margin (lower tip hash on a tie). nil when the node holds
	// none. Rivals counts them. A rival with no conflicting spend only
	// delays the payment (PP 6.4) and is not counted. Like From and Bar,
	// it is a local read and changes no verdict (B3.28).
	Rival  *Rival
	Rivals int
}

// Rival is one known inactive history holding a spend that conflicts with
// a payment (PP 7.3): its tip, the last pool entry it shares with the
// selected history (the pool root when none), the conflicting tid (the
// lowest it holds), the selected history's weight after the fork
// (Payment) and the rival's (Weight).
type Rival struct {
	Tip, Fork, Spend hash.Hash
	Payment, Weight  weight.Weight
}

// Margin is Payment minus Weight: how far the payment is ahead of the
// rival after the fork point. behind is true when the rival is the
// heavier, and m is then how far behind (a weight is never negative). The
// selected history is never lighter after a fork than a held rival once
// the node has reselected, so behind is seen only between a layer and
// the reselect it calls for.
func (r Rival) Margin() (m weight.Weight, behind bool) {
	if r.Weight.Greater(r.Payment) {
		return r.Weight.Sub(r.Payment), true
	}
	return r.Payment.Sub(r.Weight), false
}

// Settle returns what protects transaction tid of credit serial in the
// selected history, and false when no selected pool entry includes it. It
// changes nothing. It finds p through the tid's target index and reads
// from(p) and the pool part of bar_X(p) from the branch sums, so its cost
// is the forks on the selected history times log n, never p's depth
// below the tip nor credit X's credit entries after m; the numbers are
// the walk's (RED-212, D372).
func (p *Pool) Settle(serial uint64, tid hash.Hash) (Settle, bool) {
	at, m, ok := p.selectedHolding(serial, layer.LevelTx, tid)
	if !ok {
		return Settle{}, false
	}
	from := cum(p.tip).Sub(cum(at.parent))
	var bar weight.Sum
	bar.Add(pcum(p.tip).Sub(pcum(at.parent)))
	bar.Add(xcum(p.tip, serial).Sub(xcum(at.parent, serial)))
	own := p.t.OwnCredit(m)
	st := Settle{Pool: at.hash, Credit: m.Hash, Own: own, From: from, Bar: bar.Weight()}
	st.Rival, st.Rivals = p.rival(serial, at, tid)
	return st, true
}

// spendKey is one thing a transaction spends: a portion of credit
// serial, or, for a claim, the credit itself (a credit's first credit
// entry holds exactly one claim, so two claims of one credit conflict).
type spendKey struct {
	serial uint64
	in     tx.Input
	claim  bool
}

// spender is a held pool entry holding a transaction with a spendKey.
type spender struct {
	n   *node
	tid hash.Hash
}

func spendKeys(serial uint64, t *tx.Tx) []spendKey {
	if t.IsClaim() {
		return []spendKey{{serial: serial, claim: true}}
	}
	ks := make([]spendKey, len(t.Inputs))
	for i, in := range t.Inputs {
		ks[i] = spendKey{serial: serial, in: in}
	}
	return ks
}

// indexSpends adds (add) or removes n's transactions in the spends
// index, as n is held or dropped. Each change is O(1) per spend
// (RED-216, BLUE-098).
func (p *Pool) indexSpends(n *node, add bool) {
	for i, ce := range n.entries {
		for j, t := range ce.Txs {
			sp := spender{n, n.credits[i].TIDs[j]}
			for _, k := range spendKeys(ce.Serial, t) {
				ss := p.spends[k]
				if add {
					if ss == nil {
						ss = map[spender]struct{}{}
						p.spends[k] = ss
					}
					ss[sp] = struct{}{}
					continue
				}
				delete(ss, sp)
				if len(ss) == 0 {
					delete(p.spends, k)
				}
			}
		}
	}
}

// rival returns the margin's rival for transaction tid of credit serial,
// which selected pool entry at includes, and how many held inactive
// histories hold a conflicting spend (PP 7.3, D393). It finds the
// conflicting spends through the spends index and, for each held
// history's tip, whether one is on that history, by branches; so it
// walks no pool entry of any history and stops at no depth. The
// conflicting spends are grouped by branch once, sorted by position with
// the lowest tid up to each, so each held tip looks up each branch on its
// history: the cost is the conflicting spends (log) plus the held tips
// times the forks on a history (log), not their product (RED-216,
// BLUE-098), and the answer is the pairwise one's.
func (p *Pool) rival(serial uint64, at *node, tid hash.Hash) (*Rival, int) {
	var t *tx.Tx
	for i, ce := range at.entries {
		if ce.Serial != serial {
			continue
		}
		if j := slices.Index(at.credits[i].TIDs, tid); j >= 0 {
			t = ce.Txs[j]
			break
		}
	}
	if t == nil {
		return nil, 0
	}
	onBranch := map[*branch]*branchConflicts{}
	for _, k := range spendKeys(serial, t) {
		for s := range p.spends[k] {
			// A selected pool entry never conflicts with another: the
			// head table refuses a second spend of a portion.
			if s.tid != tid && !s.n.sel {
				bc := onBranch[s.n.br]
				if bc == nil {
					bc = &branchConflicts{}
					onBranch[s.n.br] = bc
				}
				bc.add(s.n.pos, s.tid)
			}
		}
	}
	if len(onBranch) == 0 {
		return nil, 0
	}
	for _, bc := range onBranch {
		bc.done()
	}
	var best *node
	var bestW weight.Weight
	var bestSpend hash.Hash
	count := 0
	for n := range p.leaves {
		if n == p.tip {
			continue
		}
		// The lowest conflicting tid at or before n on each branch of n's
		// history: descends(n, c.n) for each conflict c, by branch.
		var spend *hash.Hash
		for y := n; y != nil; y = y.br.base {
			bc := onBranch[y.br]
			if bc == nil {
				continue
			}
			if m := bc.lowestUpTo(y.pos); m != nil && (spend == nil || m.Compare(*spend) < 0) {
				spend = m
			}
		}
		if spend == nil {
			continue
		}
		count++
		// The margin is cum(tip) − cum(n) whatever the fork, so the
		// heaviest rival in total is the one with the least margin.
		w := cum(n)
		if best == nil || w.Greater(bestW) || (w.Cmp(bestW) == 0 && n.hash.Compare(best.hash) < 0) {
			best, bestW, bestSpend = n, w, *spend
		}
	}
	if best == nil {
		return nil, 0
	}
	f := fork(p.tip, best)
	fw, fh := cum(f), p.root
	if f != nil {
		fh = f.hash
	}
	return &Rival{Tip: best.hash, Fork: fh, Spend: bestSpend, Payment: cum(p.tip).Sub(fw), Weight: bestW.Sub(fw)}, count
}

// branchConflicts are the conflicting spends on one branch: their branch
// positions in order, and the lowest tid at or before each (RED-216).
type branchConflicts struct {
	pos []int
	tid []hash.Hash
	low []hash.Hash
}

func (b *branchConflicts) add(pos int, tid hash.Hash) {
	b.pos = append(b.pos, pos)
	b.tid = append(b.tid, tid)
}

// done sorts by position and works out the running lowest tid.
func (b *branchConflicts) done() {
	idx := make([]int, len(b.pos))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(i, j int) bool { return b.pos[idx[i]] < b.pos[idx[j]] })
	pos, low := make([]int, len(idx)), make([]hash.Hash, len(idx))
	for i, k := range idx {
		pos[i], low[i] = b.pos[k], b.tid[k]
		if i > 0 && low[i-1].Compare(low[i]) < 0 {
			low[i] = low[i-1]
		}
	}
	b.pos, b.low, b.tid = pos, low, nil
}

// lowestUpTo returns the lowest tid of a conflicting spend at branch
// position pos or before, or nil for none.
func (b *branchConflicts) lowestUpTo(pos int) *hash.Hash {
	i := sort.SearchInts(b.pos, pos+1) // the first position after pos
	if i == 0 {
		return nil
	}
	return &b.low[i-1]
}

// descends reports whether a is n or a pool entry before it on n's
// history. It walks branches, not pool entries.
func descends(n, a *node) bool {
	for y := n; y != nil; y = y.br.base {
		if y.br == a.br {
			return a.pos <= y.pos
		}
	}
	return false
}

// selectedHolding returns the selected pool entry that is, or includes in
// one of credit serial's credit entries, target at level v (a tid or a
// credit entry hash), with that credit entry.
func (p *Pool) selectedHolding(serial uint64, v layer.Level, target hash.Hash) (*node, tally.Credit, bool) {
	for _, n := range p.byTarget[tkey{v, target}].nodes() {
		if n == nil || !n.sel {
			continue
		}
		for i, c := range n.credits {
			if n.entries[i].Serial != serial {
				continue
			}
			if v == layer.LevelCreditEntry && c.Hash == target {
				return n, c, true
			}
			if v == layer.LevelTx && slices.Contains(c.TIDs, target) {
				return n, c, true
			}
		}
	}
	return nil, tally.Credit{}, false
}

// settleWalk is Settle by walking the selected history from the tip down
// to p, as D371 read it: the reference the sums are tested against.
func (p *Pool) settleWalk(serial uint64, tid hash.Hash) (Settle, bool) {
	at, m, ok := p.selectedHolding(serial, layer.LevelTx, tid)
	if !ok {
		return Settle{}, false
	}
	var from, bar weight.Sum
	for x := p.tip; x != nil; x = x.parent {
		from.Add(p.t.OwnPool(x.hash, x.credits))
		bar.Add(weight.OfStrength(x.hash.Strength()))
		bar.Add(p.t.Layers(layer.LevelPoolEntry, x.hash))
		for i, c := range x.credits {
			if x.entries[i].Serial == serial {
				bar.Add(p.t.OwnCredit(c))
			}
		}
		if x == at {
			break
		}
	}
	return Settle{Pool: at.hash, Credit: m.Hash, Own: p.t.OwnCredit(m), From: from.Weight(), Bar: bar.Weight()}, true
}
