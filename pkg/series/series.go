// Package series implements the published set of rules a group of credits
// follows (Credit-series: Series and Batches, SB 2), and the batch chain
// every series is made of (batch.go).
//
// A series definition has 18 fields, always all written, in a fixed
// order: format_version (3 for every series), alias, hash,
// supply_per_credit, pool_size, the two strength minimums, the allowed
// policy types and key algorithms, max_witness_size, the least and most
// pools a batch may hold, max_batches, allow_open, allow_closed,
// allow_issuer, allow_rotation and the issuer. Limits are unsigned, and
// 2^64 − 1 means no limit. It is identified by
//
//	series_id = H("PO-series" ∥ definition)
//
// A test series has the same definition and is marked outside it (Q9 of
// docs/proposals/credit-series/grey-to-change.md): its id is
// H(series_id ∥ "test"), so nothing done on it counts on the real one.
//
// Every series divides as series → batches → pools → credits, each with a
// serial id counted from 0 across the whole series. The pool of credit s
// is s / pool_size, and every pool is full.
package series

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"sort"
	"unicode/utf8"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// FormatVersion is the byte-form version of every series (SB 2). A series
// with any other version is unreadable at this node, never invalid (B1.8).
const FormatVersion = 3

// NoLimit is the value that means no limit for max_witness_size,
// max_pools_per_batch and max_batches: the largest u64.
const NoLimit = math.MaxUint64

// AliasSize is the size of the alias field: UTF-8 text, zero-padded.
const AliasSize = 32

// MaxStrength is the largest strength a 32-byte hash can have.
const MaxStrength = hash.Size * 8

var (
	// ErrInvalid marks a series whose settings break the rules every series
	// must obey, such as a pool size of 0.
	ErrInvalid = errors.New("series: invalid")
	// ErrUnreadable marks a valid series that names a number this node does
	// not implement. The node cannot verify its transactions, so it does not
	// select its entries or count its layers.
	ErrUnreadable = errors.New("series: unreadable at this node")
)

// Params are the settings a series fixes: the 18 fields of SB 2, less the
// format version, which is always 3, plus the test marker, which sits
// outside the definition. They are plain data so they can be published as
// JSON and read by people; the id is computed from their byte form.
type Params struct {
	// Alias is a label of at most 32 bytes of UTF-8 that gives otherwise
	// identical rules a different id. Empty: no alias. It is never proof
	// of who published a series; show it beside the issuer and id.
	Alias string `json:"alias,omitempty"`
	// HashID names the hash used for everything in the series.
	HashID hash.ID `json:"hash"`
	// Supply is supply_per_credit, the units in every credit.
	Supply uint64 `json:"supply_per_credit"`
	// PoolSize is the number of consecutive credits in every pool.
	PoolSize uint64 `json:"pool_size"`
	// MinLayerStrength: layers below it are ignored.
	MinLayerStrength uint16 `json:"min_layer_strength"`
	// MinEntryStrength: entries whose hash is below it are invalid. Zero
	// means none, and then entries carry no nonce.
	MinEntryStrength uint16 `json:"min_entry_strength"`
	// PolicyTypes are the allowed address policy types, sorted, no repeats.
	PolicyTypes []policy.TypeID `json:"policy_types"`
	// KeyAlgs are the allowed key algorithms, sorted, no repeats.
	KeyAlgs []policy.AlgID `json:"key_algorithms"`
	// MaxWitness is max_witness_size, the largest witness in bytes, or
	// NoLimit.
	MaxWitness uint64 `json:"max_witness_size"`
	// MinPools and MaxPools are the least and most pools a batch may hold.
	// MaxPools may be NoLimit.
	MinPools uint64 `json:"min_pools_per_batch"`
	MaxPools uint64 `json:"max_pools_per_batch"`
	// MaxBatches is how many batches can ever exist, or NoLimit.
	MaxBatches uint64 `json:"max_batches"`
	// AllowOpen: a batch with claim address 0 is valid. AllowClosed: a
	// batch with a claim address is valid.
	AllowOpen   bool `json:"allow_open"`
	AllowClosed bool `json:"allow_closed"`
	// AllowIssuer: the series has an issuer. AllowRotation: a batch may
	// name a different issuer.
	AllowIssuer   bool `json:"allow_issuer"`
	AllowRotation bool `json:"allow_rotation"`
	// Issuer signs batch 0. Always 32 bytes in the byte form; read only
	// when AllowIssuer is true. Zero is left out of the JSON.
	Issuer hash.Hash `json:"issuer,omitzero"`
	// Test marks a test series. It is not part of the definition: the id
	// of a test series is H(series_id ∥ "test"), where series_id is the
	// id of the same definition (SB 2).
	Test bool `json:"test,omitempty"`
}

