package engine_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// C46 (D445): PoolHome reads a series with batch versions as Versions
// does, and an implied series from its credit pools. For each kind,
// PoolsHolding finds a pool's credit pools, index and batch, Groups and
// Ranges list where the pools are kept, and PoolID names a pool of a
// range.
func TestC46PoolHomeReadsBothKinds(t *testing.T) {
	// A series with batch versions: two batches of 3 and 2 pools.
	p, x, _ := red217Series(t, []uint64{3, 2}, nil)
	s := testutil.MustSeries(p)
	for _, r := range x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	id := s.ID()
	home, ok := e.PoolHome(id)
	if !ok {
		t.Fatal("no pool home")
	}
	hd, ok := home.Versions()
	if !ok {
		t.Fatal("the pool home of a series with versions has none")
	}
	rs := home.Ranges()
	if len(rs) != 2 || rs[1].Start != 3 || rs[1].Count != 2 {
		t.Fatalf("ranges %+v, want batch 0's 3 pools and batch 1's 2 from pool 3", rs)
	}
	if len(home.Groups()) != 2 {
		t.Fatalf("groups %+v, want one per held version", home.Groups())
	}
	b1 := x[1].Batch.ID(s.Hash())
	pid, ok := home.PoolID(rs[1], 1)
	if !ok || pid != s.PoolID(4) {
		t.Fatalf("pool 1 of batch 1 is %s, want pool 4's id", pid.Short())
	}
	at, ok := e.PoolsHolding(id, pid)
	if !ok || at.Batch != b1 || at.Index != 4 {
		t.Fatalf("pool 4 held at %d of batch %s (%v)", at.Index, at.Batch.Short(), ok)
	}
	if cp, _ := hd.Pools(b1); at.Pools != cp {
		t.Fatal("pool 4's credit pools are not batch 1's version's")
	}
	if _, ok := home.PoolID(rs[1], 2); ok {
		t.Fatal("a pool past the range is named")
	}

	// An unknown series has no home; an unknown pool is held nowhere.
	if _, ok := e.PoolHome(hash.Hash{1}); ok {
		t.Fatal("an unknown series has a pool home")
	}
	if _, ok := e.PoolsHolding(id, hash.Hash{2}); ok {
		t.Fatal("an unknown pool id is held")
	}

	// An implied series: one group and one range of every pool.
	im := testutil.ExampleSeries()
	e.AddSeries(im)
	ih, ok := e.PoolHome(im.ID())
	if !ok {
		t.Fatal("no pool home for the implied series")
	}
	if _, ok := ih.Versions(); ok {
		t.Fatal("the implied series has versions")
	}
	if g := ih.Groups(); len(g) != 1 || g[0].Batch != (hash.Hash{}) {
		t.Fatalf("groups %+v, want the credit pools once", g)
	}
	cp, _ := e.CreditPools(im.ID())
	at, ok = e.PoolsHolding(im.ID(), im.PoolID(1))
	b0, _ := im.BatchID(0)
	if !ok || at.Pools != cp || at.Index != 1 || at.Batch != b0 {
		t.Fatalf("pool 1 of the implied series held at %d of batch %s (%v)", at.Index, at.Batch.Short(), ok)
	}
}
