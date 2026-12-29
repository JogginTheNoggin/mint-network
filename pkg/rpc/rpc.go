// Package rpc is the node's local control interface: JSON over HTTP, on a
// loopback address by default, for the node's owner and their tools (a
// wallet, a script, the poon command). It is not the peer-to-peer protocol;
// that is package p2p, and this interface only reports on it.
//
// Every request must carry the node's token, "Authorization: Bearer
// <token>". The token is 32 random bytes in hex, created on first start in
// the data directory as rpc.token, readable only by the node's user. A
// second token, rpc.view-token, made the same way, opens the GET endpoints
// only: give it to a monitor or a read-only tool, never rpc.token. The
// address the server actually listens on is written to rpc.addr, so a
// client on the same machine needs only the data directory (see Dial).
//
// Items are sent as the hex of their canonical byte form
// (docs/protocol/encoding.md). Hashes are hex. Weights are decimal strings,
// since they can exceed 64 bits.
//
// Endpoints (all under /v1):
//
//	GET  /status                          every followed pool
//	GET  /series                          the known series
//	POST /tx       {tx}                   submit a transaction
//	POST /entry    {series, pool, entry}  submit an entry
//	POST /layer    {series, pool, layer}  submit a layer
//	POST /build    {series, pool, max_tries, device, threads, for}
//	POST /work     {series, pool, entry, start, tries, device, threads, for}
//	GET  /payment?series=&serial=&tid=    where a transaction stands, the
//	                                      transaction, and known rivals
//	GET  /holdings?series=&serial=        unspent portions of a credit
//	GET  /peers                           connected peers (when p2p runs)
//	GET  /tracking[?addr=]                tracked peers, or one peer's record
//	GET  /chases                          a large item's disk wait
//	POST /peer     {addr, action, ...}    time out, block, unblock, clear,
//	                                      set a template for or delete a peer
//	GET  /pools?FILTER                    followed pools the filter covers
//	GET  /history?series=&pool=&below=&limit=&FILTER
//	                                      a page of the selected history
//	GET  /pending?FILTER                  pending transactions
//	GET  /unspent?FILTER                  unspent portions
//	GET  /tx?series=&id=[&serial=]        one transaction and its status
//	GET  /address?series=&id=&limit=&below=&holdings=&FILTER
//	                                      an address's balance and history
//	GET  /watch?FILTER                    a live event stream (NDJSON)
//	GET  /follow                          what the node follows
//	POST /follow   {remove, issuer, series, pools, credits, no_reload}
//	                                      change it and apply it
//	POST /reload                          apply the node policy again
//	GET  /metrics                         status and peer counts in
//	                                      Prometheus text format
//
// FILTER is the parameters of pkg/filter: series, pool, serial, address,
// policy, tid and kind, each comma-separated.
//
// Errors are {"error": message, "code": code} with a matching HTTP status.
package rpc

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// File names in the data directory.
const (
	TokenFile = "rpc.token"
	AddrFile  = "rpc.addr"
	// ViewTokenFile holds the view token: it opens every GET endpoint and
	// nothing else, for a monitor or a read-only tool (GREEN-007).
	ViewTokenFile = "rpc.view-token"
)

// MaxBody bounds a request body, except a policy or peer import sent
// with the full token (the unbounded entry submit went with CO-14, D613).
const MaxBody = 8 << 20

// MaxImportBody bounds a node policy import sent with the full token: any
// node policy a bundle the node reads can hold (nodepolicy.MaxBundleSize),
// even if encoding it again escapes every byte (six bytes each), and the
// options, so poon policy import never reads a file the node then refuses
// (RED-045, D150).
const MaxImportBody = 6*nodepolicy.MaxBundleSize + MaxBody

// Error codes.
const (
	CodeBadRequest     = "bad_request"
	CodeUnauthorized   = "unauthorized"
	CodeForbidden      = "forbidden"
	CodeNotFound       = "not_found"
	CodeConflict       = "conflict"
	CodeInvalid        = "invalid"
	CodeFull           = "full"
	CodeNothingPending = "nothing_pending"
	// CodeWaiting: a transaction on a credit whose batch does not exist at
	// this node yet; not invalid, it waits for a release (D166, D235).
	CodeWaiting  = "waiting"
	CodeInternal = "internal"
)

