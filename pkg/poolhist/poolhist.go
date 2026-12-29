// Package poolhist keeps the pool histories of one pool and selects among
// them (Credit-series step 4c-1; TE 5, PP 6; D248).
//
// A pool history is a chain of pool entries from the pool root. A Pool
// holds the selected history and the inactive ones as one tree of pool
// entries, keeps the head table at the selected tip, and records for each
// selected pool entry what it changed in the table, so a switch rolls the
// table back to the fork and forward along the rival (G8.4, G10.6).
//
// Selection (TE 5.3, G10.4): the selected history changes only to one with
// strictly more weight after the fork; on a tie the held history stays.
// There is no depth limit: a rival forking at the pool root is weighed and
// taken the same way as one forking at the tip. A history's weight is the
// sum of own(p) of its pool entries (pkg/tally). Each pool entry keeps its
// own(p), worked out again only after a layer on it, on one of its credit
// entries or on one of their tids arrives (Touch), so choosing never walks
// every layer (ORANGE-061 P6). The pool entries are kept as branches with
// a Fenwick tree each, so a history's weight, the weight after a fork and
// the fork itself cost a few steps per branch on the way, never one per
// pool entry, and Reselect looks only at the held histories' tips
// (RED-160, D249).
//
// Holders (Black's C5): a Pool holds in the tally each pool entry it keeps,
// each credit entry those include and each of their tids, once per pool
// entry that includes them, and releases them when it drops that pool
// entry. The tally forgets a target only at its last holder, so a credit
// entry copied into a rival history, or a tid also held pending, keeps its
// layers while anything the node keeps still includes it.
//
// A batch version has its own pool ids (pool_id depends on batch_id), so a
// Pool is the histories of one pool of one batch version; a pool entry of
// another version is never judged against this one's table (Black's C4).
//
// A Pool is not safe for use by many goroutines; the engine holds its lock.
package poolhist

import (
	"errors"
	"slices"
	"sort"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// ErrOrphan is a pool entry whose previous pool entry is not held. It is
// not invalid: the caller fetches the previous one and adds it first.
var ErrOrphan = errors.New("poolhist: previous pool entry not held")

// Outcome is what adding a pool entry did.
type Outcome int

// The outcomes of Add.
const (
	Known    Outcome = iota // already held; nothing changed
	Extended                // it extends the selected history
	Inactive                // it is held on an inactive history
	Switched                // its history is now selected
)

type node struct {
	hash    hash.Hash
	e       *poolentry.Entry
	entries []*credit.Entry
	credits []tally.Credit
	parent  *node // nil: the pool root
	height  uint64
	steps   uint64 // roll steps from the root: 1 + its credit entries, summed
	kids    int
	undo    poolentry.Undo // set while the head table stands at or after the node
	own     weight.Weight
	pw      weight.Weight // the pool part: weight(hash) plus the layers on it (RED-212)
	// xw[i] is own(m) of credits[i], and xi[i] its position in its
	// credit's sums on the branch (RED-212).
	xw  []weight.Weight
	xi  []int
	sel bool // on the selected history
	br  *branch
	pos int // in br, from 1
}

type tkey struct {
	level  layer.Level
	target hash.Hash
}

// Pool is the pool histories of one pool.
type Pool struct {
	s        *series.Series
	h        hash.Func
	t        *tally.Tally
	root     hash.Hash
	heads    *poolentry.Heads
	nodes    map[hash.Hash]*node
	byTarget map[tkey]targetList
	// spends indexes what each held transaction spends, so the margin
	// finds a rival's conflicting spend without walking the rival (PP 7.3,
	// S8-06, D393). Each key's spenders are a set, so a dropped pool
	// entry removes its own in O(1) (RED-216, BLUE-098).
	spends map[spendKey]map[spender]struct{}
	tip    *node              // nil: the selected history is empty
	leaves map[*node]struct{} // pool entries with no child: the held histories' tips
	// cur is where the head table stands (nil: the root). It moves only
	// when asked to, so a rival delivered one pool entry at a time is
	// checked from its own last entry, not from the selected tip and back
	// each time (ORANGE-062 P1, D250).
	cur *node
	// rivalTouched is set when a layer changes own(p) of a pool entry off
	// the selected history: only such a layer can make a rival heavier
	// after its fork, so Reselect has nothing to do until then (ORANGE-062
	// P3).
	rivalTouched bool
}

// New returns the histories of pool k of series s, holding only the pool
// root, with layers counted in t.
func New(s *series.Series, k uint64, t *tally.Tally) (*Pool, error) {
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		return nil, err
	}
	h := s.Hash()
	return &Pool{
		s: s, h: h, t: t, root: poolentry.Root(h, heads.Pool()), heads: heads,
		nodes: map[hash.Hash]*node{}, byTarget: map[tkey]targetList{}, spends: map[spendKey]map[spender]struct{}{},
		leaves: map[*node]struct{}{},
	}, nil
}

