// Package batchver keeps the versions of a series' batches and selects
// among them by from(batch k) (Credit-series step 4d-1; SB 7, Q7, Q8;
// D257).
//
// Batch k + 1 names batch_id(k) as its previous, so the versions a node
// holds form a tree from the series root, and a chain from the root to a
// tip is one batch history. The weight of a batch version is its own
// layers plus the selected history of every pool in it (SB 7.2):
//
//	weight(batch k) = layers on batch k + Σ weight(selected pool history)
//	from(batch k)   = weight(batch k) + Σ weight(batch j), j > k built on it
//
// A rival version is selected only when its from() is strictly greater
// than the held version's (SB 7.3): the same comparison as at a fork point
// inside a pool, so a Versions compares the weight after the fork of each
// held chain with the selected chain's, and on a tie the held chain stays.
// There is no depth limit: a rival of batch 0 is weighed the same way as
// one of the newest batch.
//
// What a Versions does not decide: whether a batch is valid (its fields,
// its issuer's release; pkg/series checks those) and the weight of its
// pools' histories, which the caller works out from the pool histories of
// that version (pkg/creditpool, one per version, Black's C4) and reports
// with SetPools. A batch layer is counted, in the tally, only while its
// batch is held (G9.2, C5).
//
// How the sums are kept (RED-164, D258). The selected chain is indexed by
// batch serial with a Fenwick tree over its versions' weights, so the
// selected chain's weight up to or after any of its versions is O(log n).
// A rival chain is summed over its own branch only, from its tip back to
// its first selected ancestor (ORANGE-065). Every change keeps one
// invariant: no held chain is strictly heavier after its fork than the
// selected one. So a change that adds weight to the selected chain, or
// takes weight from a rival, cannot select anything; one that adds weight
// to rival version x can select only a chain through x, all of which fork
// from the selected chain at the same version; and only a loss on the
// selected chain looks at every held chain.
//
// A Versions is not safe for use by many goroutines; the engine holds its
// lock.
package batchver

