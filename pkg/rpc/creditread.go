package rpc

import (
	"encoding/hex"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The credit-path reads (S8-10, G21.2, D373): what protects a payment at
// each level, and a credit's holdings and pending transactions by
// credit_id, each answered from the node's checked state. Every input is
// a hash, a serial the series has, or one of a fixed list of levels, so
// bad input is refused before any read (RK13.2). They are GETs, so the
// view-only token reads them (G21.5).

func (h *Handler) creditReadRoutes() {
	h.handle("GET /v1/settlement", h.settlement)
	h.handle("GET /v1/credit/holdings", h.creditHoldings)
	h.handle("GET /v1/credit/pending", h.creditPending)
}

// selectedCredit reads series and serial from the query and returns the
// series under the selected batch versions with the credit's credit_id.
func (h *Handler) selectedCredit(r *http.Request) (*series.Series, series.CreditID, *Error) {
	id, e := queryHash(r, "series")
	if e != nil {
		return nil, series.CreditID{}, e
	}
	serial, e := queryUint(r, "serial")
	if e != nil {
		return nil, series.CreditID{}, e
	}
	s, ok := h.n.Engine().SelectedSeries(id)
	if !ok {
		return nil, series.CreditID{}, classify(engine.ErrUnknownSeries)
	}
	m := s.Credit(serial)
	if err := tx.CheckCredit(s, m); errors.Is(err, tx.ErrWaiting) {
		return nil, series.CreditID{}, classify(err)
	} else if err != nil {
		return nil, series.CreditID{}, badRequest("serial out of range: the series has %d credits", s.Credits())
	}
	return s, m, nil
}

// SettlementReply is what protects one transaction at each level (PP 7.2
// and 7.4, G19.4, S8-06): Level is the highest it rests on (none,
// transaction, credit-entry or pool-entry), and each level's fields name
// the item it rests on. Only a transaction a selected pool entry includes,
// in a batch version on the selected chain, can be settled; a pending one
// never is (RK5.6, BC3.26).
type SettlementReply struct {
	TID      hash.Hash `json:"tid"`
	CreditID string    `json:"credit_id"`
	Level    string    `json:"level"`
	// TxPending: the pending set per credit holds it; TxLayers is the
	// weight of the layers counted on the tid.
	TxPending bool          `json:"tx_pending"`
	TxLayers  weight.Weight `json:"tx_layers"`
	// PendingEntry and PendingOwn: a pending credit entry holding it, when
	// no selected pool entry does, with own(m).
	PendingEntry *hash.Hash     `json:"pending_entry,omitempty"`
	PendingOwn   *weight.Weight `json:"pending_own,omitempty"`
	// Selected: a selected pool entry, PoolEntry, includes it in credit
	// entry CreditEntry; Own is own(m), From from(p) and Bar bar_X(p).
	Selected    bool           `json:"selected"`
	PoolEntry   *hash.Hash     `json:"pool_entry,omitempty"`
	CreditEntry *hash.Hash     `json:"credit_entry,omitempty"`
	Own         *weight.Weight `json:"own,omitempty"`
	From        *weight.Weight `json:"from,omitempty"`
	Bar         *weight.Weight `json:"bar,omitempty"`
	// Margin is the margin against a known rival (PP 7.3, G10.8, D394),
	// when the transaction is selected and the node holds an inactive
	// history with a spend that conflicts with it; absent otherwise. It is
	// a local read and changes no verdict: settled never reads it (B3.28).
	Margin *MarginReply `json:"margin,omitempty"`
	// Batch is the batch version holding the credit's pool, BatchFrom
	// from(batch), and BatchSelected whether it is on the selected chain.
	Batch         hash.Hash     `json:"batch"`
	BatchFrom     weight.Weight `json:"batch_from"`
	BatchSelected bool          `json:"batch_selected"`
	// At and Threshold echo a request's at and threshold; Settled is the
	// transaction read against them, a local read that changes nothing
	// (B3.28).
	At        string         `json:"at,omitempty"`
	Threshold *weight.Weight `json:"threshold,omitempty"`
	Settled   *bool          `json:"settled,omitempty"`
}

// MarginReply is the margin against the heaviest known rival holding a
// spend that conflicts with the payment (PP 7.3, S8-06, D393, D394):
// RivalTip is that history's tip, Fork the last pool entry it shares with
// the selected history (the pool root when none), Spend the conflicting
// tid, Payment and RivalWeight each history's weight after the fork, and
// Margin how far the payment is ahead (Behind: how far behind, seen only
// between a layer and the reselect it calls for). Rivals counts the held
// histories holding a conflicting spend.
//
// The margin covers conflicts with this transaction's own inputs (or, for
// a claim, its credit) only, not a double spend of an earlier transaction
// it builds on. So a reply with no margin means only that the node holds
// no such rival, never that the payment is safe: the bar is the safe
// bound (PP 7.5, Black C42.2).
type MarginReply struct {
	RivalTip    hash.Hash     `json:"rival_tip"`
	Fork        hash.Hash     `json:"fork"`
	Spend       hash.Hash     `json:"spend"`
	Payment     weight.Weight `json:"payment"`
	RivalWeight weight.Weight `json:"rival_weight"`
	Margin      weight.Weight `json:"margin"`
	Behind      bool          `json:"behind"`
	Rivals      int           `json:"rivals"`
}

func (h *Handler) settlement(w http.ResponseWriter, r *http.Request) {
	s, m, e := h.selectedCredit(r)
	if e != nil {
		writeError(w, e)
		return
	}
	tid, e := queryHash(r, "tid")
	if e != nil {
		writeError(w, e)
		return
	}
	q := r.URL.Query()
	at, th := q.Get("at"), q.Get("threshold")
	if (at == "") != (th == "") {
		writeError(w, badRequest("at and threshold go together"))
		return
	}
	var threshold weight.Weight
	if at != "" {
		if !slices.Contains(engine.SettleLevels, at) {
			writeError(w, badRequest("at must be one of %v", engine.SettleLevels))
			return
		}
		if err := threshold.UnmarshalText([]byte(th)); err != nil {
			writeError(w, badRequest("threshold: %v", err))
			return
		}
	}
	st, err := h.n.Engine().Settlement(s.ID(), m, tid)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	rep := settlementReply(tid, m, st)
	if at != "" {
		ok := st.Settled(at, threshold)
		rep.At, rep.Threshold, rep.Settled = at, &threshold, &ok
	}
	writeJSON(w, rep)
}

// settlementReply is st, the settlement of transaction tid of credit m,
// as the RPC shows it.
func settlementReply(tid hash.Hash, m series.CreditID, st engine.Settlement) SettlementReply {
	rep := SettlementReply{
		TID: tid, CreditID: creditIDText(m), Level: st.Level(), TxPending: st.TxPending, TxLayers: st.TxLayers,
		Selected: st.Selected, Batch: st.Batch, BatchFrom: st.BatchFrom, BatchSelected: st.BatchSelected,
	}
	if st.Pending != nil {
		pe, po := *st.Pending, st.PendingOwn
		rep.PendingEntry, rep.PendingOwn = &pe, &po
	}
	if st.Selected {
		pool, ce, own, from, bar := st.Pool, st.Credit, st.Own, st.From, st.Bar
		rep.PoolEntry, rep.CreditEntry, rep.Own, rep.From, rep.Bar = &pool, &ce, &own, &from, &bar
		if rv := st.Rival; rv != nil {
			mg, behind := rv.Margin()
			rep.Margin = &MarginReply{
				RivalTip: rv.Tip, Fork: rv.Fork, Spend: rv.Spend, Payment: rv.Payment, RivalWeight: rv.Weight,
				Margin: mg, Behind: behind, Rivals: st.Rivals,
			}
		}
	}
	return rep
}

// creditIDText is a credit_id as pool_id/serial, in full.
func creditIDText(m series.CreditID) string {
	return m.Pool.String() + "/" + strconv.FormatUint(m.Serial, 10)
}

func (h *Handler) creditHoldings(w http.ResponseWriter, r *http.Request) {
	s, m, e := h.selectedCredit(r)
	if e != nil {
		writeError(w, e)
		return
	}
	hs, err := h.n.Engine().CreditHoldings(s.ID(), m)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	out := make([]Holding, len(hs))
	for i, x := range hs {
		out[i] = Holding{TID: x.Input.TID, Index: x.Input.Index, Address: x.Portion.Address, Amount: x.Portion.Amount}
	}
	writeJSON(w, out)
}

// CreditPendingTx is one transaction the pending set per credit holds.
type CreditPendingTx struct {
	TID hash.Hash `json:"tid"`
	Tx  string    `json:"tx"`
}

func (h *Handler) creditPending(w http.ResponseWriter, r *http.Request) {
	s, m, e := h.selectedCredit(r)
	if e != nil {
		writeError(w, e)
		return
	}
	items := h.n.Engine().CreditPending(s.ID(), m)
	out := make([]CreditPendingTx, len(items))
	for i, it := range items {
		out[i] = CreditPendingTx{TID: it.TID, Tx: hex.EncodeToString(it.Tx.Encode())}
	}
	writeJSON(w, out)
}

// Settlement reads what protects transaction tid of credit serial
// (S8-10); at and threshold, when at is set, add the settled read.
func (c *Client) Settlement(id hash.Hash, serial uint64, tid hash.Hash, at string, threshold weight.Weight) (SettlementReply, error) {
	q := creditQuery(id, serial)
	q.Set("tid", tid.String())
	if at != "" {
		q.Set("at", at)
		q.Set("threshold", threshold.String())
	}
	var r SettlementReply
	return r, c.do("GET", "/v1/settlement?"+q.Encode(), nil, &r)
}

// CreditHoldings reads credit serial's unspent portions from its credit
// chain (S8-10).
func (c *Client) CreditHoldings(id hash.Hash, serial uint64) ([]Holding, error) {
	var r []Holding
	return r, c.do("GET", "/v1/credit/holdings?"+creditQuery(id, serial).Encode(), nil, &r)
}

// CreditPending reads the pending transactions of credit serial (S8-10).
func (c *Client) CreditPending(id hash.Hash, serial uint64) ([]CreditPendingTx, error) {
	var r []CreditPendingTx
	return r, c.do("GET", "/v1/credit/pending?"+creditQuery(id, serial).Encode(), nil, &r)
}
