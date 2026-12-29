package p2p

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// The regular check of credit-series pools (S6-21, HD 6, C29, D342).
//
// Each round of the weight check (checkLoop, every p2p.check_seconds) the
// node also:
//
//   - asks peers that answer weight asks (credit-items 11) for their
//     stated weight of the pools it holds a tip of, up to ccPerRound asks a
//     round, pools and peers taken in rotation, so every pool is asked of
//     every such peer in turn however many there are (Weigh);
//   - keeps, for each peer and pool where the peer stated a weight above
//     this node's computed weight, a chase: it asks that peer for an
//     extension from its own leading pool entry when the weight reply
//     starts the chase, and again each time the chase is due,
//     then waits twice as long before the next, up to ccGapMax; a page
//     that brings the pool entry it names, with a pool entry not held
//     before, resets the wait to one check (RED-200, D343), and so does
//     any gain of the pool's computed weight between two of its asks, a
//     page of layers only too (D509).
//
// The chases kept are shared out by address range: the peers of one range
// keep at most ccMax/ccRangeShare, and with the table full a new chase
// takes the place of one of the range holding the most, when that is more
// than its own range holds. The chases due in a round are taken one peer
// at a time in turn, from a peer that moves on each round, so one peer's
// chases cannot take a round. Each pool is weighed once in the rotation,
// however many tips of it are held (C30, RED-201, D343).
//
// While versions of a batch number are rivals, the rotation also weighs
// every pool of each held version from the first such number on, whether
// or not this node holds anything of it or follows it: a version's weight
// is all its pools' (SB 8.1, C9.1), and a node that follows some pools
// has no other way to learn that a rival is heavier only through one it
// does not follow. A pool stated heavier is chased from its root and
// fetched whole, each entry checked and counted as any (C13.2, C3, Q8 with
// B1.2; D344). Each such version has its own cursor over its pools, kept
// across rounds; the versions take turns, one ask each, series in a fixed
// order, and each pool is asked of every peer in turn, so every pool of
// every rival version comes up however many there are, and a version that
// comes or goes moves no other's cursor (rivalCursors). While there are
// rivals, followed pools have half the round's asks and rival pools the
// rest (RED-202, C31, D345).
//
// And every round the sweep weighs the followed pools of every held
// version, held or not, that the round does not weigh otherwise: a cursor
// over all their pools (as the rival cursor), each pool asked of every
// peer in turn, at least ccSweep asks a round and whatever the held and
// rival pools leave of ccPerRound. So a pool this node holds nothing of
// is found heavier, chased from its root and fetched whole, though no
// tip of it came on connect (maxTips paces those) and nothing of it was
// pushed since, or it was not noted at maxUnplaced: catch-up never waits
// on a reconnect or a new push (C44, D417).
//
// A chase ends only when this node's computed weight reaches what the
// peer stated, or the peer goes; nothing an ask stops ends it for good:
// retries spent, a last pool entry not held at the reply, a step back that
// meets a pool entry not held, a peer naming pool entries its answer did
// not bring (RED-199), or tips not delivered are all asked again when the
// chase is next due (C29). A liar's stated weight costs only these paced
// asks: each peer has its own chase and the round's asks are shared out
// in rotation, so no peer blocks another. The node selects only on the
// weight it computes (TE 5.3).

const (
	// ccPerRound bounds the weight asks one check round sends, and the
	// chases it takes up.
	ccPerRound = 64
	// ccMax bounds the chases kept, over all peers.
	ccMax = 4096
	// ccGapMax is the longest wait between one chase's asks, in checks.
	ccGapMax = 64
	// ccTopK is the k a regular weight ask asks for.
	ccTopK = 4
	// ccRangeShare: the peers of one address range keep at most
	// ccMax/ccRangeShare chases (C30, RED-201, D343).
	ccRangeShare = 8
	// ccSweep is the fewest weight asks a round gives the sweep of every
	// followed pool of the held versions (C44, D417); it also has what
	// the held and rival pools leave of ccPerRound.
	ccSweep = 16
)

// ccKey names one chase: a peer's stated weight of a pool.
type ccKey struct {
	peer         string
	series, pool hash.Hash
}