// Tip returns the selected history's last pool entry, or the pool root.
func (p *Pool) Tip() hash.Hash {
	if p.tip == nil {
		return p.root
	}
	return p.tip.hash
}

// Height returns the number of pool entries in the selected history.
func (p *Pool) Height() uint64 {
	if p.tip == nil {
		return 0
	}
	return p.tip.height
}

// Heads returns the head table at the selected tip. The caller must not
// change it.
func (p *Pool) Heads() *poolentry.Heads {
	p.moveTo(p.tip)
	return p.heads
}

// Has reports whether pool entry ph is held, selected or not.
func (p *Pool) Has(ph hash.Hash) bool { _, ok := p.nodes[ph]; return ok }

// Entry returns held pool entry ph, so a node can answer a peer that asks
// for it by hash (step 6b, D278).
func (p *Pool) Entry(ph hash.Hash) (*poolentry.Entry, bool) {
	n, ok := p.nodes[ph]
	if !ok || n.e == nil {
		return nil, false
	}
	return n.e, true
}

// Holds reports whether a pool entry this Pool keeps is, or includes,
// target at level v: the pool entry itself, a credit entry it names or a
// tid in one.
func (p *Pool) Holds(v layer.Level, target hash.Hash) bool {
	return p.byTarget[tkey{v, target}].len() > 0
}

// Len returns how many pool entries are held.
func (p *Pool) Len() int { return len(p.nodes) }

// Switch is what a change of the selected history did.
type Switch struct {
	Fork hash.Hash   // the last pool entry both histories share, or the root
	Out  []hash.Hash // pool entries no longer selected, newest first
	In   []hash.Hash // pool entries newly selected, oldest first
	// Displaced are the credit entries of Out that In does not include,
	// in the old order (oldest pool entry first, then by serial). Their
	// transactions are sorted by Sort (TE 5.4).
	Displaced []*credit.Entry
	// Included are the tids that the credit entries of In hold, for the
	// credits Displaced names: a displaced transaction among them is
	// unchanged (also in the new history), neither carried nor void (TE
	// 5.4). Set only when Displaced is not empty.
	Included map[hash.Hash]bool
	// Carried and Void sort the displaced transactions that are not
	// Included, in Displaced's order (TE 5.4): a carried one still applies
	// at its credit's new head and goes back to the pending transactions,
	// a void one no longer can. poolhist leaves them empty; the engine
	// fills them when it offers the displaced transactions back to the
	// pending transactions per credit (S8-11, D381), before anyone is told
	// of the switch.
	Carried, Void []hash.Hash
}

// Add takes in pool entry e, whose credit entries are entries in e's
// order. Each credit entry must already be valid against its own credit's
// chain (credit.Check): that depends only on the credit entries before it,
// so it holds in any history where it extends its credit's head. Add
// checks e against the head table after its previous pool entry (TE 4.2,
// rule 2 included for every credit entry, B1.6), holds it, and selects its
// history if that is now strictly heavier after the fork. On an error
// nothing changes.
func (p *Pool) Add(e *poolentry.Entry, entries []*credit.Entry) (Outcome, *Switch, error) {
	return p.AddPaying(e, entries, nil)
}

// ErrOverBudget is a pool entry whose roll cost the sender could not pay.
// It is not invalid: nothing is held, and the pool entry waits for the
// chase, which takes it in once its work is checked (Black's C6, D254).
var ErrOverBudget = errors.New("poolhist: the roll cost is over the sender's budget")

