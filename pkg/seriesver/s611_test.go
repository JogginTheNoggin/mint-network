package seriesver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S6-11 (G14.5, D329): a pool named by its number, as a peer's batch-of
// answer names it, is indexed at once with one pool id worked out, with
// no paging of the pool ids before it; a wrong number or a pool id no
// held version has indexes nothing; and the answerer finds the number.
func TestAPoolNamedByNumberIsIndexedAtOnce(t *testing.T) {
	p := testutil.OpenChainParams()
	p.MaxPools = series.NoLimit
	rs := testutil.ChainReleases(p, 1, func(uint64) uint64 { return 5000 })
	base := testutil.MustSeries(p)
	hd, err := seriesver.New(base, seriesver.Config{IndexPools: 16})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hd.AddRelease(rs[0]); err != nil {
		t.Fatal(err)
	}
	s, err := base.Version(rs)
	if err != nil {
		t.Fatal(err)
	}
	last := rs[0].Batch.EndPool
	pid := s.PoolID(last)
	if _, ok := hd.BatchOf(pid); ok {
		t.Fatal("the last pool is indexed already")
	}
	if hd.IndexPoolAt(pid, last-1) || hd.IndexPoolAt(hash.Hash{1}, last) || hd.IndexPoolAt(pid, last+1) {
		t.Fatal("a wrong number or pool id was indexed")
	}
	if !hd.IndexPoolAt(pid, last) {
		t.Fatal("the pool named by its number was not indexed")
	}
	if b, ok := hd.BatchOf(pid); !ok || b != rs[0].Batch.ID(base.Hash()) {
		t.Fatalf("batch of the pool: %v %v", b, ok)
	}
	if k, ok := hd.PoolNumber(pid); !ok || k != last {
		t.Fatalf("number of the pool: %d %v", k, ok)
	}
	_, pe := entries(t, s, last)
	if r, err := hd.AddPoolEntry(pe, local); err != nil || r.Unknown {
		t.Fatalf("pool entry of the pool named: %+v %v", r, err)
	}
	// The pools between are still not indexed: none was worked out.
	if _, ok := hd.BatchOf(s.PoolID(last - 1)); ok {
		t.Fatal("the pool before it was indexed too")
	}
	// The background indexing still reaches every pool once, the one
	// named included.
	for hd.IndexStep(hd.Tip()) {
	}
	if n := len(hd.PoolsOf(rs[0].Batch.ID(base.Hash()))); uint64(n) != last-rs[0].Batch.StartPool+1 {
		t.Fatalf("%d pools indexed in the end", n)
	}
}