// ccState is one chase.
type ccState struct {
	stated weight.Weight
	next   time.Time
	gap    int       // checks to wait after the next ask
	near   time.Time // when the near fallback last went for it
	rng    string    // the peer's address range, for its share (C30)
	// own is this node's computed weight of the pool when the chase last
	// asked: a gain since, by any item or layer, is progress (D509).
	own weight.Weight
	// w0 is that weight when the chase started: a chase that ends caught
	// up above it has its tip passed on again (D518).
	w0 weight.Weight
}

// creditChecks is the regular check's state.
type creditChecks struct {
	mu   sync.Mutex
	m    map[ccKey]*ccState
	near map[ccKey]time.Time
	rot  int
	// per counts the chases kept by address range; turn is the peer the
	// due chases are first taken from, moved on each round (C30, D343).
	per  map[string]int
	turn int
	// rivals are the cursors over the contested versions' pools, kept
	// across rounds (RED-202, C31, D345).
	rivals rivalCursors
	// sweep is the cursor over every pool of every held version, held or
	// not, of which the followed ones not weighed otherwise are weighed
	// (C44, D417).
	sweep rivalCursors
}

// ccEvery is one check: the gap unit.
func (h *Host) ccEvery() time.Duration {
	if h.cfg.CheckEvery > 0 {
		return h.cfg.CheckEvery
	}
	return time.Minute
}

// ccStated notes p's stated weight of pool pid of series id: a chase is
// kept while it is above this node's own, and dropped once it is not. It
// reports whether to ask for an extension now: when the chase is new (or
// none can be kept); a chase already kept asks when it is due.
func (h *Host) ccStated(p *peer, id, pid hash.Hash, stated, own weight.Weight) bool {
	k := ccKey{p.id, id, pid}
	h.cc.mu.Lock()
	defer h.cc.mu.Unlock()
	if !stated.Greater(own) {
		if st, ok := h.cc.m[k]; ok && own.Greater(st.w0) {
			// Caught up, heavier than at the start: the tip again (D518).
			go h.caughtUp(id, pid, st.w0)
		}
		h.ccDropLocked(k)
		return false
	}
	if h.cc.m == nil {
		h.cc.m, h.cc.per = map[ccKey]*ccState{}, map[string]int{}
	}
	if st, ok := h.cc.m[k]; ok {
		st.stated = stated
		return false
	}
	rng := remoteRange(p)
	if h.cc.per[rng] >= ccMax/ccRangeShare {
		return true // its range holds its share: one ask now, none kept
	}
	if len(h.cc.m) >= ccMax && !h.ccEvictLocked(rng) {
		return true
	}
	// The weight reply asks for an extension at once; the chase is next
	// due after one check.
	h.cc.m[k] = &ccState{stated: stated, next: time.Now().Add(h.ccEvery()), gap: 1, rng: rng, own: own, w0: own}
	h.cc.per[rng]++
	return true
}

// ccDropLocked drops chase k, if kept, under h.cc.mu.
func (h *Host) ccDropLocked(k ccKey) {
	st, ok := h.cc.m[k]
	if !ok {
		return
	}
	delete(h.cc.m, k)
	if h.cc.per[st.rng]--; h.cc.per[st.rng] <= 0 {
		delete(h.cc.per, st.rng)
	}
}

// ccEvictLocked makes room in the full table for a chase of range rng: it
// drops one chase of the range holding the most, if that holds more than
// rng does with the new chase, and reports whether it did (C30, D343).
// It runs only with the table full and a chase not kept yet, so at most
// once for each weight reply.
func (h *Host) ccEvictLocked(rng string) bool {
	most, n := "", 0
	for r, c := range h.cc.per {
		if c > n || (c == n && r < most) {
			most, n = r, c
		}
	}
	if n <= h.cc.per[rng]+1 {
		return false
	}
	var drop ccKey
	var at time.Time
	found := false
	for k, st := range h.cc.m {
		// The one of that range due last goes: the one asked least soon.
		if st.rng == most && (!found || st.next.After(at)) {
			drop, at, found = k, st.next, true
		}
	}
	if !found {
		return false
	}
	h.ccDropLocked(drop)
	return true
}

