package wire

import (
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
)

// Scope lists in the hello (S6-12, G14.6, D314). A node that lists
// FeatureScopeLists at version 1 may carry, in its hello's extension list,
// the scopes it follows in the five-field form, under tag ExtScopeList:
//
//	U8 count (1 to MaxScopeList) ∥ count × Section5
//
// A peer that lists the feature is matched on that list: a message scoped
// to a batch (a release in its batch's section) goes to it only when one
// of its scopes covers that batch, fully or in part (a pool of the batch
// still reads its batch's messages, G16.2). A peer that does not list the
// feature, or lists it with no list, is served as now. A node that does
// not know the tag skips it, as any unknown extension. The list is the
// peer's own claim of what it wants sent; it never decides validity,
// weight or selection. A list that does not decode is ignored: the peer
// is served as now, with no offence. Trailing bytes are malformed, so a
// field added to an entry needs a higher version of the feature (W-42).
const FeatureScopeLists = "scope-lists"

// ExtScopeList is the hello extension tag of a scope list.
const ExtScopeList uint16 = 1

// MaxScopeList is the most scopes one list names.
const MaxScopeList = 64

// EncodeScopeList returns the extension value of a scope list.
func EncodeScopeList(ss []Section5) []byte {
	w := encoding.NewWriter(1 + len(ss)*(1+4*32+8))
	w.U8(uint8(len(ss)))
	for _, s := range ss {
		s.encode(w)
	}
	return w.Bytes()
}

// DecodeScopeList reads the extension value of a scope list.
func DecodeScopeList(b []byte) ([]Section5, error) {
	r := encoding.NewReader(b)
	n := int(r.U8())
	if r.Err() == nil && (n == 0 || n > MaxScopeList) {
		return nil, fmt.Errorf("%w: a scope list of %d scopes", ErrMalformed, n)
	}
	out := make([]Section5, 0, n)
	for i := 0; i < n && r.Err() == nil; i++ {
		out = append(out, decodeSection5(r))
	}
	if err := r.Finish(); err != nil {
		return nil, fmt.Errorf("%w: scope list: %v", ErrMalformed, err)
	}
	return out, nil
}

// ScopeListOf returns the scope list h carries, when it lists
// FeatureScopeLists at version 1 and carries a list that decodes;
// otherwise ok is false and the peer is served as now.
func ScopeListOf(h Hello) ([]Section5, bool) {
	if !Has(h.Features, FeatureScopeLists, 1) {
		return nil, false
	}
	for _, e := range h.Ext {
		if e.Tag == ExtScopeList {
			ss, err := DecodeScopeList(e.Value)
			return ss, err == nil
		}
	}
	return nil, false
}

// CoveredBy reports whether one of ss covers msg, fully or in part.
func (msg Section5) CoveredBy(ss []Section5) bool {
	for _, s := range ss {
		if s.Covers(msg) != None {
			return true
		}
	}
	return false
}
