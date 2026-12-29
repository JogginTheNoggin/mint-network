package watch

import (
	"slices"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// DefaultBuffer is how many events a subscriber may fall behind by before
// events are dropped for it.
const DefaultBuffer = 1024

// Event is one line of the watch stream. Kind says which of the optional
// fields are set.
type Event struct {
	Seq    uint64      `json:"seq"`
	Time   time.Time   `json:"time"`
	Kind   filter.Kind `json:"kind"`
	Series hash.Hash   `json:"series"`
	Pool   uint64      `json:"pool"`
	// Origin is how the item came: pushed, requested, local or stored.
	Origin string `json:"origin,omitempty"`
	// From names the peer that sent the item.
	From string `json:"from,omitempty"`
	// Tx: for tx, carried and void.
	Tx  *Tx        `json:"tx,omitempty"`
	TID *hash.Hash `json:"tid,omitempty"`
	// Missed: for missed, the stream's own notice that this many events
	// were dropped because the reader fell behind.
	Missed uint64 `json:"missed,omitempty"`
	// Grind: for grind, what a grind job did.
	Grind *grind.Event `json:"grind,omitempty"`
	// PoolID, Batch and the credit path's items (S8-11, D374): Credit for
	// credit-entry, PoolEntry for pool-entry, History for history-switch;
	// Batch names the batch version the item went to, and for
	// batch-switch the series' newly selected chain is in effect.
	PoolID    *hash.Hash        `json:"pool_id,omitempty"`
	Batch     *hash.Hash        `json:"batch,omitempty"`
	Credit    *EventCredit      `json:"credit_entry,omitempty"`
	PoolEntry *EventPoolEntry   `json:"pool_entry,omitempty"`
	History   *EventHistorySwap `json:"history,omitempty"`
	// Release: for batch, the batch release taken in (D380); Batch is its
	// batch id.
	Release *EventBatch `json:"release,omitempty"`
	// DisplacedFrom: for carried and void, the credit entry that held the
	// transaction in the history switched away from (D381).
	DisplacedFrom *hash.Hash `json:"displaced_from,omitempty"`
}

// EventBatch describes a batch release taken in: the batch's fields as a
// batch file has them, and whether it is another version than the chain
// the node runs.
type EventBatch struct {
	series.Batch
	Rival bool `json:"rival"`
}

// EventCredit describes a credit entry taken in on the credit path.
type EventCredit struct {
	Hash     hash.Hash   `json:"hash"`
	Serial   uint64      `json:"credit_serial_id"`
	Previous hash.Hash   `json:"previous"`
	TIDs     []hash.Hash `json:"tids,omitempty"`
	// Pending: kept in the pending set, not yet named by a pool entry.
	Pending bool `json:"pending"`
}

// EventPoolEntry describes a pool entry taken in on the credit path.
type EventPoolEntry struct {
	Hash     hash.Hash   `json:"hash"`
	Previous hash.Hash   `json:"previous"`
	Credits  []hash.Hash `json:"credit_entries"`
	HeadRoot hash.Hash   `json:"head_root"`
	// Outcome: extended, inactive or switched (the selected history now
	// ends in it unless inactive).
	Outcome string `json:"outcome"`
}

// EventHistorySwap describes a pool's selected history switching on the
// credit path: the pool entries no longer selected (newest first), those
// newly selected (oldest first), and the credit entries left out.
type EventHistorySwap struct {
	Fork      hash.Hash   `json:"fork"`
	Out       []hash.Hash `json:"out"`
	In        []hash.Hash `json:"in"`
	Displaced []hash.Hash `json:"displaced,omitempty"`
	// Carried and Void sort the displaced credit entries' transactions
	// that the new history does not hold too (D381); each also has its
	// own carried or void event.
	Carried []hash.Hash `json:"carried,omitempty"`
	Void    []hash.Hash `json:"void,omitempty"`
}

// Hub fans a node's kept items out to subscribers as events. It is safe
// for concurrent use.
type Hub struct {
	eng  *engine.Engine
	mu   sync.Mutex
	seq  uint64
	subs map[*Sub]bool
	// closed: Close ran, so a later subscriber is closed at once rather
	// than left waiting for events that will never come.
	closed bool
}

// Sub is one subscriber. Its events arrive on C until Close.
type Sub struct {
	C      <-chan Event
	c      chan Event
	f      filter.Filter
	hub    *Hub
	missed uint64
	closed bool
}

// NewHub returns a hub fed by n. Observing is cheap while nobody is
// subscribed.
func NewHub(n *node.Node) *Hub {
	h := &Hub{eng: n.Engine(), subs: map[*Sub]bool{}}
	n.Observe(h.observe)
	n.ObservePools(h.observePools)
	return h
}

// observePools turns a credit-path PoolEvent into watch events, one per
// thing it did: the item taken in, a history switch, a batch switch.
func (h *Hub) observePools(ev node.PoolEvent) {
	if !h.active() {
		return
	}
	s, ok := h.eng.SelectedSeries(ev.Series)
	if !ok {
		return
	}
	k, hasPool := h.eng.PoolIndexOf(ev.Series, ev.PoolID)
	pid := ev.PoolID
	base := Event{Time: time.Now().UTC(), Series: ev.Series, Pool: k}
	if !pid.IsZero() {
		base.PoolID = &pid
	}
	if !ev.Batch.IsZero() {
		b := ev.Batch
		base.Batch = &b
	}
	sub := func(kind filter.Kind) filter.Subject {
		return filter.Subject{Series: ev.Series, Hash: s.Hash(), Pool: k, HasPool: hasPool, Kind: kind}
	}
	var out []sized
	switch {
	case ev.Credit != nil:
		e := base
		e.Kind = filter.KindCreditEntry
		tids := ev.Credit.TIDs(s.Hash())
		e.Credit = &EventCredit{Hash: ev.Hash, Serial: ev.Credit.Serial, Previous: ev.Credit.Previous, TIDs: tids, Pending: ev.Pending}
		x := sub(filter.KindCreditEntry)
		x.Serials, x.TIDs = []uint64{ev.Credit.Serial}, tids
		out = append(out, sized{e: e, sub: x})
	case ev.Pool != nil:
		e := base
		e.Kind = filter.KindPoolEntry
		e.PoolEntry = &EventPoolEntry{Hash: ev.Hash, Previous: ev.Pool.Previous, Credits: ev.Pool.Credits, HeadRoot: ev.Pool.HeadRoot, Outcome: outcomeName(ev.Outcome)}
		out = append(out, sized{e: e, sub: sub(filter.KindPoolEntry)})
	}
	if sw := ev.Switch; sw != nil {
		e := base
		e.Kind = filter.KindHistorySwitch
		hs := &EventHistorySwap{Fork: sw.Fork, Out: sw.Out, In: sw.In, Carried: sw.Carried, Void: sw.Void}
		for _, c := range sw.Displaced {
			hs.Displaced = append(hs.Displaced, c.Hash(s))
		}
		e.History = hs
		out = append(out, sized{e: e, sub: sub(filter.KindHistorySwitch)})
		out = append(out, sortedEvents(s, base, sw)...)
	}
	if r := ev.Release; r != nil {
		e := base
		e.Kind = filter.KindBatch
		e.Release = &EventBatch{Batch: r.Batch, Rival: ev.Rival}
		b := r.Batch
		out = append(out, sized{e: e, match: func(f filter.Filter) bool {
			return f.MatchBatch(ev.Series, b.StartPool, b.EndPool, b.StartCredit, b.EndCredit, filter.KindBatch)
		}})
	}
	// Pending transactions a batch switch let go of: each told as void,
	// under its own credit's pool, with no credit entry displaced (S8-11,
	// D414).
	for _, t := range ev.Void {
		v := TxOf(s, t)
		e := base
		pool := v.Pool
		e.Pool, e.PoolID = s.PoolOf(v.Serial), &pool
		e.Kind, e.Tx, e.TID = filter.KindVoid, &v, &v.TID
		out = append(out, sized{e: e, sub: v.Subject(s, filter.KindVoid)})
	}
	// Pending transactions the set per credit let go of, by tid alone:
	// the set no longer holds them, so no credit or pool is named
	// (CO-12d, shared list S18).
	for _, tid := range ev.Dropped {
		e := base
		id := tid
		e.Kind, e.TID = filter.KindDropped, &id
		out = append(out, sized{e: e, sub: filter.Subject{Series: ev.Series, Hash: s.Hash(), Kind: filter.KindDropped, TIDs: []hash.Hash{tid}}})
	}
	if ev.BatchSwitch {
		e := base
		e.Kind = filter.KindBatchSwitch
		out = append(out, sized{e: e, sub: filter.Subject{Series: ev.Series, Kind: filter.KindBatchSwitch}})
	}
	h.deliver(out)
}

// sortedEvents returns a carried or void event for each displaced
// transaction the engine sorted on sw (D381), in sw's order; one the new
// history holds too (unchanged) has none.
func sortedEvents(s *series.Series, base Event, sw *poolhist.Switch) []sized {
	if len(sw.Carried) == 0 && len(sw.Void) == 0 {
		return nil
	}
	kinds := make(map[hash.Hash]filter.Kind, len(sw.Carried)+len(sw.Void))
	for _, tid := range sw.Carried {
		kinds[tid] = filter.KindCarried
	}
	for _, tid := range sw.Void {
		kinds[tid] = filter.KindVoid
	}
	var out []sized
	for _, ce := range sw.Displaced {
		ch := ce.Hash(s)
		for _, t := range ce.Txs {
			v := TxOf(s, t)
			k, ok := kinds[v.TID]
			if !ok {
				continue
			}
			e := base
			e.Kind, e.Tx, e.TID, e.DisplacedFrom = k, &v, &v.TID, &ch
			out = append(out, sized{e: e, sub: v.Subject(s, k)})
		}
	}
	return out
}

func outcomeName(o poolhist.Outcome) string {
	switch o {
	case poolhist.Extended:
		return "extended"
	case poolhist.Inactive:
		return "inactive"
	case poolhist.Switched:
		return "switched"
	}
	return "known"
}

// Subscribe returns a subscriber that receives the events f selects. A
// subscriber that falls more than buffer events behind (0: DefaultBuffer)
// loses events; Missed reports how many.
func (h *Hub) Subscribe(f filter.Filter, buffer int) *Sub {
	if buffer <= 0 {
		buffer = DefaultBuffer
	}
	c := make(chan Event, buffer)
	s := &Sub{C: c, c: c, f: f, hub: h}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		s.closed = true
		close(c)
		return s
	}
	h.subs[s] = true
	return s
}