// AddPaying is Add that first asks pay for the pool entry's roll cost
// (RollCost of its previous), once it is known to be new and its previous
// held, and before it is checked: the sender pays whether it is then taken
// or refused (RED-160). When pay returns false it returns ErrOverBudget
// and changes nothing. A nil pay, or a cost of 0, is free.
func (p *Pool) AddPaying(e *poolentry.Entry, entries []*credit.Entry, pay func(cost uint64) bool) (Outcome, *Switch, error) {
	eh := e.Hash(p.h)
	if _, ok := p.nodes[eh]; ok {
		return Known, nil, nil
	}
	var parent *node
	if e.Previous != p.root {
		var ok bool
		if parent, ok = p.nodes[e.Previous]; !ok {
			return 0, nil, ErrOrphan
		}
	}
	n := &node{hash: eh, e: e, entries: entries, parent: parent}
	n.height, n.steps = height(parent)+1, stepsOf(parent)+1+uint64(len(entries))
	if pay != nil {
		if cost := p.rollCost(parent); cost > 0 && !pay(cost) {
			return 0, nil, ErrOverBudget
		}
	}
	p.moveTo(parent)
	_, u, err := poolentry.Check(p.s, p.heads, e.Previous, e, entries)
	if err != nil {
		return 0, nil, err
	}
	n.undo = u
	p.cur = n
	p.insert(n)
	if parent == p.tip {
		p.tip = n
		n.sel = true
		return Extended, nil, nil
	}
	if sw := p.consider(n); sw != nil {
		return Switched, sw, nil
	}
	return Inactive, nil, nil
}

// insert holds n and its targets.
func (p *Pool) insert(n *node) {
	n.credits = make([]tally.Credit, len(n.entries))
	for i, ce := range n.entries {
		n.credits[i] = tally.Credit{Hash: n.e.Credits[i], TIDs: ce.TIDs(p.h)}
	}
	p.nodes[n.hash] = n
	p.hold(n, tkey{layer.LevelPoolEntry, n.hash})
	for _, m := range n.credits {
		p.hold(n, tkey{layer.LevelCreditEntry, m.Hash})
		for _, tid := range m.TIDs {
			p.hold(n, tkey{layer.LevelTx, tid})
		}
	}
	p.indexSpends(n, true)
	n.own = p.t.OwnPool(n.hash, n.credits)
	n.pw = p.poolPart(n.hash)
	// Continue the parent's branch when n is its first child and the
	// parent ends it; otherwise start a branch after the parent.
	if par := n.parent; par != nil && par.kids == 0 && par.pos == len(par.br.nodes) {
		n.br = par.br
	} else {
		n.br = &branch{base: par}
	}
	n.br.nodes = append(n.br.nodes, n)
	n.pos = len(n.br.nodes)
	n.br.bit.push(n.own)
	n.br.pbit.push(n.pw)
	n.xw = make([]weight.Weight, len(n.credits))
	n.xi = make([]int, len(n.credits))
	for i, m := range n.credits {
		n.xw[i] = p.t.OwnCredit(m)
		n.xi[i] = n.br.credit(n.entries[i].Serial).push(n.pos, n.xw[i])
	}
	if n.parent != nil {
		n.parent.kids++
		delete(p.leaves, n.parent)
	}
	p.leaves[n] = struct{}{}
}

func (p *Pool) hold(n *node, k tkey) {
	p.t.Hold(k.level, k.target)
	l := p.byTarget[k]
	l.add(n)
	p.byTarget[k] = l
}

// drop releases n and its targets. n must have no children.
func (p *Pool) drop(n *node) {
	delete(p.nodes, n.hash)
	delete(p.leaves, n)
	if n.parent != nil {
		n.parent.kids--
		if n.parent.kids == 0 {
			p.leaves[n.parent] = struct{}{}
		}
	}
	// With no child, n ends its branch.
	n.br.nodes[n.pos-1] = nil
	n.br.nodes = n.br.nodes[:n.pos-1]
	n.br.bit.pop()
	n.br.pbit.pop()
	for i := len(n.credits) - 1; i >= 0; i-- {
		n.br.popCredit(n.entries[i].Serial)
	}
	p.indexSpends(n, false)
	p.release(n, tkey{layer.LevelPoolEntry, n.hash})
	for _, m := range n.credits {
		p.release(n, tkey{layer.LevelCreditEntry, m.Hash})
		for _, tid := range m.TIDs {
			p.release(n, tkey{layer.LevelTx, tid})
		}
	}
}

