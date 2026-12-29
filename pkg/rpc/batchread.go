package rpc

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The credit-path reads of batches, pool histories and layers (S8-10,
// G21.2): a batch's versions and the selected chain with their weights
// (D383), a pool's selected history with its heads and rival tips
// (D384), and the layers counted on one target at one level (D385). Each
// answers from the node's checked state and changes nothing. Every input
// is a hash, a number checked against what the series has, a level from a
// fixed list, or a page size within a ceiling, so bad input is refused
// before any read (RK13.2). They are GETs, so the view-only token reads
// them (G21.5).

// The page sizes of the reads: the default when absent, and the most one
// read answers.
const (
	DefaultChainPage   = 32
	MaxChainPage       = 256
	MaxVersionsBatches = 100
	DefaultHistoryPage = 32
	MaxHistoryPage     = 256
	MaxHistoryRivals   = 32
	MaxHistoryHeads    = 1024
	DefaultLayersPage  = 256
	MaxLayersPage      = 4096
)

func (h *Handler) batchReadRoutes() {
	h.handle("GET /v1/batches", h.batchChain)
	h.handle("GET /v1/batch/versions", h.batchVersions)
	h.handle("GET /v1/pool/history", h.poolHistory)
	h.handle("GET /v1/layers/level", h.levelLayers)
}

// pageSize reads an optional page size: def when absent, refused when 0
// or over most.
func pageSize(r *http.Request, name string, def, most int) (int, *Error) {
	if r.URL.Query().Get(name) == "" {
		return def, nil
	}
	n, e := optInt(r, name)
	if e != nil {
		return 0, e
	}
	if n < 1 || n > most {
		return 0, badRequest("%s must be 1 to %d", name, most)
	}
	return n, nil
}

// optUint reads an optional number, 0 when absent.
func optUint(r *http.Request, name string) (uint64, *Error) {
	if r.URL.Query().Get(name) == "" {
		return 0, nil
	}
	return queryUint(r, name)
}

// BatchVersion is one batch version as the batch reads show it (D383).
// Weight is weight(batch k), Layers plus Pools; From is from(batch k), the
// weight the versions are selected on (SB 7.2). The weights are left out
// for a series with one version of each batch, which selects nothing
// between versions.
type BatchVersion struct {
	Batch      uint64         `json:"batch"`
	ID         hash.Hash      `json:"batch_id"`
	Previous   hash.Hash      `json:"previous"`
	Selected   bool           `json:"selected"`
	Weight     *weight.Weight `json:"weight,omitempty"`
	Layers     *weight.Weight `json:"layers,omitempty"`
	Pools      *weight.Weight `json:"pools,omitempty"`
	From       *weight.Weight `json:"from,omitempty"`
	LayerCount int            `json:"layer_count"`
	// Release is the version's release; Batch alone stands for a batch
	// its series implies, which has none.
	Release   *series.Release `json:"release,omitempty"`
	BatchBody *series.Batch   `json:"batch_body,omitempty"`
}

func batchVersionOf(v seriesver.Version, weighed bool) BatchVersion {
	b := v.Release.Batch
	out := BatchVersion{Batch: b.Serial, ID: v.ID, Previous: b.Previous, Selected: v.Selected, LayerCount: v.LayerCount}
	if weighed {
		w, l, p, f := v.Weight, v.Layers, v.Pools, v.From
		out.Weight, out.Layers, out.Pools, out.From = &w, &l, &p, &f
	}
	if v.Released {
		r := v.Release
		out.Release = &r
	} else {
		out.BatchBody = &b
	}
	return out
}

// BatchChainReply is a page of a series' selected batch chain (D383).
type BatchChainReply struct {
	Series   hash.Hash      `json:"series"`
	Weighed  bool           `json:"weighed"`
	Versions []BatchVersion `json:"versions"`
	More     bool           `json:"more"`
}

// The chain read takes series (optional with one followed series), from
// (the first batch, default 0) and limit.
func (h *Handler) batchChain(w http.ResponseWriter, r *http.Request) {
	id, e := h.seriesParam(r)
	if e != nil {
		writeError(w, e)
		return
	}
	from, e := optUint(r, "from")
	if e != nil {
		writeError(w, e)
		return
	}
	n, e := pageSize(r, "limit", DefaultChainPage, MaxChainPage)
	if e != nil {
		writeError(w, e)
		return
	}
	vs, more, weighed, err := h.n.Engine().BatchChain(id, from, n)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	rep := BatchChainReply{Series: id, Weighed: weighed, Versions: []BatchVersion{}, More: more}
	for _, v := range vs {
		rep.Versions = append(rep.Versions, batchVersionOf(v, weighed))
	}
	writeJSON(w, rep)
}

// BatchVersionsReply lists the held versions of batches batch to
// batch+count-1, by batch and then by id (D383, S8-13).
type BatchVersionsReply struct {
	Series  hash.Hash       `json:"series"`
	Weighed bool            `json:"weighed"`
	Batches []BatchVersions `json:"batches"`
}

// BatchVersions is every held version of one batch: the selected one and
// its rivals.
type BatchVersions struct {
	Batch    uint64         `json:"batch"`
	Versions []BatchVersion `json:"versions"`
}

// The versions read takes series (optional with one followed series),
// batch, and count (batches from batch, default 1).
func (h *Handler) batchVersions(w http.ResponseWriter, r *http.Request) {
	id, e := h.seriesParam(r)
	if e != nil {
		writeError(w, e)
		return
	}
	k, e := queryUint(r, "batch")
	if e != nil {
		writeError(w, e)
		return
	}
	count, e := pageSize(r, "count", 1, MaxVersionsBatches)
	if e != nil {
		writeError(w, e)
		return
	}
	rep := BatchVersionsReply{Series: id, Batches: []BatchVersions{}}
	for i := uint64(0); i < uint64(count) && k+i >= k; i++ {
		vs, weighed, err := h.n.Engine().BatchVersions(id, k+i)
		if err != nil {
			writeError(w, classify(err))
			return
		}
		rep.Weighed = weighed
		bv := BatchVersions{Batch: k + i, Versions: []BatchVersion{}}
		for _, v := range vs {
			bv.Versions = append(bv.Versions, batchVersionOf(v, weighed))
		}
		rep.Batches = append(rep.Batches, bv)
	}
	writeJSON(w, rep)
}

// PoolHistoryReply is a page of one pool's selected history (D384).
type PoolHistoryReply struct {
	Series hash.Hash     `json:"series"`
	Pool   uint64        `json:"pool"`
	PoolID hash.Hash     `json:"pool_id"`
	Root   hash.Hash     `json:"pool_root"`
	Tip    hash.Hash     `json:"tip"`
	Height uint64        `json:"height"`
	Weight weight.Weight `json:"weight"`
	// Entries follow the anchor (after, or the pool root), oldest first;
	// OnPath is false when the anchor is not on the selected history, and
	// then none are listed.
	Entries []PoolHistoryEntry `json:"entries"`
	More    bool               `json:"more"`
	OnPath  bool               `json:"on_path"`
	Rivals  []PoolRival        `json:"rivals,omitempty"`
	Heads   []CreditHead       `json:"heads,omitempty"`
}

// PoolHistoryEntry is one pool entry of a selected history: own(p), the
// layers it counts and the history's weight up to it.
type PoolHistoryEntry struct {
	Hash     hash.Hash       `json:"hash"`
	Previous hash.Hash       `json:"previous"`
	HeadRoot hash.Hash       `json:"head_root"`
	Credits  []HistoryCredit `json:"credit_entries"`
	Own      weight.Weight   `json:"own"`
	Layers   uint32          `json:"layers"`
	Weight   weight.Weight   `json:"weight"`
}

// HistoryCredit is a credit entry a pool entry lists.
type HistoryCredit struct {
	Hash   hash.Hash `json:"hash"`
	Serial uint64    `json:"credit_serial_id"`
	Txs    int       `json:"transactions"`
}

// PoolRival is an inactive history's tip and its weight.
type PoolRival struct {
	Tip    hash.Hash     `json:"tip"`
	Weight weight.Weight `json:"weight"`
}

// CreditHead is a credit's head at the selected tip; Root says it is the
// credit's credit_root (no credit entry of it is selected).
type CreditHead struct {
	Serial uint64    `json:"credit_serial_id"`
	Head   hash.Hash `json:"head"`
	Root   bool      `json:"root"`
}

// The pool history read takes series (optional with one followed
// series), pool (its number), after (a pool entry; default the pool
// root), limit, rivals (inactive tips, default 0), and heads with
// heads_from (credits of the pool, from its heads_from-th, default 0).
func (h *Handler) poolHistory(w http.ResponseWriter, r *http.Request) {
	id, e := h.seriesParam(r)
	if e != nil {
		writeError(w, e)
		return
	}
	k, e := queryUint(r, "pool")
	if e != nil {
		writeError(w, e)
		return
	}
	s, ok := h.n.Engine().SelectedSeries(id)
	if !ok {
		writeError(w, classify(engine.ErrUnknownSeries))
		return
	}
	if k >= s.PoolCount() {
		writeError(w, badRequest("pool out of range: the series has %d pools", s.PoolCount()))
		return
	}
	var after hash.Hash
	if r.URL.Query().Has("after") {
		if after, e = queryHash(r, "after"); e != nil {
			writeError(w, e)
			return
		}
	}
	n, e := pageSize(r, "limit", DefaultHistoryPage, MaxHistoryPage)
	if e != nil {
		writeError(w, e)
		return
	}
	rivals, e := optInt(r, "rivals")
	if e == nil && rivals > MaxHistoryRivals {
		e = badRequest("rivals must be 0 to %d", MaxHistoryRivals)
	}
	if e != nil {
		writeError(w, e)
		return
	}
	heads, e := optInt(r, "heads")
	if e == nil && heads > MaxHistoryHeads {
		e = badRequest("heads must be 0 to %d", MaxHistoryHeads)
	}
	if e != nil {
		writeError(w, e)
		return
	}
	headsFrom, e := optUint(r, "heads_from")
	if e == nil && headsFrom >= s.PoolSize() {
		e = badRequest("heads_from must be below the pool size, %d", s.PoolSize())
	}
	if e != nil {
		writeError(w, e)
		return
	}
	x, err := h.n.Engine().PoolHistory(id, k, after, n, rivals, headsFrom, heads)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	writeJSON(w, poolHistoryReply(id, k, x))
}

func poolHistoryReply(id hash.Hash, k uint64, x creditpool.History) PoolHistoryReply {
	rep := PoolHistoryReply{Series: id, Pool: k, PoolID: x.Pool, Root: x.Root, Tip: x.Tip, Height: x.Height, Weight: x.Weight,
		Entries: []PoolHistoryEntry{}, More: x.More, OnPath: x.OnPath}
	for _, he := range x.Entries {
		pe := PoolHistoryEntry{Hash: he.Hash, Previous: he.Entry.Previous, HeadRoot: he.Entry.HeadRoot,
			Credits: make([]HistoryCredit, len(he.Credits)), Own: he.Own, Layers: he.Layers, Weight: he.Weight}
		for i, ce := range he.Credits {
			pe.Credits[i] = HistoryCredit{Hash: he.Entry.Credits[i], Serial: ce.Serial, Txs: len(ce.Txs)}
		}
		rep.Entries = append(rep.Entries, pe)
	}
	for _, t := range x.Rivals {
		rep.Rivals = append(rep.Rivals, PoolRival{Tip: t.Hash, Weight: t.Weight})
	}
	for _, hd := range x.Heads {
		rep.Heads = append(rep.Heads, CreditHead{Serial: hd.Serial, Head: hd.Head, Root: hd.Root})
	}
	return rep
}

// LevelLayersReply is what the node counts on one target at one level
// (D385): its weight, how many layers, and a page of their nonces in the
// order counted, from position from. With the level and target each
// nonce makes the layer.
type LevelLayersReply struct {
	Series hash.Hash     `json:"series"`
	Level  string        `json:"level"`
	Target hash.Hash     `json:"target"`
	Pool   *uint64       `json:"pool,omitempty"`
	Held   bool          `json:"held"`
	Weight weight.Weight `json:"weight"`
	Count  int           `json:"count"`
	From   int           `json:"from"`
	Nonces []uint64      `json:"nonces"`
	More   bool          `json:"more"`
}

// LayerLevels are the level names the layers read takes.
var LayerLevels = []string{engine.LevelBatch, engine.LevelPoolEntry, engine.LevelCreditEntry, engine.LevelTransaction}

// parseLayerLevel reads a level name: batch, or one grind.ParseLevel reads.
func parseLayerLevel(name string) (layer.Level, bool) {
	if name == engine.LevelBatch {
		return layer.LevelBatch, true
	}
	v, err := grind.ParseLevel(name)
	return v, err == nil
}

// The layers read takes series (optional with one followed series),
// level, target, pool (the pool the target is of; not read for a batch),
// from and limit.
func (h *Handler) levelLayers(w http.ResponseWriter, r *http.Request) {
	id, e := h.seriesParam(r)
	if e != nil {
		writeError(w, e)
		return
	}
	name := r.URL.Query().Get("level")
	v, ok := parseLayerLevel(name)
	if !ok {
		writeError(w, badRequest("level must be one of %v", LayerLevels))
		return
	}
	target, e := queryHash(r, "target")
	if e != nil {
		writeError(w, e)
		return
	}
	from, e := optInt(r, "from")
	if e != nil {
		writeError(w, e)
		return
	}
	n, e := pageSize(r, "limit", DefaultLayersPage, MaxLayersPage)
	if e != nil {
		writeError(w, e)
		return
	}
	rep := LevelLayersReply{Series: id, Level: name, Target: target, From: from}
	if name == "tx" {
		rep.Level = engine.LevelTransaction
	}
	var k uint64
	if v != layer.LevelBatch {
		if k, e = queryUint(r, "pool"); e != nil {
			writeError(w, badRequest("pool: needed below the batch level, the number of the pool the target is of"))
			return
		}
		s, ok := h.n.Engine().SelectedSeries(id)
		if !ok {
			writeError(w, classify(engine.ErrUnknownSeries))
			return
		}
		if k >= s.PoolCount() {
			writeError(w, badRequest("pool out of range: the series has %d pools", s.PoolCount()))
			return
		}
		rep.Pool = &k
	}
	x, err := h.n.Engine().LayersAt(id, k, v, target, from, n)
	if err != nil {
		writeError(w, classify(err))
		return
	}
	rep.Held, rep.Weight, rep.Count, rep.Nonces, rep.More = x.Held, x.Weight, x.Count, x.Nonces, x.More
	if rep.Nonces == nil {
		rep.Nonces = []uint64{}
	}
	writeJSON(w, rep)
}

// BatchChain reads up to limit versions of series id's selected batch
// chain from batch from (D383); a zero limit is the default.
func (c *Client) BatchChain(id hash.Hash, from uint64, limit int) (BatchChainReply, error) {
	q := url.Values{"series": {id.String()}, "from": {strconv.FormatUint(from, 10)}}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var r BatchChainReply
	return r, c.do("GET", "/v1/batches?"+q.Encode(), nil, &r)
}

// BatchVersions reads the held versions of count batches of series id
// from batch k (D383).
func (c *Client) BatchVersions(id hash.Hash, k uint64, count int) (BatchVersionsReply, error) {
	q := url.Values{"series": {id.String()}, "batch": {strconv.FormatUint(k, 10)}, "count": {strconv.Itoa(max(count, 1))}}
	var r BatchVersionsReply
	return r, c.do("GET", "/v1/batch/versions?"+q.Encode(), nil, &r)
}

// PoolHistoryQuery is what a pool history read asks for; zero fields take
// the defaults.
type PoolHistoryQuery struct {
	After     hash.Hash
	Limit     int
	Rivals    int
	Heads     int
	HeadsFrom uint64
}

// PoolHistory reads a page of pool k's selected history of series id
// (D384).
func (c *Client) PoolHistory(id hash.Hash, k uint64, pq PoolHistoryQuery) (PoolHistoryReply, error) {
	q := url.Values{"series": {id.String()}, "pool": {strconv.FormatUint(k, 10)}}
	if !pq.After.IsZero() {
		q.Set("after", pq.After.String())
	}
	if pq.Limit > 0 {
		q.Set("limit", strconv.Itoa(pq.Limit))
	}
	if pq.Rivals > 0 {
		q.Set("rivals", strconv.Itoa(pq.Rivals))
	}
	if pq.Heads > 0 {
		q.Set("heads", strconv.Itoa(pq.Heads))
		q.Set("heads_from", strconv.FormatUint(pq.HeadsFrom, 10))
	}
	var r PoolHistoryReply
	return r, c.do("GET", "/v1/pool/history?"+q.Encode(), nil, &r)
}

// LevelLayers reads what series id counts on target at level (a name in
// LayerLevels), of pool k below the batch level, with up to limit nonces
// from position from (D385).
func (c *Client) LevelLayers(id hash.Hash, level string, target hash.Hash, k uint64, from, limit int) (LevelLayersReply, error) {
	q := url.Values{"series": {id.String()}, "level": {level}, "target": {target.String()}, "from": {strconv.Itoa(from)}}
	if level != engine.LevelBatch {
		q.Set("pool", strconv.FormatUint(k, 10))
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var r LevelLayersReply
	return r, c.do("GET", "/v1/layers/level?"+q.Encode(), nil, &r)
}
