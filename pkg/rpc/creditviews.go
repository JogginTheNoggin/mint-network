package rpc

import (
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The credit-path forms of the pool-wide views (S9-03, D500): GET
// /v1/credit/pools (a summary of a series' pools), GET /v1/credit/tx (a
// transaction's place) and GET /v1/credit/pool/pending (one pool's
// pending transactions). With GET /v1/credit/holdings and GET
// /v1/credit/pending (S8-10) they are what poon pools, tx, pending and
// unspent print with -credit-path. They are GETs, so the view-only token
// reads them, and every input is a hash, a serial or pool the series has,
// or a bounded page, refused before any read.

// DefaultCreditPoolsPage and MaxCreditPoolsPage bound a page of GET
// /v1/credit/pools: each row costs its pool history's branches.
const (
	DefaultCreditPoolsPage = 64
	MaxCreditPoolsPage     = 1024
)

func (h *Handler) creditViewRoutes() {
	h.handle("GET /v1/credit/pools", h.creditPools)
	h.handle("GET /v1/credit/tx", h.creditTx)
	h.handle("GET /v1/credit/pool/pending", h.creditPoolPending)
}

// CreditPoolRow is one pool on the credit path: Followed says the node
// follows it; Tip, Height and Weight are its selected pool history's (the
// pool root, 0 and 0 while the node holds nothing of it); Pending counts
// its credits' pending transactions. FirstSerial and LastSerial are the
// pool's first and last credit serial, under the names plain GET
// /v1/pools uses (CU-17), so the GUI's Pools screen needs only this route.
type CreditPoolRow struct {
	Pool        uint64        `json:"pool"`
	PoolID      hash.Hash     `json:"pool_id"`
	FirstSerial uint64        `json:"start_credit_serial_id"`
	LastSerial  uint64        `json:"end_credit_serial_id"`
	Followed    bool          `json:"followed"`
	Tip         hash.Hash     `json:"tip"`
	Height      uint64        `json:"height"`
	Weight      weight.Weight `json:"weight"`
	Pending     int           `json:"pending"`
}

// CreditPoolsReply is a page of a series' pools from From; Pools is how
// many the series has under the selected batch versions, and Next the
// pool to ask from for the next page, when there is one.
type CreditPoolsReply struct {
	Series hash.Hash       `json:"series"`
	Pools  uint64          `json:"pools"`
	From   uint64          `json:"from"`
	Rows   []CreditPoolRow `json:"rows"`
	Next   *uint64         `json:"next,omitempty"`
}

func (h *Handler) creditPools(w http.ResponseWriter, r *http.Request) {
	id, e := h.seriesParam(r)
	if e != nil {
		writeError(w, e)
		return
	}
	from, e := optUint(r, "from")
	if e != nil {
		writeError(w, e)
		return
	}
	n, e := pageSize(r, "limit", DefaultCreditPoolsPage, MaxCreditPoolsPage)
	if e != nil {
		writeError(w, e)
		return
	}
	rows, count, err := h.n.Engine().CreditPoolRows(id, from, n)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	out := CreditPoolsReply{Series: id, Pools: count, From: from, Rows: make([]CreditPoolRow, len(rows))}
	for i, x := range rows {
		out.Rows[i] = CreditPoolRow{Pool: x.Pool, PoolID: x.PoolID, FirstSerial: x.FirstSerial, LastSerial: x.LastSerial, Followed: x.Followed, Tip: x.Tip, Height: x.Height, Weight: x.Weight, Pending: x.Pending}
	}
	if next := from + uint64(len(rows)); len(rows) > 0 && next < count {
		out.Next = &next
	}
	writeJSON(w, out)
}

// CreditTxReply is where a transaction stands on the credit path: the
// settlement read (GET /v1/settlement) with Series and Serial, and Tx,
// the transaction (watch.Tx, its bytes in
// hex in raw), when the node holds it (pending, or in a credit entry).
// Held is false when the node holds neither the transaction nor an entry
// with it: Level is then none. Without serial in the ask the node finds
// the credit itself (FindCreditTx, D502); Serial is then the credit found,
// and left out with the settlement fields when nothing holds the tid.
type CreditTxReply struct {
	Series hash.Hash `json:"series"`
	Serial *uint64   `json:"credit_serial_id,omitempty"`
	Held   bool      `json:"held"`
	Tx     *watch.Tx `json:"tx,omitempty"`
	SettlementReply
}

func (h *Handler) creditTx(w http.ResponseWriter, r *http.Request) {
	tid, e := queryHash(r, "tid")
	if e != nil {
		writeError(w, e)
		return
	}
	if r.URL.Query().Get("serial") == "" {
		id, e := queryHash(r, "series")
		if e != nil {
			writeError(w, e)
			return
		}
		s, ok := h.n.Engine().SelectedSeries(id)
		if !ok {
			writeError(w, classify(engine.ErrUnknownSeries))
			return
		}
		m, ok := h.n.Engine().FindCreditTx(id, tid)
		if !ok {
			writeJSON(w, CreditTxReply{Series: id, SettlementReply: SettlementReply{TID: tid, Level: engine.LevelNone}})
			return
		}
		h.writeCreditTx(w, s, m, tid)
		return
	}
	s, m, e := h.selectedCredit(r)
	if e != nil {
		writeError(w, e)
		return
	}
	h.writeCreditTx(w, s, m, tid)
}

func (h *Handler) writeCreditTx(w http.ResponseWriter, s *series.Series, m series.CreditID, tid hash.Hash) {
	st, t, err := h.n.Engine().CreditTx(s.ID(), m, tid)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	serial := m.Serial
	out := CreditTxReply{Series: s.ID(), Serial: &serial, SettlementReply: settlementReply(tid, m, st)}
	if t != nil {
		v := watch.TxOf(s, t)
		v.Raw = hex.EncodeToString(t.Encode())
		out.Held, out.Tx = true, &v
	}
	out.Held = out.Held || out.Selected || out.PendingEntry != nil
	writeJSON(w, out)
}

// CreditPoolPendingReply is one pool's pending transactions per credit,
// by credit serial, ascending, each credit's oldest first; Count is how
// many in all.
type CreditPoolPendingReply struct {
	Series  hash.Hash               `json:"series"`
	Pool    uint64                  `json:"pool"`
	PoolID  hash.Hash               `json:"pool_id"`
	Count   int                     `json:"count"`
	Credits []CreditPendingOfCredit `json:"credits"`
}

// CreditPendingOfCredit is one credit's pending transactions.
type CreditPendingOfCredit struct {
	Serial uint64            `json:"credit_serial_id"`
	Txs    []CreditPendingTx `json:"transactions"`
}

func (h *Handler) creditPoolPending(w http.ResponseWriter, r *http.Request) {
	id, e := queryHash(r, "series")
	if e != nil {
		writeError(w, e)
		return
	}
	k, e := queryUint(r, "pool")
	if e != nil {
		writeError(w, e)
		return
	}
	s, ok := h.n.Engine().SelectedSeries(id)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if k >= s.PoolCount() {
		writeError(w, badRequest("pool out of range: the series has %d pools", s.PoolCount()))
		return
	}
	pid := s.PoolID(k)
	out := CreditPoolPendingReply{Series: id, Pool: k, PoolID: pid, Credits: []CreditPendingOfCredit{}}
	for _, c := range h.n.Engine().CreditPoolPending(id, pid) {
		row := CreditPendingOfCredit{Serial: c.Serial, Txs: make([]CreditPendingTx, len(c.Items))}
		for i, it := range c.Items {
			row.Txs[i] = CreditPendingTx{TID: it.TID, Tx: hex.EncodeToString(it.Tx.Encode())}
		}
		out.Count += len(row.Txs)
		out.Credits = append(out.Credits, row)
	}
	writeJSON(w, out)
}

// CreditPools reads a page of series id's pools on the credit path (nil
// id: the node's only followed series), from pool from, limit rows (0:
// the default).
func (c *Client) CreditPools(id *hash.Hash, from uint64, limit int) (CreditPoolsReply, error) {
	q := url.Values{}
	if id != nil {
		q.Set("series", id.String())
	}
	if from != 0 {
		q.Set("from", strconv.FormatUint(from, 10))
	}
	if limit != 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var r CreditPoolsReply
	return r, c.do("GET", "/v1/credit/pools?"+q.Encode(), nil, &r)
}

// CreditTx reads where transaction tid of credit serial stands on the
// credit path; with serial nil the node finds the credit (D502).
func (c *Client) CreditTx(id hash.Hash, serial *uint64, tid hash.Hash) (CreditTxReply, error) {
	q := url.Values{"series": {id.String()}, "tid": {tid.String()}}
	if serial != nil {
		q.Set("serial", strconv.FormatUint(*serial, 10))
	}
	var r CreditTxReply
	return r, c.do("GET", "/v1/credit/tx?"+q.Encode(), nil, &r)
}

// CreditPoolPending reads pool k's pending transactions per credit.
func (c *Client) CreditPoolPending(id hash.Hash, k uint64) (CreditPoolPendingReply, error) {
	q := url.Values{"series": {id.String()}, "pool": {strconv.FormatUint(k, 10)}}
	var r CreditPoolPendingReply
	return r, c.do("GET", "/v1/credit/pool/pending?"+q.Encode(), nil, &r)
}