// Error is an error reply.
type Error struct {
	Message string `json:"error"`
	Code    string `json:"code"`
	Status  int    `json:"-"`
}

func (e *Error) Error() string { return e.Message }

// LoadOrCreateToken returns the token in dir, creating it if missing.
func LoadOrCreateToken(dir string) (string, error) {
	return loadOrCreateToken(filepath.Join(dir, TokenFile))
}

// LoadOrCreateViewToken returns the view token in dir, creating it if
// missing.
func LoadOrCreateViewToken(dir string) (string, error) {
	return loadOrCreateToken(filepath.Join(dir, ViewTokenFile))
}

func loadOrCreateToken(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		tok := strings.TrimSpace(string(b))
		if len(tok) == 64 {
			return tok, nil
		}
		return "", fmt.Errorf("rpc: %s is not a token; delete it to make a new one", path)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(raw)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(tok + "\n"); err != nil {
		f.Close()
		return "", err
	}
	return tok, f.Close()
}

// Handler serves the interface for one node.
type Handler struct {
	n      *node.Node
	host   *p2p.Host
	hub    *watch.Hub
	reload func()
	grind  *grind.Manager
	token  []byte
	view   []byte // the view token, or nil for none
	addr   string // the address in rpc.addr, which hello binds
	mux    *http.ServeMux
	// routes lists every pattern registered, so a test walks the real
	// route table, not a hand list (RK13.1, BC3.25, S8-11).
	routes []string
	// policyMu serialises the edits of node.json (follow, unfollow, the
	// grind schedule), each a read, a change and a write (RED-013). It is
	// the node's own (node.PolicyMu), which the p2p host takes too when it
	// keeps a release a peer passed on (D168).
	policyMu *sync.Mutex
	// seen caches node.json for status, which a front end polls
	// (RED-094).
	seen policyCache
}

// policyCache holds node.json as last loaded, with the file it came from:
// a status request loads the file again only once it has been replaced
// or changed.
type policyCache struct {
	mu   sync.Mutex
	fi   os.FileInfo
	pol  nodepolicy.Policy
	good bool
}

// loadPolicy is nodepolicy.Load; a test counts the calls.
var loadPolicy = nodepolicy.Load

