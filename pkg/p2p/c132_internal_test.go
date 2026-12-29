package p2p

import (
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// fakeVersions names each held version's batch number.
type fakeVersions map[hash.Hash]uint64

func (f fakeVersions) Release(id hash.Hash) (series.Release, bool) {
	k, ok := f[id]
	var r series.Release
	r.Batch.Serial = k
	return r, ok
}

// C13.2 (D344): the versions whose every pool the regular check weighs
// are none while no batch number has rivals, and otherwise those of the
// first number held twice and of every number after it, on each branch.
func TestContestedVersions(t *testing.T) {
	v := func(b byte) hash.Hash { return hash.Hash{b} }
	chain := fakeVersions{v(0): 0, v(1): 1, v(2): 2, v(3): 3}
	held := []hash.Hash{v(0), v(1), v(2), v(3)}
	if got := contestedVersions(chain, held); got != nil {
		t.Fatalf("no rivals: %v", got)
	}
	chain[v(12)], chain[v(13)] = 2, 3 // a rival of 2, and a 3 built on it
	held = []hash.Hash{v(0), v(1), v(2), v(12), v(3), v(13)}
	got := contestedVersions(chain, held)
	want := []hash.Hash{v(2), v(12), v(3), v(13)}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
