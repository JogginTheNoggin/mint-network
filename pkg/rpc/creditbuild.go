package rpc

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// The credit-path build and work writes (S8-15, with S8-10's "build a
// credit or pool entry; add layers at a level"): each goes through the
// node's builder (S8-02), which takes what it builds in through the same
// full checks as a peer's item and passes it on as a credit-path item, and
// through the node's build settings (S8-03).

func (h *Handler) creditBuildRoutes() {
	h.handle("POST /v1/build/credit", h.buildCredit)
	h.handle("POST /v1/build/pool", h.buildPool)
	h.handle("POST /v1/work/leveled", h.workLeveled)
}

// CreditBuildRequest asks the node to build credit Serial's next credit
// entry from its pending transactions.
type CreditBuildRequest struct {
	Series hash.Hash `json:"series"`
	Serial uint64    `json:"credit_serial_id"`
	// MaxTries bounds the nonces tried for the series' minimum entry
	// strength, 1 to MaxBuildTries (0: MaxBuildTries).
	MaxTries uint64 `json:"max_tries,omitempty"`
}

// PoolBuildRequest asks the node to build pool Pool's next pool entry from
// the pending credit entries that extend its selected tip's heads.
type PoolBuildRequest struct {
	Series   hash.Hash `json:"series"`
	Pool     uint64    `json:"pool"`
	MaxTries uint64    `json:"max_tries,omitempty"`
}

// BuiltReply reports a credit or pool entry the node built and took in.
type BuiltReply struct {
	// Kind is credit-entry or pool-entry.
	Kind string    `json:"kind"`
	Hash hash.Hash `json:"hash"`
	// Pool and PoolID name the pool, under the selected batch version.
	Pool   uint64    `json:"pool"`
	PoolID hash.Hash `json:"pool_id"`
	// Serial and Txs, for a credit entry: its credit and how many
	// transactions it holds.
	Serial *uint64 `json:"credit_serial_id,omitempty"`
	Txs    int     `json:"txs,omitempty"`
	// Credits, for a pool entry: how many credit entries it names.
	Credits  int  `json:"credits,omitempty"`
	Strength int  `json:"strength"`
	Known    bool `json:"known"`
	// Selected, for a pool entry: the pool's selected history now ends
	// in it (it extended the selected tip or switched to its history).
	Selected bool `json:"selected,omitempty"`
	// Switched: the pool's selected history switched, or the batch
	// versions now select another chain.
	Switched bool `json:"switched"`
}

// buildTries bounds max_tries as /v1/build does.
func buildTries(n uint64) (uint64, *Error) {
	switch {
	case n > MaxBuildTries:
		return 0, badRequest("max_tries must be at most %d", MaxBuildTries)
	case n == 0:
		return MaxBuildTries, nil
	}
	return n, nil
}

func (h *Handler) buildCredit(w http.ResponseWriter, r *http.Request) {
	var req CreditBuildRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	tries, e := buildTries(req.MaxTries)
	if e != nil {
		writeError(w, e)
		return
	}
	s, ok := h.n.Engine().SelectedSeries(req.Series)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if err := tx.CheckCredit(s, s.Credit(req.Serial)); errors.Is(err, tx.ErrWaiting) {
		writeError(w, classify(err))
		return
	} else if err != nil {
		writeError(w, badRequest("serial out of range: the series has %d credits", s.Credits()))
		return
	}
	en, res, err := h.n.BuildCredit(r.Context(), req.Series, req.Serial, tries)
	if err != nil {
		writeError(w, classifyBuild(err))
		return
	}
	eh := en.Hash(s)
	k := s.PoolOf(req.Serial)
	serial := req.Serial
	writeJSON(w, BuiltReply{
		Kind: "credit-entry", Hash: eh, Pool: k, PoolID: s.PoolID(k), Serial: &serial, Txs: len(en.Txs),
		Strength: eh.Strength(), Known: res.Results[0].Pool.Known, Switched: switched(res),
	})
}

