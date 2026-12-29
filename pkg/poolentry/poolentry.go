// Package poolentry implements pool entries and the head root (TE 2.7,
// 4.2, 4.5; the head root addendum): each pool keeps one chain of pool
// entries, which orders its credits' entries and settles which spend came
// first.
//
//	PoolEntry {
//	    pool_id        : hash    // the pool
//	    previous       : hash    // the pool entry before, or the pool_root
//	    credit_entries : [hash]  // at most one per credit, ascending serial
//	    head_root      : hash    // the head tree's root after them
//	    nonce          : u64     // varied until the hash is strong enough
//	}
//	pool_root       = H("PO-pool-root" ∥ pool_id)
//	pool_entry_hash = H("PO-pool-entry" ∥ pool_id ∥ previous ∥ count ∥
//	                    credit_entry_hashes ∥ head_root ∥ nonce)
//
// count is a u32, as every list count (D238). The head tree has one leaf
// per credit, H("PO-head-leaf" ∥ pool_id ∥ credit_serial_id ∥ head),
// padding leaves H("PO-head-empty" ∥ pool_id) up to 2^d, and inner nodes
// H("PO-head-node" ∥ left ∥ right).
//
// Steps 4 and 5 moved selection, state and building here (D238). The
// pool-wide entries (pkg/entry) went with CO-12e (D625).
package poolentry

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Errors returned by Check. Any of them makes the pool entry invalid.
var (
	ErrWrongPool   = errors.New("poolentry: the pool entry is for another pool")
	ErrPrevious    = errors.New("poolentry: previous is not the pool entry this one extends")
	ErrMissing     = errors.New("poolentry: a credit entry it names is not given")
	ErrNotInPool   = errors.New("poolentry: a credit entry is of a credit of another pool")
	ErrOrder       = errors.New("poolentry: credit entries are not in ascending credit_serial_id order, one per credit")
	ErrNotHead     = errors.New("poolentry: a credit entry does not extend its credit's head")
	ErrHeadRoot    = errors.New("poolentry: head_root is not the head root after its credit entries")
	ErrWeak        = errors.New("poolentry: the entry hash is below the series' minimum entry strength")
	ErrNotFound    = errors.New("poolentry: no nonce found in the tries given")
	ErrCreditCount = errors.New("poolentry: more credit entries than the pool has credits")
)

// Root returns the pool's pool_root, H("PO-pool-root" ∥ pool_id): the
// previous of its first pool entry.
func Root(h hash.Func, pool hash.Hash) hash.Hash { return h(hash.TagPoolRoot, pool[:]) }

// Entry is a pool entry.
type Entry struct {
	Pool     hash.Hash   `json:"pool_id"`
	Previous hash.Hash   `json:"previous"`
	Credits  []hash.Hash `json:"credit_entries"`
	HeadRoot hash.Hash   `json:"head_root"`
	Nonce    uint64      `json:"nonce"`
}

// prefix is what the hash covers before the nonce.
func (e *Entry) prefix() []byte {
	w := encoding.NewWriter(hash.Size*(3+len(e.Credits)) + 4)
	w.Raw(e.Pool[:]).Raw(e.Previous[:]).Count(len(e.Credits))
	for _, c := range e.Credits {
		w.Raw(c[:])
	}
	return w.Raw(e.HeadRoot[:]).Bytes()
}

// Hash returns e's pool entry hash under h.
func (e *Entry) Hash(h hash.Func) hash.Hash {
	return h(hash.TagPoolEntry, e.prefix(), encoding.NewWriter(8).U64(e.Nonce).Bytes())
}

// EncodeTo writes pool_id ∥ previous ∥ count ∥ credit_entry_hashes ∥
// head_root ∥ nonce: the fields in the order the hash covers them.
func (e *Entry) EncodeTo(w *encoding.Writer) { w.Raw(e.prefix()).U64(e.Nonce) }

// Encode returns e's byte form.
func (e *Entry) Encode() []byte {
	w := encoding.NewWriter(e.Size())
	e.EncodeTo(w)
	return w.Bytes()
}

