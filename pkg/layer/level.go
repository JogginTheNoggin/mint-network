package layer

import (
	"errors"
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Level is what a layer's target names (TE 2.8).
type Level uint8

// The four levels. The level is inside the layer hash, so work done for one
// level never counts at another, even on the same hash.
const (
	LevelBatch       Level = 0 // a batch_id
	LevelPoolEntry   Level = 1 // a pool entry hash
	LevelCreditEntry Level = 2 // a credit entry hash
	LevelTx          Level = 3 // a tid
)

// String returns the level's name.
func (v Level) String() string {
	switch v {
	case LevelBatch:
		return "batch"
	case LevelPoolEntry:
		return "pool entry"
	case LevelCreditEntry:
		return "credit entry"
	case LevelTx:
		return "transaction"
	}
	return fmt.Sprintf("level %d", uint8(v))
}

// ErrLevel is a level past the four the design names.
var ErrLevel = errors.New("layer: unknown level")

// LeveledSize is the encoded size of a leveled layer.
const LeveledSize = 1 + hash.Size + 8

// Leveled is a layer of the credit series (TE 2.8, step 3): unsigned work
// on one target at one level.
//
//	layer_hash = H("PO-layer" ∥ level ∥ target ∥ nonce)
//	weight(L)  = 2^(leading zero bits of layer_hash)
//
// Since step 4 the engine counts weight and selection at the four levels
// (D238), and Leveled is the only layer a node takes or weighs. Layer is
// the plain form the grind's search and rate measure run (D625).
type Leveled struct {
	Level  Level     `json:"level"`
	Target hash.Hash `json:"target"`
	Nonce  uint64    `json:"nonce"`
}

// Hash returns H("PO-layer" ∥ level ∥ target ∥ nonce).
func (l Leveled) Hash(h hash.Func) hash.Hash {
	return h(hash.TagLayer, []byte{byte(l.Level)}, l.Target[:], encoding.NewWriter(8).U64(l.Nonce).Bytes())
}

// Strength returns the leading zero bits of the layer hash.
func (l Leveled) Strength(h hash.Func) int { return l.Hash(h).Strength() }

// Weight returns 2^strength.
func (l Leveled) Weight(h hash.Func) weight.Weight { return weight.OfStrength(l.Strength(h)) }

// Check reports ErrLevel for a level past LevelTx.
func (l Leveled) Check() error {
	if l.Level > LevelTx {
		return fmt.Errorf("%w %d", ErrLevel, uint8(l.Level))
	}
	return nil
}

// EncodeTo writes level ∥ target ∥ nonce to w.
func (l Leveled) EncodeTo(w *encoding.Writer) { w.U8(uint8(l.Level)).Raw(l.Target[:]).U64(l.Nonce) }

// Encode returns level ∥ target ∥ nonce.
func (l Leveled) Encode() []byte {
	w := encoding.NewWriter(LeveledSize)
	l.EncodeTo(w)
	return w.Bytes()
}

// DecodeLeveledFrom reads one leveled layer from r. A level past LevelTx
// is unreadable.
func DecodeLeveledFrom(r *encoding.Reader) Leveled {
	var l Leveled
	l.Level = Level(r.U8())
	r.Into(l.Target[:])
	l.Nonce = r.U64()
	if err := l.Check(); err != nil {
		r.Fail(err)
	}
	return l
}

// GrindLeveled tries nonces from start for up to maxTries and returns the
// first leveled layer on target of at least min strength.
func GrindLeveled(h hash.Func, v Level, target hash.Hash, start uint64, min int, maxTries uint64) (Leveled, bool) {
	for i := uint64(0); i < maxTries; i++ {
		l := Leveled{Level: v, Target: target, Nonce: start + i}
		if l.Strength(h) >= min {
			return l, true
		}
	}
	return Leveled{}, false
}