// load returns the policy in path, loading it only when the file is not
// the one loaded last (another file, size or modification time).
func (c *policyCache) load(path string) (nodepolicy.Policy, bool) {
	fi, err := os.Stat(path)
	if err != nil {
		return nodepolicy.Policy{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.fi != nil && os.SameFile(c.fi, fi) && c.fi.Size() == fi.Size() && c.fi.ModTime().Equal(fi.ModTime()) {
		return c.pol, c.good
	}
	p, err := loadPolicy(path)
	c.fi, c.pol, c.good = fi, p, err == nil
	return p, err == nil
}

// NewHandler returns the HTTP handler for n, accepting only token.
func NewHandler(n *node.Node, token string) *Handler {
	h := &Handler{n: n, token: []byte(token), mux: http.NewServeMux(), policyMu: &sync.Mutex{}}
	if n != nil {
		h.policyMu = n.PolicyMu()
	}
	h.handle("GET /v1/status", h.status)
	h.handle("GET /v1/series", h.series)
	h.handle("POST /v1/tx", h.submitTx)
	h.handle("POST /v1/build", h.build)
	h.handle("POST /v1/work", h.work)
	h.handle("GET /v1/peers", h.peers)
	h.handle("GET /v1/tracking", h.tracking)
	h.handle("GET /v1/chases", h.chases)
	h.handle("POST /v1/peer", h.peer)
	h.handle("POST /v1/peers/import", h.importPeers)
	h.handle("POST /v1/policy/limits", h.setLimits)
	h.handle("POST /v1/policy/build", h.setBuildPolicy)
	h.handle("POST /v1/batch/release", h.addRelease)
	h.handle("POST /v1/batch/layer", h.addBatchLayer)
	h.handle("POST /v1/peers/forget-imported", h.forgetImported)
	h.handle("GET /v1/metrics", h.metrics)
	h.routeBounty()
	h.viewRoutes()
	h.grindRoutes()
	h.creditBuildRoutes()
	h.creditReadRoutes()
	h.creditViewRoutes()
	h.creditAddressRoutes()
	h.batchReadRoutes()
	h.proofRoutes()
	return h
}

// SetViewToken makes the interface also accept tok, for GET requests
// only. Call it before serving.
func (h *Handler) SetViewToken(tok string) { h.view = []byte(tok) }

// handle registers fn for pattern ("METHOD /path") and records it.
func (h *Handler) handle(pattern string, fn http.HandlerFunc) {
	h.routes = append(h.routes, pattern)
	h.mux.HandleFunc(pattern, fn)
}

// Routes returns every pattern the handler serves, as "METHOD /path".
func (h *Handler) Routes() []string { return slices.Clone(h.routes) }

// SetHost lets the interface report on the node's p2p host. Call it before
// serving.
func (h *Handler) SetHost(host *p2p.Host) { h.host = host }

// PeersReply is the reply of /v1/peers.
type PeersReply struct {
	NodeID string `json:"node_id"`
	Listen string `json:"listen,omitempty"`
	// Features is what this node lists in its own hello, beside what
	// each peer claims (GREEN-067).
	Features []wire.Feature `json:"features,omitempty"`
	Peers    []p2p.PeerInfo `json:"peers"`
	// Book is every node in the peer book, with its state per policy. It
	// is left out of a counts-only reply (GET /v1/peers?counts=1).
	Book []peers.Record `json:"book"`
	// Counts is the book's size, set in a counts-only reply.
	Counts *BookCounts `json:"counts,omitempty"`
}

// BookCounts is a peer book's size without its records, for a view that
// refreshes often: a full book of 16,384 addresses is about 12.8 MB of
// JSON (GUI ORANGE-017).
type BookCounts struct {
	// Addresses is the number of records in the book.
	Addresses int `json:"addresses"`
	// Connected is the number of open connections.
	Connected int `json:"connected"`
	// States counts, for each book state, the addresses that hold it for
	// at least one scope; an address may count under several.
	States map[string]int `json:"states"`
	// Releases counts the open connections by the release each peer's
	// hello claims ("" for none shared), so the owner sees what the
	// network runs (D186).
	Releases map[string]int `json:"releases,omitempty"`
	// Features counts the open connections by each feature their hellos
	// list, so the owner sees how many peers can, for example, send
	// entry weights (GREEN-067).
	Features map[string]int `json:"features,omitempty"`
}

// countReleases counts connections by claimed release.
func countReleases(conns []p2p.PeerInfo) map[string]int {
	out := map[string]int{}
	for _, p := range conns {
		out[p.Release]++
	}
	return out
}

// countFeatures counts connections by each feature their hellos list.
func countFeatures(conns []p2p.PeerInfo) map[string]int {
	out := map[string]int{}
	for _, p := range conns {
		for _, f := range p.ClaimedFeatures {
			out[f.Name]++
		}
	}
	return out
}

// CountBook returns the counts of a book's records and connections.
func CountBook(book []peers.Record, conns int) BookCounts {
	c := BookCounts{Addresses: len(book), Connected: conns, States: map[string]int{}}
	for _, st := range peers.States {
		c.States[st.String()] = 0
	}
	for _, r := range book {
		seen := map[peers.State]bool{}
		for _, p := range r.Policies {
			if !seen[p.State] {
				seen[p.State] = true
				c.States[p.State.String()]++
			}
		}
	}
	return c
}

func (h *Handler) peers(w http.ResponseWriter, r *http.Request) {
	if !h.needHost(w) {
		return
	}
	conns := h.host.Peers()
	reply := PeersReply{NodeID: h.host.ID().String(), Listen: h.host.Addr(), Features: h.host.Features(), Peers: conns, Book: []peers.Record{}}
	if r.URL.Query().Get("counts") == "1" {
		// Counted in place: a counts-only reply copies no record
		// (ORANGE-034).
		n, states := h.host.Book().Counts()
		c := BookCounts{Addresses: n, Connected: len(conns), States: map[string]int{}, Releases: countReleases(conns), Features: countFeatures(conns)}
		for _, st := range peers.States {
			c.States[st.String()] = states[st]
		}
		reply.Counts = &c
	} else if book := h.host.Book().Records(); book != nil {
		reply.Book = book
	}
	writeJSON(w, reply)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == HelloPath {
		h.hello(w, r)
		return
	}
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	full := ok && subtle.ConstantTimeCompare([]byte(got), h.token) == 1
	view := ok && len(h.view) > 0 && subtle.ConstantTimeCompare([]byte(got), h.view) == 1
	switch {
	case full:
	case view && (r.Method == http.MethodGet || r.Method == http.MethodHead):
	case view:
		writeError(w, &Error{Message: "the view token only reads; this needs " + TokenFile, Code: CodeForbidden, Status: http.StatusForbidden})
		return
	default:
		writeError(w, &Error{Message: "missing or wrong token", Code: CodeUnauthorized, Status: http.StatusUnauthorized})
		return
	}
	if full {
		r = r.WithContext(context.WithValue(r.Context(), fullKey{}, true))
	}
	switch {
	case full && r.Method == http.MethodPost && r.URL.Path == "/v1/policy/import":
		r.Body = http.MaxBytesReader(w, r.Body, MaxImportBody)
	case full && r.Method == http.MethodPost && r.URL.Path == "/v1/peers/import":
		r.Body = http.MaxBytesReader(w, r.Body, MaxPeerImportBody)
	default:
		r.Body = http.MaxBytesReader(w, r.Body, MaxBody)
	}
	h.mux.ServeHTTP(w, r)
}

// fullKey marks a request made with the full token, for the reads that
// serve the full token more than the view token (RED-214).
type fullKey struct{}

// fullToken reports whether r was made with the full token.
func fullToken(r *http.Request) bool {
	full, _ := r.Context().Value(fullKey{}).(bool)
	return full
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, e *Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.Status)
	json.NewEncoder(w).Encode(e)
}

func badRequest(format string, args ...any) *Error {
	return &Error{Message: fmt.Sprintf(format, args...), Code: CodeBadRequest, Status: http.StatusBadRequest}
}

// classify maps an engine or mempool error to a reply.
func classify(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	code, status := CodeInternal, http.StatusInternalServerError
	switch {
	case errors.Is(err, engine.ErrUnknownSeries), errors.Is(err, engine.ErrNotFollowed):
		code, status = CodeNotFound, http.StatusNotFound
	case errors.Is(err, engine.ErrSeen), errors.Is(err, mempool.ErrKnown), errors.Is(err, mempool.ErrConflict),
		errors.Is(err, mempool.ErrDependsOnPending):
		code, status = CodeConflict, http.StatusConflict
	case errors.Is(err, mempool.ErrInvalid), isTxRule(err):
		code, status = CodeInvalid, http.StatusUnprocessableEntity
	case errors.Is(err, mempool.ErrFull):
		code, status = CodeFull, http.StatusServiceUnavailable
	case errors.Is(err, tx.ErrWaiting):
		// Not invalid: the credit's batch does not exist at this node yet
		// (D166, D235).
		code, status = CodeWaiting, http.StatusConflict
	case errors.Is(err, engine.ErrNoStrongerLayer):
		code, status = CodeNothingPending, http.StatusConflict
	}
	return &Error{Message: err.Error(), Code: code, Status: status}
}

func isTxRule(err error) bool {
	for _, e := range []error{
		tx.ErrWrongSeries, tx.ErrSerialRange, tx.ErrNoOutputs, tx.ErrZeroAmount, tx.ErrRepeatedAddress,
		tx.ErrRepeatedInput, tx.ErrOverflow, tx.ErrClaimSupply, tx.ErrWitnessCount, tx.ErrWitness,
	} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

func decodeBody(r *http.Request, v any) *Error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return badRequest("body: %v", err)
	}
	if dec.More() {
		return badRequest("body: more than one JSON value")
	}
	return nil
}