func (h *Handler) buildPool(w http.ResponseWriter, r *http.Request) {
	var req PoolBuildRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	tries, e := buildTries(req.MaxTries)
	if e != nil {
		writeError(w, e)
		return
	}
	s, ok := h.n.Engine().SelectedSeries(req.Series)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if req.Pool >= s.PoolCount() {
		writeError(w, badRequest("pool out of range: the series has %d pools", s.PoolCount()))
		return
	}
	en, res, err := h.n.BuildPool(r.Context(), req.Series, req.Pool, tries)
	if err != nil {
		writeError(w, classifyBuild(err))
		return
	}
	ph := en.Hash(s.Hash())
	o := res.Results[0].Pool.Outcome
	writeJSON(w, BuiltReply{
		Kind: "pool-entry", Hash: ph, Pool: req.Pool, PoolID: s.PoolID(req.Pool), Credits: len(en.Credits),
		Strength: ph.Strength(), Known: res.Results[0].Pool.Known, Switched: switched(res),
		Selected: o == poolhist.Extended || o == poolhist.Switched,
	})
}

// LeveledWorkRequest asks the node to grind a layer at Level ("pool-entry",
// "credit-entry" or "transaction") on Target, an item of pool Pool it
// holds (S8-08, S8-15).
type LeveledWorkRequest struct {
	Series hash.Hash `json:"series"`
	Pool   uint64    `json:"pool"`
	Level  string    `json:"level"`
	// Target is the item to grind on. Zero (left out) is the selected tip
	// at the level (S9-27, D505): the pool's selected credit-path tip for
	// pool-entry, and credit Serial's head for credit-entry, whose pool
	// is then Serial's. A transaction layer always names its tid.
	Target hash.Hash `json:"target,omitzero"`
	Serial *uint64   `json:"credit_serial_id,omitempty"`
	Start  uint64    `json:"start,omitempty"`
	// Tries is 1 to WorkTriesFor(series); 0 with for tries as many as
	// fit in that time.
	Tries uint64 `json:"tries,omitempty"`
	GrindOptions
}

// LeveledReply reports a leveled layer the node ground and counted.
type LeveledReply struct {
	Level    string      `json:"level"`
	Target   hash.Hash   `json:"target"`
	Hash     hash.Hash   `json:"hash"`
	Strength int         `json:"strength"`
	Switched bool        `json:"switched"`
	Grind    *GrindStats `json:"grind,omitempty"`
	// StoppedOnTime: the request gave more than MaxWorkTries tries and no
	// for, and stopped on the time bound before trying them all (RED-081).
	StoppedOnTime bool `json:"stopped_on_time,omitempty"`
	// Reloading, for a batch layer only, is as in BatchLayerReply: the
	// layer made the batch versions select another chain, written to
	// node.json, and the node reloads to run it (D527).
	Reloading bool `json:"reloading,omitempty"`
}

func (h *Handler) workLeveled(w http.ResponseWriter, r *http.Request) {
	var req LeveledWorkRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	h.doWorkLeveled(w, r, req)
}

