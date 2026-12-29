package poolhist

import (
	"math/rand"
	"slices"
	"testing"
)

// CU-12 (D538): a targetList gives the same pool entries in the same
// order as the slice it replaced (append on hold, remove the first place
// on release), through random holds, repeats and drops, on both sides of
// targetIndexAt and across compactions.
func TestTargetListKeepsTheOrderOfTheSliceItReplaced(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	pool := make([]*node, 40)
	for i := range pool {
		pool[i] = &node{}
	}
	for round := 0; round < 200; round++ {
		var l targetList
		var want []*node
		for step := 0; step < 300; step++ {
			n := pool[rng.Intn(len(pool))]
			if rng.Intn(3) > 0 {
				l.add(n)
				want = append(want, n)
			} else {
				i := slices.Index(want, n)
				got := l.remove(n)
				if got != (i >= 0) {
					t.Fatalf("round %d step %d: remove reported %v, slice held it at %d", round, step, got, i)
				}
				if i >= 0 {
					want = slices.Delete(want, i, i+1)
				}
			}
			var have []*node
			for _, x := range l.nodes() {
				if x != nil {
					have = append(have, x)
				}
			}
			if !slices.Equal(have, want) || l.len() != len(want) {
				t.Fatalf("round %d step %d: list %d long, slice %d, or another order", round, step, l.len(), len(want))
			}
		}
	}
}