func decodeHex(field, s string) ([]byte, *Error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, badRequest("%s: not hex", field)
	}
	return b, nil
}

// PoolRef names a pool in a request.
type PoolRef struct {
	Series hash.Hash `json:"series"`
	Pool   uint64    `json:"pool"`
}

// SeriesStatus is one followed series in a status reply: the pending
// transactions its sets per credit hold (CO-12d, D621).
type SeriesStatus struct {
	Series hash.Hash `json:"series"`
	// Builtin names a series the code carries, as poon series followed
	// does ("default"; GUI-GREEN-056, D192).
	Builtin string `json:"builtin,omitempty"`
	Pending int    `json:"pending"`
}

// StatusReply is the reply to GET /v1/status.
type StatusReply struct {
	// Release is the running node's version and commit, so a front end
	// built from another release can say so (W-10, D184).
	Release node.Release `json:"release"`
	// Series lists the followed series, by id.
	Series []SeriesStatus `json:"series"`
	// PolicyChanged says node.json now differs from the policy the node
	// runs, outside the grind section it applies at once: a change made
	// with -no-reload or by hand waits for poon reload (GREEN-037). Limits
	// applied in place count as applied (D168).
	PolicyChanged bool `json:"policy_changed,omitempty"`
	// FileLimit is the open file limit checked at start (ORANGE-037).
	FileLimit nodepolicy.FileLimit `json:"file_limit"`
	// PortMap is the port mapping asked of the router (p2p.port_map,
	// D182): absent when the node runs no peer host.
	PortMap *p2p.PortMapStatus `json:"port_map,omitempty"`
	// Bounty says whether the running policy posts or takes bounty
	// offers (D196), always given, so a front end need not read an
	// error's text to know the market is off (W-30).
	Bounty BountyStatus `json:"bounty"`
}

