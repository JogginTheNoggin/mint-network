package rpc

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// The address read by credit (S8-14, G22.3, D390): GET /v1/credit/address
// reads what one address holds and has pending on the credit path,
// credit by credit (engine.CreditAddress). serial (repeatable) names the
// credits to read; without it the node reads the credits it holds a
// credit entry or a pending transaction of, from serial from on, at most
// credits of them (default engine.DefaultAddressCredits, at most
// engine.MaxAddressCredits), and next says where the rest start. holdings
// keeps only the first holdings rows; balance and holdings_count still
// cover every one read. It is a GET, so the view-only token reads it.

func (h *Handler) creditAddressRoutes() {
	h.handle("GET /v1/credit/address", h.creditAddress)
}

// CreditAddressHolding is one portion the address holds.
type CreditAddressHolding struct {
	CreditID string    `json:"credit_id"`
	Serial   uint64    `json:"credit_serial_id"`
	TID      hash.Hash `json:"tid"`
	Index    uint32    `json:"index"`
	Amount   uint64    `json:"amount"`
}

// CreditAddressPending is one pending transaction that pays the address
// (received units) or spends portions it holds (spends).
type CreditAddressPending struct {
	CreditID string    `json:"credit_id"`
	Serial   uint64    `json:"credit_serial_id"`
	TID      hash.Hash `json:"tid"`
	Received uint64    `json:"received"`
	Spends   int       `json:"spends"`
}

// CreditAddressReply is the address read by credit.
type CreditAddressReply struct {
	Series  hash.Hash `json:"series"`
	Address hash.Hash `json:"address"`
	// Balance sums every holding read; Credits gives it per credit serial
	// (only credits with a holding).
	Balance       uint64                 `json:"balance"`
	Credits       map[string]uint64      `json:"credits"`
	Holdings      []CreditAddressHolding `json:"holdings"`
	HoldingsCount int                    `json:"holdings_count"`
	Pending       []CreditAddressPending `json:"pending"`
	// CreditsRead counts the credits looked at; Next, when set, is the
	// from of the next page.
	CreditsRead int     `json:"credits_read"`
	Next        *uint64 `json:"next,omitempty"`
}

func (h *Handler) creditAddress(w http.ResponseWriter, r *http.Request) {
	id, e := h.seriesParam(r)
	if e != nil {
		writeError(w, e)
		return
	}
	a, e := queryHash(r, "id")
	if e != nil {
		writeError(w, e)
		return
	}
	q := r.URL.Query()
	if len(q["serial"]) > engine.MaxAddressCredits {
		writeError(w, badRequest("at most %d serials", engine.MaxAddressCredits))
		return
	}
	serials := make([]uint64, 0, len(q["serial"]))
	for _, v := range q["serial"] {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			writeError(w, badRequest("serial: not a number"))
			return
		}
		serials = append(serials, n)
	}
	from, e := optUint(r, "from")
	if e != nil {
		writeError(w, e)
		return
	}
	credits, e := optInt(r, "credits")
	if e != nil {
		writeError(w, e)
		return
	}
	page, e := optInt(r, "holdings")
	if e != nil {
		writeError(w, e)
		return
	}
	if credits < 0 || credits > engine.MaxAddressCredits || page < 0 {
		writeError(w, badRequest("credits must be 0 to %d and holdings 0 or more", engine.MaxAddressCredits))
		return
	}
	ca, err := h.n.Engine().CreditAddress(id, a, serials, from, credits)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	rep := CreditAddressReply{
		Series: id, Address: a, Credits: map[string]uint64{}, Holdings: []CreditAddressHolding{},
		Pending: []CreditAddressPending{}, CreditsRead: ca.Read, Next: ca.Next,
	}
	for _, x := range ca.Holdings {
		rep.Balance += x.Portion.Amount
		rep.Credits[strconv.FormatUint(x.Credit.Serial, 10)] += x.Portion.Amount
		rep.Holdings = append(rep.Holdings, CreditAddressHolding{
			CreditID: creditIDText(x.Credit), Serial: x.Credit.Serial, TID: x.Input.TID, Index: x.Input.Index, Amount: x.Portion.Amount,
		})
	}
	rep.HoldingsCount = len(rep.Holdings)
	if page > 0 && len(rep.Holdings) > page {
		rep.Holdings = rep.Holdings[:page]
	}
	for _, p := range ca.Pending {
		rep.Pending = append(rep.Pending, CreditAddressPending{
			CreditID: creditIDText(p.Credit), Serial: p.Credit.Serial, TID: p.Item.TID, Received: p.Received, Spends: p.Spends,
		})
	}
	writeJSON(w, rep)
}

// CreditAddressQuery is what the address read by credit asks.
type CreditAddressQuery struct {
	Series   *hash.Hash
	Address  hash.Hash
	Serials  []uint64
	From     uint64
	Credits  int
	Holdings int
}

// CreditAddress reads what address q.Address holds and has pending on the
// credit path (D390).
func (c *Client) CreditAddress(q CreditAddressQuery) (CreditAddressReply, error) {
	v := withSeries(url.Values{}, q.Series)
	v.Set("id", q.Address.String())
	for _, s := range q.Serials {
		v.Add("serial", strconv.FormatUint(s, 10))
	}
	if q.From > 0 {
		v.Set("from", strconv.FormatUint(q.From, 10))
	}
	if q.Credits > 0 {
		v.Set("credits", strconv.Itoa(q.Credits))
	}
	if q.Holdings > 0 {
		v.Set("holdings", strconv.Itoa(q.Holdings))
	}
	var out CreditAddressReply
	return out, c.do("GET", "/v1/credit/address?"+v.Encode(), nil, &out)
}
