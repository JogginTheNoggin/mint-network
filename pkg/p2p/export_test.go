package p2p

import (
	"errors"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// SetDiskSpace makes the parts' disk space read as f reads it, and
// returns the call that puts statDisk back. Set it before a node starts
// and put it back after the node stops.
func SetDiskSpace(f func(dir string) (free, total uint64, err error)) func() {
	diskFn.Store(&f)
	return func() { diskFn.Store(nil) }
}

// Coverage returns the sections the host announces.
func (h *Host) Coverage() []wire.Section { return h.coverage }

// IndexedPools returns how many pools the host has indexed.
func (h *Host) IndexedPools() int { return len(h.sortedPools()) }

// SendRelease sends r to every connected peer as it is, unchecked, so a
// test can pass on a release that does not check.
func (h *Host) SendRelease(r series.Release) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, p := range h.peers {
		p.send(h.releaseMsg(r))
	}
}

// SetReleaseWindow sets the release window for a test and returns a
// function that puts it back.
func SetReleaseWindow(d time.Duration) func() {
	old := releaseWindow
	releaseWindow = d
	return func() { releaseWindow = old }
}

// SetPortMapWaits shortens the port mapping's waits and returns the call
// that puts them back.
func SetPortMapWaits(retry, renew time.Duration) func() {
	r, m, n, l := pmRetry, pmMaxRetry, pmMinRenew, pmMinLife
	pmRetry, pmMaxRetry, pmMinRenew, pmMinLife = retry, retry, renew, min(pmMinLife, renew)
	return func() { pmRetry, pmMaxRetry, pmMinRenew, pmMinLife = r, m, n, l }
}

// SetHelloEdit makes a host built from c change its hello with f.
func SetHelloEdit(c *Config, f func(*wire.Hello)) { c.editHello = f }

// GapAsks returns how many requests chases made about entries a sender
// stated more weight for (D211).
func (h *Host) GapAsks() uint64 { return h.gapAsks.Load() }

// StrandedCount returns how many pending transactions the host remembers
// as stranded (RED-145).
func (h *Host) StrandedCount() int { return h.stranded.count() }

// StrandedFanout is how many peers a stranded transaction goes to.
const StrandedFanout = strandedFanout

// DropPeers closes every connection, as if each peer went away.
func (h *Host) DropPeers() {
	h.mu.Lock()
	ps := make([]*peer, 0, len(h.peers))
	for _, p := range h.peers {
		ps = append(ps, p)
	}
	h.mu.Unlock()
	for _, p := range ps {
		p.close(errors.New("dropped by the test"))
	}
}

// HeldReleases returns how many releases of series id are held ahead of
// the next batch.
func (h *Host) HeldReleases(id hash.Hash) int { return h.chain.heldCount(id) }

// SetReleasesPace sets how many releases a second c's host sends one
// peer (releasePace, 10; a host setting since D592).
func SetReleasesPace(c *Config, n int) { c.releasesPace = n }

// SetBeforeRegister makes f run after each handshake and before its peer
// is added, and returns the call that removes it.
func SetBeforeRegister(f func()) func() {
	beforeRegister.Store(&f)
	return func() { beforeRegister.Store(nil) }
}

// ChaseItemsKept is how many entries over their sender's roll budget the
// host has kept for the chase (D296).
func (h *Host) ChaseItemsKept() uint64 {
	h.chaseItems.mu.Lock()
	defer h.chaseItems.mu.Unlock()
	return h.chaseItems.kept
}

// ChaseRollsTaken is how many rolls with a cost the chase's re-takes
// paid from its steps a second (RED-185, D297).
func (h *Host) ChaseRollsTaken() uint64 {
	h.chaseSteps.mu.Lock()
	defer h.chaseSteps.mu.Unlock()
	return h.chaseSteps.took
}

// SetBeforeWorkRelease sets a function the series' release worker runs as
// it takes a release, with its mark, for a test (C20).
func SetBeforeWorkRelease(f func(asked bool)) func() {
	beforeWorkRelease.Store(&f)
	return func() { beforeWorkRelease.Store(nil) }
}

// AskBatch has the host send the peer with node id peerID a batch ask of
// series id, from the start (S6-05).
func (h *Host) AskBatch(peerID string, id hash.Hash, kind uint8, serial uint64) bool {
	h.mu.Lock()
	p := h.peers[peerID]
	h.mu.Unlock()
	return p != nil && h.askBatch(p, id, kind, serial, 0)
}

