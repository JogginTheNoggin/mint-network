package sim_test

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/sim"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// Orange R76 C (ORANGE-088, S9-07, G24.3): the credit load scenario at
// pool sizes 8 to 128 over the same credits, the same payments and the
// same builders, to see what pool size changes on a network: payments
// included, pool entries and messages per included payment, and the
// simulator's own run time. Gated: ORANGE088=1; O88_CREDITS, O88_SEEDS.
func TestOrange088SimPoolSize(t *testing.T) {
	if os.Getenv("ORANGE088") == "" {
		t.Skip("measurement: ORANGE088=1")
	}
	credits := uint64(256)
	if v, err := strconv.ParseUint(os.Getenv("O88_CREDITS"), 10, 64); err == nil && v > 0 {
		credits = v
	}
	seeds := 3
	if v, err := strconv.Atoi(os.Getenv("O88_SEEDS")); err == nil && v > 0 {
		seeds = v
	}
	fmt.Printf("O88S size pools seed sent included pool_entries credit_entries messages msgs_per_incl pe_per_incl agree conserve wall_ms\n")
	for _, size := range []uint64{8, 16, 32, 64, 128} {
		p := testutil.ExampleParams()
		p.PoolSize = size
		p = testutil.WithCredits(p, credits)
		s := testutil.MustSeries(p)
		for seed := int64(1); seed <= int64(seeds); seed++ {
			n := sim.DefaultNet()
			t0 := time.Now()
			r, err := sim.Load(seed, n, s, 100, 60*sim.Second)
			if err != nil {
				t.Fatal(err)
			}
			wall := time.Since(t0)
			inc := max(r.Included, 1)
			fmt.Printf("O88S %d %d %d %d %d %d %d %d %.1f %.3f %v %v %d\n", size, credits/size, seed,
				r.Sent, r.Included, r.Credit.PoolEntries, r.Credit.CreditEntries, r.Stats.Messages,
				float64(r.Stats.Messages)/float64(inc), float64(r.Credit.PoolEntries)/float64(inc),
				r.Agree, r.Conserve, wall.Milliseconds())
		}
	}
}