// BountyStatus is the market's part of the status.
type BountyStatus struct {
	Post bool `json:"post"`
	Take bool `json:"take"`
	// Notes say what will not work as most likely meant, such as post on
	// with no spending limits, so post: true is not read as able to post
	// (GUI-GREEN-064, D202).
	Notes []string `json:"notes,omitempty"`
}

func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	rep := StatusReply{Release: node.RunningRelease(), Series: h.seriesStatus(), FileLimit: h.n.FileLimit()}
	if h.host != nil {
		pm := h.host.PortMap()
		rep.PortMap = &pm
	}
	if b := h.n.Running().Bounty; b != nil {
		rep.Bounty = BountyStatus{Post: b.Post, Take: b.Take, Notes: h.n.Running().BountyNotes()}
	}
	if p, ok := h.seen.load(h.policyPath()); ok {
		rep.PolicyChanged = !p.SameApplied(h.n.Running())
	}
	writeJSON(w, rep)
}

// seriesStatus is a row for each followed series, by id, never nil.
func (h *Handler) seriesStatus() []SeriesStatus {
	ids := h.n.Engine().FollowedSeries()
	slices.SortFunc(ids, func(a, b hash.Hash) int { return a.Compare(b) })
	out := make([]SeriesStatus, 0, len(ids))
	for _, id := range ids {
		out = append(out, SeriesStatus{Series: id, Builtin: Builtin(id), Pending: h.n.Engine().CreditPendingLen(id)})
	}
	return out
}

// SeriesInfo is one series in a series reply.
type SeriesInfo struct {
	ID     hash.Hash     `json:"id"`
	Params series.Params `json:"params"`
	Pools  uint64        `json:"pools"`
	// Batches is what this node knows of the series' batch chain.
	Batches *BatchInfo `json:"batches"`
	// Builtin is "default" when the series is the built-in default series,
	// matched on its full id (D170; "reserve" before D192).
	Builtin string `json:"builtin,omitempty"`
	// Warning says the series sets no witness ceiling, or one above
	// nodepolicy.CeilingLimit (RED-083); left out otherwise.
	Warning string `json:"warning,omitempty"`
}

// BuiltinDefault is what Builtin names the built-in default series.
const BuiltinDefault = "default"

// BuiltinTestnet is what Builtin names the built-in testnet series (D219).
const BuiltinTestnet = "testnet"

// BuiltinQuickTestnet is what Builtin names the quick testnet series, the
// optional low-floor test series (D221).
const BuiltinQuickTestnet = "testnet-quick"

// Builtin returns BuiltinDefault for the built-in default series' full id,
// BuiltinTestnet for the testnet series', BuiltinQuickTestnet for the
// quick testnet series' and "" for any other (D170, D192, D219, D221).
func Builtin(id hash.Hash) string {
	switch {
	case series.IsReserve(id):
		return BuiltinDefault
	case series.IsTestnet(id):
		return BuiltinTestnet
	case series.IsQuickTestnet(id):
		return BuiltinQuickTestnet
	}
	return ""
}

