package engine

import (
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Settlement levels, lowest first (G19.4, S8-06, D371).
const (
	LevelNone        = "none"
	LevelTransaction = "transaction"
	LevelCreditEntry = "credit-entry"
	LevelPoolEntry   = "pool-entry"
	LevelBatch       = "batch"
)

// SettleLevels lists the levels a settlement threshold may name.
var SettleLevels = []string{LevelTransaction, LevelCreditEntry, LevelPoolEntry, LevelBatch}

// Settlement is what the node holds of one transaction of a credit at
// each level (G19.4, PP 7.2 and 7.4, S8-06, D371). Each level names the
// item it rests on. Only a transaction a selected pool entry includes, in
// a batch version on the selected chain, can be settled: one held only
// pending, in the pending set or a pending credit entry, never is (RK5.6,
// BC3.26). Reading it changes nothing (B3.28). A selected one also
// carries the margin against the heaviest known rival holding a
// conflicting spend (Rival, Rivals; PP 7.3, D393), which Settled never
// reads: a margin changes no verdict.
type Settlement struct {
	creditpool.Settlement
	// TxPending: the transaction is held in the pending set per credit.
	TxPending bool
	// Batch is the batch version holding the credit's pool; BatchFrom is
	// from(batch) along its heaviest chain (zero for a series with one
	// version of each batch, which has no rival to beat), and
	// BatchSelected whether it is on the selected chain.
	Batch         hash.Hash
	BatchFrom     weight.Weight
	BatchSelected bool
}

// Level is the highest level the transaction rests on: pool-entry once a
// selected pool entry includes it, credit-entry while only a pending
// credit entry holds it, transaction while it is only pending or has
// layers, else none. batch is never a level of its own here: a selected
// pool entry rests on its batch, which Settled checks.
func (st Settlement) Level() string {
	switch {
	case st.Selected:
		return LevelPoolEntry
	case st.Pending != nil:
		return LevelCreditEntry
	case st.TxPending || !st.TxLayers.IsZero():
		return LevelTransaction
	}
	return LevelNone
}

// Settled reads the transaction against a receiver's local threshold at
// one level (PP 7.4): a selected pool entry in a batch on the selected
// chain, and at that level the layers on the tid, own(m), bar_X(p) or
// from(batch) at least threshold. The threshold is the receiver's own; it
// changes no verdict and nothing the node holds (B3.28). An unknown level
// is never settled.
func (st Settlement) Settled(level string, threshold weight.Weight) bool {
	if !st.Selected || !st.BatchSelected {
		return false
	}
	var w weight.Weight
	switch level {
	case LevelTransaction:
		w = st.TxLayers
	case LevelCreditEntry:
		w = st.Own
	case LevelPoolEntry:
		w = st.Bar
	case LevelBatch:
		w = st.BatchFrom
	default:
		return false
	}
	return !threshold.Greater(w)
}

// Settlement returns what the node holds of transaction tid of credit m of
// series id (S8-06). A credit the node does not route or follow is
// ErrNotFollowed.
func (e *Engine) Settlement(id hash.Hash, m series.CreditID, tid hash.Hash) (Settlement, error) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return Settlement{}, ErrNotFollowed
	}
	cs, err := cp.Settlement(m.Serial, tid)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		return Settlement{}, ErrNotFollowed
	}
	if err != nil {
		return Settlement{}, err
	}
	out := Settlement{Settlement: cs}
	for _, it := range e.CreditPending(id, m) {
		if it.TID == tid {
			out.TxPending = true
		}
	}
	if hd, ok := e.Versions(id); ok {
		if b, ok := hd.BatchOf(m.Pool); ok {
			out.Batch = b
			out.BatchFrom, out.BatchSelected, _ = hd.BatchFrom(b)
		}
		return out, nil
	}
	if b, ok := s.BatchOfPool(s.PoolOf(m.Serial)); ok {
		out.Batch, out.BatchSelected = b.ID(s.Hash()), true
	}
	return out, nil
}

// HeadProof returns the head proof of credit m of series id as of pool
// entry at (the selected tip when zero), with that pool entry and the
// series (batch version) whose pool it is (S8-17, D375). A credit not
// followed is ErrNotFollowed. Unless anyHeld, at must be the selected tip
// or one of the recent pool entries below it (creditpool.Config
// ProofWindow; creditpool.ErrProofTooOld otherwise, RED-214, BLUE-097);
// with anyHeld, any held pool entry.
func (e *Engine) HeadProof(id hash.Hash, m series.CreditID, at hash.Hash, anyHeld bool) (poolentry.Proof, *poolentry.Entry, *series.Series, error) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return poolentry.Proof{}, nil, nil, ErrNotFollowed
	}
	p, pe, err := cp.HeadProof(m.Serial, at, anyHeld)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		err = ErrNotFollowed
	}
	return p, pe, s, err
}

// CreditChain returns credit m's head in its pool's selected history and
// up to limit credit entries of the path from its credit root to that
// head, from the from'th, with the path's length (S8-07, S8-10, D377;
// pages, D392), and the series under the batch version holding the
// credit.
func (e *Engine) CreditChain(id hash.Hash, m series.CreditID, from uint64, limit int) (hash.Hash, []*credit.Entry, uint64, *series.Series, error) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return hash.Hash{}, nil, 0, nil, ErrNotFollowed
	}
	head, es, total, err := cp.CreditChain(m.Serial, from, limit)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		err = ErrNotFollowed
	}
	return head, es, total, s, err
}

// CreditProof returns credit m's credit proof as of its pool's selected
// tip, with up to back pool entries below it (S8-07, D377), its credit
// chain after since when since is set (D391);
// creditpool.Series.CreditProof says what anyHeld allows.
func (e *Engine) CreditProof(id hash.Hash, m series.CreditID, back int, anyHeld bool, since hash.Hash) (creditpool.CreditProof, *series.Series, error) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return creditpool.CreditProof{}, nil, ErrNotFollowed
	}
	pr, err := cp.CreditProof(m.Serial, back, anyHeld, since)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		err = ErrNotFollowed
	}
	return pr, s, err
}
