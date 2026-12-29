package engine_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-08: GrindLeveled's midstate search finds what Leveled.Hash says: the
// strongest layer of the nonces it tried, at the level and target asked,
// counting every try; a level past the four is refused.
func TestS808GrindLeveledMatchesTheLayerHash(t *testing.T) {
	s := testutil.ExampleSeries()
	h := s.Hash()
	e := builderEngine(t, s)
	var target hash.Hash
	target[3] = 9
	const start, tries = 1000, 5000
	for _, workers := range []int{1, 3} {
		var tried atomic.Uint64
		l, err := e.GrindLeveled(context.Background(), s.ID(), layer.LevelCreditEntry, target, start, tries, engine.Grind{Workers: workers, Tried: &tried})
		if err != nil {
			t.Fatal(err)
		}
		best, bestN := -1, uint64(0)
		for n := uint64(start); n < start+tries; n++ {
			if st := (layer.Leveled{Level: layer.LevelCreditEntry, Target: target, Nonce: n}).Strength(h); st > best {
				best, bestN = st, n
			}
		}
		if l.Level != layer.LevelCreditEntry || l.Target != target || l.Strength(h) != best || l.Nonce != bestN {
			t.Fatalf("workers %d: %+v strength %d, want nonce %d strength %d", workers, l, l.Strength(h), bestN, best)
		}
		if tried.Load() != tries {
			t.Fatalf("workers %d: counted %d tries, want %d", workers, tried.Load(), tries)
		}
	}
	if _, err := e.GrindLeveled(context.Background(), s.ID(), layer.Level(9), target, 0, 10, engine.Grind{}); !errors.Is(err, layer.ErrLevel) {
		t.Fatalf("level 9: %v", err)
	}
}