// doWorkLeveled grinds the layer req asks for; /v1/work's default comes
// here too (D504).
func (h *Handler) doWorkLeveled(w http.ResponseWriter, r *http.Request, req LeveledWorkRequest) {
	if req.Level == engine.LevelBatch {
		h.workBatchLayer(w, r, req)
		return
	}
	v, err := grind.ParseLevel(req.Level)
	if err != nil {
		writeError(w, badRequest("%v", err))
		return
	}
	s, ok := h.n.Engine().SelectedSeries(req.Series)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if req.Serial != nil && v != layer.LevelCreditEntry {
		writeError(w, badRequest("credit_serial_id goes with level credit-entry"))
		return
	}
	if req.Target.IsZero() {
		var tip hash.Hash
		var err error
		switch v {
		case layer.LevelPoolEntry:
			if req.Pool >= s.PoolCount() {
				break // refused below
			}
			_, tip, err = h.n.Engine().SelectedPoolTip(req.Series, req.Pool)
		case layer.LevelCreditEntry:
			if req.Serial == nil {
				writeError(w, badRequest("level credit-entry with no target needs credit_serial_id: the tip is that credit's head"))
				return
			}
			if *req.Serial >= s.Credits() {
				writeError(w, badRequest("serial out of range: the series has %d credits", s.Credits()))
				return
			}
			req.Pool = s.PoolOf(*req.Serial)
			_, tip, err = h.n.Engine().SelectedCreditTip(req.Series, *req.Serial)
		default:
			writeError(w, badRequest("level %s needs a target: there is no tip at that level", req.Level))
			return
		}
		if err != nil {
			writeError(w, classifyBuild(err))
			return
		}
		req.Target = tip
	}
	if req.Pool >= s.PoolCount() {
		writeError(w, badRequest("pool out of range: the series has %d pools", s.PoolCount()))
		return
	}
	if most := WorkTriesFor(s); req.Tries > most || (req.Tries == 0 && req.For == "") {
		writeError(w, badRequest("tries must be 1 to %d, or 0 with for", most))
		return
	}
	p, d, e := h.plan(engine.PoolKey{Series: req.Series, Index: req.Pool}, req.GrindOptions)
	if e != nil {
		writeError(w, e)
		return
	}
	timed := d == 0 && req.Tries > MaxWorkTries
	if timed {
		d = workTimeBound
	}
	var tried atomic.Uint64
	ctx, cancel, g := grindCtx(r, p, d, &tried)
	defer cancel()
	t0 := time.Now()
	l, res, err := h.n.WorkLeveled(ctx, req.Series, s.PoolID(req.Pool), v, req.Target, req.Start, req.Tries, g)
	stopped := timed && errors.Is(ctx.Err(), context.DeadlineExceeded)
	if err != nil {
		e := *classifyBuild(err)
		if stopped {
			e.Message += fmt.Sprintf(" (stopped after %s, the bound on a request of more than %d tries with no for)", workTimeBound, MaxWorkTries)
		}
		writeError(w, &e)
		return
	}
	lh := l.Hash(s.Hash())
	writeJSON(w, LeveledReply{
		Level: req.Level, Target: req.Target, Hash: lh, Strength: lh.Strength(), Switched: switched(res),
		Grind: stats(p, tried.Load(), t0), StoppedOnTime: stopped,
	})
}

// workBatchLayer is /v1/work/leveled at level batch (D527): a batch layer
// on the batch version req.Target names, ground here and taken in as
// POST /v1/batch/layer takes one, so it is counted, kept and passed on to
// peers. A batch layer names no pool or credit, and has no tip: the
// target is always given.
func (h *Handler) workBatchLayer(w http.ResponseWriter, r *http.Request, req LeveledWorkRequest) {
	switch {
	case req.Target.IsZero():
		writeError(w, badRequest("level batch needs a target: the batch version id (a batch has no tip)"))
		return
	case req.Pool != 0 || req.Serial != nil:
		writeError(w, badRequest("a batch layer names no pool: pool and credit_serial_id do not go with level batch"))
		return
	}
	s, ok := h.n.Engine().SelectedSeries(req.Series)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if most := WorkTriesFor(s); req.Tries > most || (req.Tries == 0 && req.For == "") {
		writeError(w, badRequest("tries must be 1 to %d, or 0 with for", most))
		return
	}
	p, d, e := h.plan(engine.PoolKey{Series: req.Series}, req.GrindOptions)
	if e != nil {
		writeError(w, e)
		return
	}
	timed := d == 0 && req.Tries > MaxWorkTries
	if timed {
		d = workTimeBound
	}
	var tried atomic.Uint64
	ctx, cancel, g := grindCtx(r, p, d, &tried)
	defer cancel()
	t0 := time.Now()
	l, res, err := h.n.WorkBatchLayer(ctx, req.Series, req.Target, req.Start, req.Tries, g)
	stopped := timed && errors.Is(ctx.Err(), context.DeadlineExceeded)
	if err != nil {
		var e Error
		switch {
		case errors.Is(err, node.ErrNotTaken):
			e = Error{Message: err.Error() + " (a target must be a batch version of the series the node holds)", Code: CodeConflict, Status: http.StatusConflict}
		case errors.Is(err, node.ErrNotKnown):
			e = Error{Message: err.Error(), Code: CodeNotFound, Status: http.StatusNotFound}
		default:
			e = *classifyBuild(err)
		}
		if stopped {
			e.Message += fmt.Sprintf(" (stopped after %s, the bound on a request of more than %d tries with no for)", workTimeBound, MaxWorkTries)
		}
		writeError(w, &e)
		return
	}
	lh := l.Hash(s.Hash())
	out := LeveledReply{
		Level: req.Level, Target: req.Target, Hash: lh, Strength: lh.Strength(), Switched: res.Switched,
		Grind: stats(p, tried.Load(), t0), StoppedOnTime: stopped,
		Reloading: res.Switched && h.reload != nil,
	}
	writeJSON(w, out)
	if out.Reloading {
		h.reload()
	}
}

