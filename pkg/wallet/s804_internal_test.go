package wallet

import (
	"runtime"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// portionsOver returns n portions of amount 1 spread over 8 credits.
func portionsOver(n int) []Spendable {
	ps := make([]Spendable, 0, n)
	for i := 0; i < n; i++ {
		ps = append(ps, Spendable{Serial: uint64(i % 8), Portion: Portion{Input: tx.Input{TID: hash.Hash{byte(i), byte(i >> 8)}, Index: uint32(i)}, Amount: 1}})
	}
	return ps
}

// planTime is the CPU time of the fastest of five plans of a payment of
// 24% of ps (more than one credit holds, an eighth), with the last plan.
// CPU time, not the wall clock: on a loaded box a plan longer than a
// time slice shares the CPU and a short one does not, which skews the
// ratio (a run beside three busy processes once read 87 times).
func planTime(t *testing.T, ps []Spendable) (time.Duration, []plan) {
	t.Helper()
	s := testutil.ExampleSeries()
	best := time.Duration(1<<63 - 1)
	var plans []plan
	for i := 0; i < 5; i++ {
		runtime.GC()
		start := cpuTime()
		p, ok := choose(s, ps, uint64(len(ps))*24/100)
		best = min(best, cpuTime()-start)
		if !ok {
			t.Fatalf("no plan over %d portions", len(ps))
		}
		plans = p
	}
	return best, plans
}

// S8-04, O12.1: planning a payment over 10,000 portions, spread over many
// credits so no single one covers it, is fast and linear, and still
// prefers the fewest credits. Since CU-12 (D587) linear is checked
// against the same plan over 1,250 portions in the same run (at most
// planRatio times as long for eight times the portions; quadratic would
// be about 64), and O12.1's 100 ms on the fastest of five plans, in CPU
// time so a loaded box does not count (a single plan's wall clock under
// race tripped once in a full run, 126 ms), with five times that under
// the race detector, which slows the code it checks many times over.
func TestS804ChooseAt10kPortions(t *testing.T) {
	small, _ := planTime(t, portionsOver(1250))
	took, plans := planTime(t, portionsOver(10000))
	t.Logf("planning over 1,250 portions: %v; over 10,000: %v", small, took)
	if len(plans) != 2 {
		t.Fatalf("plans %d: want two credits", len(plans))
	}
	if took > planRatio*max(small, time.Millisecond) {
		t.Fatalf("planning over 10,000 portions took %v, over 1,250 %v: more than %d times, not linear", took, small, planRatio)
	}
	if took > planLimit {
		t.Fatalf("planning took %v of CPU, over %v (O12.1's 100 ms; 500 ms under race)", took, planLimit)
	}
}

// planRatio bounds the plan over eight times the portions, as a multiple
// of the smaller plan (plans under a millisecond count as one). The plan
// sorts each credit's portions, so it is n log n, and its maps and
// garbage grow faster than its work: measured (CPU time) 20 to 28 times
// with the race detector, and 12 to 26 on one core beside three busy
// processes; without it the smaller plan is under the millisecond. A
// quadratic plan would take about 64 times as long.
const planRatio = 48

// planLimit is O12.1's bound on the plan over 10,000 portions: 100 ms,
// and 500 ms with the race detector (measured 26 to 44 ms of CPU with it,
// 10 to 14 without).
var planLimit = map[bool]time.Duration{false: 100 * time.Millisecond, true: 500 * time.Millisecond}[raceOn]

func BenchmarkS804Choose10k(b *testing.B) {
	s := testutil.ExampleSeries()
	ps := portionsOver(10000)
	for b.Loop() {
		choose(s, ps, 2400)
	}
}
