package engine

import (
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/state"
)

// CreditHoldings returns credit m's unspent portions in series id, read
// from its credit chain at its head in its pool's selected history (S8-04,
// G19.1): by credit_id, so the batch version whose pool m names answers
// (creditHome).
func (e *Engine) CreditHoldings(id hash.Hash, m series.CreditID) ([]state.Holding, error) {
	cp, _, ok := e.creditHome(id, m)
	if !ok {
		return nil, ErrNotFollowed
	}
	hs, err := cp.Holdings(m.Serial)
	if errors.Is(err, creditpool.ErrNotFollowed) {
		return nil, ErrNotFollowed
	}
	return hs, err
}

// CreditBalance sums the units of credits ms of series id held by the
// addresses in owners, per credit_id, from CreditHoldings. A credit not
// routed or followed is left out.
func (e *Engine) CreditBalance(id hash.Hash, ms []series.CreditID, owners func(hash.Hash) bool) map[series.CreditID]uint64 {
	out := make(map[series.CreditID]uint64, len(ms))
	for _, m := range ms {
		hs, err := e.CreditHoldings(id, m)
		if err != nil {
			continue
		}
		var sum uint64
		for _, h := range hs {
			if owners == nil || owners(h.Portion.Address) {
				sum += h.Portion.Amount
			}
		}
		out[m] = sum
	}
	return out
}
