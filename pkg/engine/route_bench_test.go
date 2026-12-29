package engine_test

import (
	"fmt"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// BenchmarkKeyOfManySeries routes a transaction to its pool when the node
// follows n series: a credit_id names its pool, not its series, so each
// followed series may be asked (step 4a, D241; ORANGE-060).
func BenchmarkKeyOfManySeries(b *testing.B) {
	for _, n := range []int{1, 16, 256} {
		b.Run(fmt.Sprintf("series=%d", n), func(b *testing.B) {
			e := engine.New(engine.DefaultConfig())
			var last *series.Series
			for i := 0; i < n; i++ {
				p := testutil.ExampleParams()
				p.Alias = fmt.Sprintf("bench-%d", i)
				s := testutil.MustSeries(p)
				e.AddSeries(s)
				if err := e.FollowSeries(s.ID()); err != nil {
					b.Fatal(err)
				}
				last = s
			}
			t := testutil.NewKeys(last).Claim(3, testutil.P("alice", last.Params().Supply))
			b.ReportAllocs()
			for b.Loop() {
				if _, err := e.KeyOf(t); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