// ccProgress resets the wait of p's chase of pool pid: a page brought
// the pool entry it named.
func (h *Host) ccProgress(p *peer, id, pid hash.Hash) {
	h.cc.mu.Lock()
	defer h.cc.mu.Unlock()
	if st, ok := h.cc.m[ccKey{p.id, id, pid}]; ok {
		st.gap = 1
		st.next = time.Now().Add(h.ccEvery())
	}
}

// ccNear reports whether p's stated weight (big-endian bytes) of pool
// pid is near this node's own computed weight, within a sixteenth, and
// not equal to it, and the near fallback has not gone for it this check:
// then it is noted as gone.
func (h *Host) ccNear(p *peer, id, pid hash.Hash, statedBytes []byte) bool {
	stated, err := weight.FromBytes(statedBytes)
	if err != nil {
		return false
	}
	own := h.poolWeight(id, pid)
	if stated.Cmp(own) == 0 || stated.MulUint64(16).Cmp(own.MulUint64(15)) < 0 {
		return false
	}
	k := ccKey{p.id, id, pid}
	now := time.Now()
	h.cc.mu.Lock()
	defer h.cc.mu.Unlock()
	if at, ok := h.cc.near[k]; ok && now.Sub(at) < h.ccEvery() {
		return false
	}
	if h.cc.near == nil {
		h.cc.near = map[ccKey]time.Time{}
	}
	if len(h.cc.near) >= ccMax {
		for x, at := range h.cc.near {
			if now.Sub(at) >= h.ccEvery() {
				delete(h.cc.near, x)
			}
		}
		if len(h.cc.near) >= ccMax {
			return false
		}
	}
	h.cc.near[k] = now
	h.ccFallbacks.Add(1)
	return true
}

