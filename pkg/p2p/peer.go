package p2p

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// helloTimeout bounds the hello exchange.
const helloTimeout = 10 * time.Second

// writeTimeout bounds writing one frame.
const writeTimeout = 30 * time.Second

// callBuffer is how many reply chunks may wait for the goroutine that
// asked. A peer that sends more without the asker keeping up is
// disconnected.
const callBuffer = 1024

// beforeRegister, when set (tests only), runs after a handshake and
// before its peer is added. It is loaded atomically: a host a test left
// running may still finish a handshake while the test removes it.
var beforeRegister atomic.Pointer[func()]

var (
	errQueueFull = errors.New("send queue full")
	errSelf      = errors.New("connected to self")
	// errBelowFloor: the peer lists a feature of wire.Floors below its
	// version, or not at all (credit-items: S9-23, D498; the other four:
	// W-71, D515), and is refused at the hello. The address is
	// not marked bad and no flag is added: it is an old build, not a
	// misbehaving one, and is taken again once it upgrades.
	errBelowFloor = errors.New("peer below a feature floor")
	errDuplicate  = errors.New("already connected to this node")
	errStopping   = errors.New("shutting down")
	errNoOverlap  = errors.New("no scope in common was verified")
	errNoSlot     = errors.New("verified, but no slot is free")
	errTooMany    = errors.New("too many peers")
	errClosed     = errors.New("connection closed")
	errPaused     = errors.New("address timed out")
	errDeleted    = errors.New("deleted by the owner")
	errBlocked    = errors.New("address blocked")
	errUnlisted   = errors.New("room for unlisted connections is full")
)

// invalidItem marks an error as an invalid item: an offence, but not one
// that leaves the connection in doubt.
// invalidItem is an offence about one item; kind names the item's kind
// for the flag (G16.3, D302), "" when it has none.
type invalidItem struct {
	err  error
	kind string
}

func (e invalidItem) Error() string { return e.err.Error() }
func (e invalidItem) Unwrap() error { return e.err }

// standing is a peer's place for one of this node's scopes.
type standing struct {
	cat peers.Category
	// parts is what the peer follows of the scope; nil: all of it.
	parts []wire.Section
	// pend names the parts that stand in for a batch not known here
	// (pendingBatch, W-49): kept out of the book.
	pend  map[hash.Hash]bool
	since time.Time
}

