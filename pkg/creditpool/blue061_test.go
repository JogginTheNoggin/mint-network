package creditpool_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-165: only an item whose pool id is none of this version's pools is
// another history. A credit entry naming another of this version's pool
// ids is invalid; a pool entry naming one is taken in by that pool, never
// sent back as another history; and a weak item is invalid whatever pool
// id it names.
func TestBlue061OwnPoolIDs(t *testing.T) {
	p := testutil.ExampleParams()
	p.MinEntryStrength = 8
	s := testutil.MustSeries(p)
	h := s.Hash()
	if s.PoolCount() < 2 {
		t.Fatal("the example series needs two pools")
	}
	cs := creditpool.New(s, creditpool.Config{}, func(uint64) bool { return true })
	only0 := creditpool.New(s, creditpool.Config{}, func(k uint64) bool { return k == 0 })
	random := func(i byte) hash.Hash { return hash.Hash{0xef, i} }
	local := creditpool.Sender{}

	ce := func(pool hash.Hash, strong bool) *credit.Entry {
		e := &credit.Entry{Pool: pool, Serial: 1, Previous: random(1)}
		for (e.Hash(s).Strength() >= 8) != strong {
			e.Nonce++
		}
		return e
	}
	pe := func(pool hash.Hash, strong bool) *poolentry.Entry {
		e := &poolentry.Entry{Pool: pool, Previous: random(2), Credits: []hash.Hash{random(3)}}
		for (e.Hash(h).Strength() >= 8) != strong {
			e.Nonce++
		}
		return e
	}
	type want struct {
		err            error // nil: no error
		invalid, other bool
	}
	check := func(name string, r creditpool.Result, err error, w want) {
		t.Helper()
		if w.err == nil && err != nil || w.err != nil && !errors.Is(err, w.err) ||
			creditpool.Invalid(err) != w.invalid || creditpool.OtherHistory(err) != w.other {
			t.Fatalf("%s: %+v %v (invalid %v, other history %v)", name, r, err, creditpool.Invalid(err), creditpool.OtherHistory(err))
		}
		if err != nil && (r.Missing || len(r.Want) != 0) {
			t.Fatalf("%s: refused but asks for %d items", name, len(r.Want))
		}
	}

	// Credit entries of credit 1, in pool 0.
	r, err := cs.AddCreditEntry(ce(s.PoolID(1), true), local)
	check("credit entry with pool 1's id", r, err, want{creditpool.ErrOwnPoolID, true, false})
	r, err = cs.AddCreditEntry(ce(random(9), false), local)
	check("weak credit entry with an unknown pool id", r, err, want{credit.ErrWeak, true, false})
	r, err = cs.AddCreditEntry(ce(random(9), true), local)
	check("credit entry with an unknown pool id", r, err, want{credit.ErrWrongPool, false, true})

	// Pool entries offered as pool 0.
	own := pe(s.PoolID(1), true)
	r, err = cs.AddPoolEntry(0, own, local)
	check("pool 1's entry offered as pool 0", r, err, want{})
	if !r.Missing || len(r.Want) != 2 {
		t.Fatalf("pool 1's entry is not taken in by pool 1: %+v", r)
	}
	r, err = only0.AddPoolEntry(0, own, local)
	check("pool 1's entry where pool 1 is not followed", r, err, want{creditpool.ErrNotFollowed, false, false})
	r, err = cs.AddPoolEntry(0, pe(s.PoolID(1), false), local)
	check("weak pool entry with pool 1's id", r, err, want{poolentry.ErrWeak, true, false})
	r, err = cs.AddPoolEntry(0, pe(random(9), false), local)
	check("weak pool entry with an unknown pool id", r, err, want{poolentry.ErrWeak, true, false})
	r, err = cs.AddPoolEntry(0, pe(random(9), true), local)
	check("pool entry with an unknown pool id", r, err, want{poolentry.ErrWrongPool, false, true})
}
