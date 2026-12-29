package p2p

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Credit items in parts (S6-13, D337; wire/creditpart.go). A credit or
// pool entry larger than PartsOver goes to a peer at CreditPartsVersion
// as its parts, written one after another by the write loop, so nothing
// comes between them; the read loop joins them and dispatches the item as
// if it had come whole, with the header it was sent with. Every kept peer
// is at that version (the credit-items floor, D498, D516).

// partsPer is the most data bytes one part carries: PartsOver (at most
// what one frame holds whole), so an item that fits one frame still goes
// whole.
func partsPer(partsOver int) int {
	if partsOver <= 0 || partsOver > maxWhole {
		partsOver = maxWhole
	}
	return partsOver
}

// partJoin is an item whose parts are coming in: its header, kind and
// total, and the bytes so far. It holds only what has come, never what
// total declares (RED-100): up to joinInMemory bytes in memory, the rest
// in a file in the parts directory, as a requested large entry's parts
// are (RED-022, D123). What it holds counts against the bounds of
// partJoins, and only a peer verified for its section (or the peer of
// the ask it answers) may put it on disk (RED-197, C27, D338). When it
// cannot be kept the item is let go: its later parts are still checked
// and charged, but not kept, and it is not taken.
type partJoin struct {
	header   wire.Header
	kind     wire.Type
	total    uint64
	got      uint64
	buf      []byte
	f        *os.File
	letGo    bool
	rng      string        // the sender's address range, for its share
	verified bool          // the sender is verified for the section
	answer   bool          // it answers an open ask of this node's
	big      bool          // it holds its range's over-share slot (C27.1)
	disk     uint64        // bytes in its file, counted in partJoins.disk
	evict    atomic.Bool   // let go for a join that needs the disk (C27.1 (b))
	counted  bool          // its bytes count in partJoins.all and per
	start    time.Time     // when the first part came
	paused   time.Duration // this node's own pauses, not the peer's time
	rate     uint64        // the average it must keep, bytes a second
	grace    time.Duration // before the rate counts
	cut      string        // its key in partJoins.cuts
	mem      uint64        // bytes in buf counted in partJoins.mem
	held     uint64        // bytes counted in partJoins.all and per
	// seen and idle, under partJoins.mu, are the bytes taken and the
	// paused time as of the last take: its average rate for the reserve
	// (C27.2).
	seen uint64
	idle time.Duration
	// win and was are two marks of seen and idle, a rateWindow or more
	// apart, rolled on a take: the rate for the reserve is over the time
	// since was, so a burst long past does not keep a trickle fast (D344).
	win, was rateMark
}

// rateMark is a join's bytes taken and paused time at a time.
type rateMark struct {
	at   time.Time
	seen uint64
	idle time.Duration
}

// rateWindow is the least span of the recent rate the reserve compares
// joins on (C27.2, D344): a join's rate is over the last one to two
// windows, or its whole time while younger. A var for tests.
var rateWindow = 10 * time.Second

// frameLimit is the largest frame written: wire.MaxFrame. An item too
// large for it goes in parts (every kept peer is at the parts version
// since the credit-items floor, D498; W-53's leaving out for a peer below
// it went with the retire plan's step 3, D516). A var for tests.
var frameLimit = wire.MaxFrame

// joinInMemory is the most of an item's parts held in memory; past it
// they go to a file. A var for tests.
var joinInMemory = maxWhole

// partsGrace is how long an item in parts may come before PartsMinRate
// counts; partsRecheck is how often room is looked for once a pushed item
// was let go for want of it; budgetPoll is how often a join over its
// sender's budget looks for room in it. Vars for tests.
var (
	partsGrace   = 30 * time.Second
	partsRecheck = 5 * time.Second
	budgetPoll   = 50 * time.Millisecond
)

// minPartsPushed is the least Config.PartsPushed: four frames.
const minPartsPushed = 4 * wire.MaxFrame

