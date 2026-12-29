// Package wire is the byte form of the messages full nodes send each other
// over TCP: framing, the common header and every message body.
//
// A connection carries frames. A frame is a U32 length and that many bytes
// of message. A message is the header followed by the body:
//
//	U8   wire version (1)
//	U16  message type
//	     scope section (see Section; on a link where both peers list
//	     FeatureScope5, a U8 form first, 4 or 5, see EncodeFor)
//	Hash request id (zero on pushed data)
//	U32  chunk position (0 when the message is not a chunk)
//	U8   flags: bit 0 last chunk, bit 1 more marker
//	U16  hop count (0; relaying comes with peer discovery)
//	     body, to the end of the frame
//
// The header lets a node decide whether a message concerns it before it
// reads the body. The header carries no stated weight (W-74, D604): the
// credit path states weights in its own bodies (types 87, 89, 90).
//
// Package wire only encodes and decodes. What a node does with a message is
// in package p2p.
package wire

import (
	"bufio"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Version is the wire version this package speaks.
const Version = 1

// MaxFrame is the largest frame any node accepts. A node's own chunk size
// may be smaller.
const MaxFrame = 16 << 20

// MaxHelloFrame bounds the first frame of a connection, its hello: a
// little over the largest hello the limits allow (about 2.2 MiB), so a
// connection that has not said hello cannot declare a 16 MiB frame
// (RED-100).
const MaxHelloFrame = 3 << 20

// ErrMalformed marks a message that does not decode, or whose header and
// body do not agree. A peer that sends one is misbehaving.
var ErrMalformed = errors.New("wire: malformed message")

// Type is a message type.
type Type uint16

// Message types. Numbers are never reused (D516). The pool-wide path's
// types are gone (CO-02, D596): 11 to 13 (entry, layer, notice), 20 to
// 28 (its requests) and 40 to 54 (their replies) are unknown types to
// this node, ignored on arrival, and are never given to another message.
const (
	TypeHello Type = 1

	TypeTx Type = 10
	// TypeRelease is the in-memory form of a batch push (84, mark 0): the
	// newest release of a series that grows. It is never written or taken
	// as 14 (D516); wire.FromBatch and wire.AsBatch turn 84 into it and
	// back (S6-02, D328; C49).
	TypeRelease Type = 14
)

var typeNames = map[Type]string{
	TypeHello: "hello", TypeTx: "tx", TypeRelease: "release",
}

func (t Type) String() string {
	if n, ok := typeNames[t]; ok {
		return n
	}
	return fmt.Sprintf("type(%d)", uint16(t))
}

// Header flags.
const (
	FlagLast uint8 = 1 << 0
	FlagMore uint8 = 1 << 1
)

// Header is the part of every message before the body.
type Header struct {
	Type      Type
	Section   Section
	RequestID hash.Hash
	Chunk     uint32
	Flags     uint8
	Hops      uint16
	// Batch is the batch holding the section's scope, carried only on a
	// link where both peers list FeatureScope5 (S6-01, D307): with a
	// series section it makes the five-field section of that batch, with
	// a pool or credit section the five-field section of that pool or
	// credit in that batch. Zero when the sender does not know it exactly
	// (Black's R32 D point 1: never a guessed batch); the message then
	// goes in the four-field form. Ignored on any other link, so a peer
	// that does not list the feature gets the four-field section, which
	// for a batch section is its series (wider: traffic only). A pointer,
	// nil for none, so a header queued by the thousand grows by 8 bytes,
	// not 32 (the inbox benchmark, R33 A).
	Batch *hash.Hash
}

// BatchID returns the header's batch, or the zero hash when it carries
// none.
func (h Header) BatchID() hash.Hash {
	if h.Batch == nil {
		return hash.Hash{}
	}
	return *h.Batch
}

// Scope5 returns the header's five-field section, and false when the
// header carries none (no batch, or a section wider than a series).
// Unset fields are zero, so equal scopes compare equal (Black's R32 D
// point 3).
func (h Header) Scope5() (Section5, bool) {
	if h.Batch == nil || *h.Batch == (hash.Hash{}) || h.Section.Depth < 2 {
		return Section5{}, false
	}
	if h.Section.Depth == 2 {
		return BatchSection5(h.Section.Issuer, h.Section.Series, *h.Batch), true
	}
	return h.Section.To5(*h.Batch), true
}

// Last reports whether this is the last chunk of a reply.
func (h Header) Last() bool { return h.Flags&FlagLast != 0 }

// More reports whether the sender holds more than the asker's limits let
// it send.
func (h Header) More() bool { return h.Flags&FlagMore != 0 }

// Message is a header and its raw body.
type Message struct {
	Header
	Body []byte
}

// Encode returns the message bytes (without the frame length), with the
// four-field section.
func (m Message) Encode() []byte { return m.EncodeFor(false) }

// Section forms on a link where both peers list FeatureScope5.
const (
	form4 uint8 = 4
	form5 uint8 = 5
)

// EncodeFor returns the message bytes for a link where scope5 says both
// peers list FeatureScope5. On such a link the section is a U8 form and
// then the section: form 5 and the five-field section when the header
// carries a batch (Scope5), form 4 and the four-field section otherwise.
// Each scope has one byte form: form 5 is used only at depth 3 or more,
// where it says more than form 4 can.
func (m Message) EncodeFor(scope5 bool) []byte {
	w := encoding.NewWriter(130 + len(m.Body))
	w.U8(Version).U16(uint16(m.Type))
	if s5, ok := m.Scope5(); scope5 && ok {
		w.U8(form5)
		s5.encode(w)
	} else {
		if scope5 {
			w.U8(form4)
		}
		m.Section.encode(w)
	}
	w.Raw(m.RequestID[:]).U32(m.Chunk).U8(m.Flags)
	w.U16(m.Hops)
	w.Raw(m.Body)
	return w.Bytes()
}

// Decode reads a message with the four-field section. The body is not
// checked here; Decode* functions for each type do that.
func Decode(b []byte) (Message, error) { return DecodeFor(b, false) }

// DecodeFor reads a message written by EncodeFor with the same scope5. A
// five-field section fills Section with its four-field form (a batch
// section's is its series) and Batch with its batch, so code that reads
// only Section reads what it read before. A five-field section below
// depth 3, or with a zero batch, is malformed: it has a four-field form,
// or names no batch.
func DecodeFor(b []byte, scope5 bool) (Message, error) {
	r := encoding.NewReader(b)
	var m Message
	if v := r.U8(); r.Err() == nil && v != Version {
		return m, fmt.Errorf("%w: wire version %d", ErrMalformed, v)
	}
	m.Type = Type(r.U16())
	form := form4
	if scope5 {
		form = r.U8()
	}
	switch form {
	case form4:
		m.Section = decodeSection(r)
	case form5:
		s5 := decodeSection5(r)
		if r.Err() == nil && (s5.Depth < 3 || s5.Batch == (hash.Hash{})) {
			return m, fmt.Errorf("%w: five-field section of depth %d with batch %s", ErrMalformed, s5.Depth, s5.Batch)
		}
		m.Section, _ = s5.To4()
		b := s5.Batch
		m.Batch = &b
	default:
		if r.Err() == nil {
			return m, fmt.Errorf("%w: section form %d", ErrMalformed, form)
		}
	}
	r.Into(m.RequestID[:])
	m.Chunk = r.U32()
	m.Flags = r.U8()
	m.Hops = r.U16()
	if err := r.Err(); err != nil {
		return m, fmt.Errorf("%w: header: %v", ErrMalformed, err)
	}
	if m.Flags&^(FlagLast|FlagMore) != 0 {
		return m, fmt.Errorf("%w: unknown flags %#x", ErrMalformed, m.Flags)
	}
	m.Body = b[len(b)-r.Remaining():]
	return m, nil
}

// WriteFrame writes one framed message, with the four-field section.
func WriteFrame(w io.Writer, m Message) error { return WriteFrameFor(w, m, false) }

// WriteFrameFor writes one framed message for a link where scope5 says
// both peers list FeatureScope5 (EncodeFor).
func WriteFrameFor(w io.Writer, m Message, scope5 bool) error {
	b := m.EncodeFor(scope5)
	if len(b) > MaxFrame {
		return fmt.Errorf("wire: message of %d bytes exceeds the frame limit", len(b))
	}
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(b)))
	if _, err := w.Write(n[:]); err != nil {
		return err
	}
	_, err := w.Write(b)
	return err
}

