package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
)

// TestALateHostWithLittleRoomWalksWithOnePeer (ORANGE-081): a late host
// with 64 KiB of wait bytes and 3 upstream peers takes a chain of 1,000.
// Its walk is held up by its own bounds and goes on by asks made again
// (C18.2); those pauses are not the peer's, so the walk is not handed
// on, and the chain is fetched about once (1.44 MB; 2.6 to 3.4 MB on
// the main of Round 25 Part A).
func TestALateHostWithLittleRoomWalksWithOnePeer(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a few seconds")
	}
	little := func(c *p2p.Config) { c.WaitBytes = 64 << 10 }
	took, bytes := fanCatchup(t, 1000, 3, 25*time.Millisecond, 30*time.Second, little)
	if took == 0 {
		t.Fatal("did not take the chain within 30 s")
	}
	if bytes > 2_000_000 {
		t.Fatalf("fetched %d bytes, want the chain about once (1.44 MB)", bytes)
	}
}
