package p2p_test

import (
	"runtime"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C22 (D325): splitting a batch scope works out only the pool ids kept,
// and joining a node's own pools into batches works out none, so a batch
// of 2^21 pools costs a split of eight scopes next to nothing. Before, each
// worked out every pool id of the batch first: about 2.9 s and 1.9 GiB a
// split (Black's Round 41 note). There is no cap on a batch's size.
//
// TotalAlloc and the clock are process-wide, so the node's own indexing
// of the batch, which runs in the background, is waited out first, and
// the measure is the least of three tries: beside a loaded machine one
// try could count other work (Black's R53 note; D346). The bounds are
// unchanged.
func TestABatchScopeOfMillionsOfPoolsSplitsCheaply(t *testing.T) {
	const big = 1 << 21
	p := testutil.ExplicitParams(1, big, 4)
	p.AllowClosed, p.AllowRotation = false, false
	x := testutil.ChainReleases(p, 2, func(k uint64) uint64 {
		if k == 1 {
			return big
		}
		return 1
	})
	a, s := chainNode(t, "a", p, x, nil)
	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	bid := x[1].Batch.ID(full.Hash())
	eventually(t, "a to hold the big batch", func() bool {
		hd, ok := a.n.Engine().Versions(s.ID())
		if !ok {
			return false
		}
		n, ok := hd.PoolCount(bid)
		return ok && n == big
	})
	hd, _ := a.n.Engine().Versions(s.ID())
	eventuallyFor(t, 120*time.Second, "a to finish indexing its pools", func() bool { return !hd.Indexing() })
	scope := wire.BatchSection5(p.Issuer, s.ID(), bid)
	one := wire.Section5{Depth: 4, Issuer: p.Issuer, Series: s.ID(), Batch: bid, Pool: full.PoolID(x[1].Batch.StartPool)}
	var took time.Duration
	var alloc uint64
	for try := 0; try < 3; try++ {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		start := time.Now()
		for i := 0; i < 8; i++ {
			if got := a.h.SplitBatches([]wire.Section5{scope}, 8); len(got) != 8 || got[0].Pool != full.PoolID(x[1].Batch.StartPool) {
				t.Fatalf("split %v", got)
			}
		}
		if got := a.h.JoinBatches([]wire.Section5{one}); len(got) != 1 || got[0] != one {
			t.Fatalf("one pool of the big batch joined to %v", got)
		}
		d := time.Since(start)
		runtime.ReadMemStats(&after)
		if n := after.TotalAlloc - before.TotalAlloc; try == 0 || n < alloc {
			alloc = n
		}
		if try == 0 || d < took {
			took = d
		}
	}
	if alloc > 16<<20 || took > 2*time.Second {
		t.Fatalf("eight splits and a join of a batch of %d pools took %v and %d bytes at least", big, took, alloc)
	}
}
