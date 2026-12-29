package poolhist

import (
	"slices"
	"sort"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// A branch is a run of pool entries, each the previous one's only child
// in the run, that starts after base (nil: the pool root). The tree of
// pool entries is a tree of branches: a pool entry added after one that
// is not the end of its branch, or after one that already has a child,
// starts a new branch. Each branch keeps a Fenwick tree over its pool
// entries' own(p), so the weight from the pool root to any pool entry is
// a few prefix sums, one per branch on the way, and a layer on any pool
// entry changes O(log n) sums, not every pool entry after it (RED-160,
// D249; the pool-wide history's branch sums, G10.7).
//
// A new branch is started only by a pool entry off the end of another, so
// the branches on the way from the root to a pool entry are no more than
// the forks on its history, and Prune bounds the histories held.
type branch struct {
	base  *node   // the pool entry this branch follows; nil: the root
	nodes []*node // in order; node.pos is its index plus 1
	bit   fenwick
	// pbit sums each pool entry's pool part, the weight of its hash and
	// the layers on it, so bar_X(p) needs no walk (RED-212, D372).
	pbit fenwick
	// xs sums, for each credit a pool entry of the branch names, own(m)
	// of its credit entries on the branch, so bar_X(p) walks none of
	// credit X's credit entries either (RED-212, D372).
	xs map[uint64]*creditSums
}

// creditSums are one credit's sums on a branch: the branch positions of
// the pool entries naming its credit entries, in order, and a Fenwick
// tree over their own(m).
type creditSums struct {
	pos  []int
	vals []weight.Weight
	bit  fenwick
}

// credit returns serial's sums on b, made when first asked.
func (b *branch) credit(serial uint64) *creditSums {
	if b.xs == nil {
		b.xs = map[uint64]*creditSums{}
	}
	x := b.xs[serial]
	if x == nil {
		x = &creditSums{}
		b.xs[serial] = x
	}
	return x
}

// popCredit drops serial's last credit entry on b.
func (b *branch) popCredit(serial uint64) {
	x := b.xs[serial]
	x.pos = x.pos[:len(x.pos)-1]
	x.vals = x.vals[:len(x.vals)-1]
	x.bit.pop()
	if len(x.pos) == 0 {
		delete(b.xs, serial)
	}
}

// push adds own(m) w of a credit entry named at branch position pos and
// returns its index, from 1.
func (x *creditSums) push(pos int, w weight.Weight) int {
	x.pos = append(x.pos, pos)
	x.vals = append(x.vals, w)
	x.bit.push(w)
	return len(x.pos)
}

// set changes the own(m) at index i from old to w.
func (x *creditSums) set(i int, old, w weight.Weight) {
	x.vals[i-1] = w
	if w.Cmp(old) > 0 {
		x.bit.add(i, w.Sub(old))
		return
	}
	x.bit.t = x.bit.t[:0]
	for _, v := range x.vals {
		x.bit.push(v)
	}
}

// xcum is cum over credit serial's own(m) alone.
func xcum(n *node, serial uint64) weight.Weight {
	var sum weight.Sum
	for y := n; y != nil; y = y.br.base {
		x := y.br.xs[serial]
		if x == nil {
			continue
		}
		k := sort.SearchInts(x.pos, y.pos+1) // the entries at positions up to y.pos
		x.bit.prefixInto(&sum, k)
	}
	return sum.Weight()
}

// cum returns the weight from the pool root to n inclusive: the sum of
// own(p) of the history ending at n. nil is the root: zero.
func cum(n *node) weight.Weight {
	var sum weight.Sum
	for x := n; x != nil; x = x.br.base {
		x.br.bit.prefixInto(&sum, x.pos)
	}
	return sum.Weight()
}

// pcum is cum over the pool parts (node.pw) instead of own(p).
func pcum(n *node) weight.Weight {
	var sum weight.Sum
	for x := n; x != nil; x = x.br.base {
		x.br.pbit.prefixInto(&sum, x.pos)
	}
	return sum.Weight()
}

// fork returns the last pool entry a and b share, nil for the root. It
// walks branches, not pool entries.
func fork(a, b *node) *node {
	if a == nil || b == nil {
		return nil
	}
	at := map[*branch]int{}
	for x := a; x != nil; x = x.br.base {
		at[x.br] = x.pos
	}
	for y := b; y != nil; y = y.br.base {
		if pos, ok := at[y.br]; ok {
			return y.br.nodes[min(pos, y.pos)-1]
		}
	}
	return nil
}

// fenwick is a Fenwick tree over the own(p) of a branch's pool entries,
// indexed from 1.
type fenwick struct {
	t []weight.Sum // t[0] is unused
}

func (f *fenwick) push(w weight.Weight) {
	if len(f.t) == 0 {
		f.t = make([]weight.Sum, 1, 8)
	}
	i := len(f.t)
	var sum weight.Sum
	sum.Add(w)
	low := i & -i
	for j := i - 1; j > i-low; j -= j & -j {
		sum.AddSum(&f.t[j])
	}
	f.t = append(f.t, sum)
}

// pop drops the last position.
func (f *fenwick) pop() {
	f.t[len(f.t)-1] = weight.Sum{}
	f.t = f.t[:len(f.t)-1]
}

// add adds w to the own(p) at position i.
func (f *fenwick) add(i int, w weight.Weight) {
	for ; i < len(f.t); i += i & -i {
		f.t[i].Add(w)
	}
}

// prefixInto adds the own(p) of positions 1..i to sum.
func (f *fenwick) prefixInto(sum *weight.Sum, i int) {
	for ; i > 0; i -= i & -i {
		sum.AddSum(&f.t[i])
	}
}

// rebuild builds the tree again from the branch's own(p).
func (f *fenwick) rebuild(ns []*node) {
	f.t = f.t[:0]
	for _, n := range ns {
		f.push(n.own)
	}
}

// rebuildPool builds a pool-part tree again from the branch's node.pw.
func (f *fenwick) rebuildPool(ns []*node) {
	f.t = f.t[:0]
	for _, n := range ns {
		f.push(n.pw)
	}
}

// After returns up to n pool entries of the selected history after
// anchor, oldest first, each with the credit entries it lists, and
// whether the selected history holds more after them; ok is false when
// anchor is neither the pool root nor on the selected history (an
// extension, S6-08, HD 5.1, D339). It walks the selected history's
// branches, so it costs their number plus what it returns, never the
// history's length before the anchor.
func (p *Pool) After(anchor hash.Hash, n int) (es []*poolentry.Entry, cs [][]*credit.Entry, more, ok bool) {
	var start *node // nil: from the root
	if anchor != p.root {
		a, held := p.nodes[anchor]
		if !held || !a.sel {
			return nil, nil, false, false
		}
		start = a
	}
	if p.tip == nil {
		return nil, nil, false, true
	}
	type seg struct {
		br  *branch
		end int // the selected history's last position in br
	}
	var segs []seg
	for x := p.tip; x != nil; x = x.br.base {
		segs = append(segs, seg{x.br, x.pos})
	}
	slices.Reverse(segs)
	si, from := 0, 0 // the next node is segs[si].br.nodes[from]
	if start != nil {
		for si < len(segs) && segs[si].br != start.br {
			si++
		}
		if si == len(segs) {
			return nil, nil, false, false
		}
		from = start.pos
	}
	for si < len(segs) {
		if from >= segs[si].end {
			si, from = si+1, 0
			continue
		}
		if len(es) >= n {
			return es, cs, true, true
		}
		x := segs[si].br.nodes[from]
		if x.e == nil {
			return es, cs, false, true // its body is not here to send
		}
		es, cs = append(es, x.e), append(cs, x.entries)
		from++
	}
	return es, cs, false, true
}

// Tip is one held history's last pool entry and the history's weight.
type Tip struct {
	Hash   hash.Hash
	Weight weight.Weight
}

// TopK returns up to k of the inactive histories' tips, heaviest first,
// ties by hash: what a top K request lists (S6-09, HD 5.10, D340). The
// selected tip is never listed. It looks only at the held histories'
// tips.
func (p *Pool) TopK(k int) []Tip {
	if k <= 0 {
		return nil
	}
	var tips []Tip
	for n := range p.leaves {
		if n != p.tip {
			tips = append(tips, Tip{n.hash, cum(n)})
		}
	}
	sort.Slice(tips, func(i, j int) bool {
		if c := tips[i].Weight.Cmp(tips[j].Weight); c != 0 {
			return c > 0
		}
		return tips[i].Hash.Compare(tips[j].Hash) < 0
	})
	if len(tips) > k {
		tips = tips[:k]
	}
	return tips
}

// Stat returns own(p) of held pool entry ph and Total, how many layers it
// counts: the node's own stated entry weight for it (S6-10, D340).
func (p *Pool) Stat(ph hash.Hash) (weight.Weight, uint32, bool) {
	n, ok := p.nodes[ph]
	if !ok {
		return weight.Zero, 0, false
	}
	w, total := p.t.OwnPoolStat(n.hash, n.credits)
	return w, total, true
}
