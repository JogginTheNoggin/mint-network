package p2p

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D329: a weighted reply's releases are taken heaviest stated first; a
// weight that does not decode counts as zero. Only the order changes.
func TestAWeightedReplyIsTakenHeaviestFirst(t *testing.T) {
	rep := wire.BatchReply{
		Releases: [][]byte{{1}, {2}, {3}, {4}},
		Weights:  [][]byte{{5}, {0, 1}, {9}, nil},
	}
	byStated(&rep)
	want := []byte{3, 1, 2, 4}
	for i, r := range rep.Releases {
		if r[0] != want[i] {
			t.Fatalf("order %v, want %v", rep.Releases, want)
		}
	}
}
