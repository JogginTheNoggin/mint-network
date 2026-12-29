package poolhist_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// BenchmarkOrange083RollStep measures what one roll step costs: the
// unit p2p.chase_steps_per_second (D297) counts. Two branches of depth
// pool entries fork at the pool root, and new entries go on each in
// turn, so each Add rolls the head table back down one branch and up the
// other (RED-185's alternating sender). ns/op is per Add; ns/step is per
// pool entry rolled.
func BenchmarkOrange083RollStep(b *testing.B) {
	for _, size := range []uint64{1, 4, 32} {
		for _, depth := range []int{100, 1000} {
			b.Run(fmt.Sprintf("credits=%d/depth=%d", size, depth), func(b *testing.B) {
				par := testutil.ExampleParams()
				par.PoolSize = size
				s := testutil.MustSeries(par)
				root := poolentry.Root(s.Hash(), s.PoolID(0))
				const extra = 64
				ha, _ := poolentry.HeadsOf(s, 0)
				hb, _ := poolentry.HeadsOf(s, 0)
				a := chain(b, s, ha, root, depth+extra, 0)
				bb := chain(b, s, hb, root, depth+extra, 1)
				var steps uint64
				var spent time.Duration
				done := 0
				for done < b.N {
					p, err := poolhist.New(s, 0, tally.New(s.Hash(), 0))
					if err != nil {
						b.Fatal(err)
					}
					for _, br := range [][]link{a[:depth], bb[:depth]} {
						for _, l := range br {
							if _, _, err := p.Add(l.e, l.ces); err != nil {
								b.Fatal(err)
							}
						}
					}
					for i := 0; i < extra && done < b.N; i++ {
						for _, l := range []link{a[depth+i], bb[depth+i]} {
							steps += p.RollCost(l.e.Previous)
							t0 := time.Now()
							if _, _, err := p.Add(l.e, l.ces); err != nil {
								b.Fatal(err)
							}
							spent += time.Since(t0)
							done++
						}
					}
				}
				b.ReportMetric(float64(spent.Nanoseconds())/float64(done), "ns/add")
				b.ReportMetric(float64(spent.Nanoseconds())/float64(steps), "ns/step")
				b.ReportMetric(float64(steps)/float64(done), "steps/add")
			})
		}
	}
}