func (p *Pool) release(n *node, k tkey) {
	p.t.Release(k.level, k.target)
	l, ok := p.byTarget[k]
	if !ok || !l.remove(n) {
		return
	}
	if l.live == 0 {
		delete(p.byTarget, k)
	} else {
		p.byTarget[k] = l
	}
}

// Touch works out own(p) again of the pool entries that are or include
// target at level v: the caller calls it after the tally takes in a layer
// on that target, then Reselect. Each changed own(p) is added to its
// branch's sums, O(log n) each.
func (p *Pool) Touch(v layer.Level, target hash.Hash) {
	for _, n := range p.byTarget[tkey{v, target}].nodes() {
		if n == nil {
			continue // dropped
		}
		own := p.t.OwnPool(n.hash, n.credits)
		was := n.own
		c := own.Cmp(n.own)
		if c != 0 && !n.sel {
			p.rivalTouched = true
		}
		switch {
		case c > 0:
			n.br.bit.add(n.pos, own.Sub(n.own))
			n.own = own
		case c < 0:
			// A held target's layers are never forgotten, so own(p) only
			// grows; were it ever less, the branch is summed again.
			n.own = own
			n.br.bit.rebuild(n.br.nodes)
		}
		if v != layer.LevelPoolEntry {
			// A credit entry hash or a tid is in one credit entry of n, so
			// a rise in own(p) is all that credit entry's own(m) (own(p) is
			// the pool part plus each own(m)); a fall reads it again.
			i := n.holding(v, target)
			switch {
			case i < 0 || c == 0:
			case c > 0:
				xw := n.xw[i].Add(own.Sub(was))
				n.br.xs[n.entries[i].Serial].set(n.xi[i], n.xw[i], xw)
				n.xw[i] = xw
			default:
				xw := p.t.OwnCredit(n.credits[i])
				n.br.xs[n.entries[i].Serial].set(n.xi[i], n.xw[i], xw)
				n.xw[i] = xw
			}
			continue
		}
		switch pw := p.poolPart(n.hash); pw.Cmp(n.pw) {
		case 1:
			n.br.pbit.add(n.pos, pw.Sub(n.pw))
			n.pw = pw
		case -1:
			n.pw = pw
			n.br.pbit.rebuildPool(n.br.nodes)
		}
	}
}

// holding returns the index of n's credit entry that is target (v
// credit-entry) or holds it (v tx), or -1.
func (n *node) holding(v layer.Level, target hash.Hash) int {
	for i, c := range n.credits {
		if v == layer.LevelCreditEntry && c.Hash == target || v == layer.LevelTx && slices.Contains(c.TIDs, target) {
			return i
		}
	}
	return -1
}

// poolPart is a pool entry's pool part: the weight of its hash and the
// layers on it.
func (p *Pool) poolPart(ph hash.Hash) weight.Weight {
	return weight.OfStrength(ph.Strength()).Add(p.t.Layers(layer.LevelPoolEntry, ph))
}

// after returns the weight of the pool entries after fork up to tip.
func after(fork, tip *node) weight.Weight { return cum(tip).Sub(cum(fork)) }

// Weight returns the selected history's weight: the sum of own(p).
func (p *Pool) Weight() weight.Weight { return cum(p.tip) }

// WeightOf returns the weight of the history ending at pool entry ph.
func (p *Pool) WeightOf(ph hash.Hash) (weight.Weight, bool) {
	n, ok := p.nodes[ph]
	if !ok {
		return weight.Zero, false
	}
	return cum(n), true
}

// RollCost returns how many roll steps Add takes to check a pool entry
// after prev: one for each pool entry, and one for each of its credit
// entries, the head table rolls over from where it stands back to their
// fork and forward to prev (the table moves only when asked, D250); 0
// when the table stands at prev or prev is not held. It walks no pool
// entries. The engine charges it to the sender as it charges an entry's
// revert cost (RED-011, D111), so a rival deep in the past costs whoever
// sends it (RED-160), and the chase's re-takes draw it from
// p2p.chase_steps_per_second (D297). Like creditchain.RollCost, which
// counts each entry and each transaction, it counts what a roll does.
func (p *Pool) RollCost(prev hash.Hash) uint64 {
	var par *node
	if prev != p.root {
		var ok bool
		if par, ok = p.nodes[prev]; !ok {
			return 0
		}
	}
	return p.rollCost(par)
}

