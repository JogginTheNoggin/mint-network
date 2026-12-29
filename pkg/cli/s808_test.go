package cli

import (
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S8-08: poon grind schedule add takes -level and -pool-id and writes them
// into node.json's job; -level needs -pool-id and a level a job takes.
func TestS808ScheduleAddWithALevel(t *testing.T) {
	root := t.TempDir()
	r := []string{"-root", root}
	cli(t, nil, append([]string{"init", "-example", "-listen", "127.0.0.1:0", "-p2p", "127.0.0.1:0"}, r...)...)
	target, pid := strings.Repeat("ab", 32), strings.Repeat("cd", 32)
	var sr rpc.ScheduleReply
	cli(t, &sr, append([]string{"grind", "schedule", "add", target, "-level", "credit-entry", "-pool-id", pid}, r...)...)
	sr = rpc.ScheduleReply{}
	cli(t, &sr, append([]string{"grind", "schedule"}, r...)...)
	if len(sr.Grind.Jobs) != 1 {
		t.Fatalf("schedule %+v", sr)
	}
	j := sr.Grind.Jobs[0]
	if j.Level != "credit-entry" || j.PoolID == nil || j.PoolID.String() != pid || j.Series == nil || j.Target != target {
		t.Fatalf("job %+v", j)
	}
	for _, bad := range [][]string{
		{"grind", "schedule", "add", target, "-level", "credit-entry"},
		{"grind", "schedule", "add", target, "-level", "batch", "-pool-id", pid},
		{"grind", "schedule", "add", "tip", "-pool-id", pid},
	} {
		if _, err := runErr(append(bad, r...)...); err == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}
