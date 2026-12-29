package engine

import (
	"bytes"
	"cmp"
	"errors"
	"slices"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Pending transactions per credit (S8-01, G13.1, G13.3, D357).
//
// Each series' credit pools hold, beside the pending credit entries, the
// pending transactions of each credit, checked at the credit's head in
// the credit pools: the batch version whose pool the transaction's
// credit_id names. Since CO-12b (D617) TakeTx keeps every pending
// transaction the node takes there alone, and since CO-10 (D623) there
// is no other pending pool.
//
// The set is changed under ctMu, never under e.mu: a credit pools' lock
// may take e.mu (to ask what is followed), so ctMu is taken first, then
// the credit pools' lock, then e.mu, and never the other way.

// creditHome returns the credit pools and series (batch version) that
// hold credit m of series id. For a series with one version it checks
// m's pool id from the series' own pool id cache, never indexing the
// pools (a series of any size, as TestHugeWholeSeriesForwardsATransaction
// has).
func (e *Engine) creditHome(id hash.Hash, m series.CreditID) (*creditpool.Series, *series.Series, bool) {
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil, nil, false
	case hd != nil:
		b, ok := hd.BatchOf(m.Pool)
		if !ok {
			return nil, nil, false
		}
		v, ok := hd.Pools(b)
		if !ok {
			return nil, nil, false
		}
		return v, v.SeriesOf(), true
	}
	s := cp.SeriesOf()
	if tx.CheckCredit(s, m) != nil {
		return nil, nil, false
	}
	return cp, s, true
}

// creditLive is creditHome for a credit whose transactions can still be
// included: under batch versions, the version holding its pool must be on
// the selected chain. A version replaced but still held as a rival routes
// its pools (for its weight and reads), but a transaction displaced or
// pending there is void: every tid names its pool_id, which covers the
// batch_id (PP 6.2, SB 7.4, D451). The node lets go of the pending ones
// when it switches (DropBatchPending); this keeps a later sort from
// carrying them back.
func (e *Engine) creditLive(id hash.Hash, m series.CreditID) (*creditpool.Series, *series.Series, bool) {
	cp, s, ok := e.creditHome(id, m)
	if !ok {
		return nil, nil, false
	}
	if hd, _, err := e.poolsOf(id); err == nil && hd != nil {
		b, ok := hd.BatchOf(m.Pool)
		if !ok {
			return nil, nil, false
		}
		if _, selected, ok := hd.BatchFrom(b); !ok || !selected {
			return nil, nil, false
		}
	}
	return cp, s, true
}

// creditSet returns series id's pending transactions per credit, made on
// first use. The caller holds ctMu.
func (e *Engine) creditSet(id hash.Hash) *mempool.Credits {
	c, ok := e.creditTx[id]
	if !ok {
		c = mempool.NewCredits(e.cfg.PendingPerCredit, e.cfg.MaxPending)
		c.SetAge(e.pendingTxAge(), e.creditClock())
		e.creditTx[id] = c
	}
	return c
}

// HoldCreditTx checks transaction t of series id at its credit's head and
// keeps it in the series' pending transactions per credit if the set
// takes it (S8-01). own marks this node's own payment, which a full set
// makes room for (RK10.1). It returns the peer transaction let go, if
// any. A credit whose pool the series' credit pools do not route, or do
// not follow, is mempool.ErrInvalid's opposite: nothing is held and the
// error is ErrNotFollowed.
func (e *Engine) HoldCreditTx(id hash.Hash, t *tx.Tx, own bool) (*hash.Hash, error) {
	cp, s, ok := e.creditHome(id, t.Credit)
	if !ok {
		return nil, ErrNotFollowed
	}
	tid := t.TID(s.Hash())
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	set := e.creditSet(id)
	var evicted *hash.Hash
	var err error
	if aerr := cp.AtHead(t.Credit.Serial, func(v tx.View) {
		evicted, err = set.Add(s, v, t, tid, own)
	}); aerr != nil {
		return nil, ErrNotFollowed
	}
	return evicted, err
}

// CreditPending returns credit m's pending transactions in series id,
// oldest first: what a credit entry on the credit's head may hold.
func (e *Engine) CreditPending(id hash.Hash, m series.CreditID) []mempool.Item {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	if c, ok := e.creditTx[id]; ok {
		return c.Items(m)
	}
	return nil
}