// BatchInfo is what a node knows of a series' batch chain, worked out by
// poon so a front end holds no rule of its own (GUI-GREEN-050).
type BatchInfo struct {
	// Batches is how many batches exist at this node: 0 to Batches − 1.
	Batches uint64 `json:"batches"`
	// Grows says the series can gain batches by releases
	// (series.Series.Grows); false when its supply is fixed by the
	// definition.
	Grows bool `json:"grows"`
	// NextBatch is the next batch number that a release could add, left
	// out when the series can gain no more (every batch implied, or the
	// last batch reached).
	NextBatch *uint64 `json:"next_batch,omitempty"`
	// Follow says every batch's fields follow from the series (SB 4.2),
	// so a client builds the next batch with Series.Unsigned; otherwise
	// the issuer names them (Series.NextBatch).
	Follow bool `json:"fields_follow"`
	// Credits is the credits that exist here: 0 to Credits − 1.
	Credits uint64 `json:"credits"`
	// Units is Credits × supply_per_credit in decimal, the supply so far,
	// which may pass 64 bits.
	Units string `json:"units"`
	// Ceiling is the most credits the series can ever hold, in decimal,
	// or "none" when unbounded.
	Ceiling string `json:"ceiling"`
	// Releases are the releases the node keeps. A client adds them to its
	// own copy of the series (Series.AddRelease checks each), so it knows
	// the same batches.
	Releases []series.Release `json:"releases,omitempty"`
}

// BatchesOf returns what is known of a series' batches.
func BatchesOf(s *series.Series) *BatchInfo {
	p := s.Params()
	v := &BatchInfo{Batches: s.Batches(), Grows: s.Grows(), Credits: s.Credits(), Follow: p.FieldsFollow(), Releases: s.Releases()}
	if s.Grows() && v.Batches < p.MaxBatches && s.CanHold(v.Credits) {
		n := v.Batches
		v.NextBatch = &n
	}
	u := new(big.Int).SetUint64(v.Credits)
	v.Units = u.Mul(u, new(big.Int).SetUint64(s.Supply())).String()
	v.Ceiling = "none"
	if c, ok := p.Ceiling(); ok {
		v.Ceiling = fmt.Sprint(c)
	}
	return v
}

func (h *Handler) series(w http.ResponseWriter, r *http.Request) {
	out := []SeriesInfo{}
	for _, id := range h.n.Engine().FollowedSeries() {
		s, _ := h.n.Engine().Series(id)
		out = append(out, SeriesInfo{ID: s.ID(), Params: s.Params(), Pools: s.PoolCount(), Batches: BatchesOf(s), Builtin: Builtin(s.ID()), Warning: nodepolicy.CeilingWarning(s.Params())})
	}
	writeJSON(w, out)
}

// TxRequest submits a transaction.
type TxRequest struct {
	Tx string `json:"tx"`
}

// TxReply reports a kept transaction.
type TxReply struct {
	Series  hash.Hash `json:"series"`
	Pool    uint64    `json:"pool"`
	TID     hash.Hash `json:"tid"`
	Forward bool      `json:"forward"`
	// Every transaction is taken on the credit path alone since CO-12b
	// (D617), so credit_only, which told one apart, is gone.
}

func (h *Handler) submitTx(w http.ResponseWriter, r *http.Request) {
	var req TxRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	b, e := decodeHex("tx", req.Tx)
	if e != nil {
		writeError(w, e)
		return
	}
	t, err := tx.Decode(b)
	if err != nil {
		writeError(w, badRequest("%v", err))
		return
	}
	res, err := h.n.SubmitTx(t)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	writeJSON(w, TxReply{Series: res.Key.Series, Pool: res.Key.Index, TID: res.TID, Forward: res.Forward})
}

// MaxBuildTries bounds the nonces one build request may try for an entry,
// and is what a request that names none gets.
const MaxBuildTries = 1 << 24

// BuildRequest asks the node to build an entry from its pending
// transactions.
type BuildRequest struct {
	PoolRef
	MaxTries uint64 `json:"max_tries,omitempty"`
	// Parent, when set, is where to build instead of the selected tip
	// (D161): an entry hash, "root" for the pool's first entry, or
	// "before-claim:N" for the parent of the selected entry that holds
	// credit N's claim, to build a rival claim on.
	Parent string `json:"previous,omitempty"`
	// Txs, when set, are the transactions to build from instead of the
	// pending ones, each hex-encoded (at most MaxBuildTxs).
	Txs []string `json:"txs,omitempty"`
	// The build is on the credit path (BuildPending; with previous and
	// txs, buildCreditOn), which grinds each entry for max_tries nonces.
	// pool_wide is gone (CO-04, D613), and so are device, threads and for,
	// which only the pool-wide build read (RED-231, D614): a request that
	// sends one is refused as an unknown field.
}