// peer is one open connection after a successful hello.
type peer struct {
	h        *Host
	c        net.Conn
	id       string // the peer's node id, hex
	nodeID   hash.Hash
	addr     string
	key      string // the address it is tracked by
	outbound bool
	hello    wire.Hello
	// scopes is the scope list the peer's hello carries (scoped: every
	// kept peer and our own hello list FeatureScopeLists, a floor, D515;
	// scoped is still false with no list or one over wire.MaxScopeList);
	// a batch's messages go to it only when one of them covers that
	// batch (S6-12, D314).
	scopes []wire.Section5
	scoped bool
	// Every kept peer lists FeatureScope5 (a floor, D515), as our hello
	// always does: every frame after the hellos has the section form
	// byte, and a header that carries a batch goes five-field (S6-01,
	// D307). The scope5 gate that once chose the form went in CU-11.
	//
	// partPer: a credit or pool entry larger than it goes as parts of at
	// most partPer bytes, type 85 (S6-13, D337); every kept peer is at
	// wire.CreditPartsVersion (D498, D516). Fixed for the connection's
	// life, before its loops start.
	partPer int
	// join is the item whose parts are coming in, read only by the read
	// loop (S6-13, D337).
	join *partJoin
	// stats2 is set when both hellos list FeatureEntryWeights at
	// wire.CreditStatVersion: a credit or pool entry this node holds goes
	// to the peer after its stated entry weight, type 90 (S6-10, D340).
	// Fixed like partPer.
	stats2 bool
	// poolRefs, under mu, are the pools batch-of answers from the peer
	// named by number, kept until the batch is held and they are indexed
	// (S6-11, D329); at most maxPoolRefs.
	poolRefs []wire.PoolRef
	// retakeFrom and retakeN, under mu, pace the dropped versions the
	// peer's stated weights have taken again (C12.1, D330).
	retakeFrom time.Time
	retakeN    int
	// versionsWant, under mu, are the batch numbers a versions ask to
	// the peer is open or waiting for, started by a release of a dropped
	// version (C12.1b, D331), by when it was last sent or tried.
	versionsWant map[batchNum]time.Time
	// inVersions, under mu, is the batch version of the versions reply
	// release being taken now, if any (C12.1c, D333).
	inVersions hash.Hash
	// Every kept peer lists FeatureDiscovery5 (a floor, D515), as our
	// hello always does: the scope lists of direct discovery replies on
	// this link carry a form byte and may be five-field (S6-15, D319).
	// The disc5 gate went in CU-11.
	// tipsDue is set from the peer's verification until its tips go out
	// (sendTips); told, under tipMu, names the pools an item of which was
	// passed to it meanwhile: the peer is walking those already, and a
	// tip would only start the same walk again (D325).
	tipsDue atomic.Bool
	tipMu   sync.Mutex
	told    map[hash.Hash]bool
	// tipWeighed, under tipMu, names the pools a held pool entry of which
	// the peer pushed and this node weighed it for, with when, up to
	// maxTips (D510): weighed again on such a push only tipWeighAgain
	// later (D518).
	tipWeighed map[[2]hash.Hash]time.Time
	since      time.Time
	limiter    *bucket
	active     atomic.Int64 // unix nanos of the last message received

	sendq     chan wire.Message
	done      chan struct{}
	closeOnce sync.Once
	errMu     sync.Mutex
	err       error

	sent, received atomic.Uint64
	// reqs counts the requests sent to the peer in the last minute, and
	// asks the batch and layers asks among them (W-43, D313).
	reqs reqWindow
	asks reqWindow
	// sweeping is set while a weight sweep to the peer runs (sweep.go).
	sweeping atomic.Bool
	// checking is set while the weight check's sweep of the peer runs.
	checking atomic.Bool

	mu    sync.Mutex
	calls map[hash.Hash]chan wire.Message
	// pols are this node's scopes the peer was verified for, with
	// its own follow request or ping, and its category for each.
	pols map[wire.Section]*standing
	// contact is the address the peer offered in its replies, if any.
	contact string
	misses  map[wire.Section]int
	// listed is set once the peer has held a priority or backup place.
	listed bool
	// asked are the credit asks sent to the peer, by kind and hash, and
	// when (step 6b, creditask.go); answerCredit the releases it may send
	// outside its entry budget in answer, while the batch-of ask sent at
	// lastBatchAsk is fresh.
	asked  map[askKey]time.Time
	askedN [wire.AskReleases + 1]int // the asks open, by kind
	// waits are the items from the peer that wait on entries asked of
	// it, by ask, and waitN how many (ORANGE-073).
	waits map[askKey][]wire.Message
	waitN int
	// waitSet counts, by ask, the items in waits by their type and bytes
	// (retookKey), so whether one waits there already is a lookup, not a
	// scan of every body kept under the ask (RED-187, D300).
	waitSet map[askKey]map[[32]byte]int
	// waitBytes is the bytes of waits, counted under each ask (RED-177).
	waitBytes int
	// gone is set, under mu, when the peer's connection ends: nothing is
	// asked of it or kept for it after (RED-178).
	gone bool
	// deferred are the entry asks noted for the peer and not sent, as
	// another peer has them (D292), with the section to ask in.
	deferred map[askKey]wire.Section
	// answerLat is the running time this node waits for the first of an
	// answer to an entry ask from the peer, in nanoseconds (ORANGE-080).
	answerLat atomic.Int64
	// stallAt is when a walk with the peer held up by this node's wait
	// bounds (C18.2) last went on, by an answer or an ask made again, in
	// Unix nanoseconds (ORANGE-081).
	stallAt atomic.Int64
	// retook names the items taken in again from waits lately, so the
	// copies the peer sends again are not charged (ORANGE-075).
	retook map[[32]byte]time.Time
	// walk holds the rival releases from the peer that answered an ask
	// and wait for their previous batch, by that batch's id, while this
	// node walks the version back to a batch it holds (C16, rivalwalk.go).
	walk      map[hash.Hash]walked
	walkIDs   map[hash.Hash]struct{}
	walkBytes int
	lastWalk  time.Time
	// walkStopped: the walk stopped at this node's own bounds (D282).
	walkStopped  bool
	answerCredit int
	lastBatchAsk time.Time
	// answerMarks counts the marked answer releases (type 19) from the
	// peer let through on answerCredit and not yet read; answers names
	// the batches they released, so the release is taken as requested,
	// not announced (C17, D284).
	answerMarks int
	// batchAsks are the batch asks open to the peer, by request id
	// (S6-05, D309), at most maxBatchAsks.
	batchAsks map[hash.Hash]batchAsk
	// layerAsks are the layers asks open to the peer, by request id, at
	// most maxLayerAsks; layerWants the targets waiting to be asked, at
	// most maxLayerWants; layerQueued the targets waiting or open, so
	// each is asked once at a time (S6-06, D312).
	layerAsks   map[hash.Hash]*layerAsk
	layerWants  []layerWant
	layerQueued map[layerKey]struct{}
	layerRetry  bool // a pump is due after askRetry (W-43)
	// batchWait is the wait before a batch layers ask that went stale,
	// was refused or found no room is tried again, doubled each time
	// until it is answered; batchDue the ones whose retry is set
	// (C47.2, D496). versionsRot is, per series, the batch number the
	// versions check last asked of the peer (C47.1).
	batchWait   map[layerKey]time.Duration
	batchDue    map[layerKey]bool
	versionsRot map[hash.Hash]uint64
	// extAsks are the extension asks open to the peer, by request id, at
	// most maxExtAsks (S6-08, D339).
	extAsks map[hash.Hash]*extAsk
	// extWait are the next pages of pagings whose reply came before the
	// last pool entry it names was taken here, each with when it stops
	// waiting: asked once that entry is held (D346). At most maxExtAsks.
	extWait []extWaitPage
	// extHeld counts, by series and pool, the extension asks to the peer
	// waiting for room in the asks window (askExtension), so a paging held
	// there still counts as open (C43, D409).
	extHeld map[unplacedKey]int
	// weightAsks are the weight asks open to the peer, by request id, at
	// most maxWeightAsks; weighed the tips it listed with the weight it
	// stated for each, checked at its next weight reply for that pool;
	// stats the stated entry weights it sent, by entry, at most maxStats
	// (S6-09, S6-10, D340), and statQ the order they came in, so the
	// oldest goes first in O(1) (RED-198, D341).
	weightAsks map[hash.Hash]*weightAsk
	weighed    map[hash.Hash]weighedTip
	stats      map[hash.Hash]statAt
	statQ      []statKey
	answers    map[hash.Hash]time.Time
	// extras counts, by the entry asked for, the entries before it the
	// peer sent with its answer (chainAnswer, D288).
	extras map[hash.Hash]int
	// extraLast is, by the entry asked for, the last entry of the asked
	// kind taken in its chain answer, which the next must build on
	// (RED-181).
	extraLast map[hash.Hash]hash.Hash
	// later is what waits to be sent to the peer, laterBytes its bytes
	// and laterBusy whether its sender runs (sendlater.go, RED-181).
	laterMu    sync.Mutex
	later      []laterMsg
	laterBytes int
	laterBusy  bool
	// laterGen counts the times later was dropped, so a sender of an
	// older queue stops (D290).
	laterGen uint64
	// laterBatches counts, by batch id, the releases waiting in later,
	// so a pool item waits behind its own batch only (RED-190, D317).
	laterBatches map[hash.Hash]int
	// walkNoted are the credit asks noted, not sent, for the Previous of
	// a credit entry in a pool walk's answer (ORANGE-084), each with its
	// walk; made after all once the walk is held up by this node's bounds,
	// or once it ends without bringing them (C33, flushNoted).
	walkNoted map[askKey]notedAsk
	// walkEnded names the open pool walks (by request id) whose answer
	// reached history held here: a pool entry of it whose Previous is
	// held. For flushNoted only, such a walk has ended though its own ask
	// stays open until the entry it asked for is taken, which may wait on
	// a noted ask (D576). Bounded by the open pool asks.
	walkEnded map[hash.Hash]bool
	// chainSeen names the entries the peer sent in chain answers lately,
	// kept waiting,
	// so one waiting on another of them asks nothing (D288).
	chainSeen map[hash.Hash]seenAt
	// late names the asks of this peer dropped since another peer sent
	// what they asked for, with when: what it sends after under one of
	// them is a late answer, not a push (D342).
	late map[hash.Hash]lateAsk
	// wins are the chain answers kept waiting, by the entry asked for
	// (the RequestID of each), with how many items each keeps and its
	// ask's kind; winOrder holds them oldest first. redo are the asks
	// whose answers this node's wait bounds pushed out, the lowest last,
	// asked again once what is kept is taken; stalled is when the bounds
	// last did so and stallSec the section of that walk, lastChain when
	// an answer last came or an ask was made again (C18.2, D290).
	wins      map[hash.Hash]win
	winOrder  []hash.Hash
	redo      []askKey
	redoSet   map[askKey]bool
	stalled   time.Time
	stallSec  wire.Section
	lastChain time.Time
	// resumed are the asks made again from redo whose answers have not
	// ended (the entry each names is taken and its ask forgotten), at
	// most resumeWindow, each resent once if no answer comes (ORANGE-079).
	resumed []resumeAsk
}

