package layer

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// BenchmarkGrindLeveled is GrindLeveled's cost per try at each level, for
// each known hash, beside BenchmarkGrind's untagged layer (O1.1,
// ORANGE-059). The minimum is out of reach, so every try is counted.
func BenchmarkGrindLeveled(b *testing.B) {
	for _, id := range hash.IDs() {
		for _, v := range []Level{0, 3} {
			b.Run(fmt.Sprintf("%s/level=%d", id.Name(), v), func(b *testing.B) {
				h, _ := hash.Lookup(id)
				b.ReportAllocs()
				GrindLeveled(h, v, hash.Hash{1}, 0, 257, uint64(b.N))
			})
		}
	}
}
