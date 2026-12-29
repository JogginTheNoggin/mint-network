package wallet

import (
	"errors"
	"fmt"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/brand"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Request is a payment request: what a receiver sends a payer. It carries
// the policy behind the address so the payer can check, before paying,
// that the address is spendable under the series' rules (the design's
// section 17.6); only the payer learns it.
type Request struct {
	// Kind and Format name the file (RED-157, D239). A request with
	// neither was made before the address change (D238), and is refused.
	Kind    string    `json:"kind,omitempty"`
	Format  int       `json:"format,omitempty"`
	Series  hash.Hash `json:"series"`
	Address hash.Hash `json:"address"`
	Amount  uint64    `json:"amount"`
	Policy  Hex       `json:"policy,omitempty"`
	Memo    string    `json:"memo,omitempty"`
}

// RequestFileKind and RequestFormat name the file poon wallet request
// writes and poon wallet pay -request reads (RED-157, D239). Format 1 is
// the first with the addresses of D238; a later change of how addresses
// are made raises it, so an old request is refused, never paid to an
// address no key can spend.
const (
	RequestFileKind = brand.KindPrefix + "request"
	RequestFormat   = 1
)

// ErrOldRequest: a payment request made before the address change (D238),
// or by a later release. Its address may be one no key can spend.
var ErrOldRequest = errors.New("wallet: the request was made before the address change (D238): ask for a new request")

func decodePolicy(b []byte) (policy.Policy, error) {
	r := encoding.NewReader(b)
	p := policy.DecodePolicy(r)
	if err := r.Finish(); err != nil {
		return p, err
	}
	return p, nil
}

// Check verifies the request against s: its kind and format, its
// series, and that its policy is behind the address and allowed. It
// returns the policy. A request with no policy is refused: nothing would
// show that its address is anyone's, and an address made under an old
// label would burn the units (RED-157).
func (r Request) Check(s *series.Series) (*policy.Policy, error) {
	switch {
	case r.Kind != "" && r.Kind != RequestFileKind:
		return nil, fmt.Errorf("wallet: a %q file, not a payment request (%s)", r.Kind, RequestFileKind)
	case r.Format == 0:
		return nil, ErrOldRequest
	case r.Format > RequestFormat:
		return nil, fmt.Errorf("wallet: the request is format %d, from a later release; this release reads format %d", r.Format, RequestFormat)
	case r.Format < 0:
		return nil, fmt.Errorf("wallet: the request has format %d", r.Format)
	}
	if r.Series != s.ID() {
		return nil, errors.New("wallet: the request is for another series")
	}
	if r.Amount == 0 {
		return nil, errors.New("wallet: the request asks for nothing")
	}
	if len(r.Policy) == 0 {
		return nil, errors.New("wallet: the request carries no policy, so nothing shows its address can be spent: ask for a new request")
	}
	p, err := decodePolicy(r.Policy)
	if err != nil {
		return nil, err
	}
	if s.Address(p) != r.Address {
		return nil, errors.New("wallet: the request's policy is not behind its address")
	}
	if err := CheckPolicy(s, p); err != nil {
		return nil, err
	}
	return &p, nil
}

// PayRequest checks r and pays it.
func (w *Wallet) PayRequest(s *series.Series, n Node, r Request) (*Sent, *Unsigned, error) {
	return w.PayRequestWith(s, n, r, PayOptions{})
}

// PayRequestWith is PayRequest with o's Credits and Change; the request
// gives the address, amount, policy and memo.
func (w *Wallet) PayRequestWith(s *series.Series, n Node, r Request, o PayOptions) (*Sent, *Unsigned, error) {
	p, err := r.Check(s)
	if err != nil {
		return nil, nil, err
	}
	o.Policy, o.Memo = p, r.Memo
	return w.Pay(s, n, r.Address, r.Amount, o)
}

// TxRef names a transaction by its credit and tid.
type TxRef struct {
	Serial uint64    `json:"serial"`
	TID    hash.Hash `json:"tid"`
}

// Expected is a payment the wallet asked for: a request it gave out, and
// the transactions the payer said pay it.
type Expected struct {
	Request Request   `json:"request"`
	Created time.Time `json:"created"`
	TIDs    []TxRef   `json:"tids,omitempty"`
}

// Expected returns the payments asked for, oldest first.
func (w *Wallet) Expected() []*Expected { return w.f.Expected }

// Request makes a payment request for amount units of s to a fresh
// address, and records it as expected.
func (w *Wallet) Request(s *series.Series, amount uint64, memo string) (Request, error) {
	if amount == 0 {
		return Request{}, errors.New("wallet: request at least 1 unit")
	}
	label := "request"
	if memo != "" {
		label = "request: " + memo
	}
	a, err := w.NewAddress(s, label)
	if err != nil {
		return Request{}, err
	}
	r := Request{Kind: RequestFileKind, Format: RequestFormat, Series: s.ID(), Address: a.Address, Amount: amount, Policy: a.Policy.Encode(), Memo: memo}
	w.f.Expected = append(w.f.Expected, &Expected{Request: r, Created: now()})
	return r, nil
}

// Find returns the expected payment to address.
func (w *Wallet) Find(address hash.Hash) (*Expected, bool) {
	for _, e := range w.f.Expected {
		if e.Request.Address == address {
			return e, true
		}
	}
	return nil, false
}

// Tell adds a transaction the payer says pays e, for a leg not yet in
// the selected history.
func (e *Expected) Tell(ref TxRef) {
	for _, r := range e.TIDs {
		if r == ref {
			return
		}
	}
	e.TIDs = append(e.TIDs, ref)
}