// CreditPendingLen returns how many pending transactions per credit
// series id holds.
func (e *Engine) CreditPendingLen(id hash.Hash) int {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	if c, ok := e.creditTx[id]; ok {
		return c.Len()
	}
	return 0
}

// CreditPendingTotal returns how many pending transactions per credit
// every series holds.
func (e *Engine) CreditPendingTotal() int {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	n := 0
	for _, c := range e.creditTx {
		n += c.Len()
	}
	return n
}

// RecheckCredits checks the pending transactions of the credits of the
// pools with ids pids again at their heads (every held credit when pids
// is nil), after those heads moved: a pool entry was selected, the pool's
// selected history switched, or the batch version switched (G13.3). The
// transactions of displaced credit entries come back after, oldest pool
// entry first. A credit its series no
// longer routes keeps nothing. It returns the tids dropped.
func (e *Engine) RecheckCredits(id hash.Hash, pids []hash.Hash, displaced []*tx.Tx) (dropped []hash.Hash) {
	var sws []*poolhist.Switch
	if len(displaced) > 0 {
		// One switch holding them all, so they are offered back the same
		// way; what it sorts them into is not read.
		ce := &credit.Entry{Txs: displaced}
		sws = []*poolhist.Switch{{Displaced: []*credit.Entry{ce}}}
	}
	return e.recheckCredits(id, pids, sws)
}

// recheckCredits is RecheckCredits for the displaced transactions of the
// switches sws, which it sorts (S8-11, D381): each that is not Included
// is offered back to the pending transactions at its credit's head, and
// goes in the switch's Carried when it still applies there, else in its
// Void. A transaction that still applies is carried whether or not the
// set keeps it (it may be full, or hold a rival already); one that spends
// a portion a carried one made is carried too (TE 5.4), as is one the set
// holds back for depending on a pending one. A credit the series no
// longer routes, or whose pool is of a batch version off the selected
// chain (replaced, even while still held as a rival), makes its
// transactions void and keeps nothing pending (PP 6.2, SB 7.4, D451).
func (e *Engine) recheckCredits(id hash.Hash, pids []hash.Hash, sws []*poolhist.Switch) (dropped []hash.Hash) {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	set, ok := e.creditTx[id]
	if !ok && len(sws) == 0 {
		return nil
	}
	if !ok {
		set = e.creditSet(id)
	}
	want := map[hash.Hash]bool{}
	for _, p := range pids {
		want[p] = true
	}
	for _, m := range set.Held() {
		if pids != nil && !want[m.Pool] {
			continue
		}
		cp, s, ok := e.creditLive(id, m)
		if ok && cp.AtHead(m.Serial, func(v tx.View) {
			gone := set.Recheck(s, m, v)
			dropped = append(dropped, gone...)
			e.noteDropped(id, m, gone, true)
		}) == nil {
			continue
		}
		var gone []hash.Hash
		for _, it := range set.Items(m) {
			set.Remove(it.TID)
			gone = append(gone, it.TID)
		}
		dropped = append(dropped, gone...)
		e.noteDropped(id, m, gone, false)
	}
	running, ok := e.Series(id)
	if !ok {
		return dropped
	}
	h := running.Hash()
	carried := map[hash.Hash]bool{}
	valid := func(t *tx.Tx) bool {
		cp, s, ok := e.creditLive(id, t.Credit)
		if !ok {
			return false
		}
		tid := t.TID(h)
		var err error
		if cp.AtHead(t.Credit.Serial, func(v tx.View) {
			_, err = set.Add(s, v, t, tid, false)
		}) != nil {
			return false
		}
		if errors.Is(err, mempool.ErrInvalid) && !spendsAny(t, carried) {
			return false
		}
		carried[tid] = true
		return true
	}
	for _, sw := range sws {
		for _, x := range poolhist.Sort(h, sw.Displaced, func(tid hash.Hash) bool { return sw.Included[tid] }, valid) {
			switch x.Class {
			case poolhist.Carried:
				sw.Carried = append(sw.Carried, x.Tx.TID(h))
			case poolhist.Void:
				sw.Void = append(sw.Void, x.Tx.TID(h))
			}
		}
	}
	return dropped
}

