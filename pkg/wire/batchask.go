package wire

import (
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
)

// Batch requests (S6-05, G14.3, D309). A node asks a peer for a batch
// of a series by number, for its newest batch, or for every version of a
// number it holds, in the series section (depth 2), only of a peer that
// lists FeatureCreditItems at version 5:
//
//	80 batch ask:   U8 kind ∥ U64 serial ∥ U32 from ∥ U64 nonce
//	81 batch reply: U16 count ∥ count × Bytes release
//
// The ask's request id is RequestID over its type, section and body (the
// nonce keeps ids apart); the reply carries it, the last-chunk flag, and
// the more marker when the peer holds more than the reply carries. A
// reply carries at most MaxBatchReply releases, from position From of
// what the peer holds for the ask, so a number with more versions than
// that is fetched a page at a time.
const (
	TypeBatchAsk   Type = 80
	TypeBatchReply Type = 81
)

// The kinds of a batch ask.
const (
	BatchByNumber uint8 = 1 // the release of batch Serial on the peer's chain
	BatchNewest   uint8 = 2 // the newest release on the peer's chain
	BatchVersions uint8 = 3 // every version of batch Serial the peer holds, by id
)

// MaxBatchReply is the most releases one batch reply carries. It changes
// only with a credit-items version bump: a node refuses a longer reply as
// malformed (W-41, D311).
const MaxBatchReply = 8

// BatchAsk is the body of TypeBatchAsk.
type BatchAsk struct {
	Kind   uint8
	Serial uint64
	From   uint32
	Nonce  uint64
}

// Encode returns the ask's body.
func (a BatchAsk) Encode() []byte {
	w := encoding.NewWriter(21)
	w.U8(a.Kind).U64(a.Serial).U32(a.From).U64(a.Nonce)
	return w.Bytes()
}

// DecodeBatchAsk reads the body of TypeBatchAsk. A kind this build does
// not know is not malformed (W-40, D311): the ask is answered with an
// empty reply, so a later build can add kinds and fall back to these on
// an empty answer. Trailing bytes are malformed: a field added to the ask
// needs a higher credit-items version (W-42).
func DecodeBatchAsk(b []byte) (BatchAsk, error) {
	r := encoding.NewReader(b)
	a := BatchAsk{Kind: r.U8(), Serial: r.U64(), From: r.U32(), Nonce: r.U64()}
	if err := r.Finish(); err != nil {
		return a, fmt.Errorf("%w: batch ask: %v", ErrMalformed, err)
	}
	return a, nil
}

// Known reports whether this build answers a's kind.
func (a BatchAsk) Known() bool { return a.Kind >= BatchByNumber && a.Kind <= BatchVersions }

// BatchReply is the body of TypeBatchReply: releases in their byte form.
type BatchReply struct {
	Releases [][]byte
	// Weights are the replier's stated weights of the releases' versions,
	// minimal big-endian bytes, in the weighted form only (D329).
	Weights [][]byte
}

// Encode returns the reply's body.
func (b BatchReply) Encode() []byte {
	n := 2
	for _, r := range b.Releases {
		n += 4 + len(r)
	}
	w := encoding.NewWriter(n)
	w.U16(uint16(len(b.Releases)))
	for _, r := range b.Releases {
		w.VarBytes(r)
	}
	return w.Bytes()
}

// DecodeBatchReply reads the body of TypeBatchReply.
func DecodeBatchReply(b []byte) (BatchReply, error) {
	r := encoding.NewReader(b)
	n := int(r.U16())
	if r.Err() == nil && n > MaxBatchReply {
		return BatchReply{}, fmt.Errorf("%w: batch reply of %d releases", ErrMalformed, n)
	}
	var out BatchReply
	for i := 0; i < n && r.Err() == nil; i++ {
		out.Releases = append(out.Releases, r.VarBytes(MaxFrame))
	}
	if err := r.Finish(); err != nil {
		return BatchReply{}, fmt.Errorf("%w: batch reply: %v", ErrMalformed, err)
	}
	return out, nil
}

// EncodeFor returns the reply's body, with a stated weight after each
// release when weighted: the form a versions reply (kind 3) takes to a
// peer at BatchPoolsVersion (S6-11, D329). weights holds one per
// release; a missing one goes as zero.
func (b BatchReply) EncodeFor(weighted bool) []byte {
	if !weighted {
		return b.Encode()
	}
	w := encoding.NewWriter(2 + 40*len(b.Releases))
	w.U16(uint16(len(b.Releases)))
	for i, r := range b.Releases {
		w.VarBytes(r)
		var st []byte
		if i < len(b.Weights) {
			st = b.Weights[i]
		}
		w.VarBytes(st)
	}
	return w.Bytes()
}

// DecodeBatchReplyFor reads the body of TypeBatchReply in the form
// EncodeFor gives. A stated weight is at most 64 bytes, as a header's.
func DecodeBatchReplyFor(b []byte, weighted bool) (BatchReply, error) {
	if !weighted {
		return DecodeBatchReply(b)
	}
	r := encoding.NewReader(b)
	n := int(r.U16())
	if r.Err() == nil && n > MaxBatchReply {
		return BatchReply{}, fmt.Errorf("%w: batch reply of %d releases", ErrMalformed, n)
	}
	var out BatchReply
	for i := 0; i < n && r.Err() == nil; i++ {
		out.Releases = append(out.Releases, r.VarBytes(MaxFrame))
		st := r.VarBytes(64)
		if len(st) > 0 && st[0] == 0 {
			return BatchReply{}, fmt.Errorf("%w: batch reply with a non-minimal weight", ErrMalformed)
		}
		out.Weights = append(out.Weights, st)
	}
	if err := r.Finish(); err != nil {
		return BatchReply{}, fmt.Errorf("%w: batch reply: %v", ErrMalformed, err)
	}
	return out, nil
}

// IsBatchAsk reports whether t is a batch ask or its reply.
func (t Type) IsBatchAsk() bool { return t == TypeBatchAsk || t == TypeBatchReply }

func init() {
	typeNames[TypeBatchAsk] = "batch-ask"
	typeNames[TypeBatchReply] = "batch-reply"
}
