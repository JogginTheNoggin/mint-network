package batchver

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// RED-164: 20,000 free rival versions of batch 0 next to a selected chain
// of 32 batches. A pool change on the selected chain looks at no version,
// a gain on a rival looks only at the versions built on it, and only a
// loss on the selected chain looks at every held chain. The rivals are
// spared by the first Prune and dropped by the second, and Loose counts
// them for the caller's prune trigger.
func TestBlue060RivalsCostOnlyTheirSubtree(t *testing.T) {
	const batches, rivals = 32, 20000
	s := testutil.ExampleSeries()
	h := s.Hash()
	b0, _ := s.Batch(0)
	root := b0.Previous
	v := New(s, root, tally.New(h, 0))
	mk := func(k uint64, prev hash.Hash, claim int) series.Batch {
		return series.Batch{Series: s.ID(), Serial: k, Previous: prev, PoolCount: 1,
			StartPool: k, EndPool: k, StartCredit: 4 * k, EndCredit: 4*k + 3,
			ClaimAddress: hash.Hash{byte(claim), byte(claim >> 8), byte(claim >> 16), 1}}
	}
	prev := root
	var ids []hash.Hash
	for k := uint64(0); k < batches; k++ {
		b := mk(k, prev, 0)
		if out, _, err := v.Add(b); err != nil || out != Extended {
			t.Fatalf("batch %d: %v %v", k, out, err)
		}
		prev = b.ID(h)
		ids = append(ids, prev)
		v.SetPools(prev, weight.OfStrength(20))
	}
	tip := ids[batches-1]
	var rs []hash.Hash
	for i := 1; i <= rivals; i++ {
		b := mk(0, root, i)
		if out, _, err := v.Add(b); err != nil || out != Inactive {
			t.Fatalf("rival %d: %v %v", i, out, err)
		}
		rs = append(rs, b.ID(h))
	}
	if v.Loose() != rivals {
		t.Fatalf("Loose = %d, want %d", v.Loose(), rivals)
	}
	r := rs[rivals/2]
	// A rival with a child, so its subtree is two versions.
	child := mk(1, r, 0)
	if out, _, _ := v.Add(child); out != Inactive {
		t.Fatalf("rival child: %v", out)
	}

	v.walked = 0
	if _, sw := v.SetPools(tip, weight.OfStrength(21)); sw != nil || v.walked != 0 {
		t.Fatalf("a gain on the selected tip: switch %v, looked at %d versions", sw, v.walked)
	}
	if _, sw := v.SetPools(r, weight.OfStrength(10)); sw != nil || v.walked != 2 {
		t.Fatalf("a gain on a rival: switch %v, looked at %d versions, want its 2", sw, v.walked)
	}
	v.walked = 0
	if _, sw := v.SetPools(r, weight.OfStrength(9)); sw != nil || v.walked != 0 {
		t.Fatalf("a loss on a rival: switch %v, looked at %d versions", sw, v.walked)
	}

	// The selected chain's sums follow its changes.
	if w, _ := v.From(ids[0]); w.Cmp(weight.OfStrength(20).MulUint64(batches-1).Add(weight.OfStrength(21))) != 0 {
		t.Fatalf("From(batch 0) = %v", w)
	}
	// A loss on the selected chain looks at every held chain.
	v.walked = 0
	if _, sw := v.SetPools(tip, weight.OfStrength(20)); sw != nil || v.walked < rivals {
		t.Fatalf("a loss on the selected tip: switch %v, looked at %d versions", sw, v.walked)
	}

	// Pruning: the rivals are held since the last Prune, so spared once.
	if n := v.Prune(0); n != 0 || v.Len() != batches+rivals+1 || v.Loose() != 0 {
		t.Fatalf("first Prune dropped %d, holds %d, loose %d", n, v.Len(), v.Loose())
	}
	if n := v.Prune(0); n != rivals+1 || v.Len() != batches {
		t.Fatalf("second Prune dropped %d, holds %d", n, v.Len())
	}

	// A heavier rival still gets in at batch 0 (no depth limit, C6) and
	// is selected from its own subtree alone.
	b := mk(0, root, rivals+1)
	if out, _, _ := v.Add(b); out != Inactive {
		t.Fatalf("heavy rival: %v", out)
	}
	heavy := b.ID(h)
	v.walked = 0
	_, sw := v.SetPools(heavy, weight.OfStrength(26))
	if sw == nil || v.Tip() != heavy || v.walked != 1 || len(sw.Out) != batches {
		t.Fatalf("heavy rival: switch %+v, tip %v, looked at %d", sw, v.Tip(), v.walked)
	}
	if _, id, ok := v.Selected(0); !ok || id != heavy {
		t.Fatal("Selected(0) is not the heavy rival")
	}
	if _, _, ok := v.Selected(1); ok {
		t.Fatal("Selected(1) after switching to a one-batch chain")
	}
	if w, _ := v.From(heavy); w.Cmp(weight.OfStrength(26)) != 0 {
		t.Fatalf("From(heavy) = %v", w)
	}
	// The old chain, now a rival: From walks only what is built on it.
	if w, _ := v.From(ids[0]); w.Cmp(weight.OfStrength(20).MulUint64(batches)) != 0 {
		t.Fatalf("From(old batch 0) = %v", w)
	}
}
