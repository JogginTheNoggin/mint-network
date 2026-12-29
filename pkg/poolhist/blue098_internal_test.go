package poolhist

import (
	"math/rand"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// RED-216 (BLUE-098): a branch's conflicting spends, added in any order,
// give for every position the lowest tid at or before it, as a scan of
// them all does.
func TestBlue098BranchConflictsLowestUpTo(t *testing.T) {
	rng := rand.New(rand.NewSource(98))
	for round := 0; round < 200; round++ {
		var b branchConflicts
		type c struct {
			pos int
			tid hash.Hash
		}
		var all []c
		for i := rng.Intn(12) + 1; i > 0; i-- {
			x := c{pos: rng.Intn(20) + 1}
			rng.Read(x.tid[:])
			all = append(all, x)
			b.add(x.pos, x.tid)
		}
		b.done()
		for pos := 0; pos <= 21; pos++ {
			var want *hash.Hash
			for i := range all {
				if all[i].pos <= pos && (want == nil || all[i].tid.Compare(*want) < 0) {
					want = &all[i].tid
				}
			}
			got := b.lowestUpTo(pos)
			if (got == nil) != (want == nil) || (got != nil && *got != *want) {
				t.Fatalf("round %d, position %d: %v, want %v", round, pos, got, want)
			}
		}
	}
}