import (
	"errors"
	"sort"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Errors returned by Add. ErrOrphan is missing data, never invalid: the
// caller fetches the previous batch and adds it first.
var (
	ErrOrphan      = errors.New("batchver: previous batch not held")
	ErrOtherSeries = errors.New("batchver: a batch of another series")
	ErrSerial      = errors.New("batchver: batch_serial_id is not one after its previous")
)

// Outcome is what Add did.
type Outcome int

// The outcomes of Add.
const (
	Known    Outcome = iota // already held; nothing changed
	Extended                // it extends the selected chain
	Inactive                // it is held on an inactive chain
	Switched                // its chain is now selected
)

type node struct {
	id     hash.Hash
	b      series.Batch
	parent *node         // nil: built on the series root
	kids   []*node       // the versions built on this one
	at     int           // index in parent.kids
	pools  weight.Weight // Σ weight of the selected pool histories
	own    weight.Weight
	sel    bool
	epoch  uint64 // the Prune count when it was added
}

// Versions is the batch versions of one series.
type Versions struct {
	h      hash.Func
	sid    hash.Hash
	root   hash.Hash // batch 0's previous
	t      *tally.Tally
	nodes  map[hash.Hash]*node
	tip    *node
	leaves map[*node]struct{}
	// chain is the selected chain by batch serial: chain[k] is the
	// selected version of batch k, so Selected is one lookup (ORANGE-065).
	chain []*node
	// fen is a Fenwick tree over the own weights of chain, indexed from
	// 1 (fen[0] unused), so the selected chain's weight up to batch k is
	// O(log n) (RED-164).
	fen []weight.Weight
	// epoch counts Prunes; loose counts versions held off the selected
	// chain since the last one.
	epoch uint64
	loose int
	// walked counts the versions Reselect and reselectUnder looked at,
	// for tests (RED-164).
	walked int
}

// New returns the versions of series s, holding none, whose batch 0 names
// root as its previous, with batch layers counted in t.
func New(s *series.Series, root hash.Hash, t *tally.Tally) *Versions {
	return &Versions{
		h: s.Hash(), sid: s.ID(), root: root, t: t,
		nodes: map[hash.Hash]*node{}, leaves: map[*node]struct{}{},
		fen: make([]weight.Weight, 1),
	}
}

// Switch is what a change of the selected chain did (SB 7.4): the pools of
// every batch in Out are replaced by those of In, and their transactions
// are void, not carried, since every tid is locked to its version.
type Switch struct {
	Fork hash.Hash   // the last batch both chains share, or the root
	Out  []hash.Hash // versions no longer selected, newest first
	In   []hash.Hash // versions newly selected, oldest first
}

// Add holds batch b, already found valid by the caller (pkg/series), and
// selects its chain if that is now strictly heavier after the fork. It
// returns ErrOrphan when b's previous is not held. It costs the new
// version's branch back to the selected chain plus O(log n).
func (v *Versions) Add(b series.Batch) (Outcome, *Switch, error) {
	if b.Series != v.sid {
		return 0, nil, ErrOtherSeries
	}
	id := b.ID(v.h)
	if _, ok := v.nodes[id]; ok {
		return Known, nil, nil
	}
	var parent *node
	if b.Previous != v.root {
		var ok bool
		if parent, ok = v.nodes[b.Previous]; !ok {
			return 0, nil, ErrOrphan
		}
		if b.Serial != parent.b.Serial+1 {
			return 0, nil, ErrSerial
		}
	} else if b.Serial != 0 {
		return 0, nil, ErrSerial
	}
	n := &node{id: id, b: b, parent: parent, epoch: v.epoch}
	v.t.Hold(layer.LevelBatch, id)
	n.own = v.t.Layers(layer.LevelBatch, id)
	v.nodes[id] = n
	if parent != nil {
		n.at = len(parent.kids)
		parent.kids = append(parent.kids, n)
		delete(v.leaves, parent)
	}
	v.leaves[n] = struct{}{}
	if parent == v.tip {
		v.tip, n.sel = n, true
		v.push(n)
		return Extended, nil, nil
	}
	v.loose++
	f := selFork(n)
	if after(f, n).Greater(v.afterSel(f)) {
		return Switched, v.switchTo(n, f), nil
	}
	return Inactive, nil, nil
}

// AddLayer counts batch layer l when its batch is held (G9.2), and
// selects the heaviest chain if that changed. It returns whether l
// counted as new; a layer on a batch not held is dropped.
func (v *Versions) AddLayer(l layer.Leveled) (bool, *Switch, error) {
	if l.Level != layer.LevelBatch {
		return false, nil, layer.ErrLevel
	}
	n, ok := v.nodes[l.Target]
	if !ok {
		return false, nil, nil
	}
	isNew, err := v.t.Add(l)
	if err != nil || !isNew {
		return false, nil, err
	}
	return true, v.setOwn(n, v.t.Layers(layer.LevelBatch, n.id).Add(n.pools)), nil
}

// SetPools records w, the sum of the weights of the selected histories of
// batch version id's pools, as the caller works them out from that
// version's pool histories after any change, and selects the heaviest
// chain if that changed. It returns false when id is not held.
//
// On the selected chain a gain costs O(log n) and selects nothing; on a
// rival, a gain costs the versions built on it plus its branch back to
// the selected chain (RED-164). Only a loss on the selected chain looks
// at every held chain.
func (v *Versions) SetPools(id hash.Hash, w weight.Weight) (bool, *Switch) {
	n, ok := v.nodes[id]
	if !ok {
		return false, nil
	}
	n.pools = w
	return true, v.setOwn(n, v.t.Layers(layer.LevelBatch, id).Add(w))
}

// setOwn sets n's weight to w and selects again where the change can
// matter (see the package notes).
func (v *Versions) setOwn(n *node, w weight.Weight) *Switch {
	old := n.own
	n.own = w
	if n.sel {
		v.fenSet(int(n.b.Serial), old, w)
		if !old.Greater(w) {
			// The selected chain kept or gained weight after every fork,
			// so no rival can now beat it (ORANGE-065).
			return nil
		}
		return v.Reselect()
	}
	if !w.Greater(old) {
		// A rival that kept or lost weight can beat the selected chain
		// no more than before.
		return nil
	}
	return v.reselectUnder(n)
}

// Reselect selects the held chain that is strictly heavier after its fork
// than the selected one; among several, the heaviest in total, and on a
// tie the lower tip id, so nodes with the same batches, layers and entries
// select the same one. It returns nil when the selected chain stays. It
// looks at every held chain, each over its own branch.
func (v *Versions) Reselect() *Switch {
	var best, bestF *node
	var bestW weight.Weight
	total := v.selTotal()
	for n := range v.leaves {
		if n == v.tip {
			continue
		}
		v.walked++
		f := selFork(n)
		a, want := after(f, n), total.Sub(v.selCum(f))
		if !a.Greater(want) {
			continue
		}
		w := total.Sub(want).Add(a)
		if best == nil || w.Greater(bestW) || (w.Cmp(bestW) == 0 && n.id.Compare(best.id) < 0) {
			best, bestF, bestW = n, f, w
		}
	}
	if best == nil {
		return nil
	}
	return v.switchTo(best, bestF)
}

// reselectUnder is Reselect when only rival version x gained weight:
// then only a chain through x can newly beat the selected one, and every
// such chain forks from it at x's first selected ancestor, so their
// totals rank as their weights after that fork do (RED-164).
func (v *Versions) reselectUnder(x *node) *Switch {
	f := selFork(x)
	want := v.afterSel(f)
	type item struct {
		n *node
		w weight.Weight // after(f, n)
	}
	stack := []item{{x, after(f, x.parent).Add(x.own)}}
	var best *node
	var bestW weight.Weight
	for len(stack) > 0 {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		v.walked++
		if len(it.n.kids) == 0 {
			if it.w.Greater(want) && (best == nil || it.w.Greater(bestW) ||
				(it.w.Cmp(bestW) == 0 && it.n.id.Compare(best.id) < 0)) {
				best, bestW = it.n, it.w
			}
			continue
		}
		for _, k := range it.n.kids {
			stack = append(stack, item{k, it.w.Add(k.own)})
		}
	}
	if best == nil {
		return nil
	}
	return v.switchTo(best, f)
}

func (v *Versions) switchTo(n, f *node) *Switch {
	out, in := path(f, v.tip), path(f, n)
	for _, x := range out {
		x.sel = false
	}
	for _, x := range in {
		x.sel = true
	}
	v.tip = n
	keep := int(serialOf(f) + 1)
	for i := keep + 1; i < len(v.fen); i++ {
		v.fen[i] = weight.Weight{}
	}
	v.chain, v.fen = v.chain[:keep], v.fen[:keep+1]
	for _, x := range in {
		v.push(x)
	}
	sw := &Switch{Fork: v.root}
	if f != nil {
		sw.Fork = f.id
	}
	for i := len(out) - 1; i >= 0; i-- {
		sw.Out = append(sw.Out, out[i].id)
	}
	for _, x := range in {
		sw.In = append(sw.In, x.id)
	}
	return sw
}

// Selected returns the selected version of batch k.
func (v *Versions) Selected(k uint64) (series.Batch, hash.Hash, bool) {
	if k < uint64(len(v.chain)) {
		x := v.chain[k]
		return x.b, x.id, true
	}
	return series.Batch{}, hash.Hash{}, false
}

// IsSelected reports whether version id is on the selected chain.
func (v *Versions) IsSelected(id hash.Hash) bool {
	n, ok := v.nodes[id]
	return ok && n.sel
}

// Tip returns the selected chain's newest version, or the root.
func (v *Versions) Tip() hash.Hash {
	if v.tip == nil {
		return v.root
	}
	return v.tip.id
}

// Has reports whether version id is held.
func (v *Versions) Has(id hash.Hash) bool { _, ok := v.nodes[id]; return ok }

// Get returns held version id.
func (v *Versions) Get(id hash.Hash) (series.Batch, bool) {
	n, ok := v.nodes[id]
	if !ok {
		return series.Batch{}, false
	}
	return n.b, true
}

// Len returns how many versions are held.
func (v *Versions) Len() int { return len(v.nodes) }

// Loose returns how many versions were held off the selected chain since
// the last Prune. The caller prunes once it passes a settable node limit
// (RED-164, D258); a version over it is still held, so the limit only
// brings the next Prune forward.
func (v *Versions) Loose() int { return v.loose }

// Age makes held version id one the next Prune judges by its weight, as
// if it had been held before the last Prune, so it is no longer spared
// as just taken (C9.3). A caller ages a version taken again on a peer's
// stated weight once its own weight had time to come (RED-194, D332). It
// reports whether id is held.
func (v *Versions) Age(id hash.Hash) bool {
	n, ok := v.nodes[id]
	if ok && n.epoch == v.epoch {
		n.epoch = v.epoch - 1 // any count but this one
	}
	return ok
}

// Weight returns weight(batch k) of version id: its layers plus its pools.
func (v *Versions) Weight(id hash.Hash) (weight.Weight, bool) {
	n, ok := v.nodes[id]
	if !ok {
		return weight.Zero, false
	}
	return n.own, true
}

// Parts returns the two parts of weight(batch k) of version id: the
// weight of its batch layers and that of its pools' selected histories,
// for the batch versions read (S8-10, D383).
func (v *Versions) Parts(id hash.Hash) (layers, pools weight.Weight, ok bool) {
	n, ok := v.nodes[id]
	if !ok {
		return weight.Zero, weight.Zero, false
	}
	return v.t.Layers(layer.LevelBatch, id), n.pools, true
}

// From returns from(batch k) of version id along the heaviest chain built
// on it: its weight plus that of every later batch on the chain (SB 7.2).
func (v *Versions) From(id hash.Hash) (weight.Weight, bool) {
	n, ok := v.nodes[id]
	if !ok {
		return weight.Zero, false
	}
	if n.sel {
		// No held chain is heavier after its fork than the selected
		// one, so the heaviest chain built on a selected version is the
		// selected chain itself (ORANGE-065).
		return v.afterSel(n.parent), true
	}
	// Off the selected chain: the heaviest chain through the versions
	// built on n.
	var best weight.Weight
	type item struct {
		n *node
		w weight.Weight
	}
	stack := []item{{n, n.own}}
	for len(stack) > 0 {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if len(it.n.kids) == 0 {
			if it.w.Greater(best) {
				best = it.w
			}
			continue
		}
		for _, k := range it.n.kids {
			stack = append(stack, item{k, it.w.Add(k.own)})
		}
	}
	return best, true
}

// Prune keeps the selected chain and the keep heaviest inactive chains,
// ranked by total weight and then by lower tip id, and drops every other
// version, releasing its batch layers' hold. It never drops a chain
// heavier after its fork than the selected one, whatever keep is, nor a
// version held since the last Prune, so the pools of a version just
// fetched can be reported before it is judged lighter (as creditpool
// spares new pool entries, C7). A dropped version is fetched again if it
// is later stated to be heavier (SB 8.3): pruning only delays. It returns
// how many versions it dropped.
func (v *Versions) Prune(keep int) int {
	tips := v.pruneTips()
	if keep < 0 {
		keep = 0
	}
	dropped := 0
	for i := keep; i < len(tips); i++ {
		for x := tips[i].n; x != nil && x != v.tip && len(x.kids) == 0 && !x.sel; {
			parent := x.parent
			v.drop(x)
			dropped++
			x = parent
		}
	}
	v.epoch++
	v.loose = 0
	return dropped
}

// PruneSome judges only the versions ids by Prune's keep rules, and
// drops those of them Prune would drop: it ranks the same tips (the
// selected chain, chains heavier after their fork, and versions held
// since the last Prune are never dropped; the keep heaviest of the rest
// are kept), but drops a version only if it is in ids, and starts no new
// Prune count, so versions taken just before keep their grace (C9.3,
// C23). A version of ids with a child not in ids is not dropped. It
// returns how many versions it dropped.
func (v *Versions) PruneSome(ids []hash.Hash, keep int) int {
	want := make(map[*node]bool, len(ids))
	for _, id := range ids {
		if n, ok := v.nodes[id]; ok {
			want[n] = true
		}
	}
	if len(want) == 0 {
		return 0
	}
	tips := v.pruneTips()
	if keep < 0 {
		keep = 0
	}
	dropped := 0
	for i := keep; i < len(tips); i++ {
		for x := tips[i].n; x != nil && want[x] && x != v.tip && len(x.kids) == 0 && !x.sel; {
			parent := x.parent
			v.drop(x)
			dropped++
			x = parent
		}
	}
	return dropped
}

// tipWeight is a tip Prune may drop, with its chain's total weight.
type tipWeight struct {
	n *node
	w weight.Weight
}

// pruneTips returns the tips Prune judges, heaviest first (then by lower
// tip id): every leaf but the selected tip, a version held since the last
// Prune, and one heavier after its fork than the selected chain.
func (v *Versions) pruneTips() []tipWeight {
	type tw = tipWeight
	var tips []tw
	total := v.selTotal()
	for n := range v.leaves {
		if n == v.tip || n.epoch == v.epoch {
			continue
		}
		f := selFork(n)
		a, before := after(f, n), v.selCum(f)
		if a.Greater(total.Sub(before)) {
			continue // heavier after its fork: never dropped
		}
		tips = append(tips, tw{n, before.Add(a)})
	}
	sort.Slice(tips, func(i, j int) bool {
		if c := tips[i].w.Cmp(tips[j].w); c != 0 {
			return c > 0
		}
		return tips[i].n.id.Compare(tips[j].n.id) < 0
	})
	return tips
}

func (v *Versions) drop(n *node) {
	delete(v.nodes, n.id)
	delete(v.leaves, n)
	if p := n.parent; p != nil {
		last := p.kids[len(p.kids)-1]
		p.kids[n.at], last.at = last, n.at
		p.kids[len(p.kids)-1] = nil
		p.kids = p.kids[:len(p.kids)-1]
		if len(p.kids) == 0 {
			v.leaves[p] = struct{}{}
		}
	}
	v.t.Release(layer.LevelBatch, n.id)
}

// push appends n, the selected version of the next batch, to the chain
// and its Fenwick tree.
func (v *Versions) push(n *node) {
	v.chain = append(v.chain, n)
	i := len(v.fen)
	var s weight.Sum
	s.Add(n.own)
	for j := i - 1; j > i-(i&-i); j -= j & -j {
		s.Add(v.fen[j])
	}
	v.fen = append(v.fen, s.Weight())
}

// fenSet changes the weight of the selected version of batch k from old
// to w.
func (v *Versions) fenSet(k int, old, w weight.Weight) {
	for i := k + 1; i < len(v.fen); i += i & -i {
		v.fen[i] = v.fen[i].Sub(old).Add(w)
	}
}

// prefix returns the weight of the selected versions of batches 0 to i-1.
func (v *Versions) prefix(i int) weight.Weight {
	var s weight.Sum
	for ; i > 0; i -= i & -i {
		s.Add(v.fen[i])
	}
	return s.Weight()
}

// selCum returns the weight of the selected chain from the root up to f
// inclusive; f is on it, or nil for the root.
func (v *Versions) selCum(f *node) weight.Weight { return v.prefix(int(serialOf(f) + 1)) }

// selTotal returns the weight of the whole selected chain.
func (v *Versions) selTotal() weight.Weight { return v.prefix(len(v.chain)) }

// afterSel returns the weight of the selected chain after f, which is on
// it or nil for the root, up to the tip.
func (v *Versions) afterSel(f *node) weight.Weight {
	return v.selTotal().Sub(v.selCum(f))
}

// selFork returns the last version on n's chain that is on the selected
// chain (nil: the root), the fork of n's chain and the selected one. It
// walks only n's own branch.
func selFork(n *node) *node {
	for x := n; x != nil; x = x.parent {
		if x.sel {
			return x
		}
	}
	return nil
}

// after returns the weight of the versions after f up to n.
func after(f, n *node) weight.Weight {
	var s weight.Sum
	for x := n; x != f; x = x.parent {
		s.Add(x.own)
	}
	return s.Weight()
}

func serialOf(n *node) int64 {
	if n == nil {
		return -1
	}
	return int64(n.b.Serial)
}

// path returns the versions after f up to n, oldest first.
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
