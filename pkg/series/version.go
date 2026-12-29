package series

import (
	"bytes"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// ErrOneVersion is asked of a series whose batch fields follow from the
// series: each of its batches has exactly one version (SB 4), so there is
// no other chain to hold.
var ErrOneVersion = errors.New("series: every batch of this series has one version (its fields follow from the series)")

// Version returns the series under one batch chain (Credit-series step
// 4d-2, D260): rs are the releases of batches 0 to len(rs) − 1 of that
// chain, oldest first, each checked against the one before it as
// AddRelease checks it (SB 3.3, 6). The result shares s's definition and
// policy registry, so it has the same series id, and has its own batch
// state: its pool ids, credit checks (CheckCredit), credit count and pool
// id cache follow that chain alone (Black's C4). A rival version of batch
// k is held as the series of its own chain, beside the series of the
// selected one, and a transaction or entry of either is judged against its
// own. It returns ErrOneVersion for a series whose batch fields follow.
func (s *Series) Version(rs []Release) (*Series, error) {
	if s.batches.chain != nil {
		return nil, ErrOneVersion
	}
	v := &Series{params: s.params, id: s.id, h: s.h, types: s.types, algs: s.algs, reg: s.reg, verified: s.verified}
	v.batches = newBatchState(v)
	f := v.batches.share(s.batches, rs)
	for i, r := range rs[f:] {
		i += f
		if r.Batch.Serial != uint64(i) {
			return nil, fmt.Errorf("%w: release %d is of batch %d", ErrRelease, i, r.Batch.Serial)
		}
		if _, err := v.AddRelease(r); err != nil {
			return nil, err
		}
	}
	return v, nil
}

// NewestID returns the id of the newest batch this series value holds of an
// explicit chain, the version it stands for, or false when it holds none
// or its batch fields follow.
func (s *Series) NewestID() (hash.Hash, bool) {
	st := s.batches
	if st.chain != nil {
		return hash.Zero, false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if len(st.ids) == 0 {
		return hash.Zero, false
	}
	return st.ids[len(st.ids)-1], true
}

// share takes into st, a new explicit chain's state, the releases rs
// begins with that held holds already, as held took them: each was
// checked there against the same batches before it, so it is not checked
// again (ORANGE-066). A release whose batch or witness differs ends the
// shared part. It returns how many it took.
func (st *batchState) share(held *batchState, rs []Release) int {
	held.mu.Lock()
	defer held.mu.Unlock()
	f := 0
	for f < len(rs) && f < len(held.releases) && rs[f].Batch == held.explicit[f] &&
		sameWitness(rs[f].Witness, held.releases[f].Witness) {
		f++
	}
	st.view(held, f)
	return f
}

// view makes st, a new explicit chain's state, the first n batches of
// held, which held's mutex guards. held only appends to its slices, so
// their first n entries never change; capped at n, an append here copies
// them first. The issuers come from held's firsts, not from a walk.
func (st *batchState) view(held *batchState, n int) {
	if held.tail == nil {
		held.tail = new(atomic.Int64)
		held.tail.Store(int64(len(held.explicit)))
	}
	st.tail = held.tail
	st.explicit = held.explicit[:n]
	st.ids = held.ids[:n]
	st.releases = held.releases[:n]
	for _, i := range held.firsts {
		if i < n {
			st.firsts = append(st.firsts, i)
			st.issuers[held.explicit[i].Issuer] = true
		}
	}
	st.origin = held
	if held.origin != nil {
		st.origin = held.origin
	}
	st.exists.Store(uint64(n))
}

// Extend returns the series under s's chain followed by release r, a new
// value as Version returns, with s unchanged. s's releases are taken as s
// took them. When r is the release that follows them in the chain they
// were shared from, the result shares it too and nothing is checked or
// copied; otherwise r is checked as AddRelease checks it, and s's batches
// are copied once (ORANGE-067).
func (s *Series) Extend(r Release) (*Series, error) {
	st := s.batches
	if st.chain != nil {
		return nil, ErrOneVersion
	}
	v := &Series{params: s.params, id: s.id, h: s.h, types: s.types, algs: s.algs, reg: s.reg, verified: s.verified}
	v.batches = newBatchState(v)
	st.mu.Lock()
	n := len(st.releases)
	if r.Batch.Serial != uint64(n) {
		st.mu.Unlock()
		return nil, fmt.Errorf("%w: release %d is of batch %d", ErrRelease, n, r.Batch.Serial)
	}
	if o := st.origin; o != nil {
		o.mu.Lock()
		next := len(o.releases) > n && o.releases[n].Batch == r.Batch && sameWitness(o.releases[n].Witness, r.Witness)
		if next {
			v.batches.view(o, n+1)
		}
		o.mu.Unlock()
		if next {
			st.mu.Unlock()
			return v, nil
		}
	}
	v.batches.view(st, n)
	st.mu.Unlock()
	if _, err := v.AddRelease(r); err != nil {
		return nil, err
	}
	return v, nil
}

func sameWitness(a, b policy.Witness) bool {
	return a.Policy.Type == b.Policy.Type && bytes.Equal(a.Policy.Params, b.Policy.Params) && bytes.Equal(a.Data, b.Data)
}
