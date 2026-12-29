package engine

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// UncachedBatchFollows answers as D427's walk does with no batch cache
// (RED-218, C45.3): the pools of every batch followed by number, sorted,
// and the batches not followed, each read from the selected versions now.
func (e *Engine) UncachedBatchFollows() ([]PoolKey, []BatchNotFollowed) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var pools []PoolKey
	var nf []BatchNotFollowed
	var budget uint64
	if l := e.listedSectionsLocked(); l < MaxSections {
		budget = MaxSections - l
	}
	var used uint64
	e.batchWalkLocked(e.selectedLocked, func(ref batchRef, r series.Release, followed bool) bool {
		if followed {
			used += r.Batch.PoolCount
			for i := uint64(0); i < r.Batch.PoolCount; i++ {
				pools = append(pools, PoolKey{Series: ref.series, Index: r.Batch.StartPool + i})
			}
			return true
		}
		room := min(e.follows[ref.series].batches[ref.batch], budget-used)
		nf = append(nf, BatchNotFollowed{Series: ref.series, Batch: ref.batch, Pools: r.Batch.PoolCount, Room: room})
		return true
	})
	sortKeys(pools)
	return pools, nf
}

// UncachedBatchHas is batchHasLocked by D427's walk, with no cache.
func (e *Engine) UncachedBatchHas(k PoolKey) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	f := e.follows[k.Series]
	if f == nil || len(f.batches) == 0 {
		return false
	}
	sel := e.selectedLocked(k.Series)
	if sel == nil {
		return false
	}
	b, ok := sel.BatchOfPool(k.Index)
	if !ok {
		return false
	}
	if _, ok := f.batches[b.Serial]; !ok {
		return false
	}
	has := false
	e.batchWalkLocked(e.selectedLocked, func(ref batchRef, _ series.Release, followed bool) bool {
		if ref.series == k.Series && ref.batch == b.Serial {
			has = followed
			return false
		}
		return true
	})
	return has
}
