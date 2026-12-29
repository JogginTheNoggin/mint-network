package wire

import (
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Batch pushes (S6-02, G14.2, D328). On the credit-series path a batch
// travels as its own type, 84, in place of the release types 14 (pushed)
// and 19 (in answer to an ask): U8 mark ∥ the release's byte form
// (series.Release.Encode), the batch's own record. Mark 0 is a push,
// mark 1 an answer, as type 19 (C17, D284). The section is the one a
// release goes in: the batch's five-field section to a peer that lists
// FeatureScope5, else its series.
//
// A node sends type 84 only to a peer that lists FeatureCreditItems at
// version 7; to one below it, the same batch goes as 14 or 19, as
// before. A receiver takes 84 exactly as it takes 14 or 19.
const TypeBatch Type = 84

// The marks of a batch push.
const (
	BatchPushed uint8 = 0
	BatchAnswer uint8 = 1
	// BatchAnswerPools is an answer to a batch-of ask (kind 1) that names,
	// for each pool id asked whose batch it is, that pool's number:
	// U8 2 ∥ U16 n (1 to MaxAskHashes) ∥ n × (Hash pool id ∥ U64 number)
	// ∥ release. Sent only to a peer at BatchPoolsVersion (S6-11, D329).
	BatchAnswerPools uint8 = 2
)

// BatchVersion is the FeatureCreditItems version at which a node takes
// type 84 (D328).
const BatchVersion = 7

// BatchPoolsVersion is the FeatureCreditItems version at which a node
// takes mark 2 and weighted versions replies (S6-11, D329).
const BatchPoolsVersion = 8

// PoolRef names a pool of a batch by its number (the series' pool index).
type PoolRef struct {
	Pool   hash.Hash
	Number uint64
}

// poolRefSize is one PoolRef on the wire.
const poolRefSize = hash.Size + 8

func init() { typeNames[TypeBatch] = "batch" }

// EncodeBatch returns the body of a batch push: mark ∥ release.
func EncodeBatch(mark uint8, release []byte) []byte {
	out := make([]byte, 1+len(release))
	out[0] = mark
	copy(out[1:], release)
	return out
}

// EncodeBatchPools returns the body of a batch answer naming the pools
// asked by number (mark 2). refs holds 1 to MaxAskHashes.
func EncodeBatchPools(refs []PoolRef, release []byte) []byte {
	w := encoding.NewWriter(3 + poolRefSize*len(refs) + len(release))
	w.U8(BatchAnswerPools).U16(uint16(len(refs)))
	for _, r := range refs {
		w.Raw(r.Pool[:]).U64(r.Number)
	}
	w.Raw(release)
	return w.Bytes()
}

// DecodeBatch reads the body of a batch push. The release bytes are
// returned as they are, for the series to check; they share b.
func DecodeBatch(b []byte) (mark uint8, release []byte, err error) {
	mark, _, release, err = DecodeBatchPools(b)
	return mark, release, err
}

// DecodeBatchPools reads the body of a batch push of any mark, with the
// pools a mark 2 answer names (nil for the others).
func DecodeBatchPools(b []byte) (mark uint8, refs []PoolRef, release []byte, err error) {
	if len(b) < 2 || b[0] > BatchAnswerPools {
		return 0, nil, nil, fmt.Errorf("%w: batch push of %d bytes", ErrMalformed, len(b))
	}
	if b[0] != BatchAnswerPools {
		return b[0], nil, b[1:], nil
	}
	r := encoding.NewReader(b[1:])
	n := int(r.U16())
	if r.Err() == nil && (n == 0 || n > MaxAskHashes) {
		return 0, nil, nil, fmt.Errorf("%w: batch answer naming %d pools", ErrMalformed, n)
	}
	for i := 0; i < n && r.Err() == nil; i++ {
		var ref PoolRef
		r.Into(ref.Pool[:])
		ref.Number = r.U64()
		refs = append(refs, ref)
	}
	if r.Err() != nil || r.Remaining() == 0 {
		return 0, nil, nil, fmt.Errorf("%w: batch answer with pools of %d bytes", ErrMalformed, len(b))
	}
	return BatchAnswerPools, refs, b[len(b)-r.Remaining():], nil
}

// AsBatch returns m as a batch push when it carries a release (type 14
// or 19), else m as it is. m's body is not changed.
func AsBatch(m Message) Message {
	switch m.Type {
	case TypeRelease:
		m.Type, m.Body = TypeBatch, EncodeBatch(BatchPushed, m.Body)
	case TypeAnswerRelease:
		m.Type, m.Body = TypeBatch, EncodeBatch(BatchAnswer, m.Body)
	}
	return m
}

// FromBatch returns a batch push as the release type it stands for:
// 14 for a push, 19 for an answer (mark 1 or 2), with the pools a mark 2
// answer names.
func FromBatch(m Message) (Message, []PoolRef, error) {
	mark, refs, rel, err := DecodeBatchPools(m.Body)
	if err != nil {
		return m, nil, err
	}
	m.Type, m.Body = TypeRelease, rel
	if mark != BatchPushed {
		m.Type = TypeAnswerRelease
	}
	return m, refs, nil
}