// Encode returns the series definition's byte form, the bytes series_id
// hashes. The test marker is not part of it.
func (p Params) Encode() []byte {
	w := encoding.NewWriter(192)
	var alias [AliasSize]byte
	copy(alias[:], p.Alias)
	w.U8(FormatVersion).Raw(alias[:]).U32(uint32(p.HashID))
	w.U64(p.Supply).U64(p.PoolSize)
	w.U16(p.MinLayerStrength).U16(p.MinEntryStrength)
	w.Count(len(p.PolicyTypes))
	for _, t := range p.PolicyTypes {
		w.U32(uint32(t))
	}
	w.Count(len(p.KeyAlgs))
	for _, a := range p.KeyAlgs {
		w.U32(uint32(a))
	}
	w.U64(p.MaxWitness).U64(p.MinPools).U64(p.MaxPools).U64(p.MaxBatches)
	w.Bool(p.AllowOpen).Bool(p.AllowClosed).Bool(p.AllowIssuer).Bool(p.AllowRotation)
	w.Raw(p.Issuer[:])
	return w.Bytes()
}

// DecodeParams reads the definition's byte form. A format version other
// than 3 is unreadable (B1.8). The result is not a test series.
func DecodeParams(b []byte) (Params, error) {
	var p Params
	r := encoding.NewReader(b)
	v := r.U8()
	if r.Err() == nil && v != FormatVersion {
		return p, fmt.Errorf("%w: format version %d", ErrUnreadable, v)
	}
	alias := r.Raw(AliasSize)
	p.HashID = hash.ID(r.U32())
	p.Supply, p.PoolSize = r.U64(), r.U64()
	p.MinLayerStrength, p.MinEntryStrength = r.U16(), r.U16()
	n := r.Count(1024, 4)
	for i := 0; i < n; i++ {
		p.PolicyTypes = append(p.PolicyTypes, policy.TypeID(r.U32()))
	}
	n = r.Count(1024, 4)
	for i := 0; i < n; i++ {
		p.KeyAlgs = append(p.KeyAlgs, policy.AlgID(r.U32()))
	}
	p.MaxWitness, p.MinPools, p.MaxPools, p.MaxBatches = r.U64(), r.U64(), r.U64(), r.U64()
	p.AllowOpen, p.AllowClosed, p.AllowIssuer, p.AllowRotation = r.Bool(), r.Bool(), r.Bool(), r.Bool()
	r.Into(p.Issuer[:])
	if err := r.Finish(); err != nil {
		return p, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	a, err := decodeAlias(alias)
	if err != nil {
		return p, err
	}
	p.Alias = a
	return p, nil
}

// decodeAlias reads the 32 alias bytes: UTF-8 text, then zero bytes only.
func decodeAlias(b []byte) (string, error) {
	end := len(b)
	for i, c := range b {
		if c == 0 {
			end = i
			break
		}
	}
	for _, c := range b[end:] {
		if c != 0 {
			return "", fmt.Errorf("%w: alias has text after its first zero byte", ErrInvalid)
		}
	}
	if !utf8.Valid(b[:end]) {
		return "", fmt.Errorf("%w: alias is not valid UTF-8", ErrInvalid)
	}
	return string(b[:end]), nil
}

// FieldsFollow reports whether every batch's fields follow from the series
// and the batch before it (SB 4.2): min_pools_per_batch equals
// max_pools_per_batch, allow_open is true and allow_closed false, and
// allow_rotation is false.
func (p Params) FieldsFollow() bool {
	return p.MinPools == p.MaxPools && p.AllowOpen && !p.AllowClosed && !p.AllowRotation
}

// AllImplied reports whether every batch is implied (SB 4.2): the fields
// follow, the series has no issuer, and max_batches is a number below
// 2^64 − 1. The batches then exist as soon as the series does.
func (p Params) AllImplied() bool {
	return p.FieldsFollow() && !p.AllowIssuer && p.MaxBatches != NoLimit
}

// Ceiling returns the most credits the series can ever hold,
// max_batches × max_pools_per_batch × pool_size, and false when that is
// unbounded: a limit is 2^64 − 1, or the product passes what 64 bits hold
// (no serial id may pass 2^64 − 1, so the series then holds at most 2^64
// credits).
func (p Params) Ceiling() (uint64, bool) {
	if p.MaxBatches == NoLimit || p.MaxPools == NoLimit {
		return 0, false
	}
	hi, n := bits.Mul64(p.MaxBatches, p.MaxPools)
	if hi != 0 {
		return 0, false
	}
	hi, n = bits.Mul64(n, p.PoolSize)
	if hi != 0 {
		return 0, false
	}
	return n, true
}

// Series is a validated, readable series with its id and hash function.
type Series struct {
	params Params
	id     hash.Hash
	h      hash.Func
	types  map[policy.TypeID]bool
	algs   map[policy.AlgID]bool
	reg    *policy.Registry
	// verified remembers witnesses already satisfied, a local cache that
	// never changes a result (see policy.Verified).
	verified *policy.Verified
	// batches is what this node knows of the batch chain (batch.go).
	batches *batchState
}

// New validates params against the default policy registry and returns the
// series. It returns an error wrapping ErrInvalid or ErrUnreadable.
func New(p Params) (*Series, error) {
	return NewWithRegistry(p, policy.Default())
}

// NewWithRegistry is New with a chosen policy registry.
func NewWithRegistry(p Params, reg *policy.Registry) (*Series, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	h, err := hash.Lookup(p.HashID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreadable, err)
	}
	s := &Series{params: p, h: h, reg: reg, verified: policy.NewVerified(0), types: map[policy.TypeID]bool{}, algs: map[policy.AlgID]bool{}}
	for _, t := range p.PolicyTypes {
		if !reg.HasType(t) {
			return nil, fmt.Errorf("%w: policy type %d", ErrUnreadable, t)
		}
		s.types[t] = true
	}
	for _, a := range p.KeyAlgs {
		if !reg.HasAlg(a) {
			return nil, fmt.Errorf("%w: key algorithm %d", ErrUnreadable, a)
		}
		s.algs[a] = true
	}
	s.id = h(hash.TagSeries, p.Encode())
	if p.Test {
		s.id = h(s.id[:], []byte(TestSuffix))
	}
	s.batches = newBatchState(s)
	return s, nil
}

