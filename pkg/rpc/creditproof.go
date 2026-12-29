package rpc

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/brand"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/state"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// Credit proofs (S8-07, G19.5, PoO 17.6, D377): what a wallet keeps and
// hands on to show a credit's state to someone with no node of their own.
// A head proof alone binds a head to one pool entry and says nothing of
// where that pool entry stands (RED-213, C41.1). A credit proof adds what
// places it (Black's R69 D note): the pool entries of the selected history
// below it, back to an anchor, each with its own work, and the credit
// chain from the credit root to the head, which the verifier replays in
// full to learn the credit's portions there.

// Proof file numbers (W-67, D377).
const (
	// HeadProofFormat is the format of a head proof file.
	HeadProofFormat = 1
	// CreditProofKind and CreditProofFormat name a credit proof file.
	CreditProofKind   = brand.KindPrefix + "credit-proof"
	CreditProofFormat = 1
)

// CreditProof is a credit proof as GET /v1/proof/credit serves it and poon
// proof credit writes it.
type CreditProof struct {
	Kind   string    `json:"kind"`
	Format int       `json:"format"`
	Series hash.Hash `json:"series"`
	// Head is the head proof as of the pool's selected tip when served.
	Head HeadProof `json:"head_proof"`
	// Below is the byte form, in hex, of each pool entry of the selected
	// history below Head's pool entry, oldest first; Anchor is the hash
	// the oldest names as previous (the pool root when they reach it, and
	// Head's pool entry's previous when there are none).
	Below  []string  `json:"pool_entries_below"`
	Anchor hash.Hash `json:"anchor"`
	// Chain is the byte form, in hex, of each credit entry from the
	// credit root to the head, oldest first; with Since, of each one after
	// Since (RED-215, D391).
	Chain []string `json:"credit_chain"`
	// Since, when set, is a credit entry the receiver already trusts: the
	// head of, or an entry on, a proof it kept. The chain starts after it,
	// and the proof checks only against that kept proof
	// (CheckCreditProofKept), never alone. Absent: the chain starts at the
	// credit root, the default.
	Since *hash.Hash `json:"since,omitempty"`
}

// CreditChainReply is a page of the credit chain read: a credit's head in
// its pool's selected history and the credit entries from its credit root
// to it, oldest first, in hex. Entries holds the path's entries from From
// on, at most the page size asked; Length is the whole path's, and More
// says entries follow the page (RED-215, D392).
type CreditChainReply struct {
	CreditID string    `json:"credit_id"`
	Root     hash.Hash `json:"credit_root"`
	Head     hash.Hash `json:"head"`
	From     uint64    `json:"from"`
	Length   uint64    `json:"length"`
	Entries  []string  `json:"entries"`
	More     bool      `json:"more"`
}

// The credit chain read's page: the default when limit is absent, and
// the most one read answers (D392). A credit entry with no transactions
// is about 180 bytes of JSON (RED-215), so a full page of such entries is
// under a megabyte.
const (
	DefaultCreditChainPage = 256
	MaxCreditChainPage     = 4096
)

// The credit chain read takes the credit (series, credit_id or serial),
// from (the first entry, 0 the oldest, default 0) and limit.
func (h *Handler) creditChain(w http.ResponseWriter, r *http.Request) {
	s, m, e := h.selectedCredit(r)
	if e != nil {
		writeError(w, e)
		return
	}
	from, e := optUint(r, "from")
	if e != nil {
		writeError(w, e)
		return
	}
	n, e := pageSize(r, "limit", DefaultCreditChainPage, MaxCreditChainPage)
	if e != nil {
		writeError(w, e)
		return
	}
	head, es, total, _, err := h.n.Engine().CreditChain(s.ID(), m, from, n)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	writeJSON(w, CreditChainReply{CreditID: creditIDText(m), Root: credit.Root(s.Hash(), m.Pool, m.Serial), Head: head,
		From: from, Length: total, Entries: hexCredits(es), More: from+uint64(len(es)) < total})
}