// maxRateCuts bounds how often the rate an item must keep is halved (and
// its grace doubled) for its cuts: 1/1024 of PartsMinRate at most.
const maxRateCuts = 10

// maxCutsKept bounds the items whose cuts are remembered; past it they
// are forgotten, all at once.
const maxCutsKept = 4096

var (
	errPartsBound  = errors.New("the bound on items coming in parts unasked is reached")
	errPartsMemory = errors.New("the memory for items coming in parts is full")
	// errPartsUnverified: past memory, from a peer not verified for the
	// item's section.
	errPartsUnverified = errors.New("the sender is not verified for the section, so its parts are not put on disk")
	errPartsAgain      = errors.New("reconnecting for the tips of an item let go for want of room")
)

// lostPush is a peer whose pushed item was let go for want of room, and
// the address to dial it again at ("" if it gave none).
type lostPush struct {
	p    *peer
	addr string
}

// partJoins counts what all joins hold, holds the one over-share slot,
// remembers the cuts of each item for its rate, and the peers whose
// pushed item was let go for want of room, to be connected again once
// there is room so their catch-up sends the tips again (C26, C27, D338).
type partJoins struct {
	mu    sync.Mutex
	mem   uint64               // bytes in memory, all joins
	all   uint64               // bytes of pushed joins under their share
	per   map[string]uint64    // all, by address range
	big   map[string]*partJoin // the over-share join of each range
	turn  string               // the range whose over-share join reads now
	end   time.Time            // when its turn ends
	queue []string             // ranges whose over-share joins wait a turn
	disk  map[string]uint64    // bytes on disk, by range
	files map[*partJoin]bool   // the joins with a file
	cuts  map[string]int       // rate cuts by item and sender address
	lost  map[string]lostPush
	armed bool
}

// partsShare is what one address range's pushed joins may hold: an
// eighth of PartsPushed, at least two joins in memory, at most
// PartsPushed.
func (h *Host) partsShare() uint64 {
	return min(max(h.cfg.PartsPushed/8, 2*uint64(joinInMemory)), h.cfg.PartsPushed)
}

// takeJoin counts n more bytes of j, in memory when mem, or reports why
// not. A pushed join past its range's share or PartsPushed takes the one
// over-share slot if j's peer is verified and the slot is free; from then
// on, as an answer's, it is bounded only by the disk's reserve (C27 (1),
// (2)): the bounds limit how many large joins run at once, never an
// item's size (D117).
func (h *Host) takeJoin(j *partJoin, n uint64, mem bool) error {
	js := &h.joins
	js.mu.Lock()
	defer js.mu.Unlock()
	if mem && js.mem+n > h.cfg.PartsMemory {
		return errPartsMemory
	}
	if !j.answer && !j.big && (js.all+n > h.cfg.PartsPushed || js.per[j.rng]+n > h.partsShare()) {
		if !j.verified || js.big[j.rng] != nil {
			return errPartsBound
		}
		if js.big == nil {
			js.big = map[string]*partJoin{}
		}
		j.big, js.big[j.rng] = true, j
		h.uncountLocked(j)
	}
	if !j.answer && !j.big {
		if js.per == nil {
			js.per = map[string]uint64{}
		}
		js.all += n
		js.per[j.rng] += n
		j.held += n
		j.counted = true
	}
	j.seen, j.idle = j.seen+n, j.paused
	if now := time.Now(); j.win.at.IsZero() {
		j.win = rateMark{at: j.start}
		j.was = j.win
	} else if now.Sub(j.win.at) >= rateWindow {
		j.was, j.win = j.win, rateMark{at: now, seen: j.seen, idle: j.idle}
	}
	if mem {
		js.mem += n
		j.mem += n
	} else {
		h.onDiskLocked(j, n)
	}
	return nil
}

