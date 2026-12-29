package poolentry_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-156 (D239): a pool too large for a head table is ErrTooLarge, not a
// panic, and the table that holds no leaves gives the same roots and
// proofs as the whole tree of the head root addendum.
func TestBlue054HeadsTooLarge(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	for _, size := range []uint64{0, 1<<40 + 1, 1 << 62, 1<<63 + 1, ^uint64(0)} {
		if _, err := poolentry.NewHeads(h, hash.Hash{1}, 0, size); !errors.Is(err, poolentry.ErrTooLarge) {
			t.Fatalf("size %d: %v", size, err)
		}
	}
}

// naiveRoot is the head root by the addendum, with every leaf.
func naiveRoot(h hash.Func, pool hash.Hash, start, size uint64, heads []hash.Hash) hash.Hash {
	d := poolentry.Depth(size)
	level := make([]hash.Hash, 1<<d)
	for i := range level {
		if uint64(i) < size {
			level[i] = poolentry.Leaf(h, pool, start+uint64(i), heads[i])
		} else {
			level[i] = poolentry.Empty(h, pool)
		}
	}
	for len(level) > 1 {
		up := make([]hash.Hash, len(level)/2)
		for j := range up {
			up[j] = poolentry.Node(h, level[2*j], level[2*j+1])
		}
		level = up
	}
	return level[0]
}

func TestBlue054HeadsMatchTheAddendum(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	pool := hash.Hash{7}
	for _, size := range []uint64{1, 2, 3, 5, 8, 13, 32} {
		start := 100 * size
		tr := mustHeads(t)(poolentry.NewHeads(h, pool, start, size))
		heads := make([]hash.Hash, size)
		for i := range heads {
			heads[i] = credit.Root(h, pool, start+uint64(i))
		}
		for step := uint64(0); step <= 2*size; step++ {
			if got, want := tr.Root(), naiveRoot(h, pool, start, size, heads); got != want {
				t.Fatalf("size %d step %d: root %s, want %s", size, step, got.Short(), want.Short())
			}
			for i := uint64(0); i < size; i++ {
				sib, ok := tr.Proof(start + i)
				p := poolentry.Proof{Pool: pool, Serial: start + i, Head: heads[i], Siblings: sib}
				if !ok || poolentry.CheckProof(h, start, size, p, tr.Root()) != nil {
					t.Fatalf("size %d step %d: proof of %d", size, step, i)
				}
			}
			i := (step * 7) % size
			heads[i] = hash.Hash{byte(step), byte(i), 9}
			tr.Set(start+i, heads[i])
		}
	}
}
