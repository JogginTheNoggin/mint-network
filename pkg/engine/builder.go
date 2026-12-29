package engine

import (
	"context"
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// The credit-path builder (S8-02, G13.4, D360). A node builds a credit
// entry from the pending transactions of one credit, on the credit's head
// in its pool's selected history, and a pool entry from the pending credit
// entries that extend their credits' heads at the pool's selected tip.
// Neither build is taken in here: the caller adds what is built through
// AddCreditEntry and AddPoolPage, the same full checks a peer's item goes
// through (RK10.3, G7.3, G8.5), and the node passes it on as a credit-path
// item. The builder builds only on the selected tip and gives the node's
// own items no weight or choice of their own: a peer's heavier history
// replaces them as any other (C9, Black R63 D amendment 3). The nonce is
// ground with no engine lock held, as Build's is (RED-006).

// ErrNothingToBuild: nothing pending can go in the entry asked for.
var ErrNothingToBuild = creditpool.ErrNothingToBuild

// BuildCreditEntry builds credit m's next credit entry of series id, on
// its head, from its pending transactions (CreditPending): those one entry
// may hold, the first seen of any two that conflict (credit.Choose, TE
// 4.4). The first entry of a credit holds its claim alone. The nonce is
// varied from start for up to maxTries tries. It returns the entry and its
// hash; the caller adds it (AddCreditEntry).
func (e *Engine) BuildCreditEntry(ctx context.Context, id hash.Hash, m series.CreditID, start, maxTries uint64) (*credit.Entry, hash.Hash, error) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return nil, hash.Hash{}, ErrNotFollowed
	}
	head, err := cp.Head(m.Serial)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		return nil, hash.Hash{}, ErrNotFollowed
	}
	if err != nil {
		return nil, hash.Hash{}, err
	}
	first := head == credit.Root(s.Hash(), m.Pool, m.Serial)
	var pending []*tx.Tx
	for _, it := range e.CreditPending(id, m) {
		// The set holds only what is valid at the head; a claim is valid
		// only at the credit_root, where nothing else is.
		if first == it.Tx.IsClaim() {
			pending = append(pending, it.Tx)
		}
	}
	txs := credit.Choose(s.Hash(), pending)
	if len(txs) == 0 {
		return nil, hash.Hash{}, ErrNothingToBuild
	}
	return credit.Build(ctx, s, m.Serial, head, txs, start, maxTries)
}

// BuildPoolEntry builds the next pool entry of the pool with id pid of
// series id, on the pool's selected tip, from the pending credit entries
// that extend their credits' heads there (creditpool.PlanPoolEntryHeld),
// ranking rivals on one head by how many of the pool's pending
// transactions per credit each includes (RED-211, D366). The
// nonce is varied from start for up to maxTries tries. It returns the
// entry and its hash; the caller adds it (AddPoolPage).
func (e *Engine) BuildPoolEntry(ctx context.Context, id, pid hash.Hash, start, maxTries uint64) (*poolentry.Entry, hash.Hash, error) {
	return e.BuildPoolEntryBy(ctx, id, pid, creditpool.RuleTransactions, start, maxTries)
}

// BuildPoolEntryBy is BuildPoolEntry with rivals on one head ranked by
// rule, the node's building choice (S8-03, NP 10, D367): held first under
// every rule.
func (e *Engine) BuildPoolEntryBy(ctx context.Context, id, pid hash.Hash, rule creditpool.Rule, start, maxTries uint64) (*poolentry.Entry, hash.Hash, error) {
	cp, k, ok := e.poolHome(id, pid)
	if !ok {
		return nil, hash.Hash{}, ErrNotFollowed
	}
	// Read under ctMu, then released before the pools' lock (D357's lock
	// order: ctMu is never taken under a credit pools' lock).
	plan, _, err := cp.PlanPoolEntryBy(k, e.heldTIDs(id, pid), rule)
	switch {
	case errors.Is(err, creditpool.ErrNotFollowed):
		return nil, hash.Hash{}, ErrNotFollowed
	case err != nil:
		return nil, hash.Hash{}, err
	}
	return poolentry.Grind(ctx, cp.SeriesOf(), plan, start, maxTries)
}

