// Package tally counts the weight of credit entries and pool entries
// (Credit-series step 4b, TE 5, D245).
//
//	own(m) = layers on m + weight(hash(m)) + layers on each tid in m
//	own(p) = layers on p + weight(hash(p)) + own(m) of each m that p includes
//	weight of a pool history = the sum of own(p) over its pool entries
//
// weight(h) is 2^(leading zero bits of h). A Tally keeps one running sum per
// (level, target), updated as each layer is taken in, so own(m) and own(p)
// never walk every layer (O3.2, G10.7). It is a cache of those sums and
// changes no rule.
//
// What a Tally does not decide: a layer counts only when its target is held
// at that level, in the selected history, an inactive one, a pending credit
// entry, a pending transaction or a held batch version (G9.2). The caller
// adds a layer once it holds the layer's target and asks for own(m) and
// own(p) only of entries it holds; a pending credit entry's weight counts
// toward a pool history only once a pool entry includes it (G7.4), which is
// the caller asking for own(p) of the pool entries in that history.
// Provisional layers are never added, and stated weights never count.
// When a target stops being held (a pending transaction or credit entry
// dropped, an inactive history pruned, a batch version that loses), the
// caller forgets it (Forget), which drops its sum and the hashes of its
// layers (RED-159, D246).
package tally

import (
	"errors"
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// ErrWeak is a layer below the series' minimum layer strength. It is
// ignored, never counted (SB 2).
var ErrWeak = errors.New("tally: layer below the minimum layer strength")

// key names one target at one level.
type key struct {
	level  layer.Level
	target hash.Hash
}

// Tally is the layer weight a node holds per (level, target). It is safe
// for use by many goroutines.
type Tally struct {
	h   hash.Func
	min int

	mu      sync.Mutex
	targets map[key]*target
	holds   map[key]int // holders per target (Black's C5, D248)
}

// target is what a Tally holds for one (level, target): the sum of its
// layers' weights and their hashes, so each counts once. A layer's hash
// covers its level and target, so a layer hash is under one key only, and
// forgetting the key frees every hash it took (RED-159).
type target struct {
	sum   weight.Sum
	seen  map[hash.Hash]struct{}
	order []uint64 // the counted layers' nonces, in arrival order (S6-07)
}

// New returns an empty tally for a series with hash function h and minimum
// layer strength min.
func New(h hash.Func, min int) *Tally {
	return &Tally{h: h, min: min, targets: map[key]*target{}, holds: map[key]int{}}
}

// Add counts l. It returns true when l is new, false when a layer with the
// same hash was counted before (a layer counts once by its hash, G9.2), and
// ErrWeak or layer.ErrLevel when l does not count at all.
func (t *Tally) Add(l layer.Leveled) (bool, error) {
	if err := l.Check(); err != nil {
		return false, err
	}
	lh := l.Hash(t.h)
	s := lh.Strength()
	if s < t.min {
		return false, ErrWeak
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	k := key{l.Level, l.Target}
	tg := t.targets[k]
	if tg == nil {
		tg = &target{seen: map[hash.Hash]struct{}{}}
		t.targets[k] = tg
	}
	if _, ok := tg.seen[lh]; ok {
		return false, nil
	}
	tg.seen[lh] = struct{}{}
	tg.order = append(tg.order, l.Nonce)
	tg.sum.Add(weight.OfStrength(s))
	return true, nil
}

// Page returns up to n of the nonces of the layers counted on target at
// level v, in the order this tally counted them, from position from, and
// whether it holds more after them: what a layers ask is answered with
// (S6-06, S6-07, D312). The level and target with each nonce make the
// layer. A target it holds nothing for has none.
func (t *Tally) Page(v layer.Level, target hash.Hash, from, n int) ([]uint64, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tg := t.targets[key{v, target}]
	if tg == nil || from < 0 || from >= len(tg.order) || n <= 0 {
		return nil, false
	}
	end := min(from+n, len(tg.order))
	return append([]uint64(nil), tg.order[from:end]...), end < len(tg.order)
}

// Count returns how many layers are counted on target at level v: the
// length of what Page pages (S8-10, D385).
func (t *Tally) Count(v layer.Level, target hash.Hash) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if tg := t.targets[key{v, target}]; tg != nil {
		return len(tg.order)
	}
	return 0
}

// Counted reports whether l, by its hash, is counted (D315).
func (t *Tally) Counted(l layer.Leveled) bool {
	lh := l.Hash(t.h)
	t.mu.Lock()
	defer t.mu.Unlock()
	tg := t.targets[key{l.Level, l.Target}]
	if tg == nil {
		return false
	}
	_, ok := tg.seen[lh]
	return ok
}

// Forget drops what the tally holds for target at level v, whatever its
// holders: its layers no longer count, their hashes are freed, and a layer
// on it added again counts as new. It returns how many layers were dropped
// (RED-159). A node that holds a target in several ways uses Release, which
// forgets only at its last holder (Black's C5, D248).
func (t *Tally) Forget(v layer.Level, target hash.Hash) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	k := key{v, target}
	tg := t.targets[k]
	if tg == nil {
		return 0
	}
	delete(t.targets, k)
	return len(tg.seen)
}

