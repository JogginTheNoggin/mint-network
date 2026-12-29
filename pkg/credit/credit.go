// Package credit implements credit entries (TE 2.6, 4.1, 4.4): each credit
// keeps one chain of entries, its credit chain, and a credit entry is a set
// of transactions of that one credit plus the hash of the credit entry
// before it.
//
//	CreditEntry {
//	    pool_id          : hash   // the pool the credit belongs to
//	    credit_serial_id : u64    // the credit, within the pool's range
//	    previous         : hash   // the credit's entry before, or its credit_root
//	    transactions     : [Tx]   // of this credit, in ascending tid order
//	    nonce            : u64    // varied until the hash is strong enough
//	}
//	credit_root       = H("PO-credit" ∥ pool_id ∥ credit_serial_id)
//	credit_entry_hash = H("PO-credit-entry" ∥ pool_id ∥ credit_serial_id ∥
//	                      previous ∥ count ∥ tids ∥ nonce)
//
// count is the number of transactions as a u32, the width of every other
// list count (D238, Black's G31.7). The hash covers the tids, never the
// witnesses, so which witnesses travel with a transaction never changes it.
//
// Steps 4 and 5 moved selection, state and building to credit and pool
// entries (D238); the pool-wide entries (pkg/entry) went with CO-12e
// (D625).
package credit

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Errors returned by Check and CheckForm. Any of them makes the whole
// credit entry invalid (TE 4.3), except ErrWaiting: the credit's batch does
// not exist here yet, and the entry waits for it (SB 8.2).
var (
	ErrWrongPool   = errors.New("credit: the pool_id is not the pool of this credit")
	ErrOtherCredit = errors.New("credit: a transaction names another credit")
	ErrOrder       = errors.New("credit: transactions are not in ascending tid order")
	ErrDependent   = errors.New("credit: a transaction spends a portion another transaction of the same entry creates")
	ErrConflict    = errors.New("credit: two transactions of the entry spend the same portion")
	ErrFirst       = errors.New("credit: the first entry of a credit must hold its claim and nothing else")
	ErrLateClaim   = errors.New("credit: a claim after the credit's first entry")
	ErrWeak        = errors.New("credit: the entry hash is below the series' minimum entry strength")
	ErrWaiting     = series.ErrWaiting
)

// Root returns the credit's credit_root, H("PO-credit" ∥ pool_id ∥
// credit_serial_id): the previous of its first entry, and its head while
// it has none. Every node works it out from the pool alone.
func Root(h hash.Func, pool hash.Hash, serial uint64) hash.Hash {
	return h(hash.TagCredit, pool[:], encoding.NewWriter(8).U64(serial).Bytes())
}

// Entry is a credit entry.
type Entry struct {
	Pool     hash.Hash `json:"pool_id"`
	Serial   uint64    `json:"credit_serial_id"`
	Previous hash.Hash `json:"previous"`
	Txs      []*tx.Tx  `json:"transactions"`
	Nonce    uint64    `json:"nonce"`
}

// TIDs returns the tids of e's transactions, in their order.
func (e *Entry) TIDs(h hash.Func) []hash.Hash {
	ts := make([]hash.Hash, len(e.Txs))
	for i, t := range e.Txs {
		ts[i] = t.TID(h)
	}
	return ts
}

// HashOf returns the credit entry hash of these fields.
func HashOf(h hash.Func, pool hash.Hash, serial uint64, previous hash.Hash, tids []hash.Hash, nonce uint64) hash.Hash {
	return h(hash.TagCreditEntry, prefix(pool, serial, previous, tids), encoding.NewWriter(8).U64(nonce).Bytes())
}

// prefix is what the hash covers before the nonce.
func prefix(pool hash.Hash, serial uint64, previous hash.Hash, tids []hash.Hash) []byte {
	w := encoding.NewWriter(hash.Size*(2+len(tids)) + 12)
	w.Raw(pool[:]).U64(serial).Raw(previous[:]).Count(len(tids))
	for _, t := range tids {
		w.Raw(t[:])
	}
	return w.Bytes()
}

// Hash returns e's credit entry hash under the series' hash.
func (e *Entry) Hash(s *series.Series) hash.Hash {
	return HashOf(s.Hash(), e.Pool, e.Serial, e.Previous, e.TIDs(s.Hash()), e.Nonce)
}

// EncodeTo writes pool_id ∥ credit_serial_id ∥ previous ∥ count ∥ txs ∥
// nonce, each transaction with its witnesses.
func (e *Entry) EncodeTo(w *encoding.Writer) {
	w.Raw(e.Pool[:]).U64(e.Serial).Raw(e.Previous[:]).Count(len(e.Txs))
	for _, t := range e.Txs {
		t.EncodeTo(w)
	}
	w.U64(e.Nonce)
}