// onDiskLocked counts n more bytes of j's file.
func (h *Host) onDiskLocked(j *partJoin, n uint64) {
	js := &h.joins
	if js.disk == nil {
		js.disk, js.files = map[string]uint64{}, map[*partJoin]bool{}
	}
	js.disk[j.rng] += n
	j.disk += n
	js.files[j] = true
}

// uncountLocked takes j's bytes out of all and per.
func (h *Host) uncountLocked(j *partJoin) {
	js := &h.joins
	if !j.counted {
		return
	}
	js.all -= j.held
	if js.per[j.rng] -= j.held; js.per[j.rng] == 0 {
		delete(js.per, j.rng)
	}
	j.held, j.counted = 0, false
}

// toDisk moves j's count out of memory, as its buffer goes to its file.
func (h *Host) toDisk(j *partJoin) {
	js := &h.joins
	js.mu.Lock()
	js.mem -= j.mem
	h.onDiskLocked(j, j.mem)
	js.mu.Unlock()
	j.mem = 0
}

// endJoin gives back all j holds and removes its file, if any. The
// over-share slot freed, a peer waiting on it is looked at again.
func (h *Host) endJoin(j *partJoin) {
	if j == nil {
		return
	}
	js := &h.joins
	js.mu.Lock()
	js.mem -= j.mem
	h.uncountLocked(j)
	if j.disk > 0 {
		if js.disk[j.rng] -= j.disk; js.disk[j.rng] == 0 {
			delete(js.disk, j.rng)
		}
		delete(js.files, j)
		j.disk = 0
	}
	freed := j.big && js.big[j.rng] == j
	if freed {
		delete(js.big, j.rng)
		if js.turn == j.rng {
			js.turn = ""
		}
		js.queue = slices.DeleteFunc(js.queue, func(r string) bool { return r == j.rng })
	}
	arm := freed && len(js.lost) > 0 && !js.armed
	if arm {
		js.armed = true
	}
	js.mu.Unlock()
	j.mem, j.buf, j.big = 0, nil, false
	j.close()
	if arm {
		time.AfterFunc(0, h.recheckParts)
	}
}

// evictWait bounds how long a join waits for the room a join told to let
// go frees; past it, it is let go itself.
var evictWait = 30 * time.Second

// errPartsEvicted lets a join go for one that needs the disk it holds
// (C27.1 (b), C27.2).
var errPartsEvicted = errors.New("let go, the slowest on disk, for an item that needs the disk it holds")

// slowest returns the join on disk with the lowest average rate, the
// bytes taken over the time since its first part less this node's own
// pauses, with ties to the one holding the most disk; or nil (C27.2,
// D339). Liars that trickle at the least rate, from as many ranges as
// they like, are let go before an honest item sent at the link's speed,
// whatever disk each holds; of two honest items that do not both fit,
// the faster finishes and the other is sent again.
//
// waiting, if not nil, is the join asking for room, and waited the time it
// has spent on that so far: this node's own pause, so not counted against
// its rate (D344). Else its rate fell the longer the evicted join took to
// free the room, and it was let go itself in place of the slower one.
func (h *Host) slowest(now time.Time, waiting *partJoin, waited time.Duration) *partJoin {
	js := &h.joins
	js.mu.Lock()
	defer js.mu.Unlock()
	var v *partJoin
	var vr float64
	for j := range js.files {
		r := joinRate(j, now)
		if j == waiting {
			r = joinRateLess(j, now, waited)
		}
		if v == nil || r < vr || (r == vr && j.disk > v.disk) {
			v, vr = j, r
		}
	}
	return v
}

// joinRate is j's recent rate in bytes a second, under partJoins.mu: the
// bytes taken since its older rate mark over the time since, less this
// node's own pauses; over its whole time while it has no mark a window
// old (D344). A join with no time yet counts as fastest.
func joinRate(j *partJoin, now time.Time) float64 {
	return joinRateLess(j, now, 0)
}

