package seriesver

import (
	"math"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// PoolsOf returns for a batch version that ends at the last pool id,
// 2^64 − 1 (backlog, Blue R56 C; D422): it loops by the batch's pool
// count, so k never wraps past the end. No series can release such a
// batch with few pools (they start at 0 and run on), so the version is
// set in place here.
func TestPoolsOfABatchEndingAtTheLastPoolID(t *testing.T) {
	s := testutil.MustSeries(testutil.OpenChainParams())
	id := hash.Hash{1}
	v := &ver{id: id, s: s, r: series.Release{Batch: series.Batch{StartPool: math.MaxUint64 - 2, EndPool: math.MaxUint64, PoolCount: 3}}}
	hd := &Holder{vers: map[hash.Hash]*ver{id: v}}
	got := hd.PoolsOf(id)
	if len(got) != 3 {
		t.Fatalf("%d pools, want 3", len(got))
	}
	for i, pid := range got {
		if want := s.PoolID(math.MaxUint64 - 2 + uint64(i)); pid != want {
			t.Fatalf("pool %d: %s, want %s", i, pid.Short(), want.Short())
		}
	}
}