// Encode returns e's byte form.
func (e *Entry) Encode() []byte {
	w := encoding.NewWriter(e.Size())
	e.EncodeTo(w)
	return w.Bytes()
}

// Size returns the length of Encode's result.
func (e *Entry) Size() int {
	n := 2*hash.Size + 8 + 4 + 8
	for _, t := range e.Txs {
		n += t.Size()
	}
	return n
}

// Decode reads a credit entry written by Encode.
func Decode(b []byte) (*Entry, error) {
	r := encoding.NewReader(b)
	e := DecodeFrom(r)
	if err := r.Finish(); err != nil {
		return nil, fmt.Errorf("credit: decode: %w", err)
	}
	return e, nil
}

// DecodeFrom reads one credit entry from r. Check r.Err afterwards. The
// transaction count is not capped (D117): Reader.Count refuses a count
// the bytes left could not hold.
func DecodeFrom(r *encoding.Reader) *Entry {
	e := &Entry{}
	r.Into(e.Pool[:])
	e.Serial = r.U64()
	r.Into(e.Previous[:])
	n := r.Count(0, 60)
	e.Txs = make([]*tx.Tx, 0, n)
	for i := 0; i < n && r.Err() == nil; i++ {
		e.Txs = append(e.Txs, tx.DecodeFrom(r))
	}
	e.Nonce = r.U64()
	return e
}

// Item pairs a transaction with its tid.
type Item struct {
	TID hash.Hash
	Tx  *tx.Tx
}

// CheckForm checks every rule of TE 4.1 that needs no state: the credit
// and its pool, each transaction's own form (tx.CheckForm), one credit,
// ascending tids, no dependence and no conflict inside, the claim's place,
// and the hash's strength. It returns the entry's hash and its items in
// order. A claim's witnesses are left to Check, as every signature is.
func CheckForm(s *series.Series, e *Entry) (hash.Hash, []Item, error) {
	return checkForm(s, e, nil, nil)
}

// checkForm is CheckForm. With tids given (e's tids, in order) it hashes
// no transaction, and with eh given it does not hash the entry again
// (ORANGE-063 P2).
func checkForm(s *series.Series, e *Entry, eh *hash.Hash, tids []hash.Hash) (hash.Hash, []Item, error) {
	h := s.Hash()
	m := s.Credit(e.Serial)
	if err := tx.CheckCredit(s, m); err != nil {
		return hash.Hash{}, nil, err
	}
	if s.PoolID(s.PoolOf(e.Serial)) != e.Pool {
		return hash.Hash{}, nil, ErrWrongPool
	}
	if tids != nil && len(tids) != len(e.Txs) {
		return hash.Hash{}, nil, errTIDs
	}
	items := make([]Item, len(e.Txs))
	for i, t := range e.Txs {
		if t.Credit != m {
			return hash.Hash{}, nil, ErrOtherCredit
		}
		if err := tx.CheckForm(s, t); err != nil {
			return hash.Hash{}, nil, err
		}
		if tids != nil {
			items[i] = Item{TID: tids[i], Tx: t}
		} else {
			items[i] = Item{TID: t.TID(h), Tx: t}
		}
		if i > 0 && items[i-1].TID.Compare(items[i].TID) >= 0 {
			return hash.Hash{}, nil, ErrOrder
		}
	}
	first := e.Previous == Root(h, e.Pool, e.Serial)
	if first && (len(items) != 1 || !items[0].Tx.IsClaim()) {
		return hash.Hash{}, nil, ErrFirst
	}
	in := make(map[hash.Hash]bool, len(items))
	for _, it := range items {
		in[it.TID] = true
	}
	spent := make(map[tx.Input]bool)
	for _, it := range items {
		if !first && it.Tx.IsClaim() {
			return hash.Hash{}, nil, ErrLateClaim
		}
		for _, inp := range it.Tx.Inputs {
			if in[inp.TID] {
				return hash.Hash{}, nil, ErrDependent
			}
			if spent[inp] {
				return hash.Hash{}, nil, ErrConflict
			}
			spent[inp] = true
		}
	}
	var sum hash.Hash
	if eh != nil {
		sum = *eh
	} else {
		sum = HashOf(h, e.Pool, e.Serial, e.Previous, tidsOf(items), e.Nonce)
	}
	if sum.Strength() < s.MinEntryStrength() {
		return hash.Hash{}, nil, ErrWeak
	}
	return sum, items, nil
}