func (h *Handler) creditProof(w http.ResponseWriter, r *http.Request) {
	s, m, e := h.selectedCredit(r)
	if e != nil {
		writeError(w, e)
		return
	}
	back := creditpool.BackWindow
	switch v := r.URL.Query().Get("back"); v {
	case "":
	case "all":
		back = creditpool.BackAll
	default:
		n, err := strconv.ParseUint(v, 10, 31)
		if err != nil {
			writeError(w, badRequest("back: a count of pool entries, or all"))
			return
		}
		back = int(n)
	}
	var since hash.Hash
	if v := r.URL.Query().Get("since"); v != "" {
		x, err := hash.Parse(v)
		if err != nil {
			writeError(w, badRequest("since: a credit entry hash"))
			return
		}
		since = x
	}
	// The view token reaches back at most credit.proof_window pool
	// entries, as a head proof does (RED-214, C41.2); the full token to the
	// pool root.
	cp, _, err := h.n.Engine().CreditProof(s.ID(), m, back, fullToken(r), since)
	if errors.Is(err, creditpool.ErrSinceNotOnChain) {
		writeError(w, &Error{Message: err.Error(), Code: CodeNotFound, Status: http.StatusNotFound})
		return
	}
	if errors.Is(err, creditpool.ErrNoProof) {
		writeError(w, &Error{Message: err.Error(), Code: CodeNotFound, Status: http.StatusNotFound})
		return
	}
	if errors.Is(err, creditpool.ErrProofTooOld) {
		writeError(w, &Error{Message: err.Error() + "; the view token reaches back credit.proof_window pool entries, " + TokenFile + " to the pool root", Code: CodeForbidden, Status: http.StatusForbidden})
		return
	}
	if err != nil {
		writeError(w, classify(err))
		return
	}
	out := CreditProof{
		Kind: CreditProofKind, Format: CreditProofFormat, Series: s.ID(),
		Head:   HeadProof{Format: HeadProofFormat, Series: s.ID(), Proof: cp.Proof, PoolEntry: hex.EncodeToString(cp.PoolEntry.Encode())},
		Anchor: cp.Anchor, Chain: hexCredits(cp.Chain), Below: make([]string, len(cp.Below)),
	}
	for i, pe := range cp.Below {
		out.Below[i] = hex.EncodeToString(pe.Encode())
	}
	if !cp.Since.IsZero() {
		x := cp.Since
		out.Since = &x
	}
	writeJSON(w, out)
}

func hexCredits(es []*credit.Entry) []string {
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = hex.EncodeToString(e.Encode())
	}
	return out
}

// CreditChain reads the first page of credit serial's credit chain to its
// head (S8-10), at the node's default page size.
func (c *Client) CreditChain(id hash.Hash, serial uint64) (CreditChainReply, error) {
	return c.CreditChainPage(id, serial, 0, 0)
}