// Size returns the length of Encode's result.
func (e *Entry) Size() int { return hash.Size*(3+len(e.Credits)) + 4 + 8 }

// Decode reads a pool entry written by Encode.
func Decode(b []byte) (*Entry, error) {
	r := encoding.NewReader(b)
	e := DecodeFrom(r)
	if err := r.Finish(); err != nil {
		return nil, fmt.Errorf("poolentry: decode: %w", err)
	}
	return e, nil
}

// DecodeFrom reads one pool entry from r. Check r.Err afterwards.
func DecodeFrom(r *encoding.Reader) *Entry {
	e := &Entry{}
	r.Into(e.Pool[:])
	r.Into(e.Previous[:])
	n := r.Count(0, hash.Size)
	e.Credits = make([]hash.Hash, n)
	for i := range e.Credits {
		r.Into(e.Credits[i][:])
	}
	r.Into(e.HeadRoot[:])
	e.Nonce = r.U64()
	return e
}

// Undo is what applying a pool entry changed in a head table: each changed
// credit's head before, so a switch can set the table back (G8.4).
type Undo struct {
	Serials []uint64
	Before  []hash.Hash
}

// Revert sets heads back to before u was applied.
func (heads *Heads) Revert(u Undo) {
	for i := len(u.Serials) - 1; i >= 0; i-- {
		heads.Set(u.Serials[i], u.Before[i])
	}
}

// Check checks e against the pool's head table after previous, the pool
// entry e must extend (or the pool_root), and applies it there (TE 4.2,
// the head root addendum). entries holds the credit entries e names, in
// its order. It checks that each is of a credit of this pool, in ascending
// credit_serial_id order with at most one per credit, that each extends
// its credit's head, that head_root is the root after them, and that e's
// hash is strong enough. Each credit entry's own validity, transactions
// and witnesses included, is credit.Check's, against its credit's state:
// an invalid one makes e invalid (TE 4.3). On success heads is the table
// after e and the result undoes it; on any error heads is unchanged.
func Check(s *series.Series, heads *Heads, previous hash.Hash, e *Entry, entries []*credit.Entry) (hash.Hash, Undo, error) {
	h := s.Hash()
	switch {
	case e.Pool != heads.Pool():
		return hash.Hash{}, Undo{}, ErrWrongPool
	case e.Previous != previous:
		return hash.Hash{}, Undo{}, ErrPrevious
	case uint64(len(e.Credits)) > heads.size:
		return hash.Hash{}, Undo{}, ErrCreditCount
	case len(entries) != len(e.Credits):
		return hash.Hash{}, Undo{}, ErrMissing
	}
	eh := e.Hash(h)
	if eh.Strength() < s.MinEntryStrength() {
		return hash.Hash{}, Undo{}, ErrWeak
	}
	u := Undo{Serials: make([]uint64, 0, len(entries)), Before: make([]hash.Hash, 0, len(entries))}
	fail := func(err error) (hash.Hash, Undo, error) {
		heads.Revert(u)
		return hash.Hash{}, Undo{}, err
	}
	for i, ce := range entries {
		switch {
		case ce == nil || ce.Hash(s) != e.Credits[i]:
			return fail(ErrMissing)
		case ce.Pool != e.Pool || !heads.Has(ce.Serial):
			return fail(ErrNotInPool)
		case i > 0 && ce.Serial <= entries[i-1].Serial:
			return fail(ErrOrder)
		}
		if head, _ := heads.Head(ce.Serial); ce.Previous != head {
			return fail(ErrNotHead)
		}
		u.Serials = append(u.Serials, ce.Serial)
		u.Before = append(u.Before, heads.Set(ce.Serial, e.Credits[i]))
	}
	if heads.Root() != e.HeadRoot {
		return fail(ErrHeadRoot)
	}
	return eh, u, nil
}