// PendingBuildReply reports /v1/build's default on the credit path
// (S9-27, D503): the credit entries built, one per credit of the pool
// with pending transactions, and the pool entry naming them, if one was.
type PendingBuildReply struct {
	Credits []BuiltReply `json:"credits"`
	Pool    *BuiltReply  `json:"pool_entry,omitempty"`
}

// buildPending is /v1/build (D503; pool_wide removed in CO-04, D613). With previous and
// txs it builds a rival on the credit path instead (buildCreditOn, D522).
func (h *Handler) buildPending(w http.ResponseWriter, r *http.Request, req BuildRequest) {
	if req.Parent != "" || len(req.Txs) > 0 {
		h.buildCreditOn(w, r, req)
		return
	}
	s, ok := h.n.Engine().SelectedSeries(req.Series)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if req.Pool >= s.PoolCount() {
		writeError(w, badRequest("pool out of range: the series has %d pools", s.PoolCount()))
		return
	}
	tries := min(req.MaxTries, MaxBuildTries)
	if tries == 0 {
		tries = MaxBuildTries
	}
	b, err := h.n.BuildPending(r.Context(), req.Series, req.Pool, tries)
	if err != nil {
		writeError(w, classifyBuild(err))
		return
	}
	rep := PendingBuildReply{Credits: []BuiltReply{}}
	for i, en := range b.Credits {
		rep.Credits = append(rep.Credits, creditBuilt(s, en, b.CreditsRes[i]))
	}
	if b.Pool != nil {
		pr := poolBuilt(s, req.Pool, b.Pool, b.PoolRes)
		rep.Pool = &pr
	}
	writeJSON(w, rep)
}

// creditBuilt is the BuiltReply of credit entry en of series s.
func creditBuilt(s *series.Series, en *credit.Entry, res node.PoolsAdded) BuiltReply {
	eh := en.Hash(s)
	serial := en.Serial
	k := s.PoolOf(serial)
	return BuiltReply{
		Kind: "credit-entry", Hash: eh, Pool: k, PoolID: s.PoolID(k), Serial: &serial, Txs: len(en.Txs),
		Strength: eh.Strength(), Known: res.Results[0].Pool.Known, Switched: switched(res),
	}
}

// poolBuilt is the BuiltReply of pool entry en of pool k of series s.
func poolBuilt(s *series.Series, k uint64, en *poolentry.Entry, res node.PoolsAdded) BuiltReply {
	ph := en.Hash(s.Hash())
	o := res.Results[0].Pool.Outcome
	return BuiltReply{
		Kind: "pool-entry", Hash: ph, Pool: k, PoolID: s.PoolID(k), Credits: len(en.Credits),
		Strength: ph.Strength(), Known: res.Results[0].Pool.Known, Switched: switched(res),
		Selected: o == poolhist.Extended || o == poolhist.Switched,
	}
}

