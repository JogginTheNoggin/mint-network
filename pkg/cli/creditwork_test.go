package cli

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// creditWork builds pool pool's pending credits on the credit path with a
// pool-entry layer on the new pool entry (poon build -pool K -work 4000),
// for the tests that read what they built (CO-12a: every read is on the
// credit path).
func creditWork(t *testing.T, r []string, pool string) {
	t.Helper()
	var b struct {
		rpc.PendingBuildReply
		Layer *rpc.LeveledReply `json:"layer"`
	}
	cli(t, &b, append([]string{"build", "-pool", pool, "-work", "4000"}, r...)...)
	if b.Pool == nil || b.Layer == nil {
		t.Fatalf("build -work made no pool entry or layer: %+v", b)
	}
}