func (p *Pool) rollCost(par *node) uint64 {
	if par == p.cur {
		return 0
	}
	f := fork(p.cur, par)
	return stepsOf(p.cur) - stepsOf(f) + stepsOf(par) - stepsOf(f)
}

// stepsOf returns the roll steps from the pool root to n: each pool
// entry counts one, and one for each of its credit entries, whose heads
// the roll reverts or sets (ORANGE-083). Counted by pool entries alone,
// a roll over pool entries of 32 credit entries cost some 85 times what
// one over pool entries of one did, for the same steps.
func stepsOf(n *node) uint64 {
	if n == nil {
		return 0
	}
	return n.steps
}

func height(n *node) uint64 {
	if n == nil {
		return 0
	}
	return n.height
}

// consider selects the history ending at tip n if it is strictly heavier
// after the fork than the selected one.
func (p *Pool) consider(n *node) *Switch {
	f := fork(p.tip, n)
	if !after(f, n).Greater(after(f, p.tip)) {
		return nil
	}
	return p.switchTo(n, f)
}

// Reselect selects the heaviest held history if it is strictly heavier
// after its fork than the selected one, after layers have arrived. It
// returns nil when the selected history stays.
func (p *Pool) Reselect() *Switch {
	// A layer on the selected history adds the same weight to it as to any
	// rival sharing that pool entry, or adds only to it: neither can make
	// a rival heavier after its fork. Add weighs each new pool entry
	// itself, so only a layer off the selected history calls for a look.
	if !p.rivalTouched {
		return nil
	}
	p.rivalTouched = false
	var best *node
	var bestW weight.Weight
	tipW := cum(p.tip)
	for n := range p.leaves {
		if n == p.tip {
			continue
		}
		f := fork(p.tip, n)
		w, fw := cum(n), cum(f)
		if !w.Sub(fw).Greater(tipW.Sub(fw)) {
			continue
		}
		// Among rivals that each beat the selected history, take the
		// heaviest in total; on a tie, the lower hash, so every node with
		// the same entries and layers takes the same one.
		if best == nil || w.Greater(bestW) || (w.Cmp(bestW) == 0 && n.hash.Compare(best.hash) < 0) {
			best, bestW = n, w
		}
	}
	if best == nil {
		return nil
	}
	return p.switchTo(best, fork(p.tip, best))
}

