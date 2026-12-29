// Package creditchain keeps the credit entries of one credit and checks
// each against its credit's state (Credit-series step 4c-2a; TE 4.1, G7,
// G11; D251).
//
// The credit entries of one credit form a tree from the credit root: each
// names its previous entry, and rival entries may name the same one. A
// credit entry's validity depends only on the entries before it in that
// tree, never on a pool history, so a Chain checks it once, when it
// arrives, and the pool histories (pkg/poolhist) only check that it extends
// its credit's head where a pool entry includes it.
//
// The state is kept like poolhist's head table: one state.State stands
// after one entry (cur), with an undo record per entry on the way, and
// moves only when asked, so a run of entries on one branch is checked
// without going back to the root.
//
// Moving the state costs one step per entry and per transaction reverted
// or applied, and a rival far behind where the state stands costs that
// much: RollCost says how much before Add, so the engine charges it to the
// sender under Black's C6 (over budget an entry waits among the items kept for the chase,
// never refused), whether Add then takes the entry or refuses it. Prune
// lets go of entries no held pool history or pending set names; a dropped
// entry is fetched again if a heavier history names it later, so pruning
// delays and never refuses a heavier history (RED-161, D252).
//
// A Chain is not safe for use by many goroutines; the engine holds its
// lock.
package creditchain

