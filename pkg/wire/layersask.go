package wire

import (
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
)

// Layers requests (S6-06, S6-07, G14.3, D312). A node asks a peer for the
// layers it counted on one target at one level, in the series section
// (depth 2), only of a peer that lists FeatureCreditItems at version 6:
//
//	82 layers ask:   Hash pool id ∥ U8 level ∥ Hash target ∥ U32 from ∥ U64 nonce
//	83 layers reply: U16 count ∥ count × U64 nonce
//
// The pool id names the pool the target is of (a batch layer's target is
// a batch id, and its pool id is not read). The peer answers with the
// nonces of the layers it counted on the target, in the order it counted
// them (its arrival order: two peers holding the same layers may answer in
// different orders), from position From; each nonce with the ask's level
// and target is one layer. The reply carries the ask's request id, the
// last-chunk flag, and the more marker when the peer holds more, so a
// target with more layers than one reply carries is fetched a page at a
// time. A level this build does not know gets an empty reply, as an
// unknown batch ask kind does (W-40); trailing bytes on the ask are
// malformed (W-42).
const (
	TypeLayersAsk   Type = 82
	TypeLayersReply Type = 83
)

// MaxLayersReply is the most nonces one layers reply carries (2 KB). It
// changes only with a credit-items version bump: a node refuses a longer
// reply as malformed (W-41).
const MaxLayersReply = 256

// LayersAsk is the body of TypeLayersAsk.
type LayersAsk struct {
	Pool   hash.Hash
	Level  layer.Level
	Target hash.Hash
	From   uint32
	Nonce  uint64
}

// Encode returns the ask's body.
func (a LayersAsk) Encode() []byte {
	w := encoding.NewWriter(2*hash.Size + 13)
	w.Raw(a.Pool[:]).U8(uint8(a.Level)).Raw(a.Target[:]).U32(a.From).U64(a.Nonce)
	return w.Bytes()
}

// DecodeLayersAsk reads the body of TypeLayersAsk. A level this build
// does not know is not malformed: the ask is answered with none.
func DecodeLayersAsk(b []byte) (LayersAsk, error) {
	r := encoding.NewReader(b)
	var a LayersAsk
	r.Into(a.Pool[:])
	a.Level = layer.Level(r.U8())
	r.Into(a.Target[:])
	a.From, a.Nonce = r.U32(), r.U64()
	if err := r.Finish(); err != nil {
		return a, fmt.Errorf("%w: layers ask: %v", ErrMalformed, err)
	}
	return a, nil
}

// Known reports whether this build answers a's level.
func (a LayersAsk) Known() bool { return a.Level <= layer.LevelTx }

// LayersReply is the body of TypeLayersReply: the nonces of the layers on
// the asked target, in the replier's order.
type LayersReply struct {
	Nonces []uint64
}

// Encode returns the reply's body.
func (b LayersReply) Encode() []byte {
	w := encoding.NewWriter(2 + 8*len(b.Nonces))
	w.U16(uint16(len(b.Nonces)))
	for _, n := range b.Nonces {
		w.U64(n)
	}
	return w.Bytes()
}

// DecodeLayersReply reads the body of TypeLayersReply.
func DecodeLayersReply(b []byte) (LayersReply, error) {
	r := encoding.NewReader(b)
	n := int(r.U16())
	if r.Err() == nil && n > MaxLayersReply {
		return LayersReply{}, fmt.Errorf("%w: layers reply of %d layers", ErrMalformed, n)
	}
	var out LayersReply
	if r.Err() == nil && n > 0 {
		out.Nonces = make([]uint64, 0, n)
	}
	for i := 0; i < n && r.Err() == nil; i++ {
		out.Nonces = append(out.Nonces, r.U64())
	}
	if err := r.Finish(); err != nil {
		return LayersReply{}, fmt.Errorf("%w: layers reply: %v", ErrMalformed, err)
	}
	return out, nil
}

// IsLayersAsk reports whether t is a layers ask or its reply.
func (t Type) IsLayersAsk() bool { return t == TypeLayersAsk || t == TypeLayersReply }

func init() {
	typeNames[TypeLayersAsk] = "layers-ask"
	typeNames[TypeLayersReply] = "layers-reply"
}
