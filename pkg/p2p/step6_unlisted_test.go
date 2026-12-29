package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-28 (G16.4, PC 4): a node that is verified for nothing (unlisted, a
// wallet or light node) may send a batch. Its release of the next batch
// is taken and passed on to the node's listed peers.
func TestAnUnlistedPeerMaySendABatch(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x[:2], nil)
	b, _ := chainNode(t, "b", p, x[:2], nil)
	b.connect(a)
	eventually(t, "a and b connected", func() bool { return len(a.h.Peers()) > 0 && len(b.h.Peers()) > 0 })
	id := s.ID()
	r := dialRaw(t, a, nil) // verified for nothing: unlisted
	// b is verified for the series; the raw peer for nothing.
	eventually(t, "a to hold one peer verified for nothing and one for the series", func() bool {
		unlisted, listed := 0, 0
		for _, pi := range a.h.Peers() {
			if len(pi.Categories) == 0 {
				unlisted++
			} else {
				listed++
			}
		}
		return unlisted == 1 && listed == 1
	})
	sec := wire.SeriesSection(p.Issuer, id)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: x[2].Encode()})
	eventuallyFor(t, 10*time.Second, "a to take the batch the unlisted peer sent", func() bool { return batches(a, id) == 3 })
	eventuallyFor(t, 10*time.Second, "b to take the batch a passed on", func() bool { return batches(b, id) == 3 })
}
