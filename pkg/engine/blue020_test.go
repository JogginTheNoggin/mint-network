package engine_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-050, D154: a whole follow but some pools follows every other pool;
// a pool followed by its index or another whole follow puts one back.
func TestFollowSeriesExcept(t *testing.T) {
	s := testutil.ExampleSeries() // two pools
	q := testutil.ExampleParams()
	q = testutil.WithCredits(q, 40) // ten pools
	big := testutil.MustSeries(q)
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	e.AddSeries(big)
	k := func(i uint64) engine.PoolKey { return engine.PoolKey{Series: big.ID(), Index: i} }
	if err := e.FollowSeriesExcept(big.ID(), []uint64{3, 7}); err != nil {
		t.Fatal(err)
	}
	if e.Follows(k(3)) || e.Follows(k(7)) || !e.Follows(k(4)) || !e.FollowsWhole(big.ID()) {
		t.Fatal("except not applied")
	}
	if n := e.FollowedCount(); n != 8 {
		t.Fatalf("followed %d", n)
	}
	if err := e.FollowPool(big.ID(), 3); err != nil || !e.Follows(k(3)) || e.Follows(k(7)) {
		t.Fatalf("a pool followed by index: %v", err)
	}
	if err := e.FollowSeriesExcept(big.ID(), []uint64{7, 8}); err != nil || e.Follows(k(7)) || !e.Follows(k(8)) {
		t.Fatalf("two excepts follow what either follows: %v", err)
	}
	if err := e.FollowSeries(big.ID()); err != nil || !e.Follows(k(7)) {
		t.Fatalf("a whole follow: %v", err)
	}
	if err := e.FollowSeriesExcept(big.ID(), []uint64{40}); err == nil {
		t.Fatal("a pool out of range was taken")
	}
	for _, l := range e.ListedPools() {
		if l.Series == big.ID() && !e.Follows(l) {
			t.Fatalf("listed a pool not followed: %v", l)
		}
	}
}
