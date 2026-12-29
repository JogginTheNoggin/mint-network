package engine

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The credit-path views (S9-03, D500): a summary
// of a series' pools, a transaction's place, and the pending set of one
// pool, each read from the pool histories and the pending set per credit
// the credit path keeps, so a node that builds only on the credit path
// shows what it holds.

// CreditPoolRow is one pool of a series on the credit path: Followed says
// the node follows it; Tip, Height and Weight are its selected pool
// history's (the pool root, 0 and zero while it holds nothing); Pending
// counts the pending transactions of its credits. FirstSerial and
// LastSerial are the pool's first and last credit serial (Series.PoolRange,
// the same for implied and explicit chain series; CU-17).
type CreditPoolRow struct {
	Pool        uint64
	PoolID      hash.Hash
	FirstSerial uint64
	LastSerial  uint64
	Followed    bool
	Tip         hash.Hash
	Height      uint64
	Weight      weight.Weight
	Pending     int
}

// CreditPoolRows returns the rows of up to n pools of series id from pool
// from, under the selected batch versions, with the number of pools the
// selected series has. Each row costs its pool history's branches, never
// its length (creditpool.History with no entries).
func (e *Engine) CreditPoolRows(id hash.Hash, from uint64, n int) ([]CreditPoolRow, uint64, error) {
	s, ok := e.SelectedSeries(id)
	if !ok {
		return nil, 0, ErrUnknownSeries
	}
	count := s.PoolCount()
	pending := e.creditPendingByPool(id)
	var rows []CreditPoolRow
	for k := from; k < count && len(rows) < n; k++ {
		first, last := s.PoolRange(k)
		row := CreditPoolRow{Pool: k, PoolID: s.PoolID(k), FirstSerial: first, LastSerial: last, Pending: pending[s.PoolID(k)]}
		if cp, k2, err := e.selectedPools(id, k); err == nil {
			if x, err := cp.History(k2, hash.Zero, 0, 0, 0, 0); err == nil {
				row.Followed, row.Tip, row.Height, row.Weight = true, x.Tip, x.Height, x.Weight
			}
		}
		rows = append(rows, row)
	}
	return rows, count, nil
}

// creditPendingByPool counts series id's pending transactions per credit
// by pool id.
func (e *Engine) creditPendingByPool(id hash.Hash) map[hash.Hash]int {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	out := map[hash.Hash]int{}
	if c, ok := e.creditTx[id]; ok {
		for _, m := range c.Held() {
			out[m.Pool] += len(c.Items(m))
		}
	}
	return out
}

// CreditPendingOf is one credit's pending transactions, oldest first.
type CreditPendingOf struct {
	Serial uint64
	Items  []mempool.Item
}

// CreditPoolPending returns the pending transactions of every credit of
// pool pid of series id that holds one, by credit serial, ascending. It
// is bounded by the series' pending limit (credit.pending_tx_limit).
func (e *Engine) CreditPoolPending(id, pid hash.Hash) []CreditPendingOf {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	c, ok := e.creditTx[id]
	if !ok {
		return nil
	}
	var out []CreditPendingOf
	for _, m := range c.Held() {
		if m.Pool != pid {
			continue
		}
		if items := c.Items(m); len(items) > 0 {
			out = append(out, CreditPendingOf{Serial: m.Serial, Items: items})
		}
	}
	for i := 1; i < len(out); i++ { // few credits: insertion sort by serial
		for j := i; j > 0 && out[j].Serial < out[j-1].Serial; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// CreditTx returns where transaction tid of credit m of series id stands
// (Settlement) and the transaction itself when the node holds it: in the
// pending set per credit, in the credit entry a selected pool entry
// includes it in, or in the pending credit entry that holds it. A credit
// the node does not route or follow is ErrNotFollowed.
func (e *Engine) CreditTx(id hash.Hash, m series.CreditID, tid hash.Hash) (Settlement, *tx.Tx, error) {
	st, err := e.Settlement(id, m, tid)
	if err != nil {
		return st, nil, err
	}
	for _, it := range e.CreditPending(id, m) {
		if it.TID == tid {
			return st, it.Tx, nil
		}
	}
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return st, nil, ErrNotFollowed
	}
	var where []hash.Hash
	if st.Selected {
		where = append(where, st.Credit)
	}
	if st.Pending != nil {
		where = append(where, *st.Pending)
	}
	for _, ce := range where {
		ent, ok := cp.CreditEntry(ce)
		if !ok {
			continue
		}
		for _, t := range ent.Txs {
			if t.TID(s.Hash()) == tid {
				return st, t, nil
			}
		}
	}
	return st, nil, nil
}

// FindCreditTx returns the credit of transaction tid of series id when
// the node holds it on the credit path: pending (an index by tid), or in
// a pending credit entry or a held pool entry of any batch version's
// pools (creditpool.FindTx: one index lookup per held pool, then the
// entries that hold it). ok is false when nothing holds it.
func (e *Engine) FindCreditTx(id, tid hash.Hash) (series.CreditID, bool) {
	e.ctMu.Lock()
	if c, ok := e.creditTx[id]; ok {
		if m, ok := c.Where(tid); ok {
			e.ctMu.Unlock()
			return m, true
		}
	}
	e.ctMu.Unlock()
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return series.CreditID{}, false
	case hd != nil:
		for _, v := range hd.AllPools() {
			if t, ok := v.FindTx(tid); ok {
				return t.Credit, true
			}
		}
	default:
		if t, ok := cp.FindTx(tid); ok {
			return t.Credit, true
		}
	}
	return series.CreditID{}, false
}