// spendsAny reports whether t spends a portion one of the transactions
// tids made.
func spendsAny(t *tx.Tx, tids map[hash.Hash]bool) bool {
	for _, in := range t.Inputs {
		if tids[in.TID] {
			return true
		}
	}
	return false
}

// afterPoolResults rechecks the credits whose heads the results moved
// (S8-01): a pool entry that extended or switched its pool's selected
// history, a layer that switched it, or a batch version switch. The
// displaced transactions of each pool switch are sorted into its Carried
// and Void (D381).
func (e *Engine) afterPoolResults(id hash.Hash, pids []hash.Hash, rs []seriesver.Result) {
	e.ctMu.Lock()
	_, held := e.creditTx[id]
	e.ctMu.Unlock()
	var moved []hash.Hash
	var sws []*poolhist.Switch
	all := false
	for i, r := range rs {
		if r.Switch != nil {
			all = true
		}
		if r.Pool.Outcome == poolhist.Extended || r.Pool.Outcome == poolhist.Switched || r.Pool.Switch != nil {
			if i < len(pids) {
				moved = append(moved, pids[i])
			}
		}
		if sw := r.Pool.Switch; sw != nil && len(sw.Displaced) > 0 {
			sws = append(sws, sw)
		}
	}
	if !held && len(sws) == 0 {
		return
	}
	switch {
	case all:
		e.recheckCredits(id, nil, sws)
	case len(moved) > 0 || len(sws) > 0:
		e.recheckCredits(id, moved, sws)
	}
}

// A pending transaction per credit leaves when a selected credit entry
// includes it, when a recheck at its credit's head finds it no longer
// valid (recheckCredits), or by the age bound (PruneAgedCreditTx).

// pendingTxAge is PendingTxAge with its default.
func (e *Engine) pendingTxAge() time.Duration {
	if e.cfg.PendingTxAge == 0 {
		return creditpool.DefaultPendingAge
	}
	return e.cfg.PendingTxAge
}

// creditClock is the clock pending ages are read from: the credit pools'
// clock where a test sets one, else nil (time.Now).
func (e *Engine) creditClock() func() time.Time {
	if e.cfg.Credit.Now != nil {
		return e.cfg.Credit.Now
	}
	return e.cfg.Versions.Pools.Now
}

// PruneAgedCreditTx lets go, in every series' set per credit, each
// pending transaction held longer than PendingTxAge, and returns how many
// went (RED-209, D359). It only drops pending transactions: never a
// credit or pool entry, nothing a held entry includes, and no Prune runs
// (C35). The node calls it on its aging timer.
func (e *Engine) PruneAgedCreditTx() int {
	now := time.Now()
	if f := e.creditClock(); f != nil {
		now = f()
	}
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	n := 0
	for id, set := range e.creditTx {
		gone := set.PruneAged(now)
		n += len(gone)
		e.noteDropped(id, series.CreditID{}, gone, false)
	}
	return n
}

// Dropped is a pending transaction a set per credit let go of: one a
// recheck at its credit's head found no longer valid there, one whose
// credit the series no longer routes, or one held past PendingTxAge
// (CO-12d, shared list S18). Recheck says a recheck at the head dropped
// it, so a selected or pending credit entry may hold it now: the node
// asks Settlement before it tells it as dropped. Credit is zero for one
// dropped by age.
type Dropped struct {
	Series  hash.Hash
	Credit  series.CreditID
	TID     hash.Hash
	Recheck bool
}

// MaxDropped is the most dropped transactions kept for the node to take;
// past it the oldest go, as the watch stream's own buffer does.
const MaxDropped = 4096

// noteDropped keeps tids, dropped from series id's set per credit, for
// TakeCreditDropped. It runs under ctMu.
func (e *Engine) noteDropped(id hash.Hash, m series.CreditID, tids []hash.Hash, recheck bool) {
	for _, tid := range tids {
		e.dropped = append(e.dropped, Dropped{Series: id, Credit: m, TID: tid, Recheck: recheck})
	}
	if over := len(e.dropped) - MaxDropped; over > 0 {
		e.dropped = slices.Delete(e.dropped, 0, over)
	}
}