// resumeAsk is an ask made again from redo, and whether it was resent.
type resumeAsk struct {
	k     askKey
	again bool
}

// seenAt is when an entry of a chain answer was kept waiting, and the
// entry its answer was asked for (C18.2).
type seenAt struct {
	at  time.Time
	rid hash.Hash
}

// win is one chain answer kept waiting (C18.2).
type win struct {
	n    int
	kind uint8
}

// covers reports whether the peer is verified for any part of s; with
// listedOnly, as a priority or backup peer.
func (p *peer) covers(s wire.Section, listedOnly bool) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for c, st := range p.pols {
		if listedOnly && st.cat != peers.CatPriority && st.cat != peers.CatBackup {
			continue
		}
		if st.parts == nil {
			if c.Covers(s) != wire.None {
				return true
			}
			continue
		}
		for _, part := range st.parts {
			if part.Covers(s) != wire.None {
				return true
			}
		}
	}
	return false
}

// catFor returns the best category the peer has for a scope that
// overlaps s, or unlisted.
func (p *peer) catFor(s wire.Section) peers.Category {
	p.mu.Lock()
	defer p.mu.Unlock()
	best := peers.CatUnlisted
	for c, st := range p.pols {
		if c.Covers(s) != wire.None && st.cat < best {
			best = st.cat
		}
	}
	return best
}

// standingFor returns a copy of the peer's place for scope s.
func (p *peer) standingFor(s wire.Section) (standing, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	st, ok := p.pols[s]
	if !ok {
		return standing{}, false
	}
	return *st, true
}

// policies returns this node's scopes the peer was verified for,
// sorted.
func (p *peer) policies() []wire.Section {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]wire.Section, 0, len(p.pols))
	for s := range p.pols {
		out = append(out, s)
	}
	wire.SortSections(out)
	return out
}

// verifiedList returns what the peer was verified to follow, sorted: each
// scope, or the parts of it the peer follows.
func (p *peer) verifiedList() []wire.Section {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []wire.Section
	for s, st := range p.pols {
		if st.parts == nil {
			out = append(out, s)
		} else {
			out = append(out, st.parts...)
		}
	}
	wire.SortSections(out)
	return out
}

// groups names the peer groups the peer is in, for choosing its tracking
// template.
func (p *peer) groups() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	seen := map[peers.Category]bool{}
	var out []string
	for _, st := range p.pols {
		if !seen[st.cat] {
			seen[st.cat] = true
			out = append(out, st.cat.String())
		}
	}
	if len(p.pols) == 0 {
		out = append(out, peers.CatUnlisted.String())
	}
	if p.outbound {
		out = append(out, "outbound")
	} else {
		out = append(out, "inbound")
	}
	return out
}

// bookAddr is the address the peer is known by in the book: the one
// dialled for an outbound connection, else none (an inbound peer's offered
// contact is only a candidate).
func (p *peer) bookAddr() string {
	if p.outbound {
		return p.addr
	}
	return ""
}