// creditCheck runs one round of the regular check, as described above.
func (h *Host) creditCheck(now time.Time) {
	peers := h.ccPeers()
	ds := h.ccDue(peers, now)
	for _, d := range ds {
		own := h.poolWeight(d.key.series, d.key.pool)
		h.cc.mu.Lock()
		st, ok := h.cc.m[d.key]
		var w0 weight.Weight
		caught := false
		if ok && !st.stated.Greater(own) {
			w0, caught = st.w0, true
			h.ccDropLocked(d.key) // caught up
			ok = false
		}
		if ok {
			if own.Greater(st.own) {
				// The pool gained weight since the chase last asked, by
				// whatever brought it (a page of layers only, too): that
				// is progress, so the wait is one check again, not the
				// doubled one ccDue set (D509).
				st.gap = 1
				st.next = now.Add(h.ccEvery())
			}
			st.own = own
		}
		h.cc.mu.Unlock()
		if caught {
			h.caughtUp(d.key.series, d.key.pool, w0) // the tip again, if heavier (D518)
		}
		if !ok {
			continue
		}
		if d.p.paging(d.key.series, d.key.pool, now) {
			continue // its paging runs: not a second one (C43, D409)
		}
		if tip, ok := h.chaseAnchor(d.key.series, d.key.pool); ok {
			h.ccChased.Add(1)
			h.askExtension(d.p, extAsk{series: d.key.series, pool: d.key.pool, variant: wire.ExtWithCredits, anchor: tip})
		}
	}
	// The weight asks of this round, pools and peers in rotation.
	if len(peers) == 0 {
		return
	}
	type poolOf struct{ series, pool hash.Hash }
	var pools []poolOf
	seen := map[poolOf]bool{} // each pool once, however many tips (C30)
	var rivals, all []rivalVer
	ids := make([]hash.Hash, 0, len(h.issuers))
	for id := range h.issuers {
		ids = append(ids, id)
	}
	// In a fixed order, so the rival cursor walks the same sequence from
	// round to round.
	slices.SortFunc(ids, func(a, b hash.Hash) int { return a.Compare(b) })
	// Either kind of series: batch versions, or an implied series'
	// credit pools (C46, D445).
	homes := map[hash.Hash]engine.PoolHome{}
	for _, id := range ids {
		home, ok := h.n.Engine().PoolHome(id)
		if !ok {
			continue
		}
		homes[id] = home
		for _, g := range home.Groups() {
			for _, tip := range g.Pools.Tips() {
				if pe, ok := g.Pools.PoolEntry(tip); ok && !seen[poolOf{id, pe.Pool}] {
					seen[poolOf{id, pe.Pool}] = true
					pools = append(pools, poolOf{id, pe.Pool})
				}
			}
		}
		for _, r := range home.Ranges() {
			all = append(all, rivalVer{series: id, bid: r.Batch, count: r.Count, start: r.Start})
		}
		hd, ok := home.Versions()
		if !ok {
			continue // an implied series has no rival versions
		}
		// Every pool of the rival versions, and of those after them, held
		// or not, followed or not (C13.2, D344), walked by the rival
		// cursor (RED-202, D345).
		for _, bid := range contestedVersions(hd, hd.Held()) {
			if r, ok := hd.Release(bid); ok {
				rivals = append(rivals, rivalVer{series: id, bid: bid, count: r.Batch.EndPool - r.Batch.StartPool + 1})
			}
		}
	}
	// And the pools a walk back stopped short in, held or not, until
	// placed or shown lighter (C43, D408).
	for _, k := range h.unplacedList() {
		if _, ok := homes[k.series]; ok && !seen[poolOf{k.series, k.pool}] {
			seen[poolOf{k.series, k.pool}] = true
			pools = append(pools, poolOf{k.series, k.pool})
		}
	}
	weigh := func(id, pid hash.Hash, p *peer) {
		sec := wire.SeriesSection(h.issuers[id], id)
		if p.covers(sec, false) {
			h.Weigh(p.id, id, pid, ccTopK)
		}
	}
	// Followed pools, then rival pools: each their share (RED-202).
	pairs := len(pools) * len(peers)
	used, rest := ccShares(pairs, len(rivals) > 0)
	h.cc.mu.Lock()
	start := h.cc.rot
	h.cc.rot = start + used
	h.cc.mu.Unlock()
	for i := 0; i < used; i++ {
		j := (start + i) % pairs
		pl, p := pools[j%len(pools)], peers[(j/len(pools))%len(peers)]
		weigh(pl.series, pl.pool, p)
	}
	// Rival pools: the rest of the round, from the cursor, and no more
	// than the peers have room for once the followed asks above are out,
	// as the sweep below (C46, D446): a pick whose ask cannot go out
	// would move the cursor past its pool unasked until the cursor's next
	// lap, a version of 2,049 pools about 40 s later, which a peer slower
	// than a round to answer made a rival chain's heavier pool taken
	// minutes late (S9-22, D594).
	var picks []rivalPick
	if len(rivals) > 0 {
		room := h.weighRoom(peers, time.Now())
		h.cc.mu.Lock()
		picks = h.cc.rivals.picks(rivals, len(peers), min(rest, room))
		h.cc.mu.Unlock()
	}
	for _, pk := range picks {
		rv := rivals[pk.v]
		if pid, ok := homes[rv.series].PoolID(engine.PoolRange{Batch: rv.bid, Count: rv.count}, pk.k); ok {
			weigh(rv.series, pid, peers[pk.p])
		}
	}
	// The sweep: what the round left, and at least ccSweep (C44, D417).
	// At most one ask of each pool to each peer a round: the cursor wraps
	// within a round over a series of few pools, and an implied series'
	// pools are swept now too, so the asks repeated in one round would
	// take the request pace the check shares (C46, D446).
	// And no more than the peers have room for: a pick whose ask cannot
	// go out would move the cursor past its pool unasked, which an
	// implied series' hundreds of pools turn into pools never asked
	// (C46, D446).
	n := min(max(ccSweep, ccPerRound-used-len(picks)), sweepPairs(all, len(peers), ccPerRound), h.weighRoom(peers, time.Now()))
	h.cc.mu.Lock()
	sw := h.cc.sweep.picks(all, len(peers), n)
	h.cc.mu.Unlock()
	for _, pk := range sw {
		v := all[pk.v]
		if !h.n.Engine().Follows(engine.PoolKey{Series: v.series, Index: v.start + pk.k}) {
			continue
		}
		if pid, ok := homes[v.series].PoolID(engine.PoolRange{Batch: v.bid, Start: v.start, Count: v.count}, pk.k); ok && !seen[poolOf{v.series, pid}] {
			weigh(v.series, pid, peers[pk.p])
		}
	}
}