// path returns the nodes after f up to n, oldest first.
func path(f, n *node) []*node {
	var out []*node
	for x := n; x != f; x = x.parent {
		out = append(out, x)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// moveTo moves the head table from where it stands to after node target
// (nil: the root), rolling back to their fork and applying forward.
func (p *Pool) moveTo(target *node) {
	if p.cur == target {
		return
	}
	f := fork(p.cur, target)
	for x := p.cur; x != f; x = x.parent {
		p.heads.Revert(x.undo)
		x.undo = poolentry.Undo{}
	}
	for _, x := range path(f, target) {
		prev := p.root
		if x.parent != nil {
			prev = x.parent.hash
		}
		// Each was checked when it was added; a failure here is a broken
		// table.
		_, u, err := poolentry.Check(p.s, p.heads, prev, x.e, x.entries)
		if err != nil {
			panic("poolhist: a held pool entry no longer applies: " + err.Error())
		}
		x.undo = u
	}
	p.cur = target
}

// switchTo selects the history ending at n, forking from the selected one
// at f.
func (p *Pool) switchTo(n, f *node) *Switch {
	out := path(f, p.tip)
	in := path(f, n)
	p.moveTo(n)
	p.tip = n
	for _, x := range out {
		x.sel = false
	}
	for _, x := range in {
		x.sel = true
	}
	sw := &Switch{Fork: p.root}
	if f != nil {
		sw.Fork = f.hash
	}
	kept := map[hash.Hash]bool{}
	for _, x := range in {
		sw.In = append(sw.In, x.hash)
		for _, m := range x.e.Credits {
			kept[m] = true
		}
	}
	for i := len(out) - 1; i >= 0; i-- {
		sw.Out = append(sw.Out, out[i].hash)
	}
	for _, x := range out {
		for i, m := range x.e.Credits {
			if !kept[m] {
				sw.Displaced = append(sw.Displaced, x.entries[i])
			}
		}
	}
	if len(sw.Displaced) > 0 {
		// A transaction belongs to one credit, so only the credit entries
		// of In on the displaced credits can hold it again.
		serials := map[uint64]bool{}
		for _, d := range sw.Displaced {
			serials[d.Serial] = true
		}
		sw.Included = map[hash.Hash]bool{}
		for _, x := range in {
			for i, ce := range x.entries {
				if serials[ce.Serial] {
					for _, tid := range x.credits[i].TIDs {
						sw.Included[tid] = true
					}
				}
			}
		}
	}
	return sw
}

// Prune keeps the selected history and the keep heaviest inactive
// histories (G10.5), ranked by total weight and then by lower tip hash,
// and drops every other pool entry, releasing its holds. It returns how
// many pool entries it dropped. Pruning is storage policy: a dropped
// history that later becomes heavier is fetched again (no depth limit).
// It never drops a history heavier after its fork than the selected one,
// whatever keep is (Black, CREDIT-ROUND-6D): Reselect takes such a history
// first, and Prune skips it.
func (p *Pool) Prune(keep int) int { return p.PruneSparing(keep, nil) }

// PruneSparing is Prune that also keeps every pool entry spare reports,
// and so the history up to it, whatever its rank: the engine spares the
// pool entries taken in since its last prune, so the layers it asked for
// on their newly held targets arrive before their history can be judged
// lighter and dropped (Black's C7, D254). A nil spare spares nothing.
func (p *Pool) PruneSparing(keep int, spare func(ph hash.Hash) bool) int {
	type tipW struct {
		n *node
		w weight.Weight
	}
	var tips []tipW
	for n := range p.leaves {
		if n != p.tip {
			tips = append(tips, tipW{n, cum(n)})
		}
	}
	sort.Slice(tips, func(i, j int) bool {
		if c := tips[i].w.Cmp(tips[j].w); c != 0 {
			return c > 0
		}
		return tips[i].n.hash.Compare(tips[j].n.hash) < 0
	})
	if keep < 0 {
		keep = 0
	}
	p.moveTo(p.tip) // the head table never stands on a dropped pool entry
	dropped := 0
	for i := keep; i < len(tips); i++ {
		if f := fork(p.tip, tips[i].n); after(f, tips[i].n).Greater(after(f, p.tip)) {
			continue // heavier than the selected history: never dropped
		}
		// Drop from the tip back while no other history shares the node:
		// a pool entry on the selected or a kept history always has a
		// child left, or is the selected tip.
		for x := tips[i].n; x != nil && x != p.tip && x.kids == 0 && (spare == nil || !spare(x.hash)); {
			parent := x.parent
			p.drop(x)
			dropped++
			x = parent
		}
	}
	return dropped
}

// Class is how a displaced transaction fares after a switch (TE 5.4).
type Class int

// The classes of Sort.
const (
	Unchanged Class = iota // the new history includes it too
	Carried                // still valid at the new heads: pending again
	Void                   // conflicts with the new history
)

// Sorted is one displaced transaction and its class.
type Sorted struct {
	Tx    *tx.Tx
	Class Class
}

// Sort sorts the transactions of displaced credit entries in their old
// order (TE 5.4): Unchanged when inNew reports the new history includes
// its tid, else Carried when valid reports it still valid at the new heads
// (valid is asked in this order, so a transaction carried earlier counts
// as pending for later ones), else Void.
func Sort(h hash.Func, displaced []*credit.Entry, inNew func(tid hash.Hash) bool, valid func(t *tx.Tx) bool) []Sorted {
	var out []Sorted
	for _, ce := range displaced {
		for _, t := range ce.Txs {
			c := Void
			switch {
			case inNew(t.TID(h)):
				c = Unchanged
			case valid(t):
				c = Carried
			}
			out = append(out, Sorted{Tx: t, Class: c})
		}
	}
	return out
}

// Tx returns transaction tid when a held pool entry includes it, from
// the pool entry on the selected history when one does (S9-03, D502). It
// looks up the pool entries holding tid by their index and reads only
// their credit entries, never the history.
func (p *Pool) Tx(tid hash.Hash) (*tx.Tx, bool) {
	var found *tx.Tx
	for _, n := range p.byTarget[tkey{layer.LevelTx, tid}].nodes() {
		if n == nil {
			continue // dropped
		}
		for _, ce := range n.entries {
			for _, t := range ce.Txs {
				if t.TID(p.h) == tid {
					if n.sel {
						return t, true
					}
					found = t
				}
			}
		}
	}
	return found, found != nil
}