// TestSuffix is what a test series' id appends to the series_id before
// hashing: test_series_id = H(series_id ∥ "test") (SB 2).
const TestSuffix = "test"

func (p Params) validate() error {
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, a...))
	}
	switch {
	case len(p.Alias) > AliasSize:
		return bad("alias is %d bytes; at most %d", len(p.Alias), AliasSize)
	case !utf8.ValidString(p.Alias):
		return bad("alias is not valid UTF-8")
	case containsZero(p.Alias):
		return bad("alias holds a zero byte")
	case p.Supply == 0:
		return bad("supply_per_credit must be at least 1")
	case p.PoolSize == 0:
		return bad("pool_size must be at least 1")
	case p.MinPools == 0:
		return bad("min_pools_per_batch must be at least 1")
	case p.MaxBatches == 0:
		return bad("max_batches must be at least 1")
	case p.MaxPools < p.MinPools:
		return bad("max_pools_per_batch must be at least min_pools_per_batch")
	case !p.AllowOpen && !p.AllowClosed:
		return bad("at least one of allow_open and allow_closed must be set")
	case p.AllowRotation && !p.AllowIssuer:
		return bad("allow_rotation needs allow_issuer")
	case !p.AllowIssuer && !p.AllImplied():
		// B1.4: with no issuer, the fields must all follow and max_batches
		// must be a number, or nothing could ever release a batch.
		return bad("a series with no issuer must have every batch implied: min and max pools per batch equal, open claims only, no rotation, and max_batches below 2^64 − 1")
	case p.MinLayerStrength > MaxStrength || p.MinEntryStrength > MaxStrength:
		return bad("strength minimums cannot exceed %d", MaxStrength)
	case len(p.PolicyTypes) == 0:
		return bad("at least one policy type must be allowed")
	case len(p.KeyAlgs) == 0:
		return bad("at least one key algorithm must be allowed")
	}
	if !sort.SliceIsSorted(p.PolicyTypes, func(i, j int) bool { return p.PolicyTypes[i] < p.PolicyTypes[j] }) || hasRepeat(p.PolicyTypes) {
		return bad("policy types must be sorted with no repeats")
	}
	if !sort.SliceIsSorted(p.KeyAlgs, func(i, j int) bool { return p.KeyAlgs[i] < p.KeyAlgs[j] }) || hasRepeat(p.KeyAlgs) {
		return bad("key algorithms must be sorted with no repeats")
	}
	return nil
}

