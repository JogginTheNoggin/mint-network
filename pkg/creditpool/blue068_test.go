package creditpool_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// wideSeries returns an explicit series of one batch of n pools.
func wideSeries(t *testing.T, n uint64) *series.Series {
	t.Helper()
	p := testutil.ExplicitParams(1, n, 4)
	s := testutil.MustSeries(p)
	for _, r := range testutil.ChainReleases(p, 1, func(uint64) uint64 { return n }) {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// RED-176 (D279): CreditEntry and PoolEntry find what each pool holds
// from the one pool their index names. What a Prune lets go is no longer
// found and leaves the index; what it keeps still is.
func TestBlue068AskLookupIsIndexed(t *testing.T) {
	const pools = 4
	s := wideSeries(t, pools)
	h := s.Hash()
	cs := creditpool.New(s, creditpool.Config{PendingPerCredit: 1}, func(uint64) bool { return true })
	keys := testutil.NewKeys(s)
	var ces, loose []*credit.Entry
	var pes []*poolentry.Entry
	for k := uint64(0); k < pools; k++ {
		pid := s.PoolID(k)
		serial, _ := s.PoolRange(k)
		root := credit.Root(h, pid, serial)
		ce, _, err := credit.Build(context.Background(), s, serial, root, []*tx.Tx{keys.Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		// A rival of ce: over PendingPerCredit, held but not pending, so
		// the next Prune lets it go.
		lo, _, err := credit.Build(context.Background(), s, serial, root, []*tx.Tx{keys.Claim(serial, testutil.P("bob", 100))}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		heads, err := poolentry.HeadsOf(s, k)
		if err != nil {
			t.Fatal(err)
		}
		pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		if r, err := cs.AddCreditEntry(ce, local); err != nil || !r.Pending {
			t.Fatalf("credit entry: %+v %v", r, err)
		}
		if r, err := cs.AddCreditEntry(lo, local); err != nil || r.Pending || r.Known {
			t.Fatalf("rival credit entry: %+v %v", r, err)
		}
		if _, err := cs.AddPoolEntry(k, pe, local); err != nil {
			t.Fatal(err)
		}
		ces, loose, pes = append(ces, ce), append(loose, lo), append(pes, pe)
	}
	find := func(when string, es []*credit.Entry, want bool) {
		t.Helper()
		for k, ce := range es {
			if e, ok := cs.CreditEntry(ce.Hash(s)); ok != want || ok && e.Hash(s) != ce.Hash(s) {
				t.Fatalf("%s: credit entry of pool %d found %v, want %v", when, k, ok, want)
			}
		}
	}
	findPools := func(when string) {
		t.Helper()
		for k, pe := range pes {
			if e, ok := cs.PoolEntry(pe.Hash(h)); !ok || e.Hash(h) != pe.Hash(h) {
				t.Fatalf("%s: pool entry of pool %d not found", when, k)
			}
		}
		var miss hash.Hash
		miss[0] = 0xee
		if _, ok := cs.CreditEntry(miss); ok {
			t.Fatalf("%s: a credit entry not held found", when)
		}
		if _, ok := cs.PoolEntry(miss); ok {
			t.Fatalf("%s: a pool entry not held found", when)
		}
	}
	find("taken", ces, true)
	find("taken", loose, true)
	findPools("taken")
	if c, p := cs.Indexed(); c != 2*pools || p != pools {
		t.Fatalf("taken: the index names %d credit entries and %d pool entries", c, p)
	}
	cs.Prune()
	if c, p := cs.Indexed(); c != pools || p != pools {
		t.Fatalf("after a Prune: the index names %d credit entries and %d pool entries", c, p)
	}
	find("after a Prune", ces, true)
	find("after a Prune", loose, false)
	findPools("after a Prune")
}

// RED-176 (D279): an item that is not taken leaves no pool behind: an
// orphan credit entry or pool entry waiting on an ask, an invalid credit
// entry, a layer on a target not held, nor does a read of a pool's
// selected tip or a credit's state. Pools that hold something stay.
func TestBlue068ItemsNotTakenTouchNoPool(t *testing.T) {
	const pools = 64
	s := wideSeries(t, pools)
	h := s.Hash()
	cs := creditpool.New(s, creditpool.Config{}, func(uint64) bool { return true })
	keys := testutil.NewKeys(s)
	for k := uint64(0); k < pools; k++ {
		pid := s.PoolID(k)
		serial, _ := s.PoolRange(k)
		var prev hash.Hash
		prev[0], prev[1] = 0xab, byte(k)
		orphan, _, err := credit.Build(context.Background(), s, serial, prev, nil, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		if r, err := cs.AddCreditEntry(orphan, local); err != nil || !r.Missing {
			t.Fatalf("orphan credit entry: %+v %v", r, err)
		}
		// A pool entry naming a credit entry not held: Missing.
		ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, pid, serial), []*tx.Tx{keys.Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		heads, err := poolentry.HeadsOf(s, k)
		if err != nil {
			t.Fatal(err)
		}
		pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		if r, err := cs.AddPoolEntry(k, pe, local); err != nil || !r.Missing {
			t.Fatalf("pool entry waiting on its credit entry: %+v %v", r, err)
		}
		if rs, err := cs.AddPoolPage(k, []*poolentry.Entry{pe}, local); err != nil || !rs[0].Missing {
			t.Fatalf("page waiting on its credit entry: %+v %v", rs, err)
		}
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, s.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		if _, counted, err := cs.AddLayer(k, l); err != nil || counted {
			t.Fatalf("layer on a pool entry not held: %v %v", counted, err)
		}
		// Reads: a pool's selected tip, a credit's state at its head.
		if _, _, err := cs.Selected(k); err != nil {
			t.Fatal(err)
		}
		if err := cs.AtHead(serial, func(tx.View) {}); err != nil {
			t.Fatal(err)
		}
		if k == 0 {
			// An invalid credit entry: one of another pool's credit.
			bad := *ce
			bad.Pool = s.PoolID(1)
			if _, err := cs.AddCreditEntry(&bad, local); err == nil {
				t.Fatal("a credit entry naming another pool was taken")
			}
		}
	}
	if n := cs.Touched(); n != 0 {
		t.Fatalf("items not taken and reads left %d pools behind", n)
	}
	// A pool that holds a credit entry stays, and an orphan in it leaves
	// it there.
	serial, _ := s.PoolRange(3)
	ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, s.PoolID(3), serial), []*tx.Tx{keys.Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cs.AddCreditEntry(ce, local); err != nil {
		t.Fatal(err)
	}
	var prev hash.Hash
	prev[0] = 0xcd
	orphan, _, err := credit.Build(context.Background(), s, serial+1, prev, nil, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := cs.AddCreditEntry(orphan, local); err != nil || !r.Missing {
		t.Fatalf("orphan beside a held entry: %+v %v", r, err)
	}
	if n := cs.Touched(); n != 1 {
		t.Fatalf("one pool holds a credit entry; %d kept", n)
	}
	if _, ok := cs.CreditEntry(ce.Hash(s)); !ok {
		t.Fatal("the held credit entry is not found")
	}
}

// RED-176 (D279): a lookup of a hash not held costs no more beside many
// pools than beside few. Before, it looked in every pool: 1,024 times
// the pools, about 1,000 times the cost.
func TestBlue068AskLookupDoesNotGrowWithPools(t *testing.T) {
	cost := func(n uint64) time.Duration {
		s := wideSeries(t, n)
		cs := creditpool.New(s, creditpool.Config{}, func(uint64) bool { return true })
		cs.TouchPools(n)
		var miss hash.Hash
		miss[0] = 0xee
		best := time.Duration(1 << 62)
		for round := 0; round < 5; round++ {
			start := time.Now()
			for i := 0; i < 64; i++ {
				miss[1] = byte(i)
				cs.CreditEntry(miss)
				cs.PoolEntry(miss)
			}
			if d := time.Since(start); d < best {
				best = d
			}
		}
		return best
	}
	few, many := cost(16), cost(16384)
	if many > 50*few+time.Millisecond {
		t.Fatalf("64 lookups: %v beside 16 pools, %v beside 16,384", few, many)
	}
}
