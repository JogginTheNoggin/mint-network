package p2p

import (
	"errors"
	"fmt"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Step 6a (D276): credit-series pool items over the wire. A credit entry,
// pool entry or leveled layer a peer pushes in a series this node follows
// goes to the node's one home of that series' pools (node.AddCreditEntry,
// AddPoolPage, AddLayer: Black's C13, C14), charged to the sender's revert
// budget (C6). What happens next follows the result:
//
//   - taken (held and new): a first delivery for the sender, and passed on
//     to every other peer of the series that lists FeatureCreditItems
//     (FW 4 to 8, G15.1); a switch of batch versions reloads the node;
//   - known: nothing, and not a repeat;
//   - invalid in itself: an offence, as any invalid item;
//   - Unknown (a pool id no held version has, or not indexed yet),
//     Missing, Deferred, or not followed: never an offence and never kept
//     as seen (C8, C10, C11), so the same item sent again, once what it
//     waits on is here, is taken. A Deferred entry is kept for the chase,
//     which takes it in again uncharged (C6, D296).
//
// The node keeps no seen list of its own for these items: the versions
// answer Known for what they hold, so a repeat costs one routing and a
// lookup. The asks the results name (Want: the batch of an unknown pool
// id, missing entries) are made from step 6b (creditask.go).

// creditItemMsg is the message that pushes one item.
func (h *Host) creditItemMsg(t wire.Type, id hash.Hash, body []byte) wire.Message {
	m := wire.Message{Body: body}
	m.Type, m.Section = t, wire.SeriesSection(h.issuers[id], id)
	return m
}

// PassCreditItem pushes a credit entry, pool entry or leveled layer of
// series id to every peer of the series that lists FeatureCreditItems,
// but skip. The node calls it for an item it took in.
func (h *Host) PassCreditItem(t wire.Type, id hash.Hash, body []byte, skip string) {
	if h.holdBehindRun(t, id, body, skip) {
		return // passed on after its batch is announced (S6-18, D316)
	}
	h.passCreditItem(t, id, body, skip)
}

// passCreditItem is PassCreditItem with no hold: each item goes behind
// its own batch's release where that waits in a peer's background queue
// (S6-18, RED-190).
func (h *Host) passCreditItem(t wire.Type, id hash.Hash, body []byte, skip string) {
	m := h.creditItemMsg(t, id, body)
	var bid, pid hash.Hash
	located := false // the item's pool and batch, worked out once if a peer has a scope list
	locate := func() (hash.Hash, bool) {
		if !located {
			bid, pid = h.itemBatch(t, id, body)
			located = true
		}
		return bid, bid != (hash.Hash{})
	}
	var told hash.Hash // the item's pool, worked out once if a peer's tips are due
	for _, p := range h.verifiedFor(m.Section) {
		if p.id == skip {
			continue
		}
		if t == wire.TypePoolEntry && p.tipsDue.Load() {
			// Only a pool entry starts the walk a tip would (Black R42 D
			// note, D327): a credit entry or layer leaves the tip due.
			if told == (hash.Hash{}) {
				told, _ = itemPool(t, body)
			}
			p.noteTold(told)
		}
		if p.scoped {
			if b, ok := locate(); ok && !p.wantsPool(m.Section, b, pid) {
				continue // not a pool its scope list names (S6-12, D314)
			}
		}
		h.sendItem(p, m, locate)
	}
}

// onBuilt passes on a credit entry or pool entry the node built and took
// in (S8-02, D360), or a leveled layer it ground (S8-08), as any item taken from a peer is: a credit-path item,
// type 15 or 16, to every peer of the series that lists
// FeatureCreditItems, never type 11.
func (h *Host) onBuilt(it node.CreditItem) {
	switch {
	case it.Credit != nil:
		h.PassCreditItem(wire.TypeCreditEntry, it.Series, it.Credit.Encode(), "")
	case it.Pool != nil:
		h.PassCreditItem(wire.TypePoolEntry, it.Series, it.Pool.Encode(), "")
	case it.Layer != nil:
		h.PassCreditItem(wire.TypeLeveled, it.Series, wire.EncodeLeveled(it.PoolID, *it.Layer), "")
	}
}

// handleCreditItem takes in one pushed pool item. Its budget is spent
// only when it was not news (ORANGE-072): dispatch let it through while
// the sender was within its budget, without spending, so a peer that
// passes on what it took, at whatever rate the network makes items, is
// never over it, while one that sends repeats, or layers on nothing held,
// is held to the budget as before. An item that waits on what its sender
// was asked for spends only once the ask is stale (C15, creditask.go).
func (h *Host) handleCreditItem(p *peer, m wire.Message, st *wire.EntryStat) error {
	spend, err := h.takeCreditItemFree(p, m, false, st)
	if err != nil || !spend {
		return err
	}
	_, act := h.tr.Budget(p.key, budgetKind(m.Type), time.Now())
	return h.act(p, act)
}

// takeCreditItem takes in again one pushed pool item that waited on an
// ask (retake) and reports whether it spends its sender's budget.
func (h *Host) takeCreditItem(p *peer, m wire.Message) (bool, error) {
	return h.takeCreditItemAs(p, m, false, true, nil)
}

// takeCreditItemFree takes in one pool item; free takes the item
// uncharged, as the chase gives again an entry kept over its sender's
// roll budget (C6.2, D296).
func (h *Host) takeCreditItemFree(p *peer, m wire.Message, free bool, st *wire.EntryStat) (bool, error) {
	return h.takeCreditItemAs(p, m, free, false, st)
}

// takeCreditItemAs is takeCreditItemFree; retaken marks an item taken in
// again once what it waited on came (retake).
func (h *Host) takeCreditItemAs(p *peer, m wire.Message, free, retaken bool, st *wire.EntryStat) (bool, error) {
	if m.Section.Depth != 2 {
		return false, fmt.Errorf("%w: a pool item outside a series section", wire.ErrMalformed)
	}
	id := m.Section.Series
	if iss, ok := h.issuers[id]; !ok || iss != m.Section.Issuer {
		return true, nil // not a series this node follows
	}
	run, ok := h.n.Engine().Series(id)
	if !ok {
		return true, nil
	}
	now := time.Now()
	heldAgain := false // a free re-take refused and held for the next second (C19)
	from := creditpool.Sender{Spend: func(n uint64) bool {
		ok, act := h.tr.Spend(p.key, tracking.KindRevert, n, now)
		if err := h.act(p, act); err != nil {
			return false
		}
		return ok
	}}
	if free {
		// Its work checked: not charged to its sender (C6.2), but its
		// roll is paid from the chase's node-wide steps a second; over
		// them it comes back Deferred and is kept again (RED-185, D297).
		fx := itemHash(m, run)
		from = creditpool.Sender{Spend: func(n uint64) bool {
			return h.chaseSteps.spendFor(n, h.cfg.ChaseStepRate, time.Now(), fx)
		}}
		defer func() {
			// A held roll's try ended other than over the budget: the
			// hold goes, and the other re-takes spend again (C19).
			if heldAgain {
				return
			}
			if chaseTried(&h.chaseSteps, &h.chaseItems, fx, p.id) {
				h.chaseItems.wake()
			}
		}()
	}
	var res node.PoolsAdded
	var err error
	var pid, x hash.Hash
	var hashed func() hash.Hash // the item's hash, worked out once
	var pe *poolentry.Entry
	var askKind uint8
	requested, chained := false, false
	defer func() {
		// An item from p taken: a next page that waited on it is asked
		// now, not at the next second (C32).
		if p.hasExtWait() {
			h.pageWaiting(p, time.Now())
		}
	}()
	kind := "credit-entry"
	switch m.Type {
	case wire.TypeCreditEntry:
		e, derr := credit.Decode(m.Body)
		if derr != nil {
			return false, fmt.Errorf("%w: credit entry: %v", wire.ErrMalformed, derr)
		}
		pid, askKind = e.Pool, wire.AskCreditEntries
		if p.asking(askKind) {
			x = e.Hash(run)
			requested = p.answered(askKind, x)
		}
		hashed = func() hash.Hash {
			if x == (hash.Hash{}) {
				x = e.Hash(run)
			}
			return x
		}
		if !requested && p.chainAnswer(m.RequestID, m.Type, hashed, e.Previous) {
			requested, chained = true, true
			hashed()
		}
		res, err = h.n.AddCreditEntry(id, e, from)
	case wire.TypePoolEntry:
		kind = "pool-entry"
		e, derr := poolentry.Decode(m.Body)
		if derr != nil {
			return false, fmt.Errorf("%w: pool entry: %v", wire.ErrMalformed, derr)
		}
		pid, askKind = e.Pool, wire.AskPoolEntries
		if p.asking(askKind) {
			x = e.Hash(run.Hash())
			requested = p.answered(askKind, x)
		}
		hashed = func() hash.Hash {
			if x == (hash.Hash{}) {
				x = e.Hash(run.Hash())
			}
			return x
		}
		if !requested && p.chainAnswer(m.RequestID, m.Type, hashed, e.Previous) {
			requested, chained = true, true
			hashed()
		}
		pe = e
		res, err = h.n.AddPoolPage(id, []*poolentry.Entry{e}, from)
	case wire.TypeLeveled:
		kind = "layer"
		var l layer.Leveled
		var derr error
		pid, l, derr = wire.DecodeLeveled(m.Body)
		if derr != nil {
			return false, derr
		}
		// A layer of an extension this node asked for (variant 2):
		// requested data, as the entries it comes with (S6-08, D339).
		requested = p.extAnswer(m.RequestID)
		res, err = h.n.AddLayer(id, pid, l)
	default:
		return false, nil
	}
	// A late answer to an ask of p handed on (D342): neither charged nor
	// passed on, as requested data is not.
	late := !requested && askKind != 0 && p.lateAnswer(m.RequestID, now)
	if chained && m.Type == wire.TypePoolEntry && taken(res, m.Type) {
		// A pool entry new here, in an answer: an extension's page that
		// brought it made progress (RED-200, D343).
		p.extFresh(m.RequestID)
	}
	if hashed != nil {
		// Its sender's stated entry weight, a hint only, is kept once the
		// item is taken here for a pool held: past its budget, with the
		// hash worked out for it, off the read loop (S6-10, D340;
		// RED-198, D341).
		if st != nil && err == nil && len(res.Results) > 0 && !res.Results[len(res.Results)-1].Unknown {
			h.keepStatedItem(p, m.Section, run, hashed(), *st, now)
		}
		if pe != nil && p.stats2 {
			h.checkPoolStat(p, pe, hashed())
		}
	}
	if requested {
		rid := m.RequestID
		if rid == (hash.Hash{}) {
			rid = x
		}
		h.sampleAnswer(p, rid, now) // how quick, for hedge (ORANGE-080)
	}
	if requested && !chained {
		// The entry asked for is here: its ask holds (D292), and only
		// this, not an answer to another ask, keeps it from other peers
		// past hedge (RED-183, D293).
		h.gotEntry(p, askKey{askKind, x})
	}
	if err != nil {
		if creditpool.Invalid(err) && !errors.Is(err, engine.ErrUnknownSeries) && !errors.Is(err, node.ErrNotKnown) {
			return false, invalidItem{err: fmt.Errorf("passed on a %s that does not check: %w", kind, err), kind: kind}
		}
		return !requested, nil
	}
	if len(res.Results) > 0 && !res.Results[len(res.Results)-1].Unknown {
		// The items from p kept under the batch-of ask for pid are taken
		// in again (ORANGE-074 P2), taken from the ask before it is
		// forgotten, which drops what waits on it (RED-177, ORANGE-075).
		var bw []wire.Message
		if p.waiting() {
			bw = p.takeWaiting(wire.AskBatchOf, pid)
		}
		p.forget(wire.AskBatchOf, pid) // its batch is here
		if err := h.retake(p, bw); err != nil {
			return false, err
		}
	}
	if !taken(res, m.Type) {
		if !requested && !late && askKind != 0 && h.withheldItems.any() && known(res) {
			// Held already, as requested data from another peer and so
			// not passed on: p's push of it is passed on now (C18.1).
			// Its hash is worked out only while one is withheld.
			if x == (hash.Hash{}) {
				x = itemHash(m, run)
			}
			if h.withheldItems.pushed(x, p.id, now) {
				h.log.Info("entry taken as requested passed on, as pushed", "series", id.Short(), "kind", kind, "from", p.short())
				h.PassCreditItem(m.Type, id, m.Body, p.id)
				return false, nil
			}
		}
		if !requested && !late && known(res) {
			// A valid item held already: counted by kind, as a repeat of
			// a transaction or an entry is (G16.3, D302).
			h.tr.Item(p.key, m.Section.Text(), kind, now)
			if m.Type == wire.TypePoolEntry && !p.weighedTip(id, pid) {
				// A pushed pool entry held already, as a tip sent on
				// connect is to a node that restarts: the peer may count
				// more of its layers, which only a weight ask shows, and
				// the check would ask a minute or more on. It is asked
				// now, once a pool per tipWeighAgain (D518), so a heavier
				// answer starts the chase and its layered refetch at once
				// (D447, D510), and a lighter one on this node's own tip
				// has p's layers asked too (handleWeightReply). An ask
				// with no room is tried again on the next such push.
				if h.weigh(p, id, pid, ccTopK, hashed()) {
					p.noteWeighedTip(id, pid)
				}
			}
		}
		// An answer may itself wait on what is older: it asks for that
		// too (ORANGE-073), but is never charged.
		// An entry p sent as asked: what it waits on is asked of p, and
		// may push out the chain answers kept before it, which this node
		// asks for again once it is taken (C18.2, D290, RED-183).
		var w hash.Hash
		if requested && askKind != 0 {
			if w = m.RequestID; w == (hash.Hash{}) {
				w = x
			}
		}
		if deferred(res) && askKind != 0 {
			// Over its sender's roll budget: kept for the chase, which
			// takes it in again uncharged (C6, D296).
			if x == (hash.Hash{}) {
				x = itemHash(m, run)
			}
			switch {
			case free && h.chaseSteps.holdFor(x, m, p.id):
				// Refused for being over what was left of a second: the
				// next second is its (C19); the chase hands it first.
				heldAgain = true
				h.chaseItems.wake()
			default:
				// Kept again from a free re-take, the chase is not woken
				// for it: the step budget refills only with the second.
				h.keepForChase(p, m, x, !free)
			}
		}
		var tip hash.Hash // the pool entry that waits, noted for its pool (C43)
		if pe != nil && r0Missing(res) {
			tip = hashed()
		}
		spend := h.waiting(p, m.Section, res, pid, w, tip, m.Type == wire.TypeCreditEntry, now) && !free
		if spend && p.retookLately(m, now) {
			// The copy this peer sent again of an item it sent while it
			// waited, which this node kept and took in since: what C8
			// asks of it, not a repeat (ORANGE-075).
			spend = false
		}
		p.keepWaiting(m, res, pid, w, m.Section, now)
		if chained {
			// An entry of a chain answer kept waiting: those after it in
			// the answer wait on it without asking again (D288). So too
			// one this node's bounds could not keep, whose answer is
			// asked for again (C18.2): each after it asking for the one
			// before would ask for the answer again an entry at a time.
			p.sawChainEntry(x, m.RequestID, now)
		} else if requested && askKind == wire.AskCreditEntries && p.walkNotedOf(x) {
			// The Previous a walk's credit entry waits on, come with an
			// older page and waiting itself: the pool entry that lists
			// it waits on it without asking (ORANGE-084).
			p.sawChainEntry(x, m.RequestID, now)
		}
		if requested && askKind != 0 && known(res) {
			// Held already, as another peer sent it first: the ask to p
			// is answered all the same. What waits on it from p is taken
			// in, the ask is forgotten, and an ask made again from redo
			// that it ends lets the next go, where it was left open and
			// held the walk with p for resumeIdle, twice (ORANGE-079).
			if x == (hash.Hash{}) {
				x = itemHash(m, run)
			}
			var ws []wire.Message
			if p.waiting() {
				ws = p.takeWaiting(askKind, x)
			}
			p.forget(askKind, x)
			if err := h.retake(p, ws); err != nil {
				return false, err
			}
			if !chained {
				h.resumeChains(p, now, false)
			}
		}
		if requested || late {
			return false, nil // asked for: never charged
		}
		return spend, nil
	}
	if !requested && !late {
		// A requested item is not news the peer pushed: not rewarded
		// (D278), and, as the design says of all requested data, not
		// passed on (G15.2, FW 8, D282). Items kept waiting and taken
		// again were pushed, and are passed on.
		h.tr.FirstDelivery(p.key, m.Section.Text(), kind, now)
		h.PassCreditItem(m.Type, id, m.Body, p.id)
	}
	if (requested || free || retaken) && askKind != 0 {
		// An entry asked for, or given again by the chase, or a pushed
		// one taken in again once the entries it waited on came (a tip
		// sent on connect, the walk behind it asked): the targets it
		// made newly held may have layers this node never counted, or
		// forgot, so they are asked of p (S6-06, C7.3, D312; C46, D447).
		// Before, a connect tip that waited never had its own layers
		// asked, so a node could hold a peer's tip and stay lighter.
		h.wantLayers(p, id, pid, res)
	}
	// The items from p that waited on this entry are taken in again
	// (ORANGE-073): never charged, as they waited on an ask. The entry may
	// be an answer, or an item that waited itself. They are taken from
	// the ask before it is forgotten, which drops what waits on it
	// (RED-177).
	var ws []wire.Message
	if askKind != 0 && p.waiting() {
		if x == (hash.Hash{}) {
			x = itemHash(m, run)
		}
		ws = p.takeWaiting(askKind, x)
	}
	if (requested || late) && askKind != 0 {
		// Requested data is not passed on (FW 8); noted, so another
		// peer's push of it is (C18.1, D290).
		if x == (hash.Hash{}) {
			x = itemHash(m, run)
		}
		h.withheldItems.add(x, p.id, now)
	}
	if requested {
		p.forget(askKind, x) // answered and taken
	}
	if err := h.retake(p, ws); err != nil {
		return false, err
	}
	if askKind != 0 && h.othersWaiting(p) {
		// Items other peers kept waiting on this entry, on asks deferred
		// to p's or made in parallel, are taken in again too (D292).
		if x == (hash.Hash{}) {
			x = itemHash(m, run)
		}
		if err := h.takeOthersWaiting(p, askKind, x); err != nil {
			return false, err
		}
	}
	if requested && !chained {
		// The entry asked for, which ends its answer, is taken: once the
		// chain answers kept are taken too, the one this node's bounds
		// pushed out last is asked for again (C18.2).
		h.resumeChains(p, now, false)
	}
	if res.Switched && h.cfg.Reload != nil {
		h.log.Info("reloading to run the chain the batch versions selected", "series", id.Short())
		h.cfg.Reload()
	}
	return false, nil
}

// waiting reports whether an item that was not taken spends its sender's
// budget, asking the sender for what it waits on (C15): an Unknown item
// asks for the batch holding its pool id, a Missing one for the entries
// it builds on; Indexing and Deferred items wait free; anything else (a
// repeat, a layer on nothing held in a held pool) spends.
//
// An entry of p's answer to the ask for rid (rid set) asks p for what it
// waits on even when another peer has that ask: p just showed it holds
// the chain, and a peer that pushed ahead of the walk cannot hold each
// step back (RED-183, D293).
func (h *Host) waiting(p *peer, sec wire.Section, res node.PoolsAdded, pid, rid, tip hash.Hash, credit bool, now time.Time) bool {
	if len(res.Results) == 0 {
		return true
	}
	r := res.Results[len(res.Results)-1]
	switch {
	case r.Indexing, r.Pool.Deferred:
		return false
	case r.Unknown:
		return h.waitOn(p, sec, wire.AskBatchOf, []hash.Hash{pid}, now)
	case r.Pool.Missing:
		// The pool is noted, so a walk back this entry starts and the
		// ask bound stops goes on from the regular check (C43, D408).
		h.noteUnplaced(sec.Series, pid, tip, now)
		var ces, pes []hash.Hash
		for _, w := range r.Pool.Want {
			switch w.Kind {
			case creditpool.WantCreditEntry:
				ces = append(ces, w.Hash)
			case creditpool.WantPoolEntry:
				pes = append(pes, w.Hash)
			}
		}
		// A credit entry wants only its Previous (ORANGE-084).
		a := h.waitAskFor(p, sec, wire.AskCreditEntries, ces, rid, credit, now)
		b := h.waitAsk(p, sec, wire.AskPoolEntries, pes, rid, now)
		if !credit && len(pes) == 0 && p.endWalk(rid) {
			// A pool entry of a walk's answer whose Previous is held: the
			// walk brings nothing older, so the credit asks noted for it
			// go now, not when its own ask, which may wait on them, is
			// taken or expires (D576; each noted ask still goes once).
			h.flushNoted(p, now)
		}
		return a || b
	}
	return true
}

// r0Missing reports whether res says the item waits on entries before it.
func r0Missing(res node.PoolsAdded) bool {
	return len(res.Results) > 0 && res.Results[len(res.Results)-1].Pool.Missing
}

// itemHash is the hash of the credit or pool entry m pushes.
func itemHash(m wire.Message, run *series.Series) hash.Hash {
	switch m.Type {
	case wire.TypeCreditEntry:
		if e, err := credit.Decode(m.Body); err == nil {
			return e.Hash(run)
		}
	case wire.TypePoolEntry:
		if e, err := poolentry.Decode(m.Body); err == nil {
			return e.Hash(run.Hash())
		}
	}
	return hash.Hash{}
}

// deferred reports whether res says the item was over its sender's roll
// budget.
func deferred(res node.PoolsAdded) bool {
	return len(res.Results) > 0 && res.Results[len(res.Results)-1].Pool.Deferred
}

// known reports whether res says the item was held already.
func known(res node.PoolsAdded) bool {
	return len(res.Results) > 0 && res.Results[len(res.Results)-1].Pool.Known
}

// taken reports whether the one item of res was held and new.
func taken(res node.PoolsAdded, t wire.Type) bool {
	if len(res.Results) == 0 {
		return false
	}
	r := res.Results[len(res.Results)-1]
	if r.Batch == (hash.Hash{}) && t != wire.TypeLeveled {
		// An implied series: its CreditPools answer with Pool only.
		return heldNew(r)
	}
	if t == wire.TypeLeveled {
		return res.Counted && !r.Unknown && !r.Pool.Known
	}
	return heldNew(r)
}

func heldNew(r seriesver.Result) bool {
	return !r.Unknown && !r.Indexing && !r.Pool.Known && !r.Pool.Deferred && !r.Pool.Missing
}