// WantLayers queues layers asks of peerID for targets at level v of pool
// pid of series id, as an entry taken from that peer would (W-43).
func (h *Host) WantLayers(peerID string, id, pid hash.Hash, v layer.Level, targets []hash.Hash) bool {
	h.mu.Lock()
	p := h.peers[peerID]
	h.mu.Unlock()
	if p == nil {
		return false
	}
	var res node.PoolsAdded
	r := seriesver.Result{}
	for _, t := range targets {
		r.Pool.Want = append(r.Pool.Want, creditpool.Want{Kind: creditpool.WantLayers, Level: v, Hash: t})
	}
	res.Results = []seriesver.Result{r}
	h.wantLayers(p, id, pid, res)
	return true
}

// SplitListed splits listed peer pe's five-field scopes within bud, as a
// peer list reply does (RED-192).
func (h *Host) SplitListed(pe *wire.PeerInfo, bud *wire.ReplyBudget) { h.splitListed(pe, bud) }

// SplitBatches is splitBatches for the replier's own list (C22, W-49).
func (h *Host) SplitBatches(ss []wire.Section5, left int) []wire.Section {
	return h.splitBatches(ss, &left, true)
}

// JoinBatches is joinBatches (C22).
func (h *Host) JoinBatches(ss []wire.Section5) []wire.Section5 { return h.joinBatches(ss) }

// SetRetakeWait sets how long a version taken again on a stated weight
// is on probation, and returns a func that puts it back (RED-194).
func SetRetakeWait(d time.Duration) func() {
	old := retakeWaitNs.Swap(int64(d))
	return func() { retakeWaitNs.Store(old) }
}

// SetRetakeBounds sets, for a test, the probation slots (node-wide; a
// stater holds a share of them), the retakes one peer's stated weights
// may make a window, and that window (also the wait after a refusal for
// full slots), and returns a func that puts them back (C24). Zero keeps
// the default.
func SetRetakeBounds(slots, perWindow int, window time.Duration) func() {
	a := retakeSlotsTest.Swap(int64(slots))
	b := retakeMaxTest.Swap(int64(perWindow))
	c := retakeWindowTest.Swap(int64(window))
	return func() { retakeSlotsTest.Store(a); retakeMaxTest.Store(b); retakeWindowTest.Store(c) }
}

// HoldBack keeps the stated weights of every connected peer's address
// range from taking batch version bid again for d, as a stale layers ask
// does for its stater's range (RED-195, D334; RED-196, D336).
func HoldBack(h *Host, bid hash.Hash, d time.Duration) {
	h.mu.Lock()
	var rngs []string
	for _, p := range h.peers {
		rngs = append(rngs, remoteRange(p))
	}
	h.mu.Unlock()
	h.retakes.mu.Lock()
	for _, rng := range rngs {
		h.retakes.holdBack(bid, rng, time.Now(), d)
	}
	h.retakes.mu.Unlock()
}

// HeldBack reports whether some range is held back from taking batch
// version bid again now (RED-195, D334).
func HeldBack(h *Host, bid hash.Hash) bool {
	h.retakes.mu.Lock()
	defer h.retakes.mu.Unlock()
	now := time.Now()
	for k, t := range h.retakes.until {
		if k.bid == bid && now.Before(t) {
			return true
		}
	}
	return false
}

// SetJoinInMemory sets how much of an item's parts a peer's join holds in
// memory before the rest goes to a file (S6-13), and returns the call
// that puts it back.
func SetJoinInMemory(n int) func() {
	old := joinInMemory
	joinInMemory = n
	return func() { joinInMemory = old }
}

// SetPartsTiming sets partsGrace and partsRecheck (RED-197).
func SetPartsTiming(grace, recheck time.Duration) func() {
	og, or := partsGrace, partsRecheck
	partsGrace, partsRecheck = grace, recheck
	return func() { partsGrace, partsRecheck = og, or }
}

// SetPartsBounds sets h's PartsPushed and PartsMemory past their floors,
// before any part comes (RED-197).
func SetPartsBounds(h *Host, pushed, mem uint64) { h.cfg.PartsPushed, h.cfg.PartsMemory = pushed, mem }

// SetPartsMinRate sets h's PartsMinRate past its floor, before any part
// comes (C27).
func SetPartsMinRate(h *Host, rate uint64) { h.cfg.PartsMinRate = rate }

// PartsHeld returns the bytes all of h's joins hold in memory and in all.
func PartsHeld(h *Host) (mem, all uint64) {
	h.joins.mu.Lock()
	defer h.joins.mu.Unlock()
	return h.joins.mem, h.joins.all
}

// SetTurnSlice sets turnSlice (C27.1).
func SetTurnSlice(d time.Duration) func() {
	old := turnSlice
	turnSlice = d
	return func() { turnSlice = old }
}

// SetFrameLimit sets the frame size an item, with its stated weight,
// must fit to go whole (W-56), and returns the call that puts it back.
func SetFrameLimit(n int) func() {
	old := frameLimit
	frameLimit = n
	return func() { frameLimit = old }
}

