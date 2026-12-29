package wire

import (
	"errors"
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Bounds on lists in bodies. They only stop a hostile count from causing a
// large allocation; the frame size is the real limit.
const (
	maxCoverage = 4096
	maxHashes   = 1 << 16
	maxItems    = 1 << 16
	maxString   = 256
)

func finish(r *encoding.Reader, what string) error {
	if err := r.Finish(); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrMalformed, what, err)
	}
	return nil
}

// Hello opens a connection. Each side sends one first and nothing else
// until it has the other's. It says nothing about what the sender follows:
// a node learns that by asking (follow requests), never from a claim.
type Hello struct {
	// Protocol is the highest protocol version the sender speaks.
	Protocol uint16
	// NodeID is random per run, so a node can tell it connected to itself.
	NodeID hash.Hash
	// Agent names the software, for logs only.
	Agent string
	// Release is the sender's release ("" when not shared), and Features
	// the optional abilities it says it supports, sorted (D186). Both are
	// claims, for display and optional extras only.
	Release  string
	Features []Feature
	// Ext holds extension fields; a node keeps the tags it knows and
	// skips the rest.
	Ext []Ext
}

// Encode returns the body.
func (h Hello) Encode() []byte {
	w := encoding.NewWriter(128)
	w.U16(h.Protocol).Raw(h.NodeID[:]).VarBytes([]byte(h.Agent)).VarBytes([]byte(h.Release))
	encodeFeatures(w, h.Features)
	encodeExt(w, h.Ext)
	return w.Bytes()
}

// Check refuses a hello its receiver would drop as malformed.
func (h Hello) Check() error {
	if len(h.Agent) > maxString {
		return fmt.Errorf("%w: agent over %d bytes", ErrMalformed, maxString)
	}
	if err := checkSend(h.Release, h.Features, h.Ext); err != nil {
		return fmt.Errorf("%w: hello: %v", ErrMalformed, err)
	}
	return nil
}

// DecodeHello reads a hello body.
func DecodeHello(b []byte) (Hello, error) {
	r := encoding.NewReader(b)
	var h Hello
	h.Protocol = r.U16()
	r.Into(h.NodeID[:])
	h.Agent = string(r.VarBytes(maxString))
	bad := extras(r, func() {
		h.Release = string(r.VarBytes(MaxRelease))
		if r.Err() == nil && !ValidRelease(h.Release) {
			r.Fail(fmt.Errorf("release %q", h.Release))
		}
		h.Features = decodeFeatures(r)
		h.Ext = decodeExt(r, MaxExt*MaxExtValue)
	})
	if err := finishExtras(r, "hello", bad); err != nil {
		if oldHello(b) {
			return h, fmt.Errorf("%w: hello: %w", ErrMalformed, ErrOldHello)
		}
		return h, err
	}
	return h, nil
}

// ErrOldHello says a hello has the layout from before D186: no release,
// features or extensions. Such a build cannot talk to this one (D186
// changed the wire layout before any release); the error names it so
// its owner can be told to upgrade (RED-099).
var ErrOldHello = errors.New("the sender's build is from before D186 (its hello has no release, features or extensions); it must be upgraded to connect")

// oldHello reports whether b is a whole hello in the layout before D186:
// version, node id and agent, and nothing after.
func oldHello(b []byte) bool {
	r := encoding.NewReader(b)
	r.U16()
	var id hash.Hash
	r.Into(id[:])
	r.VarBytes(maxString)
	return r.Finish() == nil
}

// DecodeTx reads a pushed transaction body.
func DecodeTx(b []byte) (*tx.Tx, error) {
	t, err := tx.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return t, nil
}

func enc(f func(*encoding.Writer)) []byte { w := encoding.NewWriter(64); f(w); return w.Bytes() }

// EntryStat is what a sender says about one entry of its active history
// (D211): its stated entry weight (the weight of the layers it holds on
// the entry, plus the entry hash weight where the series counts it) and
// Total, how many layers it holds there. Like the stated weight of a
// history it costs nothing to make: a hint of where to ask, never counted.
type EntryStat struct {
	Weight weight.Weight `json:"weight"`
	Total  uint32        `json:"total"`
}

// EntryStatSize bounds the encoded size of one EntryStat.
const EntryStatSize = 4 + 64 + 4

func (s EntryStat) encode(w *encoding.Writer) { w.VarBytes(s.Weight.Bytes()).U32(s.Total) }

func decodeEntryStat(r *encoding.Reader) EntryStat {
	var s EntryStat
	b := r.VarBytes(64)
	s.Total = r.U32()
	if r.Err() == nil {
		w, err := weight.FromBytes(b)
		if err != nil {
			r.Fail(err)
		}
		s.Weight = w
	}
	return s
}

// DecodeEmpty checks that a reply that carries nothing has an empty body.
func DecodeEmpty(t Type, b []byte) error {
	if len(b) != 0 {
		return fmt.Errorf("%w: %s carries a body", ErrMalformed, t)
	}
	return nil
}