// joinRateLess is joinRate with another pause of this node's, less, not
// yet counted in j.idle.
func joinRateLess(j *partJoin, now time.Time, less time.Duration) float64 {
	from := j.was
	if from.at.IsZero() {
		from = rateMark{at: j.start}
	}
	d := now.Sub(from.at) - (j.idle - from.idle) - less
	if d <= 0 {
		return math.Inf(1)
	}
	return float64(j.seen-from.seen) / d.Seconds()
}

// turnSlice is the most one over-share join reads before another range's
// waiting one has its turn; the slice is shorter when many wait, so none
// waits past about maxTurnWait. Vars for tests.
var (
	turnSlice   = 2 * time.Second
	maxTurnWait = 20 * time.Second
)

// waitTurn holds j, an over-share join from p, until it is its range's
// turn: the over-share joins of all ranges read in turns of a slice each,
// so each makes progress and none waits on another's total (C27.1 (a)).
// The wait is this node's own, not counted against the sender's rate.
// It reports false if j was told to let go or p closed while it waited.
func (h *Host) waitTurn(p *peer, j *partJoin) bool {
	js := &h.joins
	t0 := time.Now()
	defer func() { j.paused += time.Since(t0) }()
	for {
		if j.evict.Load() || p.closed() {
			return false
		}
		now := time.Now()
		js.mu.Lock()
		slice := max(100*time.Millisecond, min(turnSlice, maxTurnWait/time.Duration(max(len(js.big), 1))))
		if js.turn == "" || js.big[js.turn] == nil {
			js.turn, js.end = j.rng, now.Add(slice)
		}
		if js.turn != j.rng && now.After(js.end) && len(js.queue) > 0 && js.queue[0] == j.rng {
			// The holder's slice is over: the first waiting range's turn.
			js.queue = append(js.queue[1:], js.turn)
			js.turn, js.end = j.rng, now.Add(slice)
		}
		if js.turn == j.rng {
			if now.After(js.end) && len(js.queue) > 0 {
				// Over its slice with others waiting: it waits its turn.
				next := js.queue[0]
				js.queue = append(js.queue[1:], j.rng)
				js.turn, js.end = next, now.Add(slice)
			} else {
				js.mu.Unlock()
				return true
			}
		} else if !slices.Contains(js.queue, j.rng) {
			js.queue = append(js.queue, j.rng)
		}
		js.mu.Unlock()
		time.Sleep(budgetPoll)
	}
}

// keepPart holds data, the next bytes of j's item from p. The time it
// spends on the disk is this node's own, not the peer's (C27 (4)).
func (h *Host) keepPart(p *peer, j *partJoin, data []byte) {
	j.got += uint64(len(data))
	if j.letGo {
		return
	}
	n := uint64(len(data))
	if j.f == nil && len(j.buf)+len(data) <= joinInMemory {
		err := h.takeJoin(j, n, true)
		if err == nil {
			j.buf = append(j.buf, data...)
			return
		}
		if err != errPartsMemory {
			h.letPartGo(p, j, err)
			return
		}
		// The memory for joins is full: to disk, if p may put it there.
	}
	t0 := time.Now()
	defer func() { j.paused += time.Since(t0) }()
	if j.f == nil {
		if !j.verified && !j.answer {
			// Never on disk for a peer not verified for its section.
			h.letPartGo(p, j, errPartsUnverified)
			return
		}
		f, err := os.CreateTemp(h.partsDir(), "poon-credit-part-*")
		if err != nil {
			h.letPartGo(p, j, err)
			return
		}
		j.f = f
		if _, err := f.Write(j.buf); err != nil {
			h.letPartGo(p, j, err)
			return
		}
		j.buf = nil
		h.toDisk(j)
	}
	for !h.partsRoom(j.f, n) {
		// At the reserve the slowest join on disk goes first (C27.2): this
		// one only if it is that join, else that one is told to let go and
		// this waits for the room it frees.
		v := h.slowest(time.Now(), j, j.paused-j.idle+time.Since(t0))
		if v == nil || v == j || p.closed() || time.Since(t0) > evictWait {
			h.letPartGo(p, j, errPartsSpace)
			return
		}
		v.evict.Store(true)
		time.Sleep(budgetPoll)
	}
	if err := h.takeJoin(j, n, false); err != nil {
		h.letPartGo(p, j, err)
		return
	}
	if _, err := j.f.Write(data); err != nil {
		h.letPartGo(p, j, err)
	}
}

