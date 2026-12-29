package engine

import (
	"context"
	"errors"
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// The builder hook for a rival on the credit path (S9-28, D522): a credit
// entry built on a credit's head after a chosen held pool entry of its
// pool (or the pool root), not after the selected tip, and a pool entry on
// that pool entry naming it. It is what a rival claim needs: a credit
// entry on the credit's root, before the claim the selected history holds,
// as poon claim -parent built on the pool-wide path (D161). Nothing here
// is a rule: what is built is taken in through AddCreditEntry and
// AddPoolPage, the same full checks a peer's item has (the credit entry
// design: its Previous a held entry of the credit's chain or its root, its
// transactions valid there; the pool entry design: its Previous a held
// pool entry or the pool root, its head table and head root at that
// point), kept as any rival and selected only once heavier (PO, D248).

// ErrParentNotHeld: the parent named for a build on the credit path is not
// a held pool entry of that pool, nor its root, or a pool entry behind it
// is no longer held.
var ErrParentNotHeld = errors.New("engine: the parent is not a held pool entry of the pool, nor its root")

// ErrNoClaimHeld: before-claim names a credit whose claim the pool's
// selected history does not hold.
var ErrNoClaimHeld = errors.New("engine: the selected history holds no claim of the credit")

// headsAt returns pool k's head table after held pool entry parent (or the
// pool root), replayed from the pool's initial table along the pool
// entries from the root to parent. It reads each pool entry and the
// credit entries it names through the credit pools' own reads, so it takes
// no lock across the walk and changes nothing held; its cost grows with
// parent's height, which is fine for a build a person asks for.
func headsAt(cp *creditpool.Series, k uint64, parent hash.Hash) (*poolentry.Heads, error) {
	s := cp.SeriesOf()
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		return nil, err
	}
	root := poolentry.Root(s.Hash(), s.PoolID(k))
	var path []*poolentry.Entry
	for at := parent; at != root; {
		pe, ok := cp.PoolEntry(at)
		if !ok || pe.Pool != s.PoolID(k) {
			return nil, ErrParentNotHeld
		}
		path = append(path, pe)
		at = pe.Previous
	}
	for i := len(path) - 1; i >= 0; i-- {
		for _, m := range path[i].Credits {
			ce, ok := cp.CreditEntry(m)
			if !ok || !heads.Has(ce.Serial) {
				return nil, fmt.Errorf("%w: credit entry %s, named on the way, is not held", ErrParentNotHeld, m.Short())
			}
			heads.Set(ce.Serial, m)
		}
	}
	return heads, nil
}

// CreditHeadAt returns credit m's head after held pool entry parent of
// its pool (or the pool root): the Previous a credit entry built there
// takes.
func (e *Engine) CreditHeadAt(id hash.Hash, m series.CreditID, parent hash.Hash) (hash.Hash, error) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return hash.Hash{}, ErrNotFollowed
	}
	k := s.PoolOf(m.Serial)
	heads, err := headsAt(cp, k, parent)
	if err != nil {
		return hash.Hash{}, err
	}
	head, ok := heads.Head(m.Serial)
	if !ok {
		return hash.Hash{}, ErrNotFollowed
	}
	return head, nil
}

// BeforeClaim returns the parent of the pool entry of the pool's selected
// history that names credit m's claim (the credit entry on its
// credit_root): where a rival claim is built (-parent before-claim, D161).
func (e *Engine) BeforeClaim(id hash.Hash, m series.CreditID) (hash.Hash, error) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return hash.Hash{}, ErrNotFollowed
	}
	root := credit.Root(s.Hash(), m.Pool, m.Serial)
	head, err := cp.Head(m.Serial)
	if err != nil {
		return hash.Hash{}, ErrNotFollowed
	}
	if head == root {
		return hash.Hash{}, ErrNoClaimHeld
	}
	claim := head
	for {
		ce, ok := cp.CreditEntry(claim)
		if !ok {
			return hash.Hash{}, ErrNoClaimHeld
		}
		if ce.Previous == root {
			break
		}
		claim = ce.Previous
	}
	k := s.PoolOf(m.Serial)
	tip, _, err := cp.Selected(k)
	if err != nil {
		return hash.Hash{}, ErrNotFollowed
	}
	proot := poolentry.Root(s.Hash(), s.PoolID(k))
	for at := tip; at != proot; {
		pe, ok := cp.PoolEntry(at)
		if !ok {
			return hash.Hash{}, ErrNoClaimHeld
		}
		for _, c := range pe.Credits {
			if c == claim {
				return pe.Previous, nil
			}
		}
		at = pe.Previous
	}
	return hash.Hash{}, ErrNoClaimHeld
}

// BuildCreditEntryOn builds a credit entry of credit m of series id
// holding txs, on the credit's head after held pool entry parent of its
// pool (or the pool root), for up to maxTries nonces from start. A claim
// goes only on the credit_root, so a rival claim's parent is a pool entry
// before the selected claim (BeforeClaim) or the pool root. It returns the
// entry and its hash; the caller adds it (AddCreditEntry), whose checks
// decide whether txs are valid there.
func (e *Engine) BuildCreditEntryOn(ctx context.Context, id hash.Hash, m series.CreditID, parent hash.Hash, txs []*tx.Tx, start, maxTries uint64) (*credit.Entry, hash.Hash, error) {
	if len(txs) == 0 {
		return nil, hash.Hash{}, ErrNothingToBuild
	}
	_, s, ok := e.creditHome(id, m)
	if !ok {
		return nil, hash.Hash{}, ErrNotFollowed
	}
	head, err := e.CreditHeadAt(id, m, parent)
	if err != nil {
		return nil, hash.Hash{}, err
	}
	return credit.Build(ctx, s, m.Serial, head, txs, start, maxTries)
}

// BuildPoolEntryOn builds a pool entry of the pool with id pid of series
// id on held pool entry parent (or the pool root), naming entries, each a
// credit entry on its credit's head there, for up to maxTries nonces from
// start. It returns the entry and its hash; the caller adds it
// (AddPoolPage), whose checks decide whether it is a pool entry there.
func (e *Engine) BuildPoolEntryOn(ctx context.Context, id, pid, parent hash.Hash, entries []*credit.Entry, start, maxTries uint64) (*poolentry.Entry, hash.Hash, error) {
	if len(entries) == 0 {
		return nil, hash.Hash{}, ErrNothingToBuild
	}
	cp, k, ok := e.poolHome(id, pid)
	if !ok {
		return nil, hash.Hash{}, ErrNotFollowed
	}
	heads, err := headsAt(cp, k, parent)
	if err != nil {
		return nil, hash.Hash{}, err
	}
	s := cp.SeriesOf()
	plan := poolentry.Plan(s, heads, parent, entries)
	return poolentry.Grind(ctx, s, plan, start, maxTries)
}
