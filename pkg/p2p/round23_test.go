package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
)

// Black R23 (D292): a late host with 8 KiB of wait bytes, less than one
// chain answer, takes a chain of 1,000 behind a 25 ms link. Each answer
// it asks again is pushed out many times before its lowest part is
// taken; a cap on those re-asks (BLUE-074's redoTries, 4) stopped this
// walk for good, a depth limit (C18.2).
func TestALateHostWithLessRoomThanAnAnswerTakesAChainOf1000(t *testing.T) {
	if testing.Short() {
		t.Skip("a long chain")
	}
	small := func(c *p2p.Config) { c.WaitBytes = 8 << 10 }
	out, line := lateLineWith(t, 1000, 1, 25*time.Millisecond, 60*time.Second, small)
	if out[0] == 0 {
		t.Fatalf("a late host with 8 KiB never took a chain of 1,000:\n%s", line[1].log)
	}
	t.Logf("took it after %v", out[0])
}