// ExtAsks returns how many extension asks h sent (S6-08).
func ExtAsks(h *Host) int64 { return h.extAsked.Load() }

// ExtStopped is how many extensions stopped paging on a last pool entry
// not held (C28).
func ExtStopped(h *Host) int64 { return h.extStopped.Load() }

// SetExtCaps sets the item and byte caps an extension answer keeps to
// and returns a func that puts them back (C28).
func SetExtCaps(items, bytes int) func() {
	oi, ob := extItemCap, extByteCap
	extItemCap, extByteCap = items, bytes
	return func() { extItemCap, extByteCap = oi, ob }
}

// WeightCounts are the weight replies whose tips contradicted themselves,
// the tips stated heavier than their entries showed, and the stated entry
// weights that failed a cheap check (S6-09, S6-10).
func WeightCounts(h *Host) (tipsBad, statedShort, statsBad int64) {
	return h.tipsBad.Load(), h.statedShort.Load(), h.statsBad.Load()
}

// SetExtTTL sets how long an extension ask waits for its reply before it
// is asked again, and returns a func that puts it back (S6-09).
func SetExtTTL(d time.Duration) func() {
	o := extTTLns.Swap(int64(d))
	return func() { extTTLns.Store(o) }
}

// ExtRetried is how many extension asks were asked again (S6-09).
func ExtRetried(h *Host) int64 { return h.extRetried.Load() }

// CCCounts are the extension asks the regular check's chases and its near
// fallback sent (S6-21, C29).
func CCCounts(h *Host) (chased, fallbacks int64) { return h.ccChased.Load(), h.ccFallbacks.Load() }

// StatedPlain is how many credit items went plain for want of frame room
// for their stat (W-56).
func StatedPlain(h *Host) int64 { return h.statedPlain.Load() }

// SetRateWindow sets the span of the recent rate the reserve compares
// joins on (D344), and returns the call that puts it back.
func SetRateWindow(d time.Duration) func() {
	old := rateWindow
	rateWindow = d
	return func() { rateWindow = old }
}

// PartsJoined returns how many credit items the host joined from parts.
func (h *Host) PartsJoined() uint64 { return h.partsJoined.Load() }

// UnplacedCounts returns how many pools h keeps as unplaced now, and how
// many it noted, left unnoted at the bound, dropped as placed and dropped
// as shown lighter (C43, D408).
func UnplacedCounts(h *Host) (kept int, noted, full, placed, lighter int64) {
	return h.unplacedLen(), h.unplacedNoted.Load(), h.unplacedFull.Load(), h.unplacedPlaced.Load(), h.unplacedLighter.Load()
}

// SetTipsMax lowers the tips c's host sends on connect (maxTips) to n
// (C44, D417; a host setting since D592, so tests that set it can run in
// parallel).
func SetTipsMax(c *Config, n int) { c.tipsMax = n }

// SetUnplacedMax lowers the unplaced pools c's host keeps (maxUnplaced)
// to n (C44, D417; D592).
func SetUnplacedMax(c *Config, n int) { c.unplacedMax = n }

// SetLayersAskTTL shortens how long c's host waits for a layers answer
// before the ask is stale (askTTL, 30 s; D592).
func SetLayersAskTTL(c *Config, d time.Duration) { c.layersAskTTL = d }

// Bounds returns h's tips and unplaced bounds as it uses them (D592).
func Bounds(h *Host) (tips, unplaced int) { return h.tipsBound(), h.unplacedBound() }

// LayerSearches counts layered searches finished, skipped on a clean
// mark, and segments after the first (RED-221, D511).
func (h *Host) LayerSearches() (done, skipped, segments int64) {
	return h.searchDone.Load(), h.searchSkipped.Load(), h.searchSegments.Load()
}

// ExtAsked counts the extension asks sent.
func (h *Host) ExtAsked() int64 { return h.extAsked.Load() }

// SetChainGate has the chain worker call f before it takes batch k of
// series id, of which it took n releases out of the queue, so a test can
// hold the worker on a batch.
func (h *Host) SetChainGate(f func(id hash.Hash, k uint64, n int)) { h.chainGate.Store(&f) }

// ChainHeld says how many releases the chain worker holds for batch k
// of series id.
func (h *Host) ChainHeld(id hash.Hash, k uint64) int {
	h.chain.mu.Lock()
	defer h.chain.mu.Unlock()
	if c := h.chain.series[id]; c != nil {
		return len(c.at[k])
	}
	return 0
}

// Covers reports whether the peer with node id is connected and verified
// for section s, so a push of an item of s goes to it (S9-28's tests
// wait for that before building).
func (h *Host) Covers(id hash.Hash, s wire.Section) bool {
	h.mu.Lock()
	p, ok := h.peers[id.String()]
	h.mu.Unlock()
	return ok && p.covers(s, false)
}
