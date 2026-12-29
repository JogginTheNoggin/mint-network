package creditpool

import (
	"errors"
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Settlement is what this series holds of one transaction of a credit, at
// each level below the batch (G19.4, PP 7.2, S8-06, D371): the weight of
// the layers on its tid, a pending credit entry holding it, and the
// selected pool entry including it with from(p) and bar_X(p). Each level
// names the item it rests on. A pending item is never part of the
// selected history, so only Selected can settle a payment.
type Settlement struct {
	// TxLayers is the weight of the layers counted on the tid.
	TxLayers weight.Weight
	// Selected: a pool entry of the selected history includes it; Settle
	// names that pool entry and credit entry with own(m), from(p) and
	// bar_X(p), and the margin against a known rival holding a
	// conflicting spend (Settle.Rival, PP 7.3, D393).
	Selected bool
	poolhist.Settle
	// Pending names a pending credit entry holding it, when no selected
	// pool entry does, with own(m) in PendingOwn.
	Pending    *hash.Hash
	PendingOwn weight.Weight
}

// Settlement returns what this series holds of transaction tid of credit
// serial. It takes nothing in and changes nothing; an unfollowed pool is
// ErrNotFollowed, and a pool the node holds nothing of reads as nothing.
func (c *Series) Settlement(serial uint64, tid hash.Hash) (Settlement, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := c.s.PoolOf(serial)
	if k >= c.s.PoolCount() || !c.follows(k) {
		return Settlement{}, ErrNotFollowed
	}
	out := Settlement{TxLayers: c.t.Layers(layer.LevelTx, tid)}
	p, ok := c.pools[k]
	if !ok {
		return out, nil
	}
	if st, ok := p.hist.Settle(serial, tid); ok {
		out.Selected, out.Settle = true, st
		return out, nil
	}
	if p.pendTIDs[tid] == 0 {
		return out, nil
	}
	sh := c.s.Hash()
	var best *hash.Hash
	for m := range p.byCredit[serial] {
		e, ok := p.pending[m]
		if !ok {
			continue
		}
		for _, t := range e.TIDs(sh) {
			if t != tid {
				continue
			}
			// Of several pending entries holding it, the heaviest; the
			// lowest hash breaks a tie, so the answer never follows map
			// order.
			w := c.t.OwnCredit(tally.Credit{Hash: m, TIDs: e.TIDs(sh)})
			if best == nil || w.Greater(out.PendingOwn) || (!out.PendingOwn.Greater(w) && m.Compare(*best) < 0) {
				mm := m
				best, out.PendingOwn = &mm, w
			}
		}
	}
	out.Pending = best
	return out, nil
}

// HeadProof returns the head proof of credit serial as of pool entry at
// of its pool (the selected tip when at is zero), with that pool entry
// (S8-17, D375). An unfollowed pool is ErrNotFollowed; a pool entry not
// held, or a pool with none, is ErrNoProof. Unless anyHeld, a held one
// older than the config's ProofWindow, or off the selected history, is
// ErrProofTooOld (RED-214, BLUE-097). It changes nothing: the head table
// stands at the selected tip again when it returns.
func (c *Series) HeadProof(serial uint64, at hash.Hash, anyHeld bool) (poolentry.Proof, *poolentry.Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := c.s.PoolOf(serial)
	if serial >= c.s.Credits() || k >= c.s.PoolCount() || !c.follows(k) {
		return poolentry.Proof{}, nil, ErrNotFollowed
	}
	p, ok := c.pools[k]
	if !ok {
		return poolentry.Proof{}, nil, ErrNoProof
	}
	window := c.cfg.proofWindow()
	if anyHeld {
		window = -1
	}
	pr, e, err := p.hist.Proof(serial, at, window)
	switch {
	case errors.Is(err, poolhist.ErrProofTooOld):
		return poolentry.Proof{}, nil, fmt.Errorf("%w (the last %d)", ErrProofTooOld, c.cfg.proofWindow())
	case err != nil:
		return poolentry.Proof{}, nil, ErrNoProof
	}
	return pr, e, nil
}

// ErrNoProof: the pool holds no pool entry to prove a head as of (none
// yet, or not the one named).
var ErrNoProof = errors.New("creditpool: no pool entry held to prove the head as of")

// ErrProofTooOld: the pool entry named is held but is neither the
// selected tip nor one of the recent pool entries below it on the
// selected history (RED-214, BLUE-097).
var ErrProofTooOld = errors.New("creditpool: a head proof is served only as of the selected tip or a recent pool entry below it on the selected history")

// CreditChain returns credit serial's head in its pool's selected history
// and up to limit credit entries of the path from its credit root to that
// head, from the from'th (0 the oldest), with the path's whole length
// (S8-07, S8-10's credit chain read, D377; pages, RED-215, D392). A
// credit with no entry, or a pool the node holds nothing of, has its
// credit root as head and no entries. An unfollowed pool is
// ErrNotFollowed. It makes nothing and moves nothing; only the page is
// copied.
func (c *Series) CreditChain(serial, from uint64, limit int) (hash.Hash, []*credit.Entry, uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := c.s.PoolOf(serial)
	if serial >= c.s.Credits() || k >= c.s.PoolCount() || !c.follows(k) {
		return hash.Hash{}, nil, 0, ErrNotFollowed
	}
	p, ok := c.pools[k]
	if !ok {
		return credit.Root(c.h, c.s.PoolID(k), serial), nil, 0, nil
	}
	head, ch, err := c.headAt(p, serial)
	if err != nil || ch == nil {
		return head, nil, 0, err
	}
	es, total, err := ch.PathPage(head, from, limit)
	if err != nil {
		return hash.Hash{}, nil, 0, fmt.Errorf("creditpool: credit %d's head %s: %w", serial, head.Short(), err)
	}
	return head, es, total, nil
}

// headAt returns credit serial's head in pool p's selected history and
// its chain (nil when the head is the credit root and nothing is held),
// with c.mu held.
func (c *Series) headAt(p *pool, serial uint64) (hash.Hash, *creditchain.Chain, error) {
	head, ok := p.hist.Heads().Head(serial)
	if !ok {
		return hash.Hash{}, nil, ErrNotFollowed
	}
	ch := p.chains[serial]
	if ch == nil && head != credit.Root(c.h, p.hist.Heads().Pool(), serial) {
		return hash.Hash{}, nil, fmt.Errorf("creditpool: credit %d's head %s is not held", serial, head.Short())
	}
	return head, ch, nil
}

// chainAt returns credit serial's head in pool p's selected history and
// the credit entries after since on the path to it (since zero, or the
// credit root: from the credit root), with c.mu held. A since not on that
// path is ErrSinceNotOnChain (RED-215, D391).
func (c *Series) chainAt(p *pool, serial uint64, since hash.Hash) (hash.Hash, []*credit.Entry, error) {
	head, ch, err := c.headAt(p, serial)
	if err != nil {
		return hash.Hash{}, nil, err
	}
	root := credit.Root(c.h, p.hist.Heads().Pool(), serial)
	if since.IsZero() {
		since = root
	}
	if ch == nil {
		if since != root {
			return hash.Hash{}, nil, ErrSinceNotOnChain
		}
		return head, nil, nil
	}
	es, err := ch.After(head, since)
	if errors.Is(err, creditchain.ErrNotOnPath) {
		return hash.Hash{}, nil, ErrSinceNotOnChain
	}
	if err != nil {
		return hash.Hash{}, nil, fmt.Errorf("creditpool: credit %d's head %s: %w", serial, head.Short(), err)
	}
	return head, es, nil
}

// ErrSinceNotOnChain: a credit proof's since entry is not on the credit
// chain from the credit root to the credit's head (RED-215, D391).
var ErrSinceNotOnChain = errors.New("creditpool: the since credit entry is not on the credit's chain to its head")

// CreditProof is what a wallet hands on to show a credit's state (S8-07,
// PoO 17.6, D377): the head proof as of the pool's selected tip, the
// credit chain to that head, and the pool entries below the tip back to
// an anchor, which place the pool entry and carry its weight (Black's
// R69 D note).
type CreditProof struct {
	Proof     poolentry.Proof
	PoolEntry *poolentry.Entry
	// Chain is the credit entries from the credit root to the head, or,
	// when Since is set, those after Since (RED-215, D391).
	Chain []*credit.Entry
	Since hash.Hash
	// Below is the selected history's pool entries below the proved one,
	// oldest first; Anchor is what the oldest names as previous (the pool
	// root when they reach it, or the proved one's previous when none).
	Below  []*poolentry.Entry
	Anchor hash.Hash
}

// How far back CreditProof reaches, besides a count of pool entries.
const (
	// BackAll reaches the pool root.
	BackAll = -1
	// BackWindow reaches the config's ProofWindow pool entries back.
	BackWindow = -2
)

// CreditProof returns credit serial's credit proof as of its pool's
// selected tip, with up to back pool entries below it (or BackAll,
// BackWindow). Unless anyHeld, back over the config's ProofWindow, or
// BackAll, is ErrProofTooOld, as a head proof's depth is (RED-214). A
// pool with no selected pool entry is ErrNoProof. With since set (not
// zero, not the credit root), the chain starts after that credit entry,
// which must be on the chain to the head (ErrSinceNotOnChain; RED-215,
// D391). It changes nothing, and one lock covers it all, so the parts
// agree.
func (c *Series) CreditProof(serial uint64, back int, anyHeld bool, since hash.Hash) (CreditProof, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := c.s.PoolOf(serial)
	if serial >= c.s.Credits() || k >= c.s.PoolCount() || !c.follows(k) {
		return CreditProof{}, ErrNotFollowed
	}
	if back == BackWindow {
		back = c.cfg.proofWindow()
	}
	if back < BackAll {
		back = BackAll
	}
	if !anyHeld && (back == BackAll || back > c.cfg.proofWindow()) {
		return CreditProof{}, fmt.Errorf("%w (at most %d pool entries below the tip)", ErrProofTooOld, c.cfg.proofWindow())
	}
	p, ok := c.pools[k]
	if !ok {
		return CreditProof{}, ErrNoProof
	}
	pr, pe, err := p.hist.Proof(serial, hash.Hash{}, -1)
	if err != nil {
		return CreditProof{}, ErrNoProof
	}
	below, anchor, err := p.hist.Below(back)
	if err != nil {
		return CreditProof{}, ErrNoProof
	}
	head, chain, err := c.chainAt(p, serial, since)
	if err != nil {
		return CreditProof{}, err
	}
	if head != pr.Head {
		return CreditProof{}, fmt.Errorf("creditpool: credit %d's head moved during the read", serial)
	}
	if since == credit.Root(c.h, p.hist.Heads().Pool(), serial) {
		since = hash.Hash{}
	}
	return CreditProof{Proof: pr, PoolEntry: pe, Chain: chain, Since: since, Below: below, Anchor: anchor}, nil
}