// CreditChainPage reads up to limit entries of credit serial's credit
// chain from the from'th (D392); limit 0 is the node's default.
func (c *Client) CreditChainPage(id hash.Hash, serial, from uint64, limit int) (CreditChainReply, error) {
	q := creditQuery(id, serial)
	if from > 0 {
		q.Set("from", strconv.FormatUint(from, 10))
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var r CreditChainReply
	return r, c.do("GET", "/v1/credit/chain?"+q.Encode(), nil, &r)
}

// CreditProof asks the node for credit serial's credit proof as of its
// pool's selected tip, with back pool entries below it:
// creditpool.BackWindow for the node's credit.proof_window, BackAll for
// every one to the pool root (the full token only).
func (c *Client) CreditProof(id hash.Hash, serial uint64, back int) (CreditProof, error) {
	return c.CreditProofSince(id, serial, back, hash.Hash{})
}

// CreditProofSince is CreditProof with the credit chain after credit
// entry since, when not zero (RED-215, D391): a proof for a receiver that
// kept one holding since. A since not on the chain is CodeNotFound.
func (c *Client) CreditProofSince(id hash.Hash, serial uint64, back int, since hash.Hash) (CreditProof, error) {
	q := creditQuery(id, serial)
	if !since.IsZero() {
		q.Set("since", since.String())
	}
	switch {
	case back == creditpool.BackAll:
		q.Set("back", "all")
	case back >= 0:
		q.Set("back", strconv.Itoa(back))
	}
	var r CreditProof
	return r, c.do("GET", "/v1/proof/credit?"+q.Encode(), nil, &r)
}

// Errors of a proof file and of CheckCreditProof.
var (
	ErrProofFormat = errors.New("rpc: the proof file's format")
	ErrProofKind   = errors.New("rpc: not a proof file")
	ErrProofChain  = errors.New("rpc: the credit chain does not lead to the proved head")
	ErrProofBelow  = errors.New("rpc: the pool entries below do not lead to the proved pool entry")
	ErrProofAnchor = errors.New("rpc: the trusted pool entry is not on the proof's pool chain")
	// ErrProofSince: a proof that starts after a since entry needs a kept
	// proof holding that entry, and the kept one is missing, trimmed
	// itself, of another credit, or does not hold since (D391).
	ErrProofSince = errors.New("rpc: a proof with since checks only against a kept proof holding that credit entry")
)

// formatError explains a proof file's format this release does not read.
func formatError(what string, got, want int) error {
	if got == 0 {
		return fmt.Errorf("%w: the %s has no format number, so it was made before proof files had one (D377); make it again with this release", ErrProofFormat, what)
	}
	return fmt.Errorf("%w: the %s is format %d, and this release reads format %d; check it with the release that made it, or a later one", ErrProofFormat, what, got, want)
}

// DecodeProof reads a proof file: a head proof (no kind) or a credit
// proof (kind CreditProofKind). Its kind and format are read first, so a
// file of another kind, or a missing or other format, is refused with a
// clear message; then the file is read strictly, with unknown fields
// refused (RK13.2, W-67). Exactly one of the results is set.
func DecodeProof(b []byte) (*HeadProof, *CreditProof, error) {
	var peek struct {
		Kind   string `json:"kind"`
		Format int    `json:"format"`
	}
	if err := json.Unmarshal(b, &peek); err != nil {
		return nil, nil, fmt.Errorf("the proof: %w", err)
	}
	strict := func(v any) error {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(v); err != nil {
			return fmt.Errorf("the proof: %w", err)
		}
		return nil
	}
	switch peek.Kind {
	case "":
		if peek.Format != HeadProofFormat {
			return nil, nil, formatError("head proof", peek.Format, HeadProofFormat)
		}
		var hp HeadProof
		if err := strict(&hp); err != nil {
			return nil, nil, err
		}
		return &hp, nil, nil
	case CreditProofKind:
		if peek.Format != CreditProofFormat {
			return nil, nil, formatError("credit proof", peek.Format, CreditProofFormat)
		}
		var cp CreditProof
		if err := strict(&cp); err != nil {
			return nil, nil, err
		}
		return nil, &cp, nil
	}
	return nil, nil, fmt.Errorf("%w: a %q file", ErrProofKind, peek.Kind)
}

// CreditProofCheck is what CheckCreditProof learned.
type CreditProofCheck struct {
	Series    hash.Hash `json:"series"`
	CreditID  string    `json:"credit_id"`
	Serial    uint64    `json:"credit_serial_id"`
	Head      hash.Hash `json:"head"`
	PoolEntry hash.Hash `json:"pool_entry"`
	// CreditEntries is how many credit entries the chain replayed, and
	// Holdings the credit's unspent portions at the head.
	CreditEntries int       `json:"credit_entries"`
	Holdings      []Holding `json:"holdings"`
	// Since and SinceEntries, for a proof that starts after a since entry:
	// that entry, and how many credit entries the proof itself carried
	// after it; CreditEntries then counts the whole path, the kept proof's
	// part included (D391).
	Since        *hash.Hash `json:"since,omitempty"`
	SinceEntries int        `json:"since_entries,omitempty"`
	// Anchor is the pool entry (or pool root) the proof's pool chain hangs
	// from: the trusted one when given, else the proof's own. PoolEntries
	// counts the pool entries above it up to the proved one, that one
	// included, and Work sums their own work (the strength of each hash,
	// no layers).
	Anchor          hash.Hash     `json:"anchor"`
	AnchorTrusted   bool          `json:"anchor_trusted"`
	ReachesPoolRoot bool          `json:"reaches_pool_root"`
	PoolEntries     int           `json:"pool_entries_above_anchor"`
	Work            weight.Weight `json:"work_above_anchor"`
	tids            map[hash.Hash]bool
}

// Includes reports whether the credit chain holds transaction tid.
func (c *CreditProofCheck) Includes(tid hash.Hash) bool { return c.tids[tid] }

// CheckCreditProof checks cp against series s with nothing else:
//   - the head proof, as CheckHeadProof does;
//   - the pool entries below, each decoded, of the pool, passing
//     poolentry.CheckForm, each naming the one before as previous, the
//     oldest naming the anchor and the proved pool entry naming the
//     newest; the anchor, when it is the pool root, needs no trust;
//   - trusted, when not zero, is the anchor or one of those pool entries,
//     and the work is counted above it;
//   - the credit chain, each entry checked in full (credit.Check, every
//     witness included) against the credit's state after the one before,
//     from the credit root, the last being the proved head.
//
// It cannot tell whether a heavier rival history exists, what layers lie
// on the pool entries, or whether the pool entries below include valid
// credit entries of other credits: a verifier compares the anchor and the
// work with what it trusts. A proof with since is ErrProofSince here: it
// checks only with CheckCreditProofKept.
func CheckCreditProof(s *series.Series, cp CreditProof, trusted hash.Hash) (*CreditProofCheck, error) {
	if cp.Since != nil {
		return nil, fmt.Errorf("%w: give the proof you kept of this credit", ErrProofSince)
	}
	c, _, err := checkCredit(s, cp, trusted, nil)
	return c, err
}

// CheckCreditProofKept checks cp, which may start after a since entry,
// against kept, a full proof of the same credit the receiver checked and
// kept before (RED-215, D391). kept is checked in full first, with
// nothing trusted; its credit chain, replayed from the credit root, is
// the state cp's chain is replayed from, so cp's chain must start right
// after since, an entry on kept's chain, and the holdings are those a
// full replay gives: the same entries pass the same checks from the same
// credit root. Nothing the sender states alone is trusted: a since not on
// kept's chain is ErrProofSince. A cp without since checks as
// CheckCreditProof does. kept's pool chain and head are only its own: the
// check of cp's pool chain, anchor and head proof is as CheckCreditProof's.
func CheckCreditProofKept(s *series.Series, cp, kept CreditProof, trusted hash.Hash) (*CreditProofCheck, error) {
	if cp.Since == nil {
		return CheckCreditProof(s, cp, trusted)
	}
	if kept.Since != nil {
		return nil, fmt.Errorf("%w: the kept proof starts after a since entry itself; keep the full proof (poon proof check -wallet keeps it joined)", ErrProofSince)
	}
	kc, ch, err := checkCredit(s, kept, hash.Hash{}, nil)
	if err != nil {
		return nil, fmt.Errorf("the kept proof does not check: %w", err)
	}
	if cp.Series != kept.Series || cp.Head.Proof.Pool != kept.Head.Proof.Pool || cp.Head.Proof.Serial != kept.Head.Proof.Serial {
		return nil, fmt.Errorf("%w: the kept proof is of credit %s", ErrProofSince, kc.CreditID)
	}
	if *cp.Since != ch.Root() && !ch.Has(*cp.Since) {
		return nil, fmt.Errorf("%w: %s is not on the kept proof's credit chain", ErrProofSince, cp.Since.Short())
	}
	c, _, err := checkCredit(s, cp, trusted, ch)
	return c, err
}

// JoinCreditProof returns cp, which starts after since, as a full proof:
// kept's credit chain from the credit root up to since, then cp's. Call it
// only after CheckCreditProofKept(s, cp, kept, …) passed; the result then
// checks alone with the same holdings. A cp without since is returned as
// it is.
func JoinCreditProof(cp, kept CreditProof) (CreditProof, error) {
	if cp.Since == nil {
		return cp, nil
	}
	since := *cp.Since
	n := -1
	for i, x := range kept.Chain {
		b, err := hex.DecodeString(x)
		if err != nil {
			return CreditProof{}, fmt.Errorf("rpc: the kept credit_chain[%d]: %w", i, err)
		}
		e, err := credit.Decode(b)
		if err != nil {
			return CreditProof{}, fmt.Errorf("rpc: the kept credit_chain[%d]: %w", i, err)
		}
		// The entry naming since as previous is the first one after it.
		if e.Previous == since {
			n = i
			break
		}
	}
	if n < 0 {
		if len(kept.Chain) == 0 || kept.Head.Proof.Head != since {
			return CreditProof{}, fmt.Errorf("%w: %s is not on the kept proof's credit chain", ErrProofSince, since.Short())
		}
		n = len(kept.Chain)
	}
	out := cp
	out.Since = nil
	out.Chain = append(slices.Clone(kept.Chain[:n]), cp.Chain...)
	return out, nil
}

// checkCredit checks cp; with base set, cp's credit chain is replayed on
// base (a chain built from a kept proof) after *cp.Since, else from the
// credit root. It returns the chain it replayed into.
func checkCredit(s *series.Series, cp CreditProof, trusted hash.Hash, base *creditchain.Chain) (*CreditProofCheck, *creditchain.Chain, error) {
	if cp.Kind != CreditProofKind {
		return nil, nil, fmt.Errorf("%w: a %q file", ErrProofKind, cp.Kind)
	}
	if cp.Format != CreditProofFormat {
		return nil, nil, formatError("credit proof", cp.Format, CreditProofFormat)
	}
	if cp.Series != s.ID() || cp.Head.Series != s.ID() {
		return nil, nil, ErrProofSeries
	}
	top, err := CheckHeadProof(s, cp.Head)
	if err != nil {
		return nil, nil, err
	}
	p := cp.Head.Proof
	h := s.Hash()
	out := &CreditProofCheck{Series: s.ID(), CreditID: creditIDText(series.CreditID{Pool: p.Pool, Serial: p.Serial}), Serial: p.Serial, Head: p.Head, PoolEntry: p.PoolEntry, tids: map[hash.Hash]bool{}}

	// The pool chain, from the anchor up to the proved pool entry.
	hashes := make([]hash.Hash, 0, len(cp.Below)+1)
	works := make([]weight.Weight, 0, len(cp.Below)+1)
	prev := cp.Anchor
	for i, x := range cp.Below {
		b, err := hex.DecodeString(x)
		if err != nil {
			return nil, nil, fmt.Errorf("rpc: pool_entries_below[%d]: %w", i, err)
		}
		e, err := poolentry.Decode(b)
		if err != nil {
			return nil, nil, fmt.Errorf("rpc: pool_entries_below[%d]: %w", i, err)
		}
		eh, err := poolentry.CheckForm(s, p.Pool, s.PoolSize(), e)
		if err != nil {
			return nil, nil, fmt.Errorf("rpc: pool_entries_below[%d]: %w", i, err)
		}
		if e.Previous != prev {
			return nil, nil, fmt.Errorf("%w: pool_entries_below[%d] does not name the one before it", ErrProofBelow, i)
		}
		hashes, works = append(hashes, eh), append(works, weight.OfStrength(eh.Strength()))
		prev = eh
	}
	if top.Previous != prev {
		return nil, nil, fmt.Errorf("%w: the proved pool entry does not name the newest of them", ErrProofBelow)
	}
	hashes, works = append(hashes, p.PoolEntry), append(works, weight.OfStrength(p.PoolEntry.Strength()))
	root := poolentry.Root(h, p.Pool)
	from := 0 // count work from hashes[from]
	out.Anchor = cp.Anchor
	if !trusted.IsZero() && trusted != cp.Anchor {
		found := false
		for i, x := range hashes {
			if x == trusted {
				from, found = i+1, true
				break
			}
		}
		if !found {
			return nil, nil, ErrProofAnchor
		}
		out.Anchor = trusted
	}
	out.AnchorTrusted = !trusted.IsZero()
	out.ReachesPoolRoot = cp.Anchor == root
	for _, wt := range works[from:] {
		out.Work = out.Work.Add(wt)
	}
	out.PoolEntries = len(works) - from

	// The credit chain, replayed in full from the credit root, or on the
	// kept proof's chain after since.
	ch := base
	if ch == nil {
		ch = creditchain.New(s, p.Serial)
	}
	at := ch.Root()
	if base != nil {
		at = *cp.Since
	}
	for i, x := range cp.Chain {
		b, err := hex.DecodeString(x)
		if err != nil {
			return nil, nil, fmt.Errorf("rpc: credit_chain[%d]: %w", i, err)
		}
		e, err := credit.Decode(b)
		if err != nil {
			return nil, nil, fmt.Errorf("rpc: credit_chain[%d]: %w", i, err)
		}
		if e.Previous != at {
			return nil, nil, fmt.Errorf("%w: credit_chain[%d] does not name the one before it", ErrProofChain, i)
		}
		m, _, err := ch.Add(e)
		if err != nil {
			return nil, nil, fmt.Errorf("rpc: credit_chain[%d]: %w", i, err)
		}
		for _, t := range e.Txs {
			out.tids[t.TID(h)] = true
		}
		at = m
	}
	if at != p.Head {
		return nil, nil, fmt.Errorf("%w: it ends at %s, the head is %s", ErrProofChain, at.Short(), p.Head.Short())
	}
	out.CreditEntries = len(cp.Chain)
	if base != nil {
		d, err := ch.Depth(at)
		if err != nil {
			return nil, nil, err
		}
		out.CreditEntries = int(d)
		out.SinceEntries = len(cp.Chain)
		out.Since = cp.Since
	}
	v, err := ch.View(at)
	if err != nil {
		return nil, nil, err
	}
	out.Holdings = []Holding{}
	if st, ok := v.(*state.State); ok {
		for _, x := range st.Portions(p.Serial) {
			out.Holdings = append(out.Holdings, Holding{TID: x.Input.TID, Index: x.Input.Index, Address: x.Portion.Address, Amount: x.Portion.Amount})
		}
	}
	return out, ch, nil
}
