package engine_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// O12.3 (S8-08, D396): a grind job that moves between levels keeps its
// tries per second. Each op is one search of o123Tries nonces, as a job
// runs one Slice at a time: "one-level" keeps the credit-entry level and
// target, "switch" moves to the next level and a new target every op, as a
// schedule moving between jobs at different levels does. Both report
// tries/s; the bar is the same rate (O1.1), since a switch costs only one
// midstate set up per search.
func BenchmarkO123GrindLeveledSwitch(b *testing.B) {
	const o123Tries = 1 << 15
	s := testutil.ExampleSeries()
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	levels := []layer.Level{layer.LevelCreditEntry, layer.LevelPoolEntry, layer.LevelTx}
	g := engine.Grind{Workers: 1}
	run := func(b *testing.B, switching bool) {
		var target hash.Hash
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v := layer.LevelCreditEntry
			if switching {
				v = levels[i%len(levels)]
				target[0], target[1] = byte(i), byte(i>>8)
			}
			if _, err := e.GrindLeveled(context.Background(), s.ID(), v, target, uint64(i)*o123Tries, o123Tries, g); err != nil && err != engine.ErrNoStrongerLayer {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(b.N)*o123Tries/b.Elapsed().Seconds(), "tries/s")
	}
	b.Run("one-level", func(b *testing.B) { run(b, false) })
	b.Run("switch", func(b *testing.B) { run(b, true) })
}