// MaxBuildTxs bounds the transactions one build request may name.
const MaxBuildTxs = 1024

func (h *Handler) build(w http.ResponseWriter, r *http.Request) {
	var req BuildRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	// Bounded like work, and given up when the client goes away
	// (RED-006, decision D99).
	switch {
	case req.MaxTries > MaxBuildTries:
		writeError(w, badRequest("max_tries must be at most %d", MaxBuildTries))
		return
	case req.MaxTries == 0:
		req.MaxTries = MaxBuildTries
	}
	h.buildPending(w, r, req)
}

// MaxWorkTries bounds the nonces one work request may try, so a request
// cannot hold the node for long. A series whose minimum layer strength
// needs more allows more: see WorkTriesFor.
const MaxWorkTries = 1 << 24

// workTimeBound is the time bound on a work request of more than
// MaxWorkTries tries with no for: MaxGrindFor, a variable only for tests.
var workTimeBound = MaxGrindFor

// maxWorkShift is the largest power of two WorkTriesFor allows (2^40).
const maxWorkShift = 40

// WorkTriesFor is the most nonces one work request may try on series s:
// MaxWorkTries, or 2^(floor+4) for a series whose minimum layer strength
// (the floor) is high, so a full-length request finds a layer at the
// floor with near certainty (1 − e^−16), up to 2^40 (D168).
func WorkTriesFor(s *series.Series) uint64 {
	n := uint64(MaxWorkTries)
	if s == nil {
		return n
	}
	if sh := min(s.MinLayerStrength()+4, maxWorkShift); sh > 24 {
		n = 1 << uint(sh)
	}
	return n
}

// DefaultWorkTries is the nonces poon work tries when neither -tries nor
// -for is given: 65,536, or 2^(floor+2) for a series whose floor needs
// more (about a 98% chance of a layer at the floor), within WorkTriesFor.
func DefaultWorkTries(s *series.Series) uint64 {
	n := uint64(1 << 16)
	if s == nil {
		return n
	}
	if sh := s.MinLayerStrength() + 2; sh > 16 {
		n = 1 << uint(min(sh, maxWorkShift))
	}
	return min(n, WorkTriesFor(s))
}

// WorkRequest asks the node to add a layer to an entry.
type WorkRequest struct {
	PoolRef
	Entry hash.Hash `json:"entry"`
	Start uint64    `json:"start,omitempty"`
	// Tries is how many nonces to try, 1 to MaxWorkTries; 0 with for
	// tries as many as fit in that time.
	Tries uint64 `json:"tries,omitempty"`
	GrindOptions
	// The layer is at the pool-entry level on the credit path: on the
	// pool entry Entry names, or on the pool's selected credit-path tip
	// when Entry is zero, and the reply is a LeveledReply. pool_wide is
	// gone (CO-04, D613).
}

func (h *Handler) work(w http.ResponseWriter, r *http.Request) {
	var req WorkRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	// A zero entry is the pool's selected credit-path tip.
	h.doWorkLeveled(w, r, LeveledWorkRequest{Series: req.Series, Pool: req.Pool, Level: "pool-entry", Target: req.Entry,
		Start: req.Start, Tries: req.Tries, GrindOptions: req.GrindOptions})
}

func queryHash(r *http.Request, name string) (hash.Hash, *Error) {
	h, err := hash.Parse(r.URL.Query().Get(name))
	if err != nil {
		return hash.Hash{}, badRequest("%s: %v", name, err)
	}
	return h, nil
}

func queryUint(r *http.Request, name string) (uint64, *Error) {
	v, err := strconv.ParseUint(r.URL.Query().Get(name), 10, 64)
	if err != nil {
		return 0, badRequest("%s: not a number", name)
	}
	return v, nil
}

// Holding is one unspent portion.
type Holding struct {
	TID     hash.Hash `json:"tid"`
	Index   uint32    `json:"index"`
	Address hash.Hash `json:"address"`
	Amount  uint64    `json:"amount"`
}
