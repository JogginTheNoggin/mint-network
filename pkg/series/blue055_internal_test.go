package series

import (
	"context"
	"testing"
)

// RED-158: ids asked again for batches spread past the newest and the
// last one answered come from the chain's recent ids, with no walk from a
// mark, and stay exact; the recent ids never pass recentIDs.
func TestBlue055RecentIDsSpareTheWalk(t *testing.T) {
	defer func(b uint64, m, r int) { idChunk, maxMarks, recentIDs = b, m, r }(idChunk, maxMarks, recentIDs)
	idChunk, maxMarks, recentIDs = 64, 16, 8
	s := impliedForTest(t)
	const n = 5000
	want := naive(s, n)
	ctx := context.Background()
	if _, err := s.impliedID(ctx, n-1); err != nil {
		t.Fatal(err)
	}
	c := s.batches.chain
	if c.stride < 256 {
		t.Fatalf("stride %d: too short to walk", c.stride)
	}
	// Batches between marks, in turn, as transactions over several pools.
	ks := []uint64{1001, 2003, 3007, 4013}
	for _, k := range ks {
		if id, _ := s.impliedID(ctx, k); id != want[k] {
			t.Fatalf("batch %d differs", k)
		}
	}
	first := c.walked
	if first == 0 {
		t.Fatal("no walk counted")
	}
	for range 100 {
		for _, k := range ks {
			if id, _ := s.impliedID(ctx, k); id != want[k] {
				t.Fatalf("batch %d differs", k)
			}
		}
	}
	if c.walked != first {
		t.Fatalf("asked again, the chain walked %d more hashes", c.walked-first)
	}
	// Bounded: more batches than recentIDs, each still exact.
	for k := uint64(1); k < n; k += 97 {
		if id, _ := s.impliedID(ctx, k); id != want[k] {
			t.Fatalf("batch %d differs", k)
		}
	}
	if len(c.recent) > recentIDs {
		t.Fatalf("%d recent ids, more than %d", len(c.recent), recentIDs)
	}
}