// letPartGo lets j's item go: nothing more of it is kept. One p pushed
// (C26 (2)) is noted, to be sent again once there is room; one in answer
// to this node's ask leaves the ask open, to time out and be asked again
// (C26 (1)).
func (h *Host) letPartGo(p *peer, j *partJoin, why error) {
	h.log.Warn("let an item sent in parts go", "peer", p.short(), "kind", j.kind.String(), "bytes", j.total, "err", why)
	j.letGo = true
	h.endJoin(j)
	if errors.Is(why, errPartsSpace) {
		h.noteDiskWait()
	}
	h.notePush(p, j)
}

// noteDiskWait marks the node as waiting for disk space for an item in
// parts, from now unless it already waits, and has recheckParts look for
// room. poon doctor warns and the metrics count it while it lasts
// (RED-022's condition, D124; C49 term 6): this was the pool-wide chase's
// WaitDisk until CO-02.
func (h *Host) noteDiskWait() {
	h.diskWait.CompareAndSwap(0, time.Now().UnixNano())
	js := &h.joins
	js.mu.Lock()
	arm := !js.armed
	js.armed = true
	js.mu.Unlock()
	if arm {
		time.AfterFunc(partsRecheck, h.recheckParts)
	}
}

// DiskWaitSince is when the node began to wait for disk space for an item
// sent in parts, and false when it is not waiting (noteDiskWait).
func (h *Host) DiskWaitSince() (time.Time, bool) {
	n := h.diskWait.Load()
	if n == 0 {
		return time.Time{}, false
	}
	return time.Unix(0, n), true
}

// notePush notes p, whose pushed item j is lost (let go for want of room,
// or cut for its rate), to be connected again once there is room, at its
// address if it dialed this node (C27 (5)).
func (h *Host) notePush(p *peer, j *partJoin) {
	if !j.verified || j.answer || j.header.RequestID != (hash.Hash{}) {
		return
	}
	addr := p.addr
	if !p.outbound {
		p.mu.Lock()
		addr = p.contact
		p.mu.Unlock()
	}
	js := &h.joins
	js.mu.Lock()
	if js.lost == nil {
		js.lost = map[string]lostPush{}
	}
	if len(js.lost) < maxPeersLost {
		js.lost[p.id] = lostPush{p: p, addr: addr}
	}
	arm := !js.armed
	js.armed = true
	js.mu.Unlock()
	if arm {
		time.AfterFunc(partsRecheck, h.recheckParts)
	}
}

// maxPeersLost bounds the peers noted by notePush.
const maxPeersLost = 1024