// ReadFrame reads one framed message, refusing frames above max (at most
// MaxFrame), with the four-field section.
func ReadFrame(r *bufio.Reader, max int) (Message, int, error) { return ReadFrameFor(r, max, false) }

// ReadFrameFor is ReadFrame for a link where scope5 says both peers list
// FeatureScope5 (DecodeFor).
func ReadFrameFor(r *bufio.Reader, max int, scope5 bool) (Message, int, error) {
	if max <= 0 || max > MaxFrame {
		max = MaxFrame
	}
	var n [4]byte
	if _, err := io.ReadFull(r, n[:]); err != nil {
		return Message{}, 0, err
	}
	size := int(binary.BigEndian.Uint32(n[:]))
	if size > max {
		return Message{}, 0, fmt.Errorf("%w: frame of %d bytes exceeds %d", ErrMalformed, size, max)
	}
	b, err := readGrowing(r, size)
	if err != nil {
		return Message{}, 0, err
	}
	m, err := DecodeFor(b, scope5)
	return m, 4 + size, err
}

// firstRead is the most ReadFrame sets aside before bytes arrive.
const firstRead = 64 << 10

// readGrowing reads size bytes into a buffer that grows, doubling, as
// they arrive, so what a frame costs follows what its sender sent rather
// than the length it declared (RED-100). Growing by doubling copies at
// most the frame's size once more.
func readGrowing(r io.Reader, size int) ([]byte, error) {
	b := make([]byte, 0, min(size, firstRead))
	for len(b) < size {
		if len(b) == cap(b) {
			nb := make([]byte, len(b), min(size, 2*cap(b)))
			copy(nb, b)
			b = nb
		}
		n, err := io.ReadFull(r, b[len(b):cap(b)])
		b = b[:len(b)+n]
		if err != nil {
			return nil, err
		}
	}
	return b, nil
}

