package series_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// sameChain fails unless v holds exactly rs, oldest first.
func sameChain(t *testing.T, name string, v *series.Series, rs []series.Release) {
	t.Helper()
	got := v.Releases()
	if len(got) != len(rs) || v.Batches() != uint64(len(rs)) {
		t.Fatalf("%s: holds %d releases (%d batches), want %d", name, len(got), v.Batches(), len(rs))
	}
	for i := range rs {
		if got[i].Batch != rs[i].Batch {
			t.Fatalf("%s: batch %d differs", name, i)
		}
	}
	if len(rs) > 0 {
		if id, ok := v.NewestID(); !ok || id != rs[len(rs)-1].Batch.ID(v.Hash()) {
			t.Fatalf("%s: NewestID", name)
		}
	}
}

// Versions share their batches' arrays and append in place only when they
// hold the arrays' last slot taken (ORANGE-074): siblings of one version,
// a shorter view and the series they came from each keep their own chain.
func TestOrange074SharedTailKeepsEachChain(t *testing.T) {
	p := testutil.OpenChainParams()
	rs := testutil.ChainReleases(p, 6, func(uint64) uint64 { return 1 })
	held := testutil.MustSeries(p)
	for _, r := range rs[:3] {
		if _, err := held.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	a, err := held.Version(rs[:3])
	if err != nil {
		t.Fatal(err)
	}
	// a's first child takes slot 3 in place; its sibling must copy.
	a1, err := a.Extend(rs[3])
	if err != nil {
		t.Fatal(err)
	}
	alt := rs[3].Batch
	alt.PoolCount, alt.EndPool, alt.EndCredit = 2, alt.StartPool+1, alt.StartCredit+2*p.PoolSize-1
	rival := testutil.SignBatch(held, alt, "issuer")
	a2, err := a.Extend(rival)
	if err != nil {
		t.Fatal(err)
	}
	// The held series appends after a view took the slot: it copies.
	if _, err := held.AddRelease(rs[3]); err != nil {
		t.Fatal(err)
	}
	// A view of a shorter prefix appends: it copies.
	short, err := held.Version(rs[:2])
	if err != nil {
		t.Fatal(err)
	}
	s2, err := short.Extend(rs[2])
	if err != nil {
		t.Fatal(err)
	}
	// Grow each further, so a write into a shared slot would show.
	a11, err := a1.Extend(rs[4])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := held.AddRelease(rs[4]); err != nil {
		t.Fatal(err)
	}
	if _, err := held.AddRelease(rs[5]); err != nil {
		t.Fatal(err)
	}
	sameChain(t, "held", held, rs)
	sameChain(t, "a", a, rs[:3])
	sameChain(t, "a1", a1, rs[:4])
	sameChain(t, "a11", a11, rs[:5])
	sameChain(t, "a2", a2, append(append([]series.Release{}, rs[:3]...), rival))
	sameChain(t, "short", short, rs[:2])
	sameChain(t, "s2", s2, rs[:3])
}

// Many versions extend one version at once; each keeps its own chain (run
// with -race: only the one that takes the slot writes it).
func TestOrange074SiblingsAtOnce(t *testing.T) {
	p := testutil.OpenChainParams()
	rs := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	held := testutil.MustSeries(p)
	if _, err := held.AddRelease(rs[0]); err != nil {
		t.Fatal(err)
	}
	base, err := held.Version(rs[:2])
	if err != nil {
		t.Fatal(err)
	}
	alt := rs[2].Batch
	alt.PoolCount, alt.EndPool, alt.EndCredit = 2, alt.StartPool+1, alt.StartCredit+2*p.PoolSize-1
	rival := testutil.SignBatch(held, alt, "issuer")
	next := []series.Release{rs[2], rival}
	const n = 16
	out := make([]*series.Series, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := base.Extend(next[i%2])
			if err != nil {
				t.Error(err)
				return
			}
			out[i] = v
		}()
	}
	wg.Wait()
	for i, v := range out {
		if v == nil {
			t.FailNow()
		}
		sameChain(t, fmt.Sprint("sibling ", i), v, append(append([]series.Release{}, rs[:2]...), next[i%2]))
	}
	sameChain(t, "base", base, rs[:2])
}

// A chain of versions, each Extend of the one before, as the C16 walk-back
// takes a deep rival: main copied every batch before each (ORANGE-074).
func BenchmarkOrange074ExtendChain(b *testing.B) {
	for _, depth := range []int{640, 4096} {
		p := testutil.OpenChainParams()
		rs := testutil.ChainReleases(p, depth, func(uint64) uint64 { return 1 })
		held := testutil.MustSeries(p)
		if _, err := held.AddRelease(rs[0]); err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprint("depth=", depth), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				v, err := held.Version(rs[:1])
				if err != nil {
					b.Fatal(err)
				}
				for _, r := range rs[1:] {
					if v, err = v.Extend(r); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