// Missed returns how many events were dropped because the subscriber was
// behind, and resets the count.
func (s *Sub) Missed() uint64 {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	n := s.missed
	s.missed = 0
	return n
}

// Close stops the subscriber and closes C.
func (s *Sub) Close() {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	if !s.closed {
		s.closed = true
		delete(s.hub.subs, s)
		close(s.c)
	}
}

// Close closes every subscriber, as when the node stops, and every one
// that subscribes after.
func (h *Hub) Close() {
	h.mu.Lock()
	h.closed = true
	subs := make([]*Sub, 0, len(h.subs))
	for s := range h.subs {
		subs = append(subs, s)
	}
	h.mu.Unlock()
	for _, s := range subs {
		s.Close()
	}
}

// PublishGrind sends a grind job's event to the subscribers whose filter
// selects it: by kind, and by series and pool when the event names a pool
// (job-wide events, such as a job's end, name none and pass any series or
// pool filter only when it is empty). It never blocks.
func (h *Hub) PublishGrind(ev grind.Event) {
	if !h.active() {
		return
	}
	e := Event{Time: time.Now().UTC(), Kind: filter.KindGrind, Series: ev.Series, Pool: ev.Pool, Grind: &ev}
	if !ev.JobWide() {
		h.deliver([]sized{{e: e, sub: filter.Subject{Kind: filter.KindGrind, Series: ev.Series, Pool: ev.Pool, HasPool: true}}})
		return
	}
	// A job-wide event (start, waiting, end) has no pool: it passes a
	// filter on series or pools when the job can work on one of them, so
	// a watcher of one series sees its jobs start and end (GREEN-017).
	h.deliver([]sized{{e: e, match: func(f filter.Filter) bool { return jobMatches(f, ev.Scope) }}})
}

