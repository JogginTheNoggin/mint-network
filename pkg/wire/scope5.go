package wire

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// FeatureScope5 is the feature a peer lists in HELLO when it takes the
// five-field scope section (G14.1, S6-01): the wire form came in D306,
// and from D307 this build lists it. On a link where both peers list it,
// the header's section has a form byte and may be five-field (EncodeFor,
// Header.Batch); a peer that does not list it is always served the
// four-field form, byte for byte as before.
const FeatureScope5 = "scope5"

// FeatureDiscovery5 is the feature a peer lists in HELLO when it takes
// the scope lists of direct discovery replies (yes, partial yes, pong,
// partial pong, peer list) with a form byte, so they may be five-field
// (S6-15, D319). A relayed reply stays four-field, as it may cross a link
// where it is not listed.
const FeatureDiscovery5 = "discovery5"

// Section5 is the five-field scope section of the credit series design
// (G14.1): issuer, series id, batch id, pool id and credit serial, where
// Depth says how many are set, from the left; the rest are wildcards. A
// series that names no issuer has the zero hash as its issuer.
//
// Byte form: U8 depth (0 to 5), then each set field (hashes raw, the
// serial U64).
type Section5 struct {
	Depth  uint8
	Issuer hash.Hash
	Series hash.Hash
	Batch  hash.Hash
	Pool   hash.Hash
	Serial uint64
}

// BatchSection5 builds the section of one batch of a series.
func BatchSection5(issuer, series, batch hash.Hash) Section5 {
	return Section5{Depth: 3, Issuer: issuer, Series: series, Batch: batch}
}

// To5 returns s in the five-field form, with batch as the batch holding
// s's pool. A section of a series or wider needs no batch; batch is then
// ignored.
func (s Section) To5(batch hash.Hash) Section5 {
	switch s.Depth {
	case 0:
		return Section5{}
	case 1:
		return Section5{Depth: 1, Issuer: s.Issuer}
	case 2:
		return Section5{Depth: 2, Issuer: s.Issuer, Series: s.Series}
	case 3:
		return Section5{Depth: 4, Issuer: s.Issuer, Series: s.Series, Batch: batch, Pool: s.Pool}
	default:
		return Section5{Depth: 5, Issuer: s.Issuer, Series: s.Series, Batch: batch, Pool: s.Pool, Serial: s.Serial}
	}
}

// To4 returns s in the four-field form, for a peer that does not list
// FeatureScope5. A batch section has no four-field form: it widens to its
// series, and ok is false, so a caller that must not widen can tell.
func (s Section5) To4() (Section, bool) {
	switch s.Depth {
	case 0, 1, 2:
		return Section{Depth: s.Depth, Issuer: s.Issuer, Series: s.Series}, true
	case 3:
		return Section{Depth: 2, Issuer: s.Issuer, Series: s.Series}, false
	case 4:
		return Section{Depth: 3, Issuer: s.Issuer, Series: s.Series, Pool: s.Pool}, true
	default:
		return Section{Depth: 4, Issuer: s.Issuer, Series: s.Series, Pool: s.Pool, Serial: s.Serial}, true
	}
}

// Encode returns the section's byte form.
func (s Section5) Encode() []byte {
	w := encoding.NewWriter(1 + 4*hash.Size + 8)
	s.encode(w)
	return w.Bytes()
}

func (s Section5) encode(w *encoding.Writer) {
	w.U8(s.Depth)
	if s.Depth >= 1 {
		w.Raw(s.Issuer[:])
	}
	if s.Depth >= 2 {
		w.Raw(s.Series[:])
	}
	if s.Depth >= 3 {
		w.Raw(s.Batch[:])
	}
	if s.Depth >= 4 {
		w.Raw(s.Pool[:])
	}
	if s.Depth >= 5 {
		w.U64(s.Serial)
	}
}

// DecodeSection5 reads a section's byte form, with nothing after it.
func DecodeSection5(b []byte) (Section5, error) {
	r := encoding.NewReader(b)
	s := decodeSection5(r)
	if err := r.Finish(); err != nil {
		return Section5{}, fmt.Errorf("%w: section: %v", ErrMalformed, err)
	}
	return s, nil
}

func decodeSection5(r *encoding.Reader) Section5 {
	var s Section5
	s.Depth = r.U8()
	if s.Depth > 5 {
		r.Fail(fmt.Errorf("section depth %d", s.Depth))
		return Section5{}
	}
	if s.Depth >= 1 {
		r.Into(s.Issuer[:])
	}
	if s.Depth >= 2 {
		r.Into(s.Series[:])
	}
	if s.Depth >= 3 {
		r.Into(s.Batch[:])
	}
	if s.Depth >= 4 {
		r.Into(s.Pool[:])
	}
	if s.Depth >= 5 {
		s.Serial = r.U64()
	}
	return s
}

func fieldsEqual5(a, b Section5, i int) bool {
	switch i {
	case 1:
		return a.Issuer == b.Issuer
	case 2:
		return a.Series == b.Series
	case 3:
		return a.Batch == b.Batch
	case 4:
		return a.Pool == b.Pool
	default:
		return a.Serial == b.Serial
	}
}

// Covers says how much of msg the followed section f covers, as
// Section.Covers does over five levels: Full when at every level f's
// field equals msg's or is a wildcard; Partial when at every level the two
// are equal or either is a wildcard, but not full; None otherwise. So a
// message scoped to a batch is fully covered by its series and by that
// batch, partly by one pool of the batch, and not at all by another batch.
func (f Section5) Covers(msg Section5) Coverage {
	full := true
	for i := 1; i <= 5; i++ {
		fw, mw := int(f.Depth) < i, int(msg.Depth) < i
		switch {
		case fw:
		case mw:
			full = false
		case !fieldsEqual5(f, msg, i):
			return None
		}
	}
	if full {
		return Full
	}
	return Partial
}

// Text is the full text form: "issuer/series/batch/pool/serial", each
// hash in full hex and * for a wildcard.
func (s Section5) Text() string {
	f := []string{"*", "*", "*", "*", "*"}
	if s.Depth >= 1 {
		f[0] = s.Issuer.String()
	}
	if s.Depth >= 2 {
		f[1] = s.Series.String()
	}
	if s.Depth >= 3 {
		f[2] = s.Batch.String()
	}
	if s.Depth >= 4 {
		f[3] = s.Pool.String()
	}
	if s.Depth >= 5 {
		f[4] = strconv.FormatUint(s.Serial, 10)
	}
	return strings.Join(f, "/")
}

// ParseSection5 reads the text form written by Text.
func ParseSection5(t string) (Section5, error) {
	f := strings.Split(t, "/")
	if len(f) != 5 {
		return Section5{}, fmt.Errorf("section %q: want five fields", t)
	}
	var s Section5
	for i, v := range f {
		if v == "*" {
			for _, rest := range f[i+1:] {
				if rest != "*" {
					return Section5{}, fmt.Errorf("section %q: a field after * is set", t)
				}
			}
			break
		}
		s.Depth = uint8(i + 1)
		var err error
		switch i {
		case 0:
			s.Issuer, err = hash.Parse(v)
		case 1:
			s.Series, err = hash.Parse(v)
		case 2:
			s.Batch, err = hash.Parse(v)
		case 3:
			s.Pool, err = hash.Parse(v)
		case 4:
			s.Serial, err = strconv.ParseUint(v, 10, 64)
		}
		if err != nil {
			return Section5{}, fmt.Errorf("section %q: %v", t, err)
		}
	}
	return s, nil
}
