package wire

import (
	"encoding/binary"
	"fmt"
)

// Credit items in parts (S6-13, G14.7, HD 4.2, D337). No series parameter
// bounds a credit entry or a pool entry below MaxFrame, so a legal one
// could be too large for one frame, and could not be sent at all on the
// credit-series path, where each item travels as its own message. Such an
// item goes as type 85, a run of parts written one after another on the
// connection, each in its own frame:
//
//	U8 kind (15 credit entry, 16 pool entry) ∥ U64 total ∥ U64 offset ∥ data
//
// carrying the item's own header (section, request id, flags) with type
// 85. The parts of one item come in order, with nothing between them: the
// first at offset 0, each next where the last ended, all naming the same
// kind and total, until total bytes have come. The receiver joins them and
// takes the item as if it had come whole. A part that starts anywhere
// else, names another kind or total, or reaches past total, or another
// message before the last part, is refused: a cut is only ever between
// whole items. The receiver holds only the bytes that have come, never
// what total declares (RED-100), and there is no cap on total (no legal
// item unsendable, D117).
//
// A node sends parts only to a peer that lists FeatureCreditItems at
// CreditPartsVersion; to one below it, an item goes whole, as before.
const TypeCreditPart Type = 85

// CreditPartsVersion is the FeatureCreditItems version at which a node
// takes type 85 (D337).
const CreditPartsVersion = 9

// creditPartHead is a part's fixed fields: kind, total and offset.
const creditPartHead = 1 + 8 + 8

// CreditPartRoom is what a part's body takes besides its data.
const CreditPartRoom = creditPartHead

func init() { typeNames[TypeCreditPart] = "credit-part" }

// CreditPart is one part of a credit item too large for one frame.
type CreditPart struct {
	Kind   Type
	Total  uint64
	Offset uint64
	Data   []byte
}

// Partable reports whether an item of type t may travel in parts.
func Partable(t Type) bool { return t == TypeCreditEntry || t == TypePoolEntry }

// Encode returns the part's body.
func (c CreditPart) Encode() []byte {
	out := make([]byte, creditPartHead+len(c.Data))
	out[0] = byte(c.Kind)
	binary.BigEndian.PutUint64(out[1:], c.Total)
	binary.BigEndian.PutUint64(out[9:], c.Offset)
	copy(out[creditPartHead:], c.Data)
	return out
}

// DecodeCreditPart reads a part's body: a kind that may travel in parts,
// some data, and data that ends within total.
func DecodeCreditPart(b []byte) (CreditPart, error) {
	if len(b) <= creditPartHead {
		return CreditPart{}, fmt.Errorf("%w: a credit part of %d bytes", ErrMalformed, len(b))
	}
	c := CreditPart{
		Kind:   Type(b[0]),
		Total:  binary.BigEndian.Uint64(b[1:]),
		Offset: binary.BigEndian.Uint64(b[9:]),
		Data:   b[creditPartHead:],
	}
	n := uint64(len(c.Data))
	switch {
	case !Partable(c.Kind):
		return CreditPart{}, fmt.Errorf("%w: a credit part of type %d", ErrMalformed, c.Kind)
	case c.Offset > c.Total || n > c.Total-c.Offset:
		return CreditPart{}, fmt.Errorf("%w: a credit part past its total", ErrMalformed)
	}
	return c, nil
}

// SplitCreditItem returns m, an item that may travel in parts, as parts
// of at most per data bytes each, each with m's header but type 85.
func SplitCreditItem(m Message, per int) []Message {
	per = max(per, 1)
	total := uint64(len(m.Body))
	out := make([]Message, 0, (len(m.Body)+per-1)/per)
	for off := 0; off < len(m.Body); off += per {
		end := min(off+per, len(m.Body))
		h := m.Header
		h.Type = TypeCreditPart
		out = append(out, Message{Header: h, Body: CreditPart{Kind: m.Type, Total: total, Offset: uint64(off), Data: m.Body[off:end]}.Encode()})
	}
	return out
}