// jobMatches reports whether filter f selects a job-wide grind event of a
// job with spec s.
func jobMatches(f filter.Filter, s *grind.Spec) bool {
	if !f.WantsKind(filter.KindGrind) || len(f.Serials) > 0 || len(f.Addresses) > 0 || len(f.Policies) > 0 || len(f.TIDs) > 0 {
		return false
	}
	if s == nil {
		return f.Empty() || (len(f.Series) == 0 && len(f.Pools) == 0)
	}
	if len(f.Series) > 0 && s.Series != nil && !slices.Contains(f.Series, *s.Series) {
		return false
	}
	if len(f.Pools) > 0 && len(s.Pools) > 0 && !slices.ContainsFunc(f.Pools, func(p uint64) bool { return slices.Contains(s.Pools, p) }) {
		return false
	}
	return true
}

func (h *Hub) active() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs) > 0
}

// observe runs under the node's lock, so it does the work of turning the
// item into events only when someone listens, and never blocks. Since
// CO-12c (D619) the node reports only the pending transactions it takes;
// the pool-wide entry, layer, switch, selected and reverted events went
// with its pool-wide intake (GUI's X3 dropped them first).
func (h *Hub) observe(ev node.Event) {
	if !h.active() || ev.Tx == nil {
		return
	}
	s, ok := h.eng.Series(ev.Key.Series)
	if !ok {
		return
	}
	v := TxOf(s, ev.Tx)
	e := Event{Time: time.Now().UTC(), Series: ev.Key.Series, Pool: ev.Key.Index, Origin: originName(ev.Origin), From: ev.From}
	e.Kind, e.Tx, e.TID = filter.KindTx, &v, &v.TID
	h.deliver([]sized{{e: e, sub: v.Subject(s, filter.KindTx)}})
}

// sized pairs an event with what filters match it against.
type sized struct {
	e   Event
	sub filter.Subject
	// match, when set, decides instead of matching sub.
	match func(filter.Filter) bool
}

func (h *Hub) deliver(evs []sized) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, x := range evs {
		h.seq++
		x.e.Seq = h.seq
		for s := range h.subs {
			if x.match != nil && !x.match(s.f) || x.match == nil && !s.f.Match(x.sub) {
				continue
			}
			select {
			case s.c <- x.e:
			default:
				s.missed++
			}
		}
	}
}

func originName(o engine.Origin) string {
	switch o {
	case engine.Pushed:
		return "pushed"
	case engine.Requested:
		return "requested"
	case engine.Local:
		return "local"
	case engine.Stored:
		return "stored"
	}
	return ""
}