// recheckParts connects again the peers whose pushed item was lost, once
// the parts directory's disk is above its reserve by a frame, the bound
// on pushed parts has a frame's room (or a share's, if less);
// until then it looks again every partsRecheck. A peer still connected
// is disconnected, with no offence, and one with an address is dialed,
// so its catch-up sends the tips again (C26 (2), C27 (5)).
func (h *Host) recheckParts() {
	h.mu.Lock()
	ctx := h.ctx
	h.mu.Unlock()
	if ctx == nil || ctx.Err() != nil {
		return // the host has stopped
	}
	room := true
	if free, total, err := diskSpace(h.partsDir()); err == nil {
		reserve := max(h.cfg.PartsReserve, total/50)
		room = free >= reserve && free-reserve >= wire.MaxFrame
	}
	if room {
		h.diskWait.Store(0) // the disk has room again (noteDiskWait)
	}
	js := &h.joins
	js.mu.Lock()
	room = room && js.all+min(wire.MaxFrame, h.partsShare()) <= h.cfg.PartsPushed
	var ls []lostPush
	if room {
		for _, l := range js.lost {
			ls = append(ls, l)
		}
		js.lost = nil
		js.armed = false
	}
	js.mu.Unlock()
	if !room {
		time.AfterFunc(partsRecheck, h.recheckParts)
		return
	}
	for _, l := range ls {
		if !l.p.closed() {
			h.log.Info("room for items in parts again: connecting again for its tips", "peer", l.p.short())
			l.p.close(errPartsAgain)
		}
		if l.addr != "" {
			addr := l.addr
			time.AfterFunc(time.Second, func() {
				if err := h.Connect(addr); err != nil {
					h.log.Info("dialing again for the tips of an item let go", "addr", addr, "err", err)
				}
			})
		}
	}
}

// cutKey is an item's key in partJoins.cuts: its kind and total, and its
// sender's address range by host, so a reconnect keeps it.
func cutKey(p *peer, kind wire.Type, total uint64) string {
	host, _, err := net.SplitHostPort(p.c.RemoteAddr().String())
	if err != nil {
		host = p.c.RemoteAddr().String()
	}
	return fmt.Sprintf("%d/%d/%s", kind, total, peers.Range(net.JoinHostPort(host, "0")))
}

// paceFor returns the rate and grace an item of key k keeps: each cut it
// had halves the rate and doubles the grace, so a sender that keeps going
// finishes (C27 (4)).
func (h *Host) paceFor(k string) (uint64, time.Duration) {
	js := &h.joins
	js.mu.Lock()
	n := min(js.cuts[k], maxRateCuts)
	js.mu.Unlock()
	return max(h.cfg.PartsMinRate>>n, 1), partsGrace << n
}

// cutJoin notes that j, from p, was cut for its rate: its next try keeps
// half the rate, and p is connected again once there is room.
func (h *Host) cutJoin(p *peer, j *partJoin) {
	js := &h.joins
	js.mu.Lock()
	if js.cuts == nil || len(js.cuts) >= maxCutsKept {
		js.cuts = map[string]int{}
	}
	js.cuts[j.cut]++
	js.mu.Unlock()
	h.notePush(p, j)
}

// readBy is when the next part of j must have come, for j to keep its
// rate on average after its grace, a part of per bytes at a time, not
// counting this node's own pauses.
func (h *Host) readBy(j *partJoin, per int) time.Time {
	need := float64(j.got+uint64(per)) / float64(j.rate)
	return j.start.Add(j.paused + j.grace + time.Duration(need*float64(time.Second)))
}

// close removes j's file, if any.
func (j *partJoin) close() {
	if j == nil || j.f == nil {
		return
	}
	j.f.Close()
	os.Remove(j.f.Name())
	j.f = nil
}

// whole returns j's item's bytes once all have come.
func (j *partJoin) whole() ([]byte, error) {
	if j.f == nil {
		return j.buf, nil
	}
	return os.ReadFile(j.f.Name())
}