func (p *peer) info() PeerInfo {
	vs := p.verifiedList()
	cov := make([]string, len(vs))
	for i, s := range vs {
		cov[i] = s.String()
	}
	p.mu.Lock()
	contact := p.contact
	cats := map[string]Standing{}
	var secs []wire.Section
	for s, st := range p.pols {
		cats[s.Text()] = Standing{Category: st.cat.String(), Partial: st.parts != nil}
		secs = append(secs, s)
	}
	p.mu.Unlock()
	now := time.Now()
	for _, s := range secs {
		c := cats[s.Text()]
		c.Points = p.h.tr.Points(p.key, s.Text(), 0, now)
		cats[s.Text()] = c
	}
	return PeerInfo{
		ID: p.id, Addr: p.addr, Key: p.key, Outbound: p.outbound, Agent: p.hello.Agent,
		Release: p.hello.Release, ClaimedFeatures: p.hello.Features,
		Listen: contact, Coverage: cov, Categories: cats, Since: p.since,
		Sent: p.sent.Load(), Received: p.received.Load(),
	}
}

// wantsPool reports whether p's scope list asks for the items of the pool
// with id pid in batch bid of the series of sec: when one of its scopes
// covers that pool, fully or in part (its series, its batch, the pool, or
// one credit of it). A peer with no list gets them as before (S6-12,
// D314). Releases are not narrowed: every follower of a series, a pool
// follower too, needs the series' batches (G16.2). The scopes are fixed
// at the handshake, so no lock is needed.
func (p *peer) wantsPool(sec wire.Section, bid, pid hash.Hash) bool {
	if !p.scoped {
		return true
	}
	return wire.Section5{Depth: 4, Issuer: sec.Issuer, Series: sec.Series, Batch: bid, Pool: pid}.CoveredBy(p.scopes)
}

// scopeList is this node's scope list for its hello: its coverage in the
// five-field form (a followed pool with the batch holding it, a whole
// batch as one scope), or none when that is more than wire.MaxScopeList
// or a pool's batch is not known yet; a peer then serves it as now
// (S6-12, D314). Batches are joined before the limit is checked, so a
// node following a few large batches still sends its list (W-50, D325).
// The list is worked out once and kept, the coverage being fixed for the
// host's life; a list not yet known is worked out again next time.
func (h *Host) scopeList() ([]wire.Section5, bool) {
	h.scopeMu.Lock()
	defer h.scopeMu.Unlock()
	if h.scopeDone {
		return h.scopeKept, h.scopeKept != nil
	}
	if len(h.coverage) == 0 {
		return nil, false
	}
	ss, ok := h.sections5(h.coverage)
	if !ok {
		return nil, false // a batch not known yet: try again next hello
	}
	ss = h.joinBatches(ss)
	h.scopeDone = true
	if len(ss) > wire.MaxScopeList {
		return nil, false
	}
	h.scopeKept = ss
	return ss, true
}

// sections5 returns ss in the five-field form, each pool with the batch
// holding it, or false when a pool's batch is not known here.
func (h *Host) sections5(ss []wire.Section) ([]wire.Section5, bool) {
	out := make([]wire.Section5, 0, len(ss))
	for _, s := range ss {
		var batch hash.Hash
		if s.Depth >= 3 {
			hd, ok := h.n.Engine().Versions(s.Series)
			if !ok {
				return nil, false
			}
			if batch, ok = hd.BatchOf(s.Pool); !ok {
				return nil, false
			}
		}
		out = append(out, s.To5(batch))
	}
	return out, true
}

// ownHello is the hello this node sends: its release (unless hidden or
// not a valid release string) and its features (D186). The self-check
// probe of a port mapping sends its own, without either.
func (h *Host) ownHello() wire.Hello {
	hl := wire.Hello{Protocol: Protocol, NodeID: h.id, Agent: h.cfg.Agent, Features: h.features()}
	if r := node.RunningRelease().Version; !h.cfg.HideRelease && wire.ValidRelease(r) {
		hl.Release = r
	}
	// Our hello always lists FeatureScopeLists (D515; CU-11), so the list
	// goes whenever there is one.
	if ss, ok := h.scopeList(); ok {
		hl.Ext = append(hl.Ext, wire.Ext{Tag: wire.ExtScopeList, Value: wire.EncodeScopeList(ss)})
	}
	if h.cfg.editHello != nil {
		h.cfg.editHello(&hl)
	}
	return hl
}

func (p *peer) short() string { return p.nodeID.Short() }

// close ends the connection. It never takes the host's lock, so it may be
// called with it held.
func (p *peer) close(err error) {
	p.closeOnce.Do(func() {
		p.errMu.Lock()
		p.err = err
		p.errMu.Unlock()
		close(p.done)
		p.c.Close()
	})
}

func (p *peer) closeErr() error {
	p.errMu.Lock()
	defer p.errMu.Unlock()
	return p.err
}

func (p *peer) closed() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// send queues m without waiting. A peer whose queue is full is too far
// behind and is disconnected.
func (p *peer) send(m wire.Message) {
	select {
	case <-p.done:
	case p.sendq <- m:
	default:
		p.close(errQueueFull)
	}
}