// sweepPairs returns how many (pool, peer) pairs the versions all hold
// with peers peers, or limit when that is more.
func sweepPairs(all []rivalVer, peers, limit int) int {
	var n uint64
	for _, v := range all {
		if n += v.count; n >= uint64(limit) {
			return limit
		}
	}
	return int(min(n*uint64(peers), uint64(limit)))
}

// weighRoom returns how many more weight asks peers have room for now:
// open asks under maxWeightAsks and asks under the ask pace (askRoom),
// summed over the peers.
func (h *Host) weighRoom(peers []*peer, now time.Time) int {
	n := 0
	for _, p := range peers {
		p.mu.Lock()
		open := 0
		for _, a := range p.weightAsks {
			if now.Sub(a.at) < askTTL {
				open++
			}
		}
		if !p.gone && !h.paced(p) {
			n += max(0, min(maxWeightAsks-open, h.askLimit(p, now)-p.asks.count(now, h.cfg.RequestPaceWindow)))
		}
		p.mu.Unlock()
	}
	return n
}

// ccDue is one chase due, with its peer.
type ccDue struct {
	p   *peer
	key ccKey
}

// ccDue returns the chases due at now, of the connected peers (ccPeers),
// at most ccPerRound, and sets when each is next due. Chases of peers
// that went are dropped.
func (h *Host) ccDue(peers []*peer, now time.Time) []ccDue {
	byID := map[string]*peer{}
	for _, p := range peers {
		byID[p.id] = p
	}
	var ds []ccDue
	h.cc.mu.Lock()
	// Due chases by peer, each peer's oldest due first; then taken one
	// peer at a time in turn, from the peer whose turn it is, so one
	// peer's chases cannot take the round's slots (C30, D343).
	byPeer := map[string][]ccKey{}
	for k, st := range h.cc.m {
		if byID[k.peer] == nil {
			h.ccDropLocked(k) // the peer went
			continue
		}
		if !now.Before(st.next) {
			byPeer[k.peer] = append(byPeer[k.peer], k)
		}
	}
	for _, ks := range byPeer {
		slices.SortFunc(ks, func(a, b ccKey) int { return h.cc.m[a].next.Compare(h.cc.m[b].next) })
	}
	if len(peers) > 0 {
		start := h.cc.turn % len(peers)
		h.cc.turn = start + 1
		for left := true; left && len(ds) < ccPerRound; {
			left = false
			for i := 0; i < len(peers) && len(ds) < ccPerRound; i++ {
				p := peers[(start+i)%len(peers)]
				ks := byPeer[p.id]
				if len(ks) == 0 {
					continue
				}
				k := ks[0]
				byPeer[p.id] = ks[1:]
				left = left || len(ks) > 1
				st := h.cc.m[k]
				ds = append(ds, ccDue{p, k})
				st.next = now.Add(time.Duration(st.gap) * h.ccEvery())
				st.gap = min(st.gap*2, ccGapMax)
			}
		}
	}
	h.cc.mu.Unlock()
	return ds
}

// ccPeers are the connected peers that answer weight asks, in a fixed
// order (by node id), so the rotation goes through each in turn.
func (h *Host) ccPeers() []*peer {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*peer
	for _, p := range h.peers {
		out = append(out, p) // every kept peer answers weight asks (D516)
	}
	slices.SortFunc(out, func(a, b *peer) int { return strings.Compare(a.id, b.id) })
	return out
}

// ccShares splits a round's ccPerRound weight asks: the followed pools'
// pairs (pool and peer) take at most half while there are rival pools,
// and all the round with none; the rival pools take the rest, so neither
// can starve the other (RED-202, C31, D345).
func ccShares(followedPairs int, rivals bool) (followed, rival int) {
	share := ccPerRound
	if rivals {
		share = ccPerRound / 2
	}
	followed = min(share, followedPairs)
	if rivals {
		rival = ccPerRound - followed
	}
	return followed, rival
}

// rivalVer is one contested version for the rival cursors: its series,
// id and pool count.
type rivalVer struct {
	series, bid hash.Hash
	count       uint64
	start       uint64 // the batch's StartPool, for the sweep (C44)
}

// rivalKey names one contested version.
type rivalKey struct{ series, bid hash.Hash }