// poolHome returns the credit pools that hold the pool with id pid of
// series id, and the pool's index in them.
func (e *Engine) poolHome(id, pid hash.Hash) (*creditpool.Series, uint64, bool) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil, 0, false
	case hd != nil:
		b, ok := hd.BatchOf(pid)
		if !ok {
			return nil, 0, false
		}
		if cp, ok = hd.Pools(b); !ok {
			return nil, 0, false
		}
	}
	k, ok := cp.PoolIndex(pid)
	return cp, k, ok
}

// heldTIDs returns the tids of the pending transactions per credit that
// series id holds for the credits of the pool with id pid (RED-211).
func (e *Engine) heldTIDs(id, pid hash.Hash) map[hash.Hash]struct{} {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	set, ok := e.creditTx[id]
	if !ok {
		return nil
	}
	out := map[hash.Hash]struct{}{}
	for _, m := range set.Held() {
		if m.Pool != pid {
			continue
		}
		for _, it := range set.Items(m) {
			out[it.TID] = struct{}{}
		}
	}
	return out
}

// SelectedSeries returns series id under its selected batch version (the
// series itself when it has one version), whose Credit and PoolID name
// the credit_ids and pool ids the node builds on now (S8-15).
func (e *Engine) SelectedSeries(id hash.Hash) (*series.Series, bool) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil, false
	case hd != nil:
		return hd.Selected(), true
	}
	return cp.SeriesOf(), true
}

// PoolIndexOf returns the index of the pool with id pid among series id's
// pools, in the batch version that holds it (S8-03).
func (e *Engine) PoolIndexOf(id, pid hash.Hash) (uint64, bool) {
	_, k, ok := e.poolHome(id, pid)
	return k, ok
}

// SelectedPoolTip returns the pool id of pool k of series id under its
// selected batch version and the selected tip of that pool's credit-path
// history: the pool entry a default layer goes on (S9-27, D504). A pool
// with no pool entry yet is ErrNothingToBuild.
func (e *Engine) SelectedPoolTip(id hash.Hash, k uint64) (pid, tip hash.Hash, err error) {
	s, ok := e.SelectedSeries(id)
	if !ok {
		return hash.Hash{}, hash.Hash{}, ErrUnknownSeries
	}
	if k >= s.PoolCount() {
		return hash.Hash{}, hash.Hash{}, ErrNotFollowed
	}
	pid = s.PoolID(k)
	cp, idx, ok := e.poolHome(id, pid)
	if !ok {
		return pid, hash.Hash{}, ErrNotFollowed
	}
	x, err := cp.History(idx, hash.Hash{}, 0, 0, 0, 0)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		return pid, hash.Hash{}, ErrNotFollowed
	}
	if err != nil {
		return pid, hash.Hash{}, err
	}
	if x.Tip == x.Root {
		return pid, hash.Hash{}, ErrNothingToBuild
	}
	return pid, x.Tip, nil
}

// SelectedCreditTip returns the pool id of credit serial of series id
// under its selected batch version and the credit's head on the credit
// path: the credit entry a default credit-entry layer goes on (S9-27,
// D505). A credit with no credit entry yet is ErrNothingToBuild.
func (e *Engine) SelectedCreditTip(id hash.Hash, serial uint64) (pid, tip hash.Hash, err error) {
	s, ok := e.SelectedSeries(id)
	if !ok {
		return hash.Hash{}, hash.Hash{}, ErrUnknownSeries
	}
	if serial >= s.Credits() {
		return hash.Hash{}, hash.Hash{}, ErrNotFollowed
	}
	m := s.Credit(serial)
	cp, rs, ok := e.creditHome(id, m)
	if !ok {
		return m.Pool, hash.Hash{}, ErrNotFollowed
	}
	head, err := cp.Head(serial)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		return m.Pool, hash.Hash{}, ErrNotFollowed
	}
	if err != nil {
		return m.Pool, hash.Hash{}, err
	}
	if head == credit.Root(rs.Hash(), m.Pool, serial) {
		return m.Pool, hash.Hash{}, ErrNothingToBuild
	}
	return m.Pool, head, nil
}
