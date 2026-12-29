package sim

import (
	"errors"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The credit path (S9-05, G24.1, D429).
//
// A simulated node carries the credit series' items: transactions held per credit
// (Engine.HoldCreditTx), credit entries (Engine.AddCreditEntry), pool
// entries (Engine.AddPoolPage), leveled layers at the pool entry, credit
// entry and transaction levels (Engine.AddLayer), batch layers, and batch
// releases, rival versions included (seriesver.Holder.AddRelease). Each
// node floods what it takes in and has not seen; an item that waits for
// another (creditpool's Missing) is parked and the missing item is asked
// of the sender; an item of a pool no held batch version has (Unknown) is
// parked until a release arrives. Nothing here is the byte form or
// pkg/p2p's asks and budgets: like the rest of the simulator, it models
// what reaches each node and when (D71), and every choice comes from the
// run's seed.

// creditNode is one node's credit-path state.
type creditNode struct {
	// items are the credit-path items the node took in, by hash, to
	// answer asks; order is the order taken, for catching up a peer.
	items map[hash.Hash]msg
	order []hash.Hash
	// layers lists the layers taken on each target, by layer hash.
	layers map[hash.Hash][]hash.Hash
	// waiting holds items parked on the hash of an item they wait for;
	// unknown those of a pool no held batch version has (C10).
	waiting map[hash.Hash][]waiter
	unknown []waiter
	asked   map[hash.Hash]Time
	// Counters, for the reports.
	stats CreditStats
}

type waiter struct {
	from int
	m    msg
}

// CreditStats counts what one node's credit path did.
type CreditStats struct {
	// CreditEntries, PoolEntries and Releases count items taken in.
	CreditEntries int `json:"credit_entries"`
	PoolEntries   int `json:"pool_entries"`
	Releases      int `json:"releases"`
	// Layers counts layers counted, by level (batch, pool entry, credit
	// entry, transaction).
	Layers [4]int `json:"layers"`
	// Switches counts switches of a pool's selected history; Carried and
	// Void the displaced transactions those switches carried back to
	// pending or made void (S8-11, D381).
	Switches int `json:"switches"`
	Carried  int `json:"carried"`
	Void     int `json:"void"`
	// BatchSwitches counts switches of the selected batch chain.
	BatchSwitches int `json:"batch_switches"`
	// Parked counts items that waited for another item or a release.
	Parked int `json:"parked"`
}

func (c *CreditStats) add(o CreditStats) {
	c.CreditEntries += o.CreditEntries
	c.PoolEntries += o.PoolEntries
	c.Releases += o.Releases
	for i := range c.Layers {
		c.Layers[i] += o.Layers[i]
	}
	c.Switches += o.Switches
	c.Carried += o.Carried
	c.Void += o.Void
	c.BatchSwitches += o.BatchSwitches
	c.Parked += o.Parked
}

// creditState returns n's credit-path state, made on first use.
func (n *Node) creditState() *creditNode {
	if n.cr == nil {
		n.cr = &creditNode{
			items:   map[hash.Hash]msg{},
			layers:  map[hash.Hash][]hash.Hash{},
			waiting: map[hash.Hash][]waiter{},
			asked:   map[hash.Hash]Time{},
		}
	}
	return n.cr
}

// CreditStats returns what node n's credit path did so far.
func (n *Node) CreditStats() CreditStats {
	if n.cr == nil {
		return CreditStats{}
	}
	return n.cr.stats
}

// CreditStats sums every node's credit-path counters.
func (s *Sim) CreditStats() CreditStats {
	var c CreditStats
	for _, n := range s.nodes {
		c.add(n.CreditStats())
	}
	return c
}

// id is the simulated series' id.
func (s *Sim) id() hash.Hash { return s.s.ID() }

// itemHash returns the hash an item of m is known by.
func (s *Sim) itemHash(m msg) hash.Hash {
	h := s.s.Hash()
	switch m.kind {
	case msgCreditTx:
		return m.tx.TID(h)
	case msgCreditEntry:
		return m.ce.Hash(s.s)
	case msgPoolEntry:
		return m.pe.Hash(h)
	case msgLeveled:
		return m.lv.Hash(h)
	case msgRelease:
		return m.rel.Batch.ID(h)
	}
	return hash.Hash{}
}

// receiveCredit handles a credit-path message from a neighbour (from -1:
// the node's own wallet or builder).
func (n *Node) receiveCredit(from int, m msg) {
	switch m.kind {
	case msgCreditTx:
		if _, err := n.Eng.HoldCreditTx(n.sim.id(), m.tx, from < 0); err == nil {
			n.forward(from, m, true)
		}
	case msgCreditEntry, msgPoolEntry, msgLeveled, msgRelease:
		n.takeItem(from, m)
	case msgGetItem:
		if it, ok := n.creditState().items[m.want]; ok {
			n.sim.send(n.ID, from, it)
		}
	case msgGetLayersOn:
		c := n.creditState()
		for _, lh := range c.layers[m.want] {
			n.sim.send(n.ID, from, c.items[lh])
		}
	}
}

// takeItem hands a credit entry, pool entry, layer or release to the
// engine. One taken is kept, forwarded, and lets what waited on it go on.
func (n *Node) takeItem(from int, m msg) {
	c := n.creditState()
	key := n.sim.itemHash(m)
	if _, ok := c.items[key]; ok {
		return
	}
	var (
		wants   []hash.Hash
		layerOn []hash.Hash
		unknown bool
		held    bool
	)
	id := n.sim.id()
	note := func(r seriesver.Result) {
		if sw := r.Pool.Switch; sw != nil {
			c.stats.Switches++
			c.stats.Carried += len(sw.Carried)
			c.stats.Void += len(sw.Void)
		}
		if r.Switch != nil {
			c.stats.BatchSwitches++
		}
		for _, w := range r.Pool.Want {
			switch w.Kind {
			case creditpool.WantPoolEntry, creditpool.WantCreditEntry:
				wants = append(wants, w.Hash)
			case creditpool.WantLayers:
				layerOn = append(layerOn, w.Hash)
			}
		}
	}
	switch m.kind {
	case msgCreditEntry:
		r, err := n.Eng.AddCreditEntry(id, m.ce, creditpool.Sender{})
		if err != nil {
			return
		}
		note(r)
		unknown = r.Unknown
		held = !r.Unknown && !r.Pool.Missing && !r.Pool.Deferred
		if held && !r.Pool.Known {
			c.stats.CreditEntries++
		}
	case msgPoolEntry:
		rs, err := n.Eng.AddPoolPage(id, []*poolentry.Entry{m.pe}, creditpool.Sender{})
		if err != nil || len(rs) == 0 {
			return
		}
		r := rs[0]
		note(r)
		unknown = r.Unknown
		held = !r.Unknown && !r.Pool.Missing && !r.Pool.Deferred
		if held && !r.Pool.Known {
			c.stats.PoolEntries++
		}
	case msgLeveled:
		if m.lv.Level == layer.LevelBatch {
			hd, ok := n.Eng.Versions(id)
			if !ok {
				return
			}
			counted, sw, err := hd.AddBatchLayer(m.lv)
			if err != nil {
				return
			}
			if !counted {
				// Its batch is not held yet: it waits for the release.
				wants = append(wants, m.lv.Target)
				break
			}
			if sw != nil {
				c.stats.BatchSwitches++
			}
			held = true
			c.stats.Layers[m.lv.Level]++
			break
		}
		r, counted, err := n.Eng.AddLayer(id, m.pid, m.lv)
		if err != nil {
			return
		}
		note(r)
		unknown = r.Unknown
		switch {
		case counted:
			held = true
			if !r.Pool.Known {
				c.stats.Layers[m.lv.Level]++
			}
		case !r.Unknown:
			// Its target is not held yet: it waits for it.
			wants = append(wants, m.lv.Target)
		}
	case msgRelease:
		hd, ok := n.Eng.Versions(id)
		if !ok {
			return
		}
		r, err := hd.AddRelease(*m.rel)
		if err != nil {
			return
		}
		if r.Switch != nil {
			c.stats.BatchSwitches++
		}
		if r.Missing {
			for _, w := range r.Want {
				if w.Kind == seriesver.WantBatch {
					wants = append(wants, w.Hash)
				}
			}
			break
		}
		held = true
		if !r.Known {
			c.stats.Releases++
		}
	}
	switch {
	case held:
		c.keep(key, m)
		n.forward(from, m, true)
		for _, t := range layerOn {
			n.askLayers(from, t)
		}
		n.adoptItem(key, m)
	case unknown:
		c.stats.Parked++
		c.unknown = append(c.unknown, waiter{from, m})
	case len(wants) > 0:
		c.stats.Parked++
		for _, w := range wants {
			c.waiting[w] = append(c.waiting[w], waiter{from, m})
			n.askItem(from, w)
		}
	}
}

// keep records item m, known by key, as taken.
func (c *creditNode) keep(key hash.Hash, m msg) {
	c.items[key] = m
	c.order = append(c.order, key)
	if m.kind == msgLeveled {
		c.layers[m.lv.Target] = append(c.layers[m.lv.Target], key)
	}
	delete(c.asked, key)
}

// adoptItem hands on what waited for item m (known by key): items parked
// on its hash, on the tids it holds (a transaction-level layer), and,
// after a release, every item of a pool no version had.
func (n *Node) adoptItem(key hash.Hash, m msg) {
	c := n.creditState()
	keys := []hash.Hash{key}
	if m.kind == msgCreditEntry {
		keys = append(keys, m.ce.TIDs(n.sim.s.Hash())...)
	}
	for _, k := range keys {
		if ws := c.waiting[k]; len(ws) > 0 {
			delete(c.waiting, k)
			for _, w := range ws {
				n.takeItem(w.from, w.m)
			}
		}
	}
	if m.kind == msgRelease && len(c.unknown) > 0 {
		ws := c.unknown
		c.unknown = nil
		for _, w := range ws {
			n.takeItem(w.from, w.m)
		}
	}
}

// askAgain is how long a node waits for an item it asked for before it
// asks again.
const askAgain = 2 * Second

// askItem asks node from for the item with hash h, unless asked lately.
func (n *Node) askItem(from int, h hash.Hash) {
	c := n.creditState()
	if t, ok := c.asked[h]; from < 0 || ok && n.sim.now-t < askAgain {
		return
	}
	c.asked[h] = n.sim.now
	n.sim.stats.Fetches++
	n.sim.send(n.ID, from, msg{kind: msgGetItem, want: h})
}

// askLayers asks node from for the layers it holds on target.
func (n *Node) askLayers(from int, target hash.Hash) {
	if from < 0 {
		return
	}
	n.sim.send(n.ID, from, msg{kind: msgGetLayersOn, want: target})
}

// syncCredit sends node b every credit-path item n took, in the order
// taken, so each arrives after what it rests on.
func (n *Node) syncCredit(b int) {
	if n.cr == nil {
		return
	}
	for _, k := range n.cr.order {
		n.sim.send(n.ID, b, n.cr.items[k])
	}
}

// SubmitCredit hands a transaction to node i as a wallet would, on the
// credit path: held per credit at its credit's head as the node's own,
// and flooded if held.
func (s *Sim) SubmitCredit(i int, t *tx.Tx) error {
	n := s.nodes[i]
	if _, err := n.Eng.HoldCreditTx(s.id(), t, true); err != nil {
		return err
	}
	n.forward(-1, msg{kind: msgCreditTx, tx: t}, true)
	return nil
}

// Release hands batch release r to node i, as the issuer publishing it
// there; it reaches the other nodes by flooding.
func (s *Sim) Release(i int, r series.Release) {
	s.nodes[i].takeItem(-1, msg{kind: msgRelease, rel: &r})
}

// Versions returns node i's batch versions, for a series with explicit
// batches (nil for an implied series).
func (s *Sim) Versions(i int) *seriesver.Holder {
	hd, _ := s.nodes[i].Eng.Versions(s.id())
	return hd
}

// poolsOf returns, at node n, the credit pools that hold pool k of
// version v (the run's series when nil).
func (n *Node) poolsOf(v *series.Series, k uint64) (*creditpool.Series, bool) {
	if v == nil {
		v = n.sim.s
	}
	if hd, ok := n.Eng.Versions(n.sim.id()); ok {
		b, ok := v.BatchOfPool(k)
		if !ok {
			return nil, false
		}
		return hd.Pools(b.ID(v.Hash()))
	}
	return n.Eng.CreditPools(n.sim.id())
}

// PoolTip returns, at node i, the selected tip and weight of pool k of
// version v (the run's series when nil); the zero hash when the node
// holds nothing of it.
func (s *Sim) PoolTip(i int, v *series.Series, k uint64) (hash.Hash, weight.Weight) {
	cp, ok := s.nodes[i].poolsOf(v, k)
	if !ok {
		return hash.Hash{}, weight.Zero
	}
	x, err := cp.History(k, hash.Hash{}, 0, 0, 0, 0)
	if err != nil {
		return hash.Hash{}, weight.Zero
	}
	return x.Tip, x.Weight
}

// PoolTied reports whether the nodes select more than one tip of pool k
// of version v, all of the same weight: a tie, which each node keeps as it
// holds it until any later weight decides it (TE 5.1, D248), not a
// disagreement.
func (s *Sim) PoolTied(v *series.Series, k uint64) bool {
	t0, w0 := s.PoolTip(0, v, k)
	differ := false
	for i := range s.nodes {
		t, w := s.PoolTip(i, v, k)
		if w.Cmp(w0) != 0 {
			return false
		}
		differ = differ || t != t0
	}
	return differ
}

// PoolAgree reports whether every node selects the same tip of pool k of
// version v, with the same weight.
func (s *Sim) PoolAgree(v *series.Series, k uint64) bool {
	t0, w0 := s.PoolTip(0, v, k)
	for i := range s.nodes {
		if t, w := s.PoolTip(i, v, k); t != t0 || w.Cmp(w0) != 0 {
			return false
		}
	}
	return true
}

// CheckCreditConservation checks, at node i, that the unspent portions of
// every claimed credit of the pools [first, first+count) of version v
// (the run's series when nil), read from the credit chain at the selected
// tip, add up to exactly the supply.
func (s *Sim) CheckCreditConservation(i int, v *series.Series, first, count uint64) error {
	if v == nil {
		v = s.s
	}
	for k := first; k < first+count; k++ {
		lo, hi := v.PoolRange(k)
		for serial := lo; serial <= hi; serial++ {
			hs, err := s.nodes[i].Eng.CreditHoldings(s.id(), v.Credit(serial))
			if err != nil {
				return err
			}
			if len(hs) == 0 {
				continue
			}
			var sum uint64
			for _, h := range hs {
				sum += h.Portion.Amount
			}
			if sum != v.Supply() {
				return errors.New("sim: credit holdings do not add up to the supply")
			}
		}
	}
	return nil
}

// Included reports whether node i's selected history of pool k of version
// v includes the transaction with tid: a credit entry the selected tip's
// history names holds it.
func (s *Sim) Included(i int, v *series.Series, k uint64, tid hash.Hash) bool {
	cp, ok := s.nodes[i].poolsOf(v, k)
	if !ok {
		return false
	}
	var anchor hash.Hash
	for {
		x, err := cp.History(k, anchor, 64, 0, 0, 0)
		if err != nil || !x.OnPath {
			return false
		}
		for _, e := range x.Entries {
			for _, ce := range e.Credits {
				for _, t := range ce.Txs {
					if t.TID(s.s.Hash()) == tid {
						return true
					}
				}
			}
		}
		if !x.More || len(x.Entries) == 0 {
			return false
		}
		anchor = x.Entries[len(x.Entries)-1].Hash
	}
}

// CreditBuilder is one node building credit entries and pool entries and
// adding leveled layers in one pool at fixed periods.
type CreditBuilder struct {
	Node int
	Pool uint64
	// Version is the batch version built in (the run's series when nil).
	Version *series.Series
	// Levels are the levels the builder's layers go to, in turn: the
	// selected tip (pool entry), a credit entry the tip names, or a
	// transaction one of those holds. Empty: the pool entry level only.
	Levels  []layer.Level
	stopped bool
	turn    int
}

// Stop ends the builder's work after the current tick.
func (b *CreditBuilder) Stop() { b.stopped = true }

// StartCreditBuilder makes node i build, every buildEvery, a credit entry
// for each credit of pool k with pending transactions and then a pool
// entry naming them, and try tries nonces every workEvery for a layer, at
// the levels given in turn. Each starts at a random offset in its period.
func (s *Sim) StartCreditBuilder(i int, v *series.Series, k uint64, buildEvery, workEvery Time, tries uint64, levels ...layer.Level) *CreditBuilder {
	b := &CreditBuilder{Node: i, Pool: k, Version: v, Levels: levels}
	if b.Version == nil {
		b.Version = s.s
	}
	n := s.nodes[i]
	every := func(period Time, fn func()) {
		s.After(Time(s.rnd.Int63n(int64(period))), func() {
			fn()
			s.Every(period, func() bool {
				if b.stopped {
					return false
				}
				fn()
				return true
			})
		})
	}
	if buildEvery > 0 {
		every(buildEvery, func() { n.BuildCredit(b.Version, k) })
	}
	if workEvery > 0 && tries > 0 {
		every(workEvery, func() {
			level := layer.LevelPoolEntry
			if len(b.Levels) > 0 {
				level = b.Levels[b.turn%len(b.Levels)]
				b.turn++
			}
			n.WorkCredit(b.Version, k, level, tries)
		})
	}
	return b
}

// BuildCredit builds, for each credit of pool k of version v with pending
// transactions, a credit entry on its head, then one pool entry on the
// pool's selected tip naming them (Engine.BuildCreditEntry and
// BuildPoolEntry), takes each in as its own and sends it out. It returns
// how many credit entries it built and whether it built a pool entry.
func (n *Node) BuildCredit(v *series.Series, k uint64) (int, bool) {
	if v == nil {
		v = n.sim.s
	}
	id, ctx := n.sim.id(), n.sim.ctx()
	built := 0
	lo, hi := v.PoolRange(k)
	for serial := lo; serial <= hi; serial++ {
		m := v.Credit(serial)
		if len(n.Eng.CreditPending(id, m)) == 0 {
			continue
		}
		ce, _, err := n.Eng.BuildCreditEntry(ctx, id, m, n.nonce, 1<<20)
		n.nonce += 1 << 20
		if err != nil || n.sim.Interrupted() {
			continue
		}
		n.takeItem(-1, msg{kind: msgCreditEntry, ce: ce})
		built++
	}
	pe, _, err := n.Eng.BuildPoolEntry(ctx, id, v.PoolID(k), n.nonce, 1<<20)
	n.nonce += 1 << 20
	if err != nil || n.sim.Interrupted() {
		return built, false
	}
	n.takeItem(-1, msg{kind: msgPoolEntry, pe: pe})
	return built, true
}

// WorkCredit tries tries nonces for a layer at level on pool k of version
// v, at node n: on the selected tip (pool entry), on a credit entry the
// tip names, or on a transaction such a credit entry holds, the last two
// chosen by the run's seed. The strongest layer is taken in and sent out;
// it reports the layer's weight.
func (n *Node) WorkCredit(v *series.Series, k uint64, level layer.Level, tries uint64) (weight.Weight, bool) {
	if v == nil {
		v = n.sim.s
	}
	target, ok := n.creditTarget(v, k, level)
	if !ok {
		return weight.Weight{}, false
	}
	l, err := n.Eng.GrindLeveled(n.sim.ctx(), n.sim.id(), level, target, n.nonce, tries, engine.Grind{})
	n.nonce += tries
	if err != nil || n.sim.Interrupted() {
		return weight.Weight{}, false
	}
	n.takeItem(-1, msg{kind: msgLeveled, pid: v.PoolID(k), lv: l})
	return l.Weight(n.sim.s.Hash()), true
}

// creditTarget picks the target of a layer at level in pool k of v.
func (n *Node) creditTarget(v *series.Series, k uint64, level layer.Level) (hash.Hash, bool) {
	cp, ok := n.poolsOf(v, k)
	if !ok {
		return hash.Hash{}, false
	}
	x, err := cp.History(k, hash.Hash{}, 0, 0, 0, 0)
	if err != nil || x.Tip == x.Root {
		return hash.Hash{}, false // no pool entry yet
	}
	if level == layer.LevelPoolEntry {
		return x.Tip, true
	}
	it, ok := n.creditState().items[x.Tip]
	if !ok || it.pe == nil || len(it.pe.Credits) == 0 {
		return hash.Hash{}, false
	}
	ch := it.pe.Credits[n.sim.rnd.Intn(len(it.pe.Credits))]
	if level == layer.LevelCreditEntry {
		return ch, true
	}
	ce, ok := n.creditState().items[ch]
	if !ok || ce.ce == nil || len(ce.ce.Txs) == 0 {
		return hash.Hash{}, false
	}
	return ce.ce.Txs[n.sim.rnd.Intn(len(ce.ce.Txs))].TID(n.sim.s.Hash()), true
}