func containsZero(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == 0 {
			return true
		}
	}
	return false
}

func hasRepeat[T comparable](xs []T) bool {
	for i := 1; i < len(xs); i++ {
		if xs[i] == xs[i-1] {
			return true
		}
	}
	return false
}

// ID returns the series_id (for a test series, the test series id).
func (s *Series) ID() hash.Hash { return s.id }

// Params returns a copy of the settings.
func (s *Series) Params() Params { return s.params }

// Hash returns the series' hash function.
func (s *Series) Hash() hash.Func { return s.h }

// Registry returns the policy registry the series was checked against.
func (s *Series) Registry() *policy.Registry { return s.reg }

// Supply returns supply_per_credit.
func (s *Series) Supply() uint64 { return s.params.Supply }

// PoolSize returns pool_size.
func (s *Series) PoolSize() uint64 { return s.params.PoolSize }

// MinLayerStrength returns the minimum layer strength.
func (s *Series) MinLayerStrength() int { return int(s.params.MinLayerStrength) }

// MinEntryStrength returns the minimum entry strength, 0 for none.
func (s *Series) MinEntryStrength() int { return int(s.params.MinEntryStrength) }

// EntriesHaveNonce reports whether entries carry a nonce, which they do
// exactly when the series sets a minimum entry strength.
func (s *Series) EntriesHaveNonce() bool { return s.params.MinEntryStrength > 0 }

// AllowsPolicyType implements policy.Rules.
func (s *Series) AllowsPolicyType(t policy.TypeID) bool { return s.types[t] }

// AllowsKeyAlg implements policy.Rules.
func (s *Series) AllowsKeyAlg(a policy.AlgID) bool { return s.algs[a] }

