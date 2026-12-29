package rpc

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Head proofs (S8-17, G22.7, D375): as of one pool entry, credit serial's
// head was a given credit entry (or its credit_root). The proof carries
// the pool entry's byte form, so it checks offline against the series
// alone: the pool entry's hash and pool, then the siblings up to its
// head_root (poolentry.CheckProof).

func (h *Handler) proofRoutes() {
	h.handle("GET /v1/proof/head", h.headProof)
	h.handle("GET /v1/proof/credit", h.creditProof)
	h.handle("GET /v1/credit/chain", h.creditChain)
}

// HeadProof is a head proof as poon proof head writes it and poon proof
// check reads it.
type HeadProof struct {
	// Format numbers the file (W-67, D377): HeadProofFormat. A reader
	// refuses a missing or other format with a clear message before its
	// strict decode, so a later field never fails as a bare unknown field.
	Format int             `json:"format"`
	Series hash.Hash       `json:"series"`
	Proof  poolentry.Proof `json:"proof"`
	// PoolEntry is the pool entry's byte form in hex: its head_root is
	// what the proof leads to.
	PoolEntry string `json:"pool_entry_bytes"`
}

func (h *Handler) headProof(w http.ResponseWriter, r *http.Request) {
	s, m, e := h.selectedCredit(r)
	if e != nil {
		writeError(w, e)
		return
	}
	var at hash.Hash
	if r.URL.Query().Has("at") {
		if at, e = queryHash(r, "at"); e != nil {
			writeError(w, e)
			return
		}
	}
	// The view token is served as of the recent pool entries of the
	// selected history only (credit.proof_window), so a read moves the head
	// table by a bounded distance under the pools' lock; the full token
	// as of any held pool entry (RED-214, C41.2, BLUE-097).
	p, pe, _, err := h.n.Engine().HeadProof(s.ID(), m, at, fullToken(r))
	if errors.Is(err, creditpool.ErrNoProof) {
		writeError(w, &Error{Message: err.Error(), Code: CodeNotFound, Status: http.StatusNotFound})
		return
	}
	if errors.Is(err, creditpool.ErrProofTooOld) {
		writeError(w, &Error{Message: err.Error() + "; the view token is served as of the last credit.proof_window pool entries, " + TokenFile + " as of any held one", Code: CodeForbidden, Status: http.StatusForbidden})
		return
	}
	if err != nil {
		writeError(w, classify(err))
		return
	}
	writeJSON(w, HeadProof{Format: HeadProofFormat, Series: s.ID(), Proof: p, PoolEntry: hex.EncodeToString(pe.Encode())})
}

// Errors of CheckHeadProof.
var (
	ErrProofSeries    = errors.New("rpc: the head proof is of another series")
	ErrProofPoolEntry = errors.New("rpc: the head proof's pool entry is not the one it names")
)

// CheckHeadProof checks hp against series s with nothing else: the pool
// entry decodes, is the one the proof names and is of the credit's pool,
// passes the checks a peer's pool entry gets on its own
// (poolentry.CheckForm: its strength reaches the series' minimum entry
// strength, RED-213, C41.1), and the siblings lead from the credit's leaf
// to its head_root (RK6.6, RK13.4). It returns the pool entry.
//
// It binds the head to that pool entry only. The pool entry's place in a
// history, its weight and whether it is selected are not checked: a
// verifier learns those separately, from a node it trusts or from the
// pool entries and weight above it. CheckHeadProof alone is never proof
// of ownership.
func CheckHeadProof(s *series.Series, hp HeadProof) (*poolentry.Entry, error) {
	if hp.Series != s.ID() {
		return nil, ErrProofSeries
	}
	p := hp.Proof
	if p.Serial >= s.Credits() {
		return nil, poolentry.ErrOutside
	}
	k := s.PoolOf(p.Serial)
	if k >= s.PoolCount() || s.PoolID(k) != p.Pool {
		return nil, fmt.Errorf("%w: credit %d is not of pool %s", poolentry.ErrOutside, p.Serial, p.Pool.Short())
	}
	b, err := hex.DecodeString(hp.PoolEntry)
	if err != nil {
		return nil, fmt.Errorf("rpc: pool_entry_bytes: %w", err)
	}
	e, err := poolentry.Decode(b)
	if err != nil {
		return nil, err
	}
	if e.Hash(s.Hash()) != p.PoolEntry || e.Pool != p.Pool {
		return nil, ErrProofPoolEntry
	}
	if _, err := poolentry.CheckForm(s, p.Pool, s.PoolSize(), e); err != nil {
		return nil, err
	}
	first, _ := s.PoolRange(k)
	if err := poolentry.CheckProof(s.Hash(), first, s.PoolSize(), p, e.HeadRoot); err != nil {
		return nil, err
	}
	return e, nil
}

// HeadProof asks the node for credit serial's head proof as of pool entry
// at (the selected tip when zero).
func (c *Client) HeadProof(id hash.Hash, serial uint64, at hash.Hash) (HeadProof, error) {
	q := creditQuery(id, serial)
	if !at.IsZero() {
		q.Set("at", at.String())
	}
	var r HeadProof
	return r, c.do("GET", "/v1/proof/head?"+q.Encode(), nil, &r)
}
