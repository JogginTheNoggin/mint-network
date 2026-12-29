package p2p

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Frame room and the largest whole item one frame carries. Moved here
// from the pool-wide serve path when that path was removed (CO-02); the
// sizes are unchanged.

// frameRoom is what a chunk's header may take beyond its body.
const frameRoom = 512

func capTo(asked uint32, max int) int {
	if asked == 0 || int64(asked) > int64(max) {
		return max
	}
	return int(asked)
}

// chunkRoom is what an entries chunk takes besides its items.
const chunkRoom = 16

// maxWhole is the largest entry item one frame can carry.
const maxWhole = wire.MaxFrame - frameRoom - chunkRoom - hash.Size - 1