// MaxWitnessSize implements policy.Rules, where 0 means no limit: 0 for
// max_witness_size 2^64 − 1, or a limit past math.MaxInt that no witness
// can reach (a witness's size is an int), and 1 for max_witness_size 0,
// which every witness is over (a witness is never under 16 bytes). Every
// other limit is kept exactly: before RED-155 any limit past 2^31 − 1 was
// read as none.
func (s *Series) MaxWitnessSize() int {
	switch m := s.params.MaxWitness; {
	case m == NoLimit || m > math.MaxInt:
		return 0
	case m == 0:
		return 1
	default:
		return int(m)
	}
}

// CheckWitness checks a witness against an address for a tid under this
// series' hash and rules.
func (s *Series) CheckWitness(w policy.Witness, addr, tid hash.Hash) error {
	return s.reg.CheckCached(s.h, s, w, addr, tid, s.verified)
}

// CheckWitnesses checks ws[i] against addrs[i] for a tid, in order, and
// returns the index and error of the first that fails (-1 and nil when
// all pass): CheckWitness on each, faster for many (ORANGE-014).
func (s *Series) CheckWitnesses(ws []policy.Witness, addrs []hash.Hash, tid hash.Hash) (int, error) {
	return s.reg.CheckAll(s.h, s, ws, addrs, tid, s.verified)
}

// WarmWitness checks w for tid and remembers a pass, without the address
// it must satisfy, which CheckWitness checks later (ORANGE-021).
func (s *Series) WarmWitness(w policy.Witness, tid hash.Hash) bool {
	return s.reg.Warm(s, w, tid, s.verified)
}

// Remembered returns how many satisfied witnesses the series remembers
// (ORANGE-002), for tests and metrics.
func (s *Series) Remembered() int { return s.verified.Len() }

// Address returns the address of a policy under this series' hash.
func (s *Series) Address(p policy.Policy) hash.Hash { return policy.Address(s.h, p) }

// PoolCount returns the number of pools that exist at this node: the pools
// of every batch it knows to exist.
func (s *Series) PoolCount() uint64 { return s.Credits() / s.params.PoolSize }

// PoolOf returns the pool serial id of a credit serial id.
func (s *Series) PoolOf(serial uint64) uint64 { return serial / s.params.PoolSize }

// PoolRange returns the first and last credit serial id of pool k. Every
// pool is full (SB 3.2).
func (s *Series) PoolRange(k uint64) (first, last uint64) {
	first = k * s.params.PoolSize
	return first, first + s.params.PoolSize - 1
}

// Credit returns the id of the credit with the given serial: its pool's
// id and the serial. The pool is hash.Zero while the batch that holds it
// does not exist at this node.
func (s *Series) Credit(serial uint64) CreditID {
	return CreditID{Pool: s.PoolID(s.PoolOf(serial)), Serial: serial}
}

// CreditID is the design's credit_id = pool_id ∥ credit_serial_id (SB
// 3.4, TE 2.1): the two fields joined, not a hash, so a transaction is
// locked to one pool and so to one version of its batch (step 4a, D241).
type CreditID struct {
	Pool   hash.Hash `json:"pool_id"`
	Serial uint64    `json:"serial"`
}

// String returns "<pool short>/<serial>".
func (m CreditID) String() string {
	return fmt.Sprintf("%s/%d", m.Pool.Short(), m.Serial)
}

// IssuerMessageTID returns H("PoON-issuer-v1" ∥ series_id), the value an
// issuer witness on the series signs in place of a tid. It proves who
// published the series, which a node may use when deciding whom to
// follow; no rule reads it.
func (s *Series) IssuerMessageTID() hash.Hash {
	return s.h(hash.TagIssuer, s.id[:])
}

// CheckIssuer verifies an issuer witness on the series: a witness by the
// series issuer over IssuerMessageTID.
func (s *Series) CheckIssuer(w policy.Witness) error {
	if !s.params.AllowIssuer {
		return fmt.Errorf("%w: series has no issuer", ErrInvalid)
	}
	return s.reg.Check(s.h, s, w, s.params.Issuer, s.IssuerMessageTID())
}