// CheckFormHashed is CheckForm for a caller that has already worked out
// e's hash eh and its tids, as CheckHashed is. It needs no state, so a
// caller runs it before asking for e's previous entry: an entry that is
// weak or malformed is refused on its own, not fetched for (RED-162).
func CheckFormHashed(s *series.Series, e *Entry, eh hash.Hash, tids []hash.Hash) error {
	if eh.Strength() < s.MinEntryStrength() {
		return ErrWeak
	}
	_, _, err := checkForm(s, e, &eh, tids)
	return err
}

// errTIDs is CheckHashed given tids that are not one per transaction: a
// caller's mistake, never a property of the entry.
var errTIDs = errors.New("credit: CheckHashed given the wrong number of tids")

func tidsOf(items []Item) []hash.Hash {
	ts := make([]hash.Hash, len(items))
	for i, it := range items {
		ts[i] = it.TID
	}
	return ts
}

// Check checks e in full against v, the state of its credit after e's
// previous (TE 4.1): CheckForm, then each transaction against v with its
// witnesses (tx.Check). Transactions of one entry neither depend on nor
// conflict with each other, so each is checked against the same v.
func Check(s *series.Series, v tx.View, e *Entry) (hash.Hash, error) {
	eh, items, err := CheckForm(s, e)
	if err != nil {
		return hash.Hash{}, err
	}
	return eh, checkItems(s, v, items)
}

// CheckHashed is Check for a caller that has already worked out e's hash
// eh and its tids (e.TIDs, in order), so neither is hashed again
// (ORANGE-063 P2). Given anything else it may pass an entry Check
// refuses, so only a caller that worked them out from e itself uses it.
func CheckHashed(s *series.Series, v tx.View, e *Entry, eh hash.Hash, tids []hash.Hash) error {
	_, items, err := checkForm(s, e, &eh, tids)
	if err != nil {
		return err
	}
	return checkItems(s, v, items)
}

func checkItems(s *series.Series, v tx.View, items []Item) error {
	for _, it := range items {
		if err := tx.Check(s, v, it.Tx, it.TID); err != nil {
			return fmt.Errorf("transaction %s: %w", it.TID.Short(), err)
		}
	}
	return nil
}

// Choose picks, from pending transactions of one credit that are valid at
// its head, those one entry may hold (TE 4.4): where two conflict, the one
// listed first (seen first) stays; one that spends a portion another
// chosen transaction creates waits for the next entry. The result is in
// ascending tid order.
func Choose(h hash.Func, pending []*tx.Tx) []*tx.Tx {
	items := make([]Item, len(pending))
	tids := make(map[hash.Hash]bool, len(pending))
	for i, t := range pending {
		items[i] = Item{TID: t.TID(h), Tx: t}
		tids[items[i].TID] = true
	}
	spent := make(map[tx.Input]bool)
	claimed := false
	var out []Item
	for _, it := range items {
		ok := !(it.Tx.IsClaim() && claimed)
		for _, in := range it.Tx.Inputs {
			if spent[in] || tids[in.TID] {
				ok = false
			}
		}
		if !ok {
			continue
		}
		if it.Tx.IsClaim() {
			claimed = true
		}
		for _, in := range it.Tx.Inputs {
			spent[in] = true
		}
		out = append(out, it)
	}
	slices.SortFunc(out, func(a, b Item) int { return a.TID.Compare(b.TID) })
	txs := make([]*tx.Tx, len(out))
	for i, it := range out {
		txs[i] = it.Tx
	}
	return txs
}

// ErrNotFound: no nonce in the range tried gave a strong enough hash.
var ErrNotFound = errors.New("credit: no nonce found in the tries given")

// Build makes the credit entry of txs after previous, sorting them by tid,
// and varies the nonce from start until the hash meets the series'
// minimum entry strength, for up to maxTries nonces. It checks nothing
// else: Check does.
func Build(ctx context.Context, s *series.Series, serial uint64, previous hash.Hash, txs []*tx.Tx, start, maxTries uint64) (*Entry, hash.Hash, error) {
	h := s.Hash()
	items := make([]Item, len(txs))
	for i, t := range txs {
		items[i] = Item{TID: t.TID(h), Tx: t}
	}
	slices.SortFunc(items, func(a, b Item) int { return a.TID.Compare(b.TID) })
	e := &Entry{Pool: s.PoolID(s.PoolOf(serial)), Serial: serial, Previous: previous, Txs: make([]*tx.Tx, len(items))}
	for i, it := range items {
		e.Txs[i] = it.Tx
	}
	pre := prefix(e.Pool, serial, previous, tidsOf(items))
	min := s.MinEntryStrength()
	// The prefix is hashed once into a midstate, so a try hashes only the
	// block that holds the nonce (ORANGE-059).
	g, err := hash.GrinderFor(s.Params().HashID)(hash.TagCreditEntry, pre)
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
			e.Nonce = start + i
			return e, eh, nil
		}
	}
	return nil, hash.Hash{}, ErrNotFound
}
