package creditpool

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// HistoryEntry is one pool entry of a pool's selected history as the pool
// history read shows it (S8-10, G21.2, D384): the entry, the credit
// entries it lists in its order, own(p) with the count of layers it
// counts, and Weight, the history's weight up to and with it.
type HistoryEntry struct {
	Hash    hash.Hash
	Entry   *poolentry.Entry
	Credits []*credit.Entry
	Own     weight.Weight
	Layers  uint32
	Weight  weight.Weight
}

// Head is one credit's head at the selected tip: a credit entry, or its
// credit_root while the selected history holds none of it.
type Head struct {
	Serial uint64
	Head   hash.Hash
	Root   bool // Head is the credit's credit_root
}

// History is a page of a pool's selected history and what stands at its
// tip (S8-10, D384).
type History struct {
	Pool   hash.Hash // the pool id
	Root   hash.Hash // the pool root, the first pool entry's previous
	Tip    hash.Hash // the selected tip, or Root
	Height uint64
	Weight weight.Weight // the selected history's weight
	// Entries are up to n pool entries after the anchor, oldest first;
	// More says the selected history holds more after them, and OnPath
	// that the anchor is Root or on the selected history (nothing is
	// listed when it is not).
	Entries []HistoryEntry
	More    bool
	OnPath  bool
	// Rivals are up to rivals of the inactive histories' tips, heaviest
	// first (poolhist.TopK).
	Rivals []poolhist.Tip
	// Heads are the heads of up to headsN credits of the pool from its
	// headsFrom-th credit, at the selected tip.
	Heads []Head
}

// History returns a page of pool k's selected history after anchor (the
// pool root when zero), with up to rivals inactive tips and the heads of
// up to headsN of its credits from offset headsFrom. A pool this series
// holds nothing of has an empty history, and no pool history is made for
// the read (D357). It costs the history's branches plus what it returns
// (poolhist.After), never the history's length before the anchor.
func (c *Series) History(k uint64, anchor hash.Hash, n, rivals int, headsFrom uint64, headsN int) (History, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if k >= c.s.PoolCount() || !c.follows(k) {
		return History{}, ErrNotFollowed
	}
	pid := c.s.PoolID(k)
	x := History{Pool: pid, Root: poolentry.Root(c.h, pid)}
	if anchor.IsZero() {
		anchor = x.Root
	}
	first, last := c.s.PoolRange(k)
	if last >= c.s.Credits() {
		last = c.s.Credits() - 1
	}
	var heads []uint64
	for i := uint64(0); i < uint64(max(headsN, 0)) && first+headsFrom+i <= last && first+headsFrom+i >= first; i++ {
		heads = append(heads, first+headsFrom+i)
	}
	p, held := c.pools[k]
	if !held {
		x.Tip, x.OnPath = x.Root, anchor == x.Root
		for _, serial := range heads {
			x.Heads = append(x.Heads, Head{Serial: serial, Head: credit.Root(c.h, pid, serial), Root: true})
		}
		return x, nil
	}
	x.Tip, x.Height, x.Weight = p.hist.Tip(), p.hist.Height(), p.hist.Weight()
	es, cs, more, onPath := p.hist.After(anchor, n)
	x.More, x.OnPath = more, onPath
	for i, e := range es {
		ph := e.Hash(c.h)
		own, layers, _ := p.hist.Stat(ph)
		w, _ := p.hist.WeightOf(ph)
		x.Entries = append(x.Entries, HistoryEntry{Hash: ph, Entry: e, Credits: cs[i], Own: own, Layers: layers, Weight: w})
	}
	x.Rivals = p.hist.TopK(rivals)
	if len(heads) > 0 {
		t := p.hist.Heads()
		for _, serial := range heads {
			h, _ := t.Head(serial)
			x.Heads = append(x.Heads, Head{Serial: serial, Head: h, Root: h == credit.Root(c.h, pid, serial)})
		}
	}
	return x, nil
}