// rivalCursor is where one contested version's walk is: pool k with the
// p-th peer next.
type rivalCursor struct {
	k uint64
	p int
}

// rivalCursors walk the pools of the contested versions across rounds
// (RED-202, C31, D345). Each version keeps its own cursor, so a version
// that comes or goes never moves another's; the versions take turns, one
// pool ask each, from the one after the version served last. Each pool is
// asked of every peer in turn before the version moves on to its next
// pool, and a version wraps to its first pool after its last.
type rivalCursors struct {
	at   map[rivalKey]*rivalCursor
	last rivalKey
	any  bool // last names a version served
}

// rivalPick is one weight ask of the rival cursors: pool k of version
// rivals[v], of peer p.
type rivalPick struct {
	v, p int
	k    uint64
}

// picks returns the next n (pool, peer) asks of the versions rivals (in
// a fixed order: series by id, then held order) with peers peers, and
// moves the cursors on. Cursors of versions no longer listed are dropped.
// Every pool of every listed version comes up within
// count×peers×len(rivals)/n rounds of its version's cursor, however many
// pools a version has and whatever versions come or go meanwhile.
func (rc *rivalCursors) picks(rivals []rivalVer, peers, n int) []rivalPick {
	if rc.at == nil {
		rc.at = map[rivalKey]*rivalCursor{}
	}
	listed := make(map[rivalKey]bool, len(rivals))
	start := 0
	for i, r := range rivals {
		key := rivalKey{r.series, r.bid}
		listed[key] = true
		if rc.any && key == rc.last {
			start = i + 1
		}
	}
	for key := range rc.at {
		if !listed[key] {
			delete(rc.at, key)
		}
	}
	if len(rivals) == 0 || peers <= 0 || n <= 0 {
		return nil
	}
	out := make([]rivalPick, 0, n)
	for empty := 0; len(out) < n && empty < len(rivals); {
		v := start % len(rivals)
		start++
		r := rivals[v]
		if r.count == 0 {
			empty++
			continue
		}
		empty = 0
		key := rivalKey{r.series, r.bid}
		c, ok := rc.at[key]
		if !ok {
			c = &rivalCursor{}
			rc.at[key] = c
		}
		if c.k >= r.count {
			c.k, c.p = 0, 0
		}
		c.p = min(c.p, peers-1) // fewer peers now: the pool is not skipped
		out = append(out, rivalPick{v: v, p: c.p, k: c.k})
		if c.p++; c.p >= peers {
			c.p, c.k = 0, c.k+1
		}
		rc.last, rc.any = key, true
	}
	return out
}

// versionHolder is what contestedVersions reads of a series' versions.
type versionHolder interface {
	Release(id hash.Hash) (series.Release, bool)
}

// contestedVersions returns, of the batch versions held (parents first),
// those of the first batch number held in more than one version and of
// every later number: the versions whose weight decides between rivals
// (Q8 with B1.2: batch k and every later batch built on each version).
// It returns none while no batch number has rivals.
func contestedVersions(hd versionHolder, held []hash.Hash) []hash.Hash {
	serial := make(map[hash.Hash]uint64, len(held))
	count := map[uint64]int{}
	for _, bid := range held {
		r, ok := hd.Release(bid)
		if !ok {
			continue
		}
		serial[bid] = r.Batch.Serial
		count[r.Batch.Serial]++
	}
	first, found := uint64(0), false
	for k, n := range count {
		if n > 1 && (!found || k < first) {
			first, found = k, true
		}
	}
	if !found {
		return nil
	}
	var out []hash.Hash
	for _, bid := range held {
		if k, ok := serial[bid]; ok && k >= first {
			out = append(out, bid)
		}
	}
	return out
}

// chaseAnchor is where a chase of pool pid asks from: this node's leading
// pool entry of it, or the pool root when it holds none, so a pool it has
// nothing of is fetched whole (C13.2, D344).
func (h *Host) chaseAnchor(id, pid hash.Hash) (hash.Hash, bool) {
	if tip, ok := h.ownTip(id, pid); ok && tip != (hash.Hash{}) {
		return tip, true
	}
	if _, ok := h.issuers[id]; !ok {
		return hash.Hash{}, false
	}
	return poolentry.Root(h.seriesHash(id), pid), true
}
