package seriesver_test

import (
	"errors"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-166: one release of 2^30 pools is taken in bounded time with one
// ask for its pools, which PoolIDs pages at most IndexPools at a time; a
// credit entry of a pool not yet indexed is routed by its serial, and a
// pool entry of one waits, Unknown, until its page is reached.
func TestBlue062ReleaseOfManyPools(t *testing.T) {
	p := testutil.OpenChainParams()
	p.MaxPools = series.NoLimit
	rs := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 1 << 30 })
	base := testutil.MustSeries(p)
	hd, err := seriesver.New(base, seriesver.Config{})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	res, err := hd.AddRelease(rs[0])
	if took := time.Since(start); err != nil || took > 2*time.Second {
		t.Fatalf("AddRelease of 2^30 pools: %v, took %v", err, took)
	}
	id := res.Batch
	if len(res.Want) != 2 || !hasWant(res.Want, seriesver.Want{Kind: seriesver.WantPools, Hash: id}) {
		t.Fatalf("asks for a batch of 2^30 pools: %d, %+v", len(res.Want), res.Want[:min(len(res.Want), 4)])
	}
	if ids := hd.PoolIDs(id, 0, 1<<20); len(ids) != seriesver.DefaultIndexPools {
		t.Fatalf("a page of pool ids: %d", len(ids))
	}
	s, err := base.Version(rs)
	if err != nil {
		t.Fatal(err)
	}
	k := uint64(1 << 29)
	ce, _ := entries(t, s, k)
	if r, err := hd.AddCreditEntry(ce, local); err != nil || r.Unknown || !r.Pool.Pending {
		t.Fatalf("credit entry of pool 2^29: %+v %v", r, err)
	}
	k2 := k + 5
	_, pe := entries(t, s, k2)
	if r, err := hd.AddPoolEntry(pe, local); err != nil || !r.Unknown {
		t.Fatalf("pool entry of a pool not yet indexed: %+v %v", r, err)
	}
	if ids := hd.PoolIDs(id, k2, 1); len(ids) != 1 || ids[0] != s.PoolID(k2) {
		t.Fatalf("PoolIDs of pool k2: %v", ids)
	}
	if r, err := hd.AddPoolEntry(pe, local); err != nil || r.Unknown {
		t.Fatalf("pool entry once its pool is paged: %+v %v", r, err)
	}
}

// RED-168: an item naming a pool id no held version has is checked for
// its own work first, so a weak one is invalid with no ask; at-strength
// items ask once per pool id, at most MaxAsked pool ids between Prunes.
func TestBlue062UnknownPoolIDs(t *testing.T) {
	p := testutil.OpenChainParams()
	p.MinEntryStrength, p.MinLayerStrength = 8, 8
	base := testutil.MustSeries(p)
	h := base.Hash()
	for _, r := range testutil.ChainReleases(p, 1, func(uint64) uint64 { return 1 }) {
		if _, err := base.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	hd, err := seriesver.New(base, seriesver.Config{MaxAsked: 2})
	if err != nil {
		t.Fatal(err)
	}
	pid := func(i int) hash.Hash { return hash.Hash{0xfe, byte(i), byte(i >> 8)} }
	ce := func(pool hash.Hash, prev int, strong bool) *credit.Entry {
		e := &credit.Entry{Pool: pool, Serial: 1, Previous: pid(prev)}
		for (e.Hash(base).Strength() >= 8) != strong {
			e.Nonce++
		}
		return e
	}
	pe := &poolentry.Entry{Pool: pid(1), Previous: pid(2)}
	for pe.Hash(h).Strength() >= 8 {
		pe.Nonce++
	}
	l := layer.Leveled{Level: layer.LevelPoolEntry, Target: pid(3)}
	for l.Strength(h) >= 8 {
		l.Nonce++
	}

	r, err := hd.AddCreditEntry(ce(pid(1), 0, false), local)
	if !errors.Is(err, credit.ErrWeak) || !creditpool.Invalid(err) || len(r.Want) != 0 {
		t.Fatalf("weak credit entry: %+v %v", r, err)
	}
	if rs, err := hd.AddPoolPage([]*poolentry.Entry{pe}, local); !errors.Is(err, poolentry.ErrWeak) || !creditpool.Invalid(err) || len(rs) != 0 {
		t.Fatalf("weak pool entry: %+v %v", rs, err)
	}
	if r, _, err := hd.AddLayer(pid(1), l); !errors.Is(err, tally.ErrWeak) || !creditpool.Invalid(err) || len(r.Want) != 0 {
		t.Fatalf("weak layer: %+v %v", r, err)
	}

	asks := 0
	for i := range 1000 {
		r, err := hd.AddCreditEntry(ce(pid(1), i, true), local)
		if err != nil || !r.Unknown {
			t.Fatalf("item %d: %+v %v", i, r, err)
		}
		asks += len(r.Want)
	}
	if asks != 1 {
		t.Fatalf("1,000 items naming one unknown pool id made %d asks", asks)
	}
	// MaxAsked 2: a second pool id is asked about, a third waits.
	if r, _ := hd.AddCreditEntry(ce(pid(2), 0, true), local); len(r.Want) != 1 {
		t.Fatalf("second unknown pool id: %+v", r)
	}
	if r, _ := hd.AddCreditEntry(ce(pid(4), 0, true), local); !r.Unknown || len(r.Want) != 0 {
		t.Fatalf("third unknown pool id past MaxAsked: %+v", r)
	}
	// Prune forgets the asks: pruning only delays.
	hd.Prune()
	if r, _ := hd.AddCreditEntry(ce(pid(4), 0, true), local); len(r.Want) != 1 {
		t.Fatalf("third unknown pool id after Prune: %+v", r)
	}
}