func (p *peer) writeLoop() {
	w := bufio.NewWriter(p.c)
	for {
		var m wire.Message
		select {
		case <-p.done:
			return
		case m = <-p.sendq:
		}
		// A release always goes as a batch push, type 84: every kept peer
		// is at the credit-items floor (D498), so no 14 or 19 is written
		// (S9-23, retire plan step 2; S6-02, D328).
		m = wire.AsBatch(m)
		ms := []wire.Message{m}
		if p.partPer > 0 && wire.Partable(m.Type) && len(m.Body) > p.partPer {
			// Too large for one frame here: its parts, one after another
			// with nothing between them (S6-13, D337).
			ms = wire.SplitCreditItem(m, p.partPer)
		} else if p.stats2 && (m.Type == wire.TypeCreditEntry || m.Type == wire.TypePoolEntry) {
			// Whole, with its stated entry weight (S6-10, D340), when the
			// wrapped item still fits one frame; else it goes plain, with no
			// stat (W-56, D342): the size checks above saw the plain item.
			if sm, ok := p.h.statedItemOnce(m); ok && (len(sm.Body) <= frameLimit-(wire.MaxFrame-maxWhole) || len(sm.EncodeFor(true)) <= frameLimit) {
				ms[0] = sm
			} else if ok {
				p.h.statedPlain.Add(1)
			}
		}
		for _, m := range ms {
			p.c.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := wire.WriteFrameFor(w, m, true); err != nil {
				p.close(fmt.Errorf("write: %w", err))
				return
			}
		}
		p.sent.Add(1)
		if len(p.sendq) == 0 {
			if err := w.Flush(); err != nil {
				p.close(fmt.Errorf("write: %w", err))
				return
			}
		}
	}
}

// runConn runs a connection until it closes.
func (h *Host) runConn(c net.Conn, outbound bool, addr string) error {
	return h.runConnNotify(c, outbound, addr, nil)
}

// runInbound runs an accepted connection, counted among those still
// saying hello until its handshake ends (RED-100).
func (h *Host) runInbound(c net.Conn) {
	h.runConnHello(c, false, c.RemoteAddr().String(), nil, func() { h.helloing.Add(-1) })
}

// runConnNotify runs a connection until it closes, reporting the hello's
// outcome on ready if it is set.
func (h *Host) runConnNotify(c net.Conn, outbound bool, addr string, ready chan error) error {
	return h.runConnHello(c, outbound, addr, ready, nil)
}

// runConnHello is runConnNotify, calling helloDone, when set, as soon as
// the handshake ends either way.
func (h *Host) runConnHello(c net.Conn, outbound bool, addr string, ready chan error, helloDone func()) error {
	var once sync.Once
	notify := func(err error) {
		once.Do(func() {
			if ready != nil {
				ready <- err
			}
		})
	}
	p, err := h.handshake(c, outbound, addr)
	if helloDone != nil {
		helloDone()
	}
	if err != nil {
		c.Close()
		notify(err)
		return err
	}
	h.log.Info("connected", "peer", p.short(), "addr", addr, "outbound", outbound)
	go p.writeLoop()
	// The newest releases this node knows, so the peer's parts open too
	// (D168).
	sent := h.sendReleases(p)
	// The hello proves nothing about what the peer follows: ask it.
	go func() {
		err := h.verifyPeer(p)
		if err != nil {
			p.close(err)
		} else {
			// The releases taken while p was verified, which neither the
			// connect's releases nor Announce sent it (D536).
			h.sendReleasesSince(p, sent)
			// Each pool's tip, so the peer catches up (S6-20), once the
			// connect's own traffic is out (tipDelay).
			p.tipsDue.Store(true)
			// Sent from a goroutine the host waits for on Close, so no
			// send runs past the host's life (the race the C46 joins
			// showed under -race, when a test put a package-wide maxTips back).
			time.AfterFunc(tipDelay, func() {
				h.spawn(func() {
					if !p.closed() {
						h.sendTips(p)
					}
				})
			})
		}
		notify(err)
	}()
	err = h.readLoop(p)
	notify(err)
	p.close(err)
	if p.outbound {
		h.book.Unverify(p.addr)
	}
	h.mu.Lock()
	if h.peers[p.id] == p {
		delete(h.peers, p.id)
	}
	h.mu.Unlock()
	p.mu.Lock()
	p.leaveLocked() // waiting bytes go back to the node (RED-177, RED-178)
	// The entry asks it had are handed on now, not on the next tick of
	// the ask timer (ORANGE-080).
	defer h.handOn(time.Now())
	for id, ch := range p.calls {
		close(ch)
		delete(p.calls, id)
	}
	freed := make([]wire.Section, 0, len(p.pols))
	for s, st := range p.pols {
		if st.cat == peers.CatPriority || st.cat == peers.CatBackup {
			freed = append(freed, s)
		}
	}
	p.mu.Unlock()
	h.tr.Connection(p.key, "closed", time.Now())
	h.log.Info("disconnected", "peer", p.short(), "err", p.closeErr())
	// A freed slot is filled at once from the peers waiting as candidates.
	if len(freed) > 0 && h.ctx.Err() == nil {
		for _, s := range freed {
			h.review(s)
		}
	}
	return p.closeErr()
}

