package watch

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Pool is one followed pool, as the follow reply lists it: its place in
// its series and the credits it holds. Since CO-12d (D621) it carries no
// pool-wide history numbers; the credit path's are on the pool views.
type Pool struct {
	Series      hash.Hash `json:"series"`
	Pool        uint64    `json:"pool"`
	FirstSerial uint64    `json:"start_credit_serial_id"`
	LastSerial  uint64    `json:"end_credit_serial_id"`
}

// Pools lists the followed pools that f's series, pool and serial fields
// select, by series id and then index.
func Pools(e *engine.Engine, f filter.Filter) []Pool {
	var out []Pool
	for _, k := range e.ListedPools() {
		s, _ := e.Series(k.Series)
		first, last := s.PoolRange(k.Index)
		if !f.MatchScope(k.Series, k.Index, first, last) {
			continue
		}
		out = append(out, Pool{Series: k.Series, Pool: k.Index, FirstSerial: first, LastSerial: last})
	}
	return out
}