// partAnswers reports whether a part of kind with request id rid answers an
// open entry ask of this node's to p.
func (p *peer) partAnswers(kind wire.Type, rid hash.Hash) bool {
	if rid == (hash.Hash{}) {
		return false
	}
	k := wire.AskCreditEntries
	if kind == wire.TypePoolEntry {
		k = wire.AskPoolEntries
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.asked[askKey{k, rid}]
	return ok
}

// joinPart takes m, read from p, while an item's parts come in: a part of
// it, which returns the item once whole, or the error that refuses it. A
// part that does not start where the last ended (the first at 0), names
// another kind, total, section, request id or batch, or any other message
// before the last part, is refused: a cut is only ever between whole
// items. A part from a peer this node did not list the version to is
// refused too. The item's size is the bytes of its parts. Each part but
// the last is charged to p's entry budget as it comes, and the whole item
// as before, so an item costs its sender by its size (RED-197); over the
// budget, the read waits for room in it, not counted against the
// sender's rate (C27 (3)). An item let go returns neither item nor error
// once whole.
func (h *Host) joinPart(p *peer, m wire.Message) (*wire.Message, int, error) {
	refuse := func(format string, args ...any) (*wire.Message, int, error) {
		h.endJoin(p.join)
		p.join = nil
		return nil, 0, fmt.Errorf("%w: "+format, append([]any{wire.ErrMalformed}, args...)...)
	}
	if m.Type != wire.TypeCreditPart {
		return refuse("a %s inside an item sent in parts", m.Type)
	}
	c, err := wire.DecodeCreditPart(m.Body)
	if err != nil {
		h.endJoin(p.join)
		p.join = nil
		return nil, 0, err
	}
	j := p.join
	now := time.Now()
	if j == nil {
		if c.Offset != 0 {
			return refuse("an item's first part at offset %d", c.Offset)
		}
		hd := m.Header
		hd.Type = c.Kind
		j = &partJoin{header: hd, kind: c.Kind, total: c.Total, rng: remoteRange(p), verified: p.covers(m.Section, false),
			answer: p.partAnswers(c.Kind, m.RequestID), start: now, cut: cutKey(p, c.Kind, c.Total)}
		j.rate, j.grace = h.paceFor(j.cut)
		p.join = j
	} else if c.Kind != j.kind || c.Total != j.total || c.Offset != j.got ||
		m.Section != j.header.Section || m.RequestID != j.header.RequestID || !bytes.Equal(batchOf(m), batchOf(wire.Message{Header: j.header})) {
		return refuse("a part that does not follow the last of its item")
	}
	// Over the budget the read waits: back-pressure, never a let-go and
	// never an offence (W-54, D339). A part but the last is charged as it
	// finds room (Tracker.Charge); the last waits for room, so the whole
	// item finds it at dispatch.
	kind := budgetKind(c.Kind)
	last := j.got+uint64(len(c.Data)) >= j.total
	room := func() bool {
		if last {
			return h.tr.Within(p.key, kind, time.Now())
		}
		return h.tr.Charge(p.key, kind, time.Now())
	}
	if !room() {
		t0 := time.Now()
		for !room() {
			if p.closed() {
				h.endJoin(j)
				p.join = nil
				return nil, 0, p.closeErr()
			}
			time.Sleep(budgetPoll)
		}
		j.paused += time.Since(t0)
	}
	if !last {
		h.tr.Message(p.key, m.Type.String(), len(m.Body), now)
	}
	if !j.letGo && (j.evict.Load() || (j.big && !h.waitTurn(p, j))) {
		if p.closed() {
			h.endJoin(j)
			p.join = nil
			return nil, 0, p.closeErr()
		}
		h.letPartGo(p, j, errPartsEvicted)
	}
	h.keepPart(p, j, c.Data)
	if j.got < j.total {
		return nil, 0, nil
	}
	p.join = nil
	if j.letGo {
		return nil, 0, nil
	}
	body, err := j.whole()
	h.endJoin(j)
	if err != nil {
		h.log.Warn("let an item sent in parts go", "kind", j.kind.String(), "bytes", j.total, "err", err)
		return nil, 0, nil
	}
	h.partsJoined.Add(1)
	whole := wire.Message{Header: j.header, Body: body}
	return &whole, len(body), nil
}

// batchOf returns the batch a message's five-field header names, if any.
func batchOf(m wire.Message) []byte {
	if m.Batch == nil {
		return nil
	}
	return m.Batch[:]
}