// Hold records one more holder of target at level v: a kept pool history
// whose pool entry is or includes it, a pending transaction or credit entry,
// or a held batch version (Black's C5, D248). One target can have many
// holders at once: a tid is pending and inside credit entries of several
// histories, a credit entry is copied into rival histories, a pool entry is
// shared by histories up to their fork.
func (t *Tally) Hold(v layer.Level, target hash.Hash) {
	t.mu.Lock()
	t.holds[key{v, target}]++
	t.mu.Unlock()
}

// Release drops one holder of target at level v, and forgets the target
// only when that was its last holder, so a history the node still keeps
// never loses layers because another holder went away (C5). It returns
// true when the target was forgotten. A release without a hold is a no-op.
func (t *Tally) Release(v layer.Level, target hash.Hash) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	k := key{v, target}
	n, ok := t.holds[k]
	if !ok {
		return false
	}
	if n > 1 {
		t.holds[k] = n - 1
		return false
	}
	delete(t.holds, k)
	delete(t.targets, k)
	return true
}

// Holders returns how many holders target at level v has.
func (t *Tally) Holders(v layer.Level, target hash.Hash) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.holds[key{v, target}]
}

// Targets returns how many (level, target) the tally holds layers for.
func (t *Tally) Targets() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.targets)
}

// Layers returns the weight of the layers counted on target at level v.
func (t *Tally) Layers(v layer.Level, target hash.Hash) weight.Weight {
	t.mu.Lock()
	defer t.mu.Unlock()
	var sum weight.Sum
	t.addLocked(&sum, v, target) // a copy: Sum.Weight empties its sum
	return sum.Weight()
}

// Credit is what own(m) needs of a credit entry: its hash and its tids.
type Credit struct {
	Hash hash.Hash
	TIDs []hash.Hash
}

// OwnCredit returns own(m): the layers on m, the weight of m's hash and
// the layers on each of m's tids. A tid's layers follow it into whichever
// credit entry includes it (G9.3), so they are looked up by tid.
func (t *Tally) OwnCredit(m Credit) weight.Weight {
	var sum weight.Sum
	t.mu.Lock()
	defer t.mu.Unlock()
	t.ownCreditLocked(&sum, m)
	return sum.Weight()
}

func (t *Tally) ownCreditLocked(sum *weight.Sum, m Credit) {
	sum.Add(weight.OfStrength(m.Hash.Strength()))
	t.addLocked(sum, layer.LevelCreditEntry, m.Hash)
	for _, tid := range m.TIDs {
		t.addLocked(sum, layer.LevelTx, tid)
	}
}

// OwnPool returns own(p): the layers on p, the weight of p's hash and
// own(m) of each credit entry p includes, given in credits. It reads
// every part under one hold of the lock, so a layer added meanwhile is in
// all of it or none (RED-159's note).
func (t *Tally) OwnPool(p hash.Hash, credits []Credit) weight.Weight {
	var sum weight.Sum
	t.mu.Lock()
	defer t.mu.Unlock()
	t.ownPoolLocked(&sum, p, credits)
	return sum.Weight()
}

func (t *Tally) ownPoolLocked(sum *weight.Sum, p hash.Hash, credits []Credit) {
	sum.Add(weight.OfStrength(p.Strength()))
	t.addLocked(sum, layer.LevelPoolEntry, p)
	for _, m := range credits {
		t.ownCreditLocked(sum, m)
	}
}

func (t *Tally) addLocked(sum *weight.Sum, v layer.Level, target hash.Hash) {
	if tg := t.targets[key{v, target}]; tg != nil {
		sum.AddSum(&tg.sum)
	}
}

// Pool is what History needs of a pool entry: its hash and the credit
// entries it includes.
type Pool struct {
	Hash    hash.Hash
	Credits []Credit
}

// History returns the weight of a pool history: the sum of own(p) over its
// pool entries, given oldest first or in any order.
func (t *Tally) History(pools []Pool) weight.Weight {
	var sum weight.Sum
	for _, p := range pools {
		sum.Add(t.OwnPool(p.Hash, p.Credits)) // the lock one pool entry at a time
	}
	return sum.Weight()
}

// OwnCreditStat returns own(m) and Total, how many layers it counts: a
// stated entry weight's figures (S6-10, D211, D340).
func (t *Tally) OwnCreditStat(m Credit) (weight.Weight, uint32) {
	var sum weight.Sum
	t.mu.Lock()
	defer t.mu.Unlock()
	t.ownCreditLocked(&sum, m)
	return sum.Weight(), t.creditCountLocked(m)
}

// OwnPoolStat returns own(p) and Total, how many layers it counts.
func (t *Tally) OwnPoolStat(p hash.Hash, credits []Credit) (weight.Weight, uint32) {
	var sum weight.Sum
	t.mu.Lock()
	defer t.mu.Unlock()
	t.ownPoolLocked(&sum, p, credits)
	n := t.countLocked(layer.LevelPoolEntry, p)
	for _, m := range credits {
		n += t.creditCountLocked(m)
	}
	return sum.Weight(), n
}

func (t *Tally) creditCountLocked(m Credit) uint32 {
	n := t.countLocked(layer.LevelCreditEntry, m.Hash)
	for _, tid := range m.TIDs {
		n += t.countLocked(layer.LevelTx, tid)
	}
	return n
}

func (t *Tally) countLocked(v layer.Level, target hash.Hash) uint32 {
	if tg := t.targets[key{v, target}]; tg != nil {
		return uint32(len(tg.seen))
	}
	return 0
}