// handshake exchanges hellos and registers the peer.
func (h *Host) handshake(c net.Conn, outbound bool, addr string) (*peer, error) {
	c.SetDeadline(time.Now().Add(helloTimeout))
	mine := h.ownHello()
	// Write and read at the same time, so neither side waits on the other.
	werr := make(chan error, 1)
	go func() {
		werr <- wire.WriteFrame(c, wire.Message{Header: wire.Header{Type: wire.TypeHello}, Body: mine.Encode()})
	}()
	r := bufio.NewReader(c)
	m, _, err := wire.ReadFrame(r, wire.MaxHelloFrame)
	if err != nil {
		return nil, fmt.Errorf("hello: %w", err)
	}
	if err := <-werr; err != nil {
		return nil, fmt.Errorf("hello: %w", err)
	}
	if m.Type != wire.TypeHello {
		return nil, fmt.Errorf("%w: expected a hello, got %s", wire.ErrMalformed, m.Type)
	}
	theirs, err := wire.DecodeHello(m.Body)
	if err != nil {
		return nil, err
	}
	// Only the scope list is read from the extensions (D314), into the
	// peer's scopes below; nothing else a peer put there is kept for the
	// life of the connection (ORANGE-043's proposal, D190).
	// Our hello always lists FeatureScopeLists (D515; CU-11).
	scopes, scoped := wire.ScopeListOf(theirs) // S6-12, D314
	theirs.Ext = nil
	if theirs.Protocol < 1 {
		return nil, fmt.Errorf("protocol %d not spoken", theirs.Protocol)
	}
	if theirs.NodeID == h.id {
		if !outbound {
			h.sawSelfProbe(theirs.Agent)
		}
		return nil, errSelf
	}
	// A peer below a feature floor is refused here, never kept and half
	// served. Below the credit-items floor it would look healthy while no
	// release reached it, since releases go only as type 84 (S9-23,
	// retire plan step 2, Black R44 D note 1, White W-52, D498); without
	// scope5, discovery5 or scope-lists it would need a path that was
	// dropped (W-71, D515; layers-by-arrival was retired, D604). It is told by the
	// closed connection and the log line; no bad mark, no flag.
	if f, below := wire.BelowFloor(theirs.Features); below {
		h.log.Info("peer refused at the hello", "peer", theirs.NodeID.Short(), "addr", addr, "outbound", outbound,
			"reason", fmt.Sprintf("peer below %s %d: upgrade", f.Name, f.Ver))
		return nil, fmt.Errorf("%w: %s %d", errBelowFloor, f.Name, f.Ver)
	}
	c.SetDeadline(time.Time{})
	p := &peer{
		h: h, c: &bufConn{Conn: c, r: r}, id: theirs.NodeID.String(), nodeID: theirs.NodeID,
		addr: addr, key: h.tr.Key(c.RemoteAddr().String()), outbound: outbound, hello: theirs, since: time.Now(),
		partPer: partsPer(h.cfg.PartsOver),
		stats2:  wire.Has(mine.Features, wire.FeatureEntryWeights, wire.CreditStatVersion) && wire.Has(theirs.Features, wire.FeatureEntryWeights, wire.CreditStatVersion),
		sendq:   make(chan wire.Message, h.cfg.QueueSize), done: make(chan struct{}),
		calls: map[hash.Hash]chan wire.Message{}, pols: map[wire.Section]*standing{},
		misses: map[wire.Section]int{}, limiter: newBucket(h.cfg.RequestRate, time.Now()),
	}
	p.scopes, p.scoped = scopes, scoped
	p.active.Store(time.Now().UnixNano())
	h.tr.Connection(p.key, "opened", time.Now())
	if f := beforeRegister.Load(); f != nil {
		(*f)()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ctx != nil && h.ctx.Err() != nil {
		// Run has stopped, or is stopping: it closes every peer it holds
		// once, under h.mu, after ctx is done. A handshake that ends after
		// that would hold a peer nothing closes, and Run would wait for it
		// forever (ORANGE-061).
		return nil, errStopping
	}
	if old, ok := h.peers[p.id]; ok {
		// Both ends connected to each other at once. Both keep the
		// connection dialled by the node with the lower id, so they agree.
		if keepNew(h.id, p, old) {
			old.close(errDuplicate)
		} else {
			return nil, errDuplicate
		}
	} else if h.fullLocked(p.outbound) {
		return nil, errTooMany
	}
	h.peers[p.id] = p
	return p, nil
}

// keepNew decides between two connections to the same node.
func keepNew(self hash.Hash, nw, old *peer) bool {
	dialer := func(p *peer) hash.Hash {
		if p.outbound {
			return self
		}
		return p.nodeID
	}
	dn, do := dialer(nw), dialer(old)
	if dn == do {
		return true // the same side redialled; the old one is stale
	}
	low := self
	if p := nw.nodeID; p.Less(low) {
		low = p
	}
	return dn == low
}

// bufConn reads through the reader that read the hello, so no bytes that
// arrived with it are lost.
type bufConn struct {
	net.Conn
	r *bufio.Reader
}

func (b *bufConn) Read(p []byte) (int, error) { return b.r.Read(p) }

func (h *Host) readLoop(p *peer) error {
	r := bufio.NewReader(p.c)
	defer func() { h.endJoin(p.join) }() // an item's parts (S6-13, RED-197)
	deadline := false
	for {
		// While an item's parts come in, the next must come in time for
		// PartsMinRate, or the connection ends (RED-197, D338).
		if p.join != nil {
			p.c.SetReadDeadline(h.readBy(p.join, p.partPer))
			deadline = true
		} else if deadline {
			p.c.SetReadDeadline(time.Time{})
			deadline = false
		}
		m, n, err := wire.ReadFrameFor(r, wire.MaxFrame, true)
		if err != nil {
			if p.closed() {
				return p.closeErr()
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() && p.join != nil {
				// Cut for its rate: its next try keeps half (C27 (4)).
				rate := p.join.rate
				h.cutJoin(p, p.join)
				return fmt.Errorf("an item sent in parts came slower than %d bytes a second", rate)
			}
			return err
		}
		p.received.Add(1)
		p.active.Store(time.Now().UnixNano())
		if h.log.Enabled(context.Background(), slog.LevelDebug) {
			// Only the type and size: never a payload a peer chose. At
			// most debugReceivedPerSecond lines a second, so a flood of
			// messages cannot stall the read loops on the log.
			ok, dropped := h.recvLines.allow(time.Now(), debugReceivedPerSecond)
			if dropped > 0 {
				h.log.Debug("received lines dropped", "lines", dropped)
			}
			if ok {
				h.log.Debug("received", "peer", p.short(), "type", m.Type.String(), "bytes", n)
			}
		}
		if m.Type == wire.TypeCreditPart || p.join != nil {
			whole, size, err := h.joinPart(p, m)
			if err != nil {
				h.misbehave(p, err)
				return p.closeErr()
			}
			if whole == nil {
				continue // more parts to come
			}
			m, n = *whole, size
		}
		if err := h.dispatch(p, m, n); err != nil {
			h.misbehave(p, err)
			return p.closeErr()
		}
	}
}

// budgetKind is the budget a message counts against.
func budgetKind(t wire.Type) string {
	switch {
	case t == wire.TypeTx:
		return tracking.KindTx
	case t.IsRelease():
		return tracking.KindEntry
	case t == wire.TypeLeveled:
		return tracking.KindLayer
	case t.IsCreditItem():
		return tracking.KindEntry
	case t.IsDiscovery() || t.IsBounty():
		return tracking.KindDiscovery
	}
	return tracking.KindRequest
}

// dispatch runs the cheap checks on one message and queues it by the
// sender's category; replies to this node's own requests go straight to
// the request. An error disconnects the peer.
func (h *Host) dispatch(p *peer, m wire.Message, size int) error {
	now := time.Now()
	h.tr.Message(p.key, m.Type.String(), size, now)
	var stated *wire.StatedItem
	if m.Type == wire.TypeStatedItem {
		// A credit or pool entry with its sender's stated entry weight:
		// the item is taken as its own type, and the stat goes with it to
		// the inbox, kept only once the item is taken there (S6-10, D340;
		// RED-198, D341). From a peer this node did not agree them with,
		// it is ignored like an unknown type.
		if !p.stats2 {
			return nil
		}
		s, err := wire.DecodeStatedItem(m.Body)
		if err != nil {
			return err
		}
		m.Type, m.Body, stated = s.Type, s.Body, &s
	}
	if m.Type.IsRelease() {
		// Types 14 and 19 are no longer taken from the wire (the retire
		// plan's step 3, D516): every kept peer is at the credit-items
		// floor and sends releases only as type 84 (D498, D499). They are
		// ignored like an unknown type, never an offence; their numbers
		// are never reused.
		return nil
	}
	if m.Type == wire.TypeBatch {
		// A batch push is taken as the release type it stands for: 14
		// pushed, 19 in answer (S6-02, D328), the node's own in-memory
		// forms from here on.
		var err error
		var refs []wire.PoolRef
		if m, refs, err = wire.FromBatch(m); err != nil {
			return err
		}
		p.notePoolRefs(refs) // the pools a batch-of answer names (S6-11, D329)
	}
	switch {
	case m.Type == wire.TypeHello:
		return fmt.Errorf("%w: second hello", wire.ErrMalformed)
	case m.Type.IsDiscoveryReply():
		return h.routeReply(p, m)
	case m.Type.IsBounty() && h.cfg.Bounty == nil:
		// The market is off here: its messages are ignored like unknown
		// types (D196).
		return nil
	case !m.Type.IsDiscovery() && !isPushed(m.Type) && !m.Type.IsRelease() && !m.Type.IsBounty() && !m.Type.IsCreditItem() && !m.Type.IsCreditAsk() && !m.Type.IsBatchAsk() && !m.Type.IsLayersAsk() && !m.Type.IsExtension() && !m.Type.IsWeightAsk():
		// Unknown types are ignored, so later versions can add messages.
		// The removed pool-wide types (11 to 13, 20 to 28, 40 to 54) are
		// ignored here the same way (CO-02, D596); their numbers are
		// never reused (D516).
		return nil
	}
	if m.Type == wire.TypeBatchReply && p.claimBatchAsk(m.RequestID) {
		// The first reply to this node's own batch ask: not charged (C21,
		// as C15); a second with the same id is (Black's R35 D note).
	} else if m.Type == wire.TypeLayersReply && p.claimLayerAsk(m.RequestID) {
		// The first reply to this node's own layers ask (D312): the same.
	} else if m.Type == wire.TypeExtensionReply && p.claimExtAsk(m.RequestID) {
		// The first reply to this node's own extension ask (D339): the same.
	} else if m.Type == wire.TypeWeightReply && p.claimWeightAsk(m.RequestID) {
		// The first reply to this node's own weight ask (D340): the same.
	} else if m.Type.IsCreditItem() {
		// Spent in handleCreditItem, only for an item that was not news
		// (ORANGE-072); over it, dropped here. An item of an extension
		// this node asked for is requested data, never dropped for the
		// budget (S6-08, D339; bounded by extMaxItems an ask).
		if !p.extOpen(m.RequestID) && !h.tr.Within(p.key, budgetKind(m.Type), now) {
			return nil
		}
	} else if !m.Type.IsRelease() || !p.takeAnswerCredit(now, m.Type == wire.TypeAnswerRelease) {
		// (A release in answer to this node's own batch-of ask is not
		// charged: C15, D278. One marked as an answer is noted, so it is
		// taken as requested: C17, D284.)
		ok, act := h.tr.Budget(p.key, budgetKind(m.Type), now)
		if err := h.act(p, act); err != nil {
			return err
		}
		if !ok {
			return nil // over budget: dropped
		}
	}
	j := job{p: p, m: m, size: size}
	if stated != nil && m.Type.IsCreditItem() {
		j.stat = &stated.Stat
	}
	if !h.inbox.put(p.catFor(m.Section), j) {
		h.logDrops(now)
	}
	return nil
}

// logDrops logs, at most once a minute, how many messages each inbox
// queue dropped as full (ORANGE-072 P3, D278).
func (h *Host) logDrops(now time.Time) {
	last := h.dropLog.Load()
	if now.UnixNano()-last < int64(time.Minute) || !h.dropLog.CompareAndSwap(last, now.UnixNano()) {
		return
	}
	d := h.inbox.takeDrops()
	h.log.Warn("inbox full: messages dropped", "priority", d[peers.CatPriority], "backup", d[peers.CatBackup],
		"candidate", d[peers.CatCandidate], "unlisted", d[peers.CatUnlisted])
}

// isPushed reports whether t is the one item pushed unasked outside the
// credit path's own types: a pending transaction (10). The pool-wide
// entry, layer and notice (11 to 13) are unknown types since CO-02.
func isPushed(t wire.Type) bool {
	return t == wire.TypeTx
}

// handle takes in one queued message. An error is an offence or
// disconnects the peer (see misbehave).
func (h *Host) handle(p *peer, m wire.Message, size int, st *wire.EntryStat) error {
	switch {
	case m.Type.IsRelease():
		return h.handleRelease(p, m)
	case m.Type.IsCreditItem():
		return h.handleCreditItem(p, m, st)
	case m.Type.IsCreditAsk():
		return h.handleCreditAsk(p, m)
	case m.Type == wire.TypeBatchAsk:
		return h.handleBatchAsk(p, m)
	case m.Type == wire.TypeBatchReply:
		return h.handleBatchReply(p, m)
	case m.Type == wire.TypeLayersAsk:
		return h.handleLayersAsk(p, m)
	case m.Type == wire.TypeLayersReply:
		return h.handleLayersReply(p, m)
	case m.Type == wire.TypeExtensionAsk:
		return h.handleExtensionAsk(p, m)
	case m.Type == wire.TypeExtensionReply:
		return h.handleExtensionReply(p, m)
	case m.Type == wire.TypeWeightAsk:
		return h.handleWeightAsk(p, m)
	case m.Type == wire.TypeWeightReply:
		return h.handleWeightReply(p, m)
	case m.Type.IsBounty():
		return h.handleBounty(p, m)
	case isPushed(m.Type):
		if pi := h.poolFor(m.Section); pi != nil && size > 0 {
			h.tr.Cost(p.key, pi.section.Text(), 0, size, false, time.Now())
		}
		return h.handlePushed(p, m)
	case m.Type.IsDiscovery():
		return h.discovery(p, m)
	}
	return nil
}

// misbehave turns an error from a peer's message into what happens to the
// peer: an invalid item is a flag, a malformed message a flag and the end
// of the connection, anything else the end of the connection.
func (h *Host) misbehave(p *peer, err error) {
	now := time.Now()
	var inv invalidItem
	switch {
	case errors.As(err, &inv):
		h.log.Warn("invalid item", "peer", p.short(), "err", err)
		if e := h.act(p, h.tr.OffendKind(p.key, tracking.InvalidItem, inv.kind, err.Error(), now)); e != nil {
			p.close(e)
		}
		return
	case errors.Is(err, wire.ErrBadExtras):
		// A bad release, features or extensions list ends the connection
		// only, with no lasting offence (D186 term 4).
		h.log.Debug("bad extras", "peer", p.short(), "err", err)
	case errors.Is(err, wire.ErrMalformed):
		if e := h.act(p, h.tr.Offend(p.key, tracking.InvalidMessage, err.Error(), now)); e != nil {
			err = e
		}
	}
	p.close(err)
}

// act carries out an offence's action on every connection from the
// peer's address, and returns the error that closes them, or nil.
func (h *Host) act(p *peer, a tracking.Action) error {
	var err error
	switch a {
	case tracking.None:
		return nil
	case tracking.TimeOut:
		err = errPaused
	case tracking.Block:
		err = errBlocked
	}
	h.mu.Lock()
	var same []*peer
	for _, o := range h.peers {
		if o.key == p.key {
			same = append(same, o)
		}
	}
	h.mu.Unlock()
	if a == tracking.TimeOut {
		// The peer keeps its categories while it is paused.
		held := map[string]string{}
		for _, o := range same {
			o.mu.Lock()
			for s, st := range o.pols {
				held[s.Text()] = st.cat.String()
			}
			o.mu.Unlock()
		}
		h.tr.Hold(p.key, held, time.Now())
	}
	h.log.Warn("peer offence", "peer", p.short(), "key", p.key, "err", err)
	for _, o := range same {
		o.close(err)
	}
	return err
}

// nonce returns a random request nonce.
func nonce() uint64 {
	var b [8]byte
	rand.Read(b[:])
	return binary.BigEndian.Uint64(b[:])
}

// bucket is a token bucket: rate requests a minute, bursting to rate.
type bucket struct {
	mu     sync.Mutex
	rate   float64
	tokens float64
	last   time.Time
}

func newBucket(perMinute int, now time.Time) *bucket {
	return &bucket{rate: float64(perMinute), tokens: float64(perMinute), last: now}
}

// take spends a token, reporting false when there is none.
func (b *bucket) take(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tokens += now.Sub(b.last).Minutes() * b.rate
	if b.tokens > b.rate {
		b.tokens = b.rate
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
