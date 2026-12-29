package wire

import (
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Extension requests (S6-08, G14.3, HD 5.1, 5.2, 5.6, D339). A node asks
// a peer whether its selected history of one pool continues from a pool
// entry the node holds and is heavier than the node's own, in the series
// section (depth 2), only of a peer that lists FeatureCreditItems at
// ExtensionVersion:
//
//	86 extension ask:   U8 variant ∥ Hash pool id ∥ Hash anchor ∥ U16 limit ∥ U32 n ∥ n × weight to beat
//	87 extension reply: U8 status ∥ U8 more ∥ Hash pool id ∥ Hash anchor ∥ Hash last ∥ U32 n ∥ n × stated weight
//
// The anchor is a pool entry the asker holds, or the pool root for the
// whole history from the root (the full history request, HD 5.6). The
// weight to beat is the asker's own computed weight of its selected
// history of the pool, big-endian with no leading zero (none for 0). The
// limit is the most pool entries the asker wants in one reply (0: as
// many as the peer sends); the peer may send fewer.
//
// The variant says what comes with each pool entry: 0 nothing, 1 the
// credit entries it lists, 2 those and the layers the peer holds on the
// pool entry, its credit entries and their transactions.
//
// An extension is sent as pushes, each carrying the ask's request id, in
// the selected history's order, oldest first: for each pool entry, its
// credit entries (variants 1 and 2) before it, as a chain answer sends
// them (D288), and its layers (variant 2) after it, as leveled layers
// (type 17). The reply, type 87, comes last, with the same request id,
// so the asker reads it after everything it answers. Its status:
//
//	0 extension: the pool entries after the anchor follow it in the
//	  peer's selected history, heavier than the weight to beat; last
//	  names the last pool entry sent, and more says the peer holds more
//	1 nothing heavier: the peer's selected history is not heavier
//	2 heavier, not from this entry: it is heavier but does not hold the
//	  anchor; the asker steps back (HD 5.2)
//	3 not held: the peer does not serve this pool
//
// A status this build does not know is read as not held, so a later
// version can add one; a variant this build does not know is answered
// not held, with no offence (W-55). Each field added, or a new variant,
// changes only with a higher credit-items version.
const (
	TypeExtensionAsk   Type = 86
	TypeExtensionReply Type = 87
)

// ExtensionVersion is the FeatureCreditItems version at which a node
// answers types 86 and 87 (D339).
const ExtensionVersion = 10

// The variants of an extension ask.
const (
	ExtPoolEntries uint8 = 0 // pool entries only
	ExtWithCredits uint8 = 1 // with the credit entries each lists
	ExtWithLayers  uint8 = 2 // with credit entries and layers
)

// The statuses of an extension reply.
const (
	ExtFollows    uint8 = 0 // the extension follows
	ExtNotHeavier uint8 = 1 // nothing heavier
	ExtNotFrom    uint8 = 2 // heavier, not from this entry
	ExtNotHeld    uint8 = 3 // the pool is not served
)

// maxWeightBytes bounds a weight's bytes: 2^256 times far more hashes
// than a pool could hold fits well within it.
const maxWeightBytes = 64

// ExtensionAsk is the body of TypeExtensionAsk.
type ExtensionAsk struct {
	Variant uint8
	Pool    hash.Hash
	Anchor  hash.Hash
	Limit   uint16
	Beat    []byte // the weight to beat, big-endian, no leading zero
}

// Encode returns the ask's body.
func (a ExtensionAsk) Encode() []byte {
	w := encoding.NewWriter(1 + 2*hash.Size + 6 + len(a.Beat))
	w.U8(a.Variant).Raw(a.Pool[:]).Raw(a.Anchor[:]).U16(a.Limit).VarBytes(a.Beat)
	return w.Bytes()
}

// DecodeExtensionAsk reads the body of TypeExtensionAsk. A variant this
// build does not know decodes: it is answered "not held", with no
// offence, as batch and layers asks answer an unknown kind or level
// empty (W-55, D340).
func DecodeExtensionAsk(b []byte) (ExtensionAsk, error) {
	r := encoding.NewReader(b)
	var a ExtensionAsk
	a.Variant = r.U8()
	r.Into(a.Pool[:])
	r.Into(a.Anchor[:])
	a.Limit = r.U16()
	a.Beat = r.VarBytes(maxWeightBytes)
	if err := r.Finish(); err != nil {
		return ExtensionAsk{}, fmt.Errorf("%w: extension ask: %v", ErrMalformed, err)
	}
	if len(a.Beat) > 0 && a.Beat[0] == 0 {
		return ExtensionAsk{}, fmt.Errorf("%w: extension ask's weight with a leading zero", ErrMalformed)
	}
	return a, nil
}

// ExtensionReply is the body of TypeExtensionReply.
type ExtensionReply struct {
	Status uint8
	More   bool
	Pool   hash.Hash
	Anchor hash.Hash
	Last   hash.Hash
	Stated []byte // the replier's weight of its selected history
}

// Encode returns the reply's body.
func (b ExtensionReply) Encode() []byte {
	w := encoding.NewWriter(2 + 3*hash.Size + 4 + len(b.Stated))
	more := uint8(0)
	if b.More {
		more = 1
	}
	w.U8(b.Status).U8(more).Raw(b.Pool[:]).Raw(b.Anchor[:]).Raw(b.Last[:]).VarBytes(b.Stated)
	return w.Bytes()
}

// DecodeExtensionReply reads the body of TypeExtensionReply.
func DecodeExtensionReply(b []byte) (ExtensionReply, error) {
	r := encoding.NewReader(b)
	var out ExtensionReply
	out.Status = r.U8()
	more := r.U8()
	r.Into(out.Pool[:])
	r.Into(out.Anchor[:])
	r.Into(out.Last[:])
	out.Stated = r.VarBytes(maxWeightBytes)
	if err := r.Finish(); err != nil {
		return ExtensionReply{}, fmt.Errorf("%w: extension reply: %v", ErrMalformed, err)
	}
	if more > 1 || (len(out.Stated) > 0 && out.Stated[0] == 0) {
		return ExtensionReply{}, fmt.Errorf("%w: extension reply's marker or weight", ErrMalformed)
	}
	out.More = more == 1
	return out, nil
}

// IsExtension reports whether t is an extension ask or its reply.
func (t Type) IsExtension() bool { return t == TypeExtensionAsk || t == TypeExtensionReply }

func init() {
	typeNames[TypeExtensionAsk] = "extension-ask"
	typeNames[TypeExtensionReply] = "extension-reply"
}
