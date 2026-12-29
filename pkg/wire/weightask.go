package wire

import (
	"bytes"
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Weight and top K requests (S6-09, G14.3, HD 5.10, 5.11, D340), and
// stated entry weights on credit items (S6-10, G14.4, HD 3, D340).
//
// A node asks a peer for its stated weight of one pool, and, with k
// above 0, for the tips of up to k of its inactive histories of that pool
// (top K), in the series section (depth 2), only of a peer that lists
// FeatureCreditItems at WeightAskVersion:
//
//	88 weight ask:   U8 k ∥ Hash pool id
//	89 weight reply: U8 status ∥ Hash pool id ∥ stated weight ∥ U8 n ∥ n × (Hash tip ∥ weight)
//
// A weight is big-endian with no leading zero (none for 0), as a VarBytes.
// k 0 is the weight check (HD 5.11). Top K is node policy, off by
// default: a node that does not answer it lists no tips (n 0), whatever k
// is. The tips go heaviest first; each is a pool entry the replier holds,
// the last of one of its inactive histories, never its selected tip, with
// the replier's own computed weight of that history, which is not above
// the stated weight of its selected history. Status 0 held, 1 not held;
// a status this build does not know is read as not held.
//
// A credit entry or pool entry goes to a peer that lists
// FeatureEntryWeights at CreditStatVersion, pushed or in an answer, as a
// stated item (type 90), with the item's own header (section, request
// id), when the sender holds the entry and the item goes whole:
//
//	90 stated item: U8 item type ∥ VarBytes weight ∥ U32 Total ∥ the item's body
//
// The item type is 15 (credit entry) or 16 (pool entry). The stat is the
// sender's own figures (D211): own(m) or own(p) of the entry and Total,
// how many layers those count. It is never part of any hash, never
// counted and never decides a verdict (B1.7): it only orders what a node
// asks for and lets it discard a hint that contradicts itself. The
// receiver takes the item as if it came as its own type. An item in parts
// (type 85) goes with no stat.
const (
	TypeWeightAsk   Type = 88
	TypeWeightReply Type = 89
	TypeStatedItem  Type = 90
)

// WeightAskVersion is the FeatureCreditItems version at which a node
// answers types 88 and 89 (D340).
const WeightAskVersion = 11

// CreditStatVersion is the FeatureEntryWeights version at which a node
// sends and reads type 90 with credit items (D340).
const CreditStatVersion = 2

// MaxTopK bounds the tips one weight reply lists.
const MaxTopK = 64

// The statuses of a weight reply.
const (
	WeightHeld    uint8 = 0
	WeightNotHeld uint8 = 1
)

// WeightAsk is the body of TypeWeightAsk.
type WeightAsk struct {
	K    uint8
	Pool hash.Hash
}

// Encode returns the ask's body.
func (a WeightAsk) Encode() []byte {
	return encoding.NewWriter(1 + hash.Size).U8(a.K).Raw(a.Pool[:]).Bytes()
}

// DecodeWeightAsk reads the body of TypeWeightAsk.
func DecodeWeightAsk(b []byte) (WeightAsk, error) {
	r := encoding.NewReader(b)
	var a WeightAsk
	a.K = r.U8()
	r.Into(a.Pool[:])
	if err := r.Finish(); err != nil {
		return WeightAsk{}, fmt.Errorf("%w: weight ask: %v", ErrMalformed, err)
	}
	return a, nil
}

// TopTip is one inactive history a weight reply lists.
type TopTip struct {
	Tip    hash.Hash
	Weight []byte // big-endian, no leading zero
}

// WeightReply is the body of TypeWeightReply.
type WeightReply struct {
	Status uint8
	Pool   hash.Hash
	Stated []byte // the selected history's weight, big-endian, no leading zero
	Tips   []TopTip
}

// Encode returns the reply's body.
func (b WeightReply) Encode() []byte {
	w := encoding.NewWriter(2 + hash.Size + 4 + len(b.Stated) + len(b.Tips)*(hash.Size+12))
	w.U8(b.Status).Raw(b.Pool[:]).VarBytes(b.Stated).U8(uint8(len(b.Tips)))
	for _, t := range b.Tips {
		w.Raw(t.Tip[:]).VarBytes(t.Weight)
	}
	return w.Bytes()
}

// DecodeWeightReply reads the body of TypeWeightReply. More than MaxTopK
// tips, or a weight with a leading zero, is malformed. Whether the tips
// agree with each other and with the stated weight is the asker's check
// (CheckTips), as that is node policy.
func DecodeWeightReply(b []byte) (WeightReply, error) {
	r := encoding.NewReader(b)
	var out WeightReply
	out.Status = r.U8()
	r.Into(out.Pool[:])
	out.Stated = r.VarBytes(maxWeightBytes)
	n := int(r.U8())
	if n > MaxTopK {
		return WeightReply{}, fmt.Errorf("%w: weight reply of %d tips", ErrMalformed, n)
	}
	for i := 0; i < n && r.Err() == nil; i++ {
		var t TopTip
		r.Into(t.Tip[:])
		t.Weight = r.VarBytes(maxWeightBytes)
		out.Tips = append(out.Tips, t)
	}
	if err := r.Finish(); err != nil {
		return WeightReply{}, fmt.Errorf("%w: weight reply: %v", ErrMalformed, err)
	}
	lead := len(out.Stated) > 0 && out.Stated[0] == 0
	for _, t := range out.Tips {
		lead = lead || (len(t.Weight) > 0 && t.Weight[0] == 0)
	}
	if lead {
		return WeightReply{}, fmt.Errorf("%w: weight reply's weight with a leading zero", ErrMalformed)
	}
	return out, nil
}

// CheckTips reports whether a held reply's tips agree with themselves:
// heaviest first, each once, none heavier than the stated weight, and
// none the zero hash. A reply that fails contradicts itself (HD 5.10).
func (b WeightReply) CheckTips() bool {
	stated, err := weight.FromBytes(b.Stated)
	if err != nil {
		return false
	}
	seen := make(map[hash.Hash]bool, len(b.Tips))
	var last []byte
	for i, t := range b.Tips {
		w, err := weight.FromBytes(t.Weight)
		if err != nil || t.Tip == (hash.Hash{}) || seen[t.Tip] || w.Greater(stated) {
			return false
		}
		if i > 0 && cmpWeightBytes(t.Weight, last) > 0 {
			return false
		}
		seen[t.Tip], last = true, t.Weight
	}
	return true
}

// cmpWeightBytes compares two big-endian weights with no leading zero.
func cmpWeightBytes(a, b []byte) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return bytes.Compare(a, b)
}