// TakeCreditDropped returns the pending transactions the sets per credit
// let go of since the last call, oldest first, and forgets them.
func (e *Engine) TakeCreditDropped() []Dropped {
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	out := e.dropped
	e.dropped = nil
	return out
}

// SubmitTx takes in a transaction sent to this node's interface: it is
// TakeTx(t, Pushed) (S8-04, D388; forwarded since D404).
func (e *Engine) SubmitTx(t *tx.Tx) (TxResult, error) {
	return e.TakeTx(t, Pushed)
}

// TakeTx takes in a transaction on the credit path alone (CO-12b, D617):
// it is checked in full at its credit's head (the stateless checks under
// the credit's batch version, then the state at the head) and held if the
// series' pending transactions per credit take it, under their bounds
// (credit.pending_tx_per_credit, max_pending, age). Nothing else is
// asked first, so a transaction is refused only by the set's own rules
// (C52.1, C9). Its tid goes on the seen list
// only once the set holds it, so one refused because its credit or inputs
// are not held yet is taken when it comes again after them (C52.2, C7).
// A credit the series' credit pools do not route or follow is
// ErrNotFollowed. Forward is the origin's (D404): a peer's node takes it
// the same way (the node's HandleTxFrom calls TakeTx), so it spreads on
// type 10 as any pending transaction does.
func (e *Engine) TakeTx(t *tx.Tx, origin Origin) (TxResult, error) {
	k, err := e.KeyOf(t)
	if err != nil {
		return TxResult{}, err
	}
	_, s, ok := e.creditHome(k.Series, t.Credit)
	if !ok {
		return TxResult{Key: k}, ErrNotFollowed
	}
	tid := t.TID(s.Hash())
	res := TxResult{Key: k, TID: tid}
	var seen bool
	e.under(func() { seen = e.seen.Has(tid) })
	if seen {
		return res, ErrSeen
	}
	if _, err := e.HoldCreditTx(k.Series, t, origin == Local); err != nil {
		return res, err
	}
	e.under(func() { e.seen.Add(tid) })
	res.Forward = origin.forwards()
	return res, nil
}

// CreditPendingAll returns every transaction held per credit (CO-12b,
// D617), each series' credit by credit, oldest first: what the node's
// pending log keeps and what it resends to a peer that reconnects. Since
// CO-12b every pending transaction the node takes is held there alone.
func (e *Engine) CreditPendingAll() []*tx.Tx {
	var out []*tx.Tx
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	for _, set := range e.creditTx {
		for _, m := range set.Held() {
			for _, it := range set.Items(m) {
				out = append(out, it.Tx)
			}
		}
	}
	return out
}

// DropBatchPending lets go, in series id's pending transactions per
// credit, of every one whose credit is of a pool of one of the batch
// versions batches, and returns them, credit by credit (by serial),
// oldest first (S8-11, D414). The node calls it when it switches to
// another chain of batch versions, with the batches that switch moves
// out: their pools are void on the chain the node runs from the reload
// on (SB 7.4), so what is pending there can no longer be included, and
// the watch stream tells each one as void. Only pending transactions go;
// nothing held in an entry and no selection changes.
func (e *Engine) DropBatchPending(id hash.Hash, batches []hash.Hash) []*tx.Tx {
	hd, ok := e.Versions(id)
	if !ok || len(batches) == 0 {
		return nil
	}
	out := make(map[hash.Hash]bool, len(batches))
	for _, b := range batches {
		out[b] = true
	}
	e.ctMu.Lock()
	defer e.ctMu.Unlock()
	set, ok := e.creditTx[id]
	if !ok {
		return nil
	}
	var ms []series.CreditID
	for _, m := range set.Held() {
		if b, ok := hd.BatchOf(m.Pool); ok && out[b] {
			ms = append(ms, m)
		}
	}
	slices.SortFunc(ms, func(a, b series.CreditID) int {
		if c := cmp.Compare(a.Serial, b.Serial); c != 0 {
			return c
		}
		return bytes.Compare(a.Pool[:], b.Pool[:])
	})
	var dropped []*tx.Tx
	for _, m := range ms {
		for _, it := range set.Items(m) {
			set.Remove(it.TID)
			dropped = append(dropped, it.Tx)
		}
	}
	return dropped
}