// Section is the scope section: issuer, series id, pool id and credit
// serial, where Depth says how many of them are set, from the left. The
// rest are wildcards. A series that names no issuer has the zero hash as
// its issuer.
//
// Byte form: U8 depth, then each set field (hashes raw, the serial U64).
type Section struct {
	Depth  uint8
	Issuer hash.Hash
	Series hash.Hash
	Pool   hash.Hash
	Serial uint64
}

// All is the section of everything.
var All = Section{}

// IssuerSection, SeriesSection, PoolSection and CreditSection build sections.
func IssuerSection(issuer hash.Hash) Section { return Section{Depth: 1, Issuer: issuer} }

func SeriesSection(issuer, series hash.Hash) Section {
	return Section{Depth: 2, Issuer: issuer, Series: series}
}

func PoolSection(issuer, series, pool hash.Hash) Section {
	return Section{Depth: 3, Issuer: issuer, Series: series, Pool: pool}
}

func CreditSection(issuer, series, pool hash.Hash, serial uint64) Section {
	return Section{Depth: 4, Issuer: issuer, Series: series, Pool: pool, Serial: serial}
}

func (s Section) encode(w *encoding.Writer) {
	w.U8(s.Depth)
	if s.Depth >= 1 {
		w.Raw(s.Issuer[:])
	}
	if s.Depth >= 2 {
		w.Raw(s.Series[:])
	}
	if s.Depth >= 3 {
		w.Raw(s.Pool[:])
	}
	if s.Depth >= 4 {
		w.U64(s.Serial)
	}
}

func decodeSection(r *encoding.Reader) Section {
	var s Section
	s.Depth = r.U8()
	if s.Depth > 4 {
		r.Fail(fmt.Errorf("section depth %d", s.Depth))
		return s
	}
	if s.Depth >= 1 {
		r.Into(s.Issuer[:])
	}
	if s.Depth >= 2 {
		r.Into(s.Series[:])
	}
	if s.Depth >= 3 {
		r.Into(s.Pool[:])
	}
	if s.Depth >= 4 {
		s.Serial = r.U64()
	}
	return s
}

// Coverage is how much of a section a followed scope covers.
type Coverage int

const (
	None Coverage = iota
	Partial
	Full
)

// fieldsEqual reports whether a and b agree on level i (1-based).
func fieldsEqual(a, b Section, i int) bool {
	switch i {
	case 1:
		return a.Issuer == b.Issuer
	case 2:
		return a.Series == b.Series
	case 3:
		return a.Pool == b.Pool
	default:
		return a.Serial == b.Serial
	}
}

// Covers says how much of msg the followed section f covers. Full: at every
// level f's field equals msg's or is a wildcard. Partial: at every level
// the two are equal or either is a wildcard, but not full. None otherwise.
func (f Section) Covers(msg Section) Coverage {
	full := true
	for i := 1; i <= 4; i++ {
		fw, mw := int(f.Depth) < i, int(msg.Depth) < i
		switch {
		case fw:
			// f is a wildcard here: covers anything.
		case mw:
			full = false // msg asks about more than f follows
		case !fieldsEqual(f, msg, i):
			return None
		}
	}
	if full {
		return Full
	}
	return Partial
}

// Contains reports whether s includes t entirely: s covers t fully.
func (s Section) Contains(t Section) bool { return s.Covers(t) == Full }

func (s Section) String() string {
	f := []string{"*", "*", "*", "*"}
	if s.Depth >= 1 {
		f[0] = s.Issuer.Short()
	}
	if s.Depth >= 2 {
		f[1] = s.Series.Short()
	}
	if s.Depth >= 3 {
		f[2] = s.Pool.Short()
	}
	if s.Depth >= 4 {
		f[3] = fmt.Sprint(s.Serial)
	}
	return f[0] + "/" + f[1] + "/" + f[2] + "/" + f[3]
}

// tagRequest prefixes the hash that names a request.
var tagRequest = []byte("PoON-request-v1")

// RequestID returns the id of a request: SHA-256 of a tag, the type, the
// section and the body. The body holds a nonce and a time, so no two
// requests share an id. The hop count is left out; it changes at each
// relay. Wire messages always use SHA-256, whatever the series' hash.
func RequestID(t Type, s Section, body []byte) hash.Hash {
	w := encoding.NewWriter(64 + len(body))
	w.Raw(tagRequest).U16(uint16(t))
	s.encode(w)
	w.Raw(body)
	return sha256.Sum256(w.Bytes())
}