// StatedItem is the body of TypeStatedItem: a credit or pool entry with
// the sender's stated entry weight for it.
type StatedItem struct {
	Type Type // TypeCreditEntry or TypePoolEntry
	Stat EntryStat
	Body []byte // the item's own body
}

// Encode returns the body.
func (s StatedItem) Encode() []byte {
	w := encoding.NewWriter(1 + EntryStatSize + len(s.Body))
	w.U8(uint8(s.Type))
	s.Stat.encode(w)
	return w.Raw(s.Body).Bytes()
}

// DecodeStatedItem reads the body of TypeStatedItem. An item type other
// than a credit or pool entry is malformed.
func DecodeStatedItem(b []byte) (StatedItem, error) {
	r := encoding.NewReader(b)
	var s StatedItem
	s.Type = Type(r.U8())
	s.Stat = decodeEntryStat(r)
	if r.Err() == nil {
		s.Body = r.Raw(r.Remaining())
	}
	if err := r.Finish(); err != nil {
		return StatedItem{}, fmt.Errorf("%w: stated item: %v", ErrMalformed, err)
	}
	if s.Type != TypeCreditEntry && s.Type != TypePoolEntry {
		return StatedItem{}, fmt.Errorf("%w: stated item of type %d", ErrMalformed, s.Type)
	}
	return s, nil
}

// IsWeightAsk reports whether t is a weight ask or its reply.
func (t Type) IsWeightAsk() bool { return t == TypeWeightAsk || t == TypeWeightReply }

func init() {
	typeNames[TypeWeightAsk] = "weight-ask"
	typeNames[TypeWeightReply] = "weight-reply"
	typeNames[TypeStatedItem] = "stated-item"
}
