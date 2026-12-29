package engine

import (
	"context"
	"encoding/binary"
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
)

// GrindLeveled searches nonces for a leveled layer on target at level v of
// series id (S8-08, G20.1): from start, for tries nonces (0: until ctx
// ends), over g.Workers goroutines with g's hasher, counting into g.Tried.
// It returns the strongest layer found at or above the series' minimum
// layer strength, or ErrNoStrongerLayer when none reached it. It takes
// nothing in: the caller adds the layer (node.Node.WorkLeveled). No engine
// lock is held while it searches.
func (e *Engine) GrindLeveled(ctx context.Context, id hash.Hash, v layer.Level, target hash.Hash, start, tries uint64, g Grind) (layer.Leveled, error) {
	if err := (layer.Leveled{Level: v}).Check(); err != nil {
		return layer.Leveled{}, err
	}
	s, ok := e.Series(id)
	if !ok {
		return layer.Leveled{}, ErrUnknownSeries
	}
	newH := g.hasher(s)
	workers := max(g.Workers, 1)
	min := s.MinLayerStrength()
	var mu sync.Mutex
	best, bestS := layer.Leveled{}, -1
	var wg sync.WaitGroup
	var herr error
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w uint64) {
			defer wg.Done()
			hs, err := newH(hash.TagLayer, []byte{byte(v)}, target[:])
			if err != nil {
				mu.Lock()
				herr = err
				mu.Unlock()
				return
			}
			var nonce [8]byte
			localBest, localS, n := uint64(0), -1, uint64(0)
			for i := w; tries == 0 || i < tries; i += uint64(workers) {
				if n%(1<<12) == 0 {
					if g.Tried != nil && n > 0 {
						g.Tried.Add(1 << 12)
					}
					if ctx.Err() != nil {
						break
					}
				}
				n++
				binary.BigEndian.PutUint64(nonce[:], start+i)
				if st := hs.Hash(nonce[:]).Strength(); st > localS {
					localBest, localS = start+i, st
				}
			}
			if g.Tried != nil {
				g.Tried.Add(n % (1 << 12))
			}
			mu.Lock()
			if localS > bestS || (localS == bestS && localBest < best.Nonce) {
				best, bestS = layer.Leveled{Level: v, Target: target, Nonce: localBest}, localS
			}
			mu.Unlock()
		}(uint64(w))
	}
	wg.Wait()
	if herr != nil {
		return layer.Leveled{}, herr
	}
	if bestS < 0 || bestS < min {
		return layer.Leveled{}, ErrNoStrongerLayer
	}
	return best, nil
}