// switched reports whether taking a built item in moved a selected
// history or the selected batch chain.
func switched(res node.PoolsAdded) bool {
	if res.Switched {
		return true
	}
	for _, r := range res.Results {
		if r.Pool.Switch != nil {
			return true
		}
	}
	return false
}

// classifyBuild is classify with the builder's own outcomes: nothing to
// build, no nonce in the tries, a target not held or an item not taken,
// and a build the settings leave out.
func classifyBuild(err error) *Error {
	switch {
	case errors.Is(err, engine.ErrNothingToBuild), errors.Is(err, engine.ErrNoStrongerLayer):
		return &Error{Message: err.Error(), Code: CodeNothingPending, Status: http.StatusConflict}
	case errors.Is(err, credit.ErrNotFound), errors.Is(err, poolentry.ErrNotFound):
		return &Error{Message: err.Error() + "; more max_tries may find one", Code: CodeConflict, Status: http.StatusConflict}
	case errors.Is(err, node.ErrNotTaken):
		return &Error{Message: err.Error() + " (a target must be an item of that pool the node holds)", Code: CodeConflict, Status: http.StatusConflict}
	case errors.Is(err, nodepolicy.ErrNotBuilding):
		return &Error{Message: err.Error(), Code: CodeConflict, Status: http.StatusConflict}
	case errors.Is(err, engine.ErrParentNotHeld), errors.Is(err, engine.ErrNoClaimHeld):
		// A build on an earlier pool entry (D522): nothing held to build on.
		return &Error{Message: err.Error(), Code: CodeConflict, Status: http.StatusConflict}
	}
	return classify(err)
}

// BuildPending asks the node for /v1/build's default on the credit path:
// a credit entry for each credit of pool p.Pool with pending transactions,
// and the pool entry naming them (S9-27, D503).
func (c *Client) BuildPending(p PoolRef, maxTries uint64) (PendingBuildReply, error) {
	var r PendingBuildReply
	return r, c.do("POST", "/v1/build", BuildRequest{PoolRef: p, MaxTries: maxTries}, &r)
}

// WorkTip asks the node for /v1/work's default on the credit path: a
// layer at the pool-entry level on target, or on the pool's selected
// credit-path tip when target is zero (S9-27, D504).
func (c *Client) WorkTip(p PoolRef, target hash.Hash, start, tries uint64, o GrindOptions) (LeveledReply, error) {
	var r LeveledReply
	return r, c.do("POST", "/v1/work", WorkRequest{PoolRef: p, Entry: target, Start: start, Tries: tries, GrindOptions: o}, &r)
}

// BuildCredit asks the node to build credit serial's next credit entry
// (S8-15).
func (c *Client) BuildCredit(id hash.Hash, serial, maxTries uint64) (BuiltReply, error) {
	var r BuiltReply
	return r, c.do("POST", "/v1/build/credit", CreditBuildRequest{Series: id, Serial: serial, MaxTries: maxTries}, &r)
}

// BuildPool asks the node to build pool k's next pool entry (S8-15).
func (c *Client) BuildPool(id hash.Hash, k, maxTries uint64) (BuiltReply, error) {
	var r BuiltReply
	return r, c.do("POST", "/v1/build/pool", PoolBuildRequest{Series: id, Pool: k, MaxTries: maxTries}, &r)
}

// WorkLeveled asks the node to grind a layer at a level on a target of
// pool req.Pool (S8-15).
func (c *Client) WorkLeveled(req LeveledWorkRequest) (LeveledReply, error) {
	var r LeveledReply
	return r, c.do("POST", "/v1/work/leveled", req, &r)
}