import (
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/state"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// ErrOrphan is a credit entry whose previous entry is not held. It is not
// invalid: the caller fetches the previous one and adds it first.
var ErrOrphan = errors.New("creditchain: previous credit entry not held")

// ErrOtherCredit is a credit entry of another credit than the chain's.
var ErrOtherCredit = errors.New("creditchain: credit entry of another credit")

type node struct {
	hash   hash.Hash
	e      *credit.Entry
	items  []state.Item
	parent *node // nil: the credit root
	kids   int
	undo   state.Undo // set while the state stands at or after the node
	depth  uint64     // entries from the credit root, this one included
	steps  uint64     // entries and transactions from the root, this one included
}

// Chain is the credit entries of one credit.
type Chain struct {
	s      *series.Series
	h      hash.Func
	pool   hash.Hash
	serial uint64
	root   hash.Hash
	nodes  map[hash.Hash]*node
	st     *state.State
	cur    *node // where st stands; nil: the root (nothing applied)
	leaves map[*node]struct{}
}

// New returns the chain of credit serial in series s, holding only the
// credit root.
func New(s *series.Series, serial uint64) *Chain {
	h := s.Hash()
	pool := s.PoolID(s.PoolOf(serial))
	return &Chain{
		s: s, h: h, pool: pool, serial: serial, root: credit.Root(h, pool, serial),
		nodes: map[hash.Hash]*node{}, st: state.New(), leaves: map[*node]struct{}{},
	}
}

// Root returns the credit root, the previous of the credit's first entry.
func (c *Chain) Root() hash.Hash { return c.root }

// Has reports whether credit entry m is held.
func (c *Chain) Has(m hash.Hash) bool { _, ok := c.nodes[m]; return ok }

// Get returns credit entry m.
func (c *Chain) Get(m hash.Hash) (*credit.Entry, bool) {
	n, ok := c.nodes[m]
	if !ok {
		return nil, false
	}
	return n.e, true
}

// Len returns how many credit entries are held.
func (c *Chain) Len() int { return len(c.nodes) }

// Add checks credit entry e in full against its credit's state after its
// previous entry (credit.Check, TE 4.1) and holds it. It returns e's hash,
// with known true when e was already held; ErrOrphan when its previous is
// not held; ErrOtherCredit for another credit; otherwise credit.Check's
// error. On an error nothing is held.
func (c *Chain) Add(e *credit.Entry) (m hash.Hash, known bool, err error) {
	return c.AddPaying(e, nil)
}

// ErrOverBudget is a credit entry whose roll cost the sender could not pay.
// It is not invalid: nothing is held, and the entry waits for the chase,
// which takes it in once its work is checked (Black's C6, D254).
var ErrOverBudget = errors.New("creditchain: the roll cost is over the sender's budget")

// AddPaying is Add that first asks pay for the entry's roll cost
// (RollCost of its previous), once the entry is known to be new and its
// previous held, and before it is checked: the sender pays whether the
// entry is then taken or refused (D252). When pay returns false it
// returns ErrOverBudget and holds nothing. A nil pay, or a cost of 0, is
// free.
func (c *Chain) AddPaying(e *credit.Entry, pay func(cost uint64) bool) (m hash.Hash, known bool, err error) {
	if e.Pool != c.pool || e.Serial != c.serial {
		return hash.Hash{}, false, ErrOtherCredit
	}
	// The tids and the entry hash are worked out once, here, and given to
	// the check (ORANGE-063 P2).
	tids := e.TIDs(c.h)
	m = credit.HashOf(c.h, e.Pool, e.Serial, e.Previous, tids, e.Nonce)
	if _, ok := c.nodes[m]; ok {
		return m, true, nil
	}
	var parent *node
	if e.Previous != c.root {
		var ok bool
		if parent, ok = c.nodes[e.Previous]; !ok {
			// Its own form and work first, which need no state: a weak or
			// malformed entry is refused, not fetched for (RED-162).
			if err := credit.CheckFormHashed(c.s, e, m, tids); err != nil {
				return hash.Hash{}, false, err
			}
			return m, false, ErrOrphan
		}
	}
	if pay != nil {
		if cost := c.rollCost(parent); cost > 0 {
			// Its own form and work before it is charged: one over the
			// budget has passed them, so the chase may give it again
			// uncharged (C6.2, D296), and a weak one is refused, not
			// charged for.
			if err := credit.CheckFormHashed(c.s, e, m, tids); err != nil {
				return hash.Hash{}, false, err
			}
			if !pay(cost) {
				return m, false, ErrOverBudget
			}
		}
	}
	c.moveTo(parent)
	if err := credit.CheckHashed(c.s, c.st, e, m, tids); err != nil {
		return hash.Hash{}, false, err
	}
	n := &node{hash: m, e: e, parent: parent, items: make([]state.Item, len(e.Txs))}
	for i, t := range e.Txs {
		n.items[i] = state.Item{TID: tids[i], Tx: t}
	}
	n.depth, n.steps = depthOf(parent)+1, stepsOf(parent)+1+uint64(len(n.items))
	c.nodes[m] = n
	if parent != nil {
		parent.kids++
		delete(c.leaves, parent)
	}
	c.leaves[n] = struct{}{}
	return m, false, nil
}

// RollCost returns how many state steps Add, or View, takes to move the
// state from where it stands to after prev: one per entry and one per
// transaction reverted back to their fork and applied forward to prev; 0
// when the state stands at prev or prev is not held. It walks parent links
// only from the deeper of the two, never the state. The engine asks it
// before Add and charges it to the sender under Black's C6 whether Add
// takes the entry or refuses it (RED-161).
func (c *Chain) RollCost(prev hash.Hash) uint64 {
	var n *node
	if prev != c.root {
		var ok bool
		if n, ok = c.nodes[prev]; !ok {
			return 0
		}
	}
	return c.rollCost(n)
}

func (c *Chain) rollCost(n *node) uint64 {
	if n == c.cur {
		return 0
	}
	f := fork(c.cur, n)
	return stepsOf(c.cur) - stepsOf(f) + stepsOf(n) - stepsOf(f)
}

// Leaves returns how many held entries no held entry names as previous:
// the tips of the credit's held branches.
func (c *Chain) Leaves() int { return len(c.leaves) }

// Prune drops every held entry that keep does not report and that no kept
// entry is built on, from each tip back. The engine keeps the entries a
// held pool history or the pending credit entries name (G7.4); the rest
// carry no weight here. A dropped entry is fetched again if a heavier
// history names it, so this only delays (no depth limit). It returns how
// many entries it dropped.
func (c *Chain) Prune(keep func(m hash.Hash) bool) int {
	var tips []*node
	for n := range c.leaves {
		tips = append(tips, n)
	}
	dropped := 0
	for _, n := range tips {
		for x := n; x != nil && x.kids == 0 && !keep(x.hash); {
			parent := x.parent
			c.Drop(x.hash)
			dropped++
			x = parent
		}
	}
	return dropped
}

// View returns the credit's state after credit entry at (the root for the
// credit root). The view is valid until the next call on c.
func (c *Chain) View(at hash.Hash) (tx.View, error) {
	var n *node
	if at != c.root {
		var ok bool
		if n, ok = c.nodes[at]; !ok {
			return nil, ErrOrphan
		}
	}
	c.moveTo(n)
	return c.st, nil
}

// Drop drops credit entry m when no held entry names it as previous. It
// returns false when m is not held or still has a child.
func (c *Chain) Drop(m hash.Hash) bool {
	n, ok := c.nodes[m]
	if !ok || n.kids != 0 {
		return false
	}
	// With no child, n is on the state's path only where the state stands.
	if n == c.cur {
		c.moveTo(n.parent)
	}
	delete(c.nodes, m)
	delete(c.leaves, n)
	if n.parent != nil {
		n.parent.kids--
		if n.parent.kids == 0 {
			c.leaves[n.parent] = struct{}{}
		}
	}
	return true
}

func depthOf(n *node) uint64 {
	if n == nil {
		return 0
	}
	return n.depth
}

func stepsOf(n *node) uint64 {
	if n == nil {
		return 0
	}
	return n.steps
}

// fork returns the last entry a and b share, nil for the credit root,
// using the depth each node keeps.
func fork(a, b *node) *node {
	for depthOf(a) > depthOf(b) {
		a = a.parent
	}
	for depthOf(b) > depthOf(a) {
		b = b.parent
	}
	for a != b {
		a, b = a.parent, b.parent
	}
	return a
}

// moveTo moves the state from where it stands to after target, reverting
// back to their fork and applying forward. Every entry was checked when it
// was added, so applying it again cannot fail.
func (c *Chain) moveTo(target *node) {
	if c.cur == target {
		return
	}
	f := fork(c.cur, target)
	for x := c.cur; x != f; x = x.parent {
		c.st.Revert(x.items, x.undo)
		x.undo = state.Undo{}
	}
	var fwd []*node
	for x := target; x != f; x = x.parent {
		fwd = append(fwd, x)
	}
	for i := len(fwd) - 1; i >= 0; i-- {
		fwd[i].undo = c.st.Apply(fwd[i].items)
	}
	c.cur = target
}

// Path returns the credit entries from the credit root to held entry at,
// oldest first: the credit chain a light verifier replays to learn the
// credit's state after at (S8-07, PoO 17.6, D377). The credit root gives
// none. Every held entry's previous is held (Add holds no orphan, and
// Prune and Drop let go only of entries nothing is built on), so the path
// has no gap. It walks parent links and moves no state.
func (c *Chain) Path(at hash.Hash) ([]*credit.Entry, error) {
	if at == c.root {
		return nil, nil
	}
	n, ok := c.nodes[at]
	if !ok {
		return nil, ErrOrphan
	}
	out := make([]*credit.Entry, n.depth)
	for i := len(out) - 1; n != nil; i, n = i-1, n.parent {
		out[i] = n.e
	}
	return out, nil
}

// ErrNotOnPath is a credit entry that is not on the path from the credit
// root to the entry asked about.
var ErrNotOnPath = errors.New("creditchain: the credit entry is not on the path to the head")

// Depth returns how many credit entries lie from the credit root to held
// entry at, at included: 0 for the credit root.
func (c *Chain) Depth(at hash.Hash) (uint64, error) {
	if at == c.root {
		return 0, nil
	}
	n, ok := c.nodes[at]
	if !ok {
		return 0, ErrOrphan
	}
	return n.depth, nil
}

// PathPage returns up to limit credit entries of Path(at), from the
// from'th (0 the oldest), and the path's whole length (RED-215, D392). It
// walks parent links from at back to the page and moves no state; only
// the page is copied.
func (c *Chain) PathPage(at hash.Hash, from uint64, limit int) ([]*credit.Entry, uint64, error) {
	if at == c.root {
		return nil, 0, nil
	}
	n, ok := c.nodes[at]
	if !ok {
		return nil, 0, ErrOrphan
	}
	total := n.depth
	if from >= total || limit <= 0 {
		return nil, total, nil
	}
	end := total
	if uint64(limit) < end-from {
		end = from + uint64(limit)
	}
	for n.depth > end {
		n = n.parent
	}
	out := make([]*credit.Entry, end-from)
	for i := len(out) - 1; i >= 0; i, n = i-1, n.parent {
		out[i] = n.e
	}
	return out, total, nil
}

// After returns the credit entries on Path(at) after since, oldest first:
// what a light verifier that already trusts the credit's state after
// since replays to learn it after at (RED-215, D391). since may be the
// credit root (the whole path) or at (none). A since that is not on the
// path is ErrNotOnPath. It walks parent links and moves no state.
func (c *Chain) After(at, since hash.Hash) ([]*credit.Entry, error) {
	d, err := c.Depth(at)
	if err != nil {
		return nil, err
	}
	ds, err := c.Depth(since)
	if err != nil {
		if errors.Is(err, ErrOrphan) {
			return nil, ErrNotOnPath
		}
		return nil, err
	}
	if ds > d {
		return nil, ErrNotOnPath
	}
	out := make([]*credit.Entry, d-ds)
	var n *node
	if at != c.root {
		n = c.nodes[at]
	}
	for i := len(out) - 1; i >= 0; i, n = i-1, n.parent {
		out[i] = n.e
	}
	// n now stands where since should: the root (nil) or since's node.
	if (n == nil) != (since == c.root) || (n != nil && n.hash != since) {
		return nil, ErrNotOnPath
	}
	return out, nil
}