// CheckForm checks what of TE 4.2 needs neither the previous pool entry
// nor the credit entries: e names pool, names at most size credit entries
// and none twice, and its hash is at least the series' minimum entry
// strength. It returns e's hash. A caller runs it before asking for what
// e names, so a weak or malformed pool entry is refused on its own, not
// fetched for (RED-162). Check refuses everything it refuses.
func CheckForm(s *series.Series, pool hash.Hash, size uint64, e *Entry) (hash.Hash, error) {
	switch {
	case e.Pool != pool:
		return hash.Hash{}, ErrWrongPool
	case uint64(len(e.Credits)) > size:
		return hash.Hash{}, ErrCreditCount
	}
	eh := e.Hash(s.Hash())
	if eh.Strength() < s.MinEntryStrength() {
		return hash.Hash{}, ErrWeak
	}
	seen := make(map[hash.Hash]struct{}, len(e.Credits))
	for _, m := range e.Credits {
		if _, dup := seen[m]; dup {
			return hash.Hash{}, ErrOrder // one per credit: no entry twice
		}
		seen[m] = struct{}{}
	}
	return eh, nil
}

// Build makes the pool entry after previous that includes entries, which
// must extend the heads in heads and be one per credit (TE 4.5): it sorts
// them by credit_serial_id, works out the head root and varies the nonce
// from start for up to maxTries nonces. heads is left unchanged.
func Build(ctx context.Context, s *series.Series, heads *Heads, previous hash.Hash, entries []*credit.Entry, start, maxTries uint64) (*Entry, hash.Hash, error) {
	return Grind(ctx, s, Plan(s, heads, previous, entries), start, maxTries)
}

// Plan is Build's first half: the pool entry after previous that includes
// entries, sorted by credit_serial_id with its head root worked out from
// heads, and no nonce yet. heads is left unchanged, so a caller holding a
// pool's lock plans there and grinds (Grind) after letting it go (S8-02).
func Plan(s *series.Series, heads *Heads, previous hash.Hash, entries []*credit.Entry) *Entry {
	sorted := append([]*credit.Entry(nil), entries...)
	for i := 1; i < len(sorted); i++ { // few entries: insertion sort keeps it stable
		for j := i; j > 0 && sorted[j].Serial < sorted[j-1].Serial; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	e := &Entry{Pool: heads.Pool(), Previous: previous, Credits: make([]hash.Hash, len(sorted))}
	var u Undo
	for i, ce := range sorted {
		e.Credits[i] = ce.Hash(s)
		u.Serials = append(u.Serials, ce.Serial)
		u.Before = append(u.Before, heads.Set(ce.Serial, e.Credits[i]))
	}
	e.HeadRoot = heads.Root()
	heads.Revert(u)
	return e
}

// Grind varies planned entry e's nonce from start until its hash meets the
// series' minimum entry strength, for up to maxTries nonces, and returns
// e with that nonce. e itself is not changed.
func Grind(ctx context.Context, s *series.Series, e *Entry, start, maxTries uint64) (*Entry, hash.Hash, error) {
	pre := e.prefix()
	min := s.MinEntryStrength()
	// The prefix is hashed once into a midstate, so a try hashes only the
	// block that holds the nonce (ORANGE-059), as entry.BuildWith does.
	g, err := hash.GrinderFor(s.Params().HashID)(hash.TagPoolEntry, pre)
	if err != nil {
		return nil, hash.Hash{}, err
	}
	var nonce [8]byte
	for i := uint64(0); i < maxTries; i++ {
		if i%(1<<12) == 0 && ctx.Err() != nil {
			return nil, hash.Hash{}, ctx.Err()
		}
		binary.BigEndian.PutUint64(nonce[:], start+i)
		eh := g.Hash(nonce[:])
		if eh.Strength() >= min {
			out := *e
			out.Credits = append([]hash.Hash(nil), e.Credits...)
			out.Nonce = start + i
			return &out, eh, nil
		}
	}
	return nil, hash.Hash{}, ErrNotFound
}

// HeadsOf returns pool k's initial head table in series s, or
// ErrTooLarge for a pool too large to hold one (RED-156).
func HeadsOf(s *series.Series, k uint64) (*Heads, error) {
	first, _ := s.PoolRange(k)
	return NewHeads(s.Hash(), s.PoolID(k), first, s.PoolSize())
}