// buildCreditOn is /v1/build on the credit path with previous and txs
// (S9-28, D522): a credit entry holding txs, all of one credit, on that
// credit's head after pool entry previous of pool Pool, and a pool entry
// on previous naming it (node.BuildCreditOn). previous is a held pool
// entry's hash, "root" for the pool root, or "before-claim:N" for the
// parent of the selected pool entry that names credit N's claim: with a
// claim as txs, a rival claim. The reply is the default build's, with the
// one credit entry and the pool entry.
func (h *Handler) buildCreditOn(w http.ResponseWriter, r *http.Request, req BuildRequest) {
	if req.Parent == "" || len(req.Txs) == 0 {
		writeError(w, badRequest("on the credit path previous and txs go together: txs of one credit, built on its head after pool entry previous (a hash, root or before-claim:N); without them the build is the default, on the selected tip from the pending transactions"))
		return
	}
	if len(req.Txs) > MaxBuildTxs {
		writeError(w, badRequest("at most %d transactions", MaxBuildTxs))
		return
	}
	s, ok := h.n.Engine().SelectedSeries(req.Series)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if req.Pool >= s.PoolCount() {
		writeError(w, badRequest("pool out of range: the series has %d pools", s.PoolCount()))
		return
	}
	txs := make([]*tx.Tx, 0, len(req.Txs))
	for i, x := range req.Txs {
		b, err := hex.DecodeString(x)
		if err != nil {
			writeError(w, badRequest("transaction %d: not hex", i))
			return
		}
		t, err := tx.Decode(b)
		if err != nil {
			writeError(w, badRequest("transaction %d: %v", i, err))
			return
		}
		if t.Credit != txs0(txs, t).Credit {
			writeError(w, badRequest("transaction %d: of another credit than transaction 0; a credit entry holds one credit's transactions", i))
			return
		}
		txs = append(txs, t)
	}
	m := txs[0].Credit
	if tx.CheckCredit(s, m) != nil || s.PoolOf(m.Serial) != req.Pool {
		writeError(w, badRequest("the transactions are of credit %d, not a credit of pool %d under the selected batch version", m.Serial, req.Pool))
		return
	}
	eng := h.n.Engine()
	pid := s.PoolID(req.Pool)
	var parent hash.Hash
	switch par := req.Parent; {
	case par == "root":
		parent = poolentry.Root(s.Hash(), pid)
	case strings.HasPrefix(par, "before-claim:"):
		serial, err := strconv.ParseUint(strings.TrimPrefix(par, "before-claim:"), 10, 64)
		if err != nil || serial != m.Serial {
			writeError(w, badRequest("previous %q: before-claim:N names the credit of the transactions, %d", par, m.Serial))
			return
		}
		ph, err := eng.BeforeClaim(req.Series, m)
		if err != nil {
			writeError(w, classifyBuild(err))
			return
		}
		parent = ph
	default:
		ph, err := hash.Parse(par)
		if err != nil {
			writeError(w, badRequest("previous %q: a pool entry hash, root or before-claim:N", par))
			return
		}
		parent = ph
	}
	b, err := h.n.BuildCreditOn(r.Context(), req.Series, m.Serial, parent, txs, req.MaxTries)
	if err != nil {
		writeError(w, classifyBuild(err))
		return
	}
	rep := PendingBuildReply{Credits: []BuiltReply{creditBuilt(s, b.Credit, b.CreditRes)}}
	pr := poolBuilt(s, req.Pool, b.Pool, b.PoolRes)
	rep.Pool = &pr
	writeJSON(w, rep)
}

// txs0 is the first of txs, or t when there is none yet.
func txs0(txs []*tx.Tx, t *tx.Tx) *tx.Tx {
	if len(txs) == 0 {
		return t
	}
	return txs[0]
}

// BuildCreditOn asks the node for a rival on the credit path (S9-28,
// D522): a credit entry holding txs, all of one credit of pool p.Pool, on
// that credit's head after pool entry parent ("root", "before-claim:N" or
// a pool entry hash), and a pool entry on parent naming it.
func (c *Client) BuildCreditOn(p PoolRef, maxTries uint64, parent string, txs []*tx.Tx) (PendingBuildReply, error) {
	req := BuildRequest{PoolRef: p, MaxTries: maxTries, Parent: parent}
	for _, t := range txs {
		req.Txs = append(req.Txs, hex.EncodeToString(t.Encode()))
	}
	var r PendingBuildReply
	return r, c.do("POST", "/v1/build", req, &r)
}
