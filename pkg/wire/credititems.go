package wire

import (
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
)

// Credit-series pool items over the wire (step 6a, D276, G14.2). A node
// pushes the credit entries, pool entries and leveled layers its series'
// batch versions take in, in the series section (depth 2), only to peers
// that list FeatureCreditItems. The bodies:
//
//	15 credit entry: the credit entry's byte form (pkg/credit)
//	16 pool entry:   the pool entry's byte form (pkg/poolentry)
//	17 leveled layer: Hash pool id ∥ level ∥ target ∥ nonce (pkg/layer)
//
// A peer that does not list the feature never gets them; one that does
// not know the types ignores them, as any unknown type.
const (
	TypeCreditEntry Type = 15
	TypePoolEntry   Type = 16
	TypeLeveled     Type = 17
	// TypeCreditAsk asks a peer for what a pushed item waits on (step
	// 6b, D278): U8 kind ∥ U16 count ∥ count × Hash. It is answered with
	// pushes, the releases of the batch holding each pool id (kind 1),
	// the credit entries (kind 2) or pool entries (kind 3) by hash, or the
	// release of each batch id and those before it (kind 4, C16), which
	// the asker takes as requested: not rewarded, though passed on as new.
	// Sent only to a peer that lists FeatureCreditItems at version 2.
	TypeCreditAsk Type = 18
	// TypeAnswerRelease is a release sent in answer to a batch-of or
	// walk ask (kind 1 or 4), marked so the asker can tell it from a
	// release the peer pushed (C17, D284): the release's byte form, as
	// type 14. Sent only to a peer that lists FeatureCreditItems at
	// version 3; to one at version 2 the answer goes as type 14.
	TypeAnswerRelease Type = 19
)

// The kinds of a credit ask.
const (
	AskBatchOf       uint8 = 1 // the batch holding each pool id
	AskCreditEntries uint8 = 2 // credit entries by hash
	AskPoolEntries   uint8 = 3 // pool entries by hash
	AskReleases      uint8 = 4 // releases by batch id, walking back (C16)
)

// MaxAskHashes is the most hashes one credit ask names.
const MaxAskHashes = 64

// CreditAsk is the body of TypeCreditAsk.
type CreditAsk struct {
	Kind   uint8
	Hashes []hash.Hash
}

// Encode returns the ask's body.
func (a CreditAsk) Encode() []byte {
	w := encoding.NewWriter(3 + hash.Size*len(a.Hashes))
	w.U8(a.Kind).U16(uint16(len(a.Hashes)))
	for _, h := range a.Hashes {
		w.Raw(h[:])
	}
	return w.Bytes()
}

// DecodeCreditAsk reads the body of TypeCreditAsk.
func DecodeCreditAsk(b []byte) (CreditAsk, error) {
	r := encoding.NewReader(b)
	a := CreditAsk{Kind: r.U8()}
	n := int(r.U16())
	if r.Err() == nil && (n == 0 || n > MaxAskHashes || a.Kind < AskBatchOf || a.Kind > AskReleases) {
		return a, fmt.Errorf("%w: credit ask of kind %d with %d hashes", ErrMalformed, a.Kind, n)
	}
	for i := 0; i < n && r.Err() == nil; i++ {
		var h hash.Hash
		r.Into(h[:])
		a.Hashes = append(a.Hashes, h)
	}
	if err := r.Finish(); err != nil {
		return a, fmt.Errorf("%w: credit ask: %v", ErrMalformed, err)
	}
	return a, nil
}

// FeatureCreditItems is listed by a node that takes types 15 to 17; at
// version 2 it also answers type 18 (D278); at version 3 it takes the
// answer mark, type 19 (D284); at version 4 it takes chain answers to
// entry asks, each entry naming the hash asked for as its RequestID
// (D288); at version 5 it answers batch asks, types 80 and 81 (S6-05,
// D309); at version 6 layers asks, types 82 and 83 (D312); at version 7
// it takes batches as type 84 (S6-02, D328); at version 8 it takes
// batch answers naming pools by number, and weighted versions replies
// (S6-11, D329).
const FeatureCreditItems = "credit-items"

// CreditItemsFloor is the lowest FeatureCreditItems version a node keeps
// a peer at (S9-23, retire plan step 2, the owner's W-51 answer, D495,
// D498): a peer that lists a lower version, or none, is refused at the
// hello. It is the version this build lists (WeightAskVersion), the one
// the first public tag sets: every kept peer takes type 84, so a release
// never travels as type 14 or 19, and every credit-path ask and answer
// up to weight asks is understood. Raising it is a wire change (White,
// WHITE-001).
const CreditItemsFloor = WeightAskVersion

// Floors is every feature a node keeps a peer only at (the owner's W-51
// answer, D495): the credit-items floor (D498) and, at version 1, the
// three features whose "not listed" path was dropped (White W-71, D515).
// layers-by-arrival left this list when it was retired (W-74, D604). A peer whose hello lacks one, or lists it lower, is refused at
// the hello. Sorted by name, as a hello's features are. entry-weights is
// not here: NoEntryWeights is a node setting, so a peer may leave it out
// on purpose. Changing this list is a wire change (White, WHITE-001).
var Floors = []Feature{
	{Name: FeatureCreditItems, Ver: CreditItemsFloor},
	{Name: FeatureDiscovery5, Ver: 1},
	{Name: FeatureScopeLists, Ver: 1},
	{Name: FeatureScope5, Ver: 1},
}

// BelowFloor returns the first of Floors that fs does not list at its
// version, and whether there is one.
func BelowFloor(fs []Feature) (Feature, bool) {
	for _, f := range Floors {
		if !Has(fs, f.Name, f.Ver) {
			return f, true
		}
	}
	return Feature{}, false
}

func init() {
	typeNames[TypeCreditEntry] = "credit-entry"
	typeNames[TypePoolEntry] = "pool-entry"
	typeNames[TypeLeveled] = "leveled-layer"
	typeNames[TypeCreditAsk] = "credit-ask"
	typeNames[TypeAnswerRelease] = "answer-release"
}

// IsCreditItem reports whether t is a pushed credit-series pool item.
func (t Type) IsCreditItem() bool { return t >= TypeCreditEntry && t <= TypeLeveled }

// IsCreditAsk reports whether t is a credit ask.
func (t Type) IsCreditAsk() bool { return t == TypeCreditAsk }

// IsRelease reports whether t carries a release: pushed (14) or in
// answer to an ask (19).
func (t Type) IsRelease() bool { return t == TypeRelease || t == TypeAnswerRelease }

// LeveledSize is the body of a leveled layer message.
const LeveledSize = hash.Size + layer.LeveledSize

// EncodeLeveled returns the body of a leveled layer on a target of the
// pool with id pid.
func EncodeLeveled(pid hash.Hash, l layer.Leveled) []byte {
	w := encoding.NewWriter(LeveledSize)
	w.Raw(pid[:])
	l.EncodeTo(w)
	return w.Bytes()
}

// DecodeLeveled reads the body of a leveled layer message. A batch layer
// is not sent this way (a batch has no pool id).
func DecodeLeveled(b []byte) (hash.Hash, layer.Leveled, error) {
	var pid hash.Hash
	r := encoding.NewReader(b)
	r.Into(pid[:])
	l := layer.DecodeLeveledFrom(r)
	if err := r.Finish(); err != nil {
		return pid, l, fmt.Errorf("%w: leveled layer: %v", ErrMalformed, err)
	}
	if l.Level == layer.LevelBatch {
		return pid, l, fmt.Errorf("%w: a batch layer sent as a pool's layer", ErrMalformed)
	}
	return pid, l, nil
}
