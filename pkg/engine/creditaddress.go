package engine

import (
	"slices"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/state"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// The address read by credit (S8-14, G22.3, D390): what one address holds
// and has pending on the credit path, credit by credit, read from each
// credit's chain at its head (CreditHoldings) and from the pending set per
// credit. It reads at most a page of credits, so a request never walks a
// whole series.

// Bounds on the credits one address read looks at.
const (
	DefaultAddressCredits = 256
	MaxAddressCredits     = 4096
)

// CreditAddressHolding is one portion an address holds, with its credit.
type CreditAddressHolding struct {
	Credit series.CreditID
	state.Holding
}

// CreditAddressPending is one pending transaction of a credit that pays
// the address (Received units) or spends a portion it holds (Spends).
type CreditAddressPending struct {
	Credit   series.CreditID
	Item     mempool.Item
	Received uint64
	Spends   int
}

// CreditAddress is the address read by credit.
type CreditAddress struct {
	Holdings []CreditAddressHolding
	Pending  []CreditAddressPending
	// Read counts the credits looked at; Next, when set, is the serial to
	// pass as from for the rest.
	Read int
	Next *uint64
}

// CreditAddress reads address a in series id on the credit path. With
// serials it reads those credits (at most n of them, in order); without,
// the credits from serial from on that hold a credit entry or a pending
// transaction at this node, in serial order, at most n (0: the default;
// at most MaxAddressCredits). A credit not routed or followed is skipped.
func (e *Engine) CreditAddress(id, a hash.Hash, serials []uint64, from uint64, n int) (CreditAddress, error) {
	s, ok := e.SelectedSeries(id)
	if !ok {
		return CreditAddress{}, ErrUnknownSeries
	}
	if n <= 0 {
		n = DefaultAddressCredits
	}
	n = min(n, MaxAddressCredits)
	var want []uint64
	if len(serials) > 0 {
		want = slices.Clone(serials)
	} else {
		want = e.addressCredits(id, from)
	}
	slices.Sort(want)
	want = slices.Compact(want)
	var out CreditAddress
	if len(want) > n {
		next := want[n]
		out.Next, want = &next, want[:n]
	}
	for _, serial := range want {
		m := s.Credit(serial)
		if tx.CheckCredit(s, m) != nil {
			continue
		}
		out.Read++
		hs, err := e.CreditHoldings(id, m)
		if err != nil {
			continue
		}
		mine := map[tx.Input]bool{}
		for _, h := range hs {
			if h.Portion.Address == a {
				out.Holdings = append(out.Holdings, CreditAddressHolding{Credit: m, Holding: h})
				mine[h.Input] = true
			}
		}
		for _, it := range e.CreditPending(id, m) {
			p := CreditAddressPending{Credit: m, Item: it}
			for _, o := range it.Tx.Outputs {
				if o.Address == a {
					p.Received += o.Amount
				}
			}
			for _, in := range it.Tx.Inputs {
				if mine[in] {
					p.Spends++
				}
			}
			if p.Received > 0 || p.Spends > 0 {
				out.Pending = append(out.Pending, p)
			}
		}
	}
	return out, nil
}

// addressCredits returns the serials, from serial from on, of the credits
// series id holds a credit entry of in any batch version, or a pending
// transaction of.
func (e *Engine) addressCredits(id hash.Hash, from uint64) []uint64 {
	var out []uint64
	hd, cp, err := e.poolsOf(id)
	switch {
	case err != nil:
		return nil
	case hd != nil:
		for _, v := range hd.AllPools() {
			out = append(out, v.HeldCredits(from)...)
		}
	default:
		out = append(out, cp.HeldCredits(from)...)
	}
	e.ctMu.Lock()
	if set, ok := e.creditTx[id]; ok {
		for _, m := range set.Held() {
			if m.Serial >= from {
				out = append(out, m.Serial)
			}
		}
	}
	e.ctMu.Unlock()
	return out
}
