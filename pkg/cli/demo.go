package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// The demo runs on the credit path (S8-18, D399): payments are held per
// credit, built into credit entries, which pool entries list, and layers
// are leveled layers on a pool entry. Four in-process engines pass every
// item to each other, the way peers do over types 10 and up; an engine set
// offline takes nothing until it comes back, when each side passes the
// other what it built meanwhile.

// demoItem is one item a demo node passes on: a transaction, a credit
// entry, a pool entry or a leveled layer.
type demoItem struct {
	tx    *tx.Tx
	ce    *credit.Entry
	pe    *poolentry.Entry
	layer *layer.Leveled
}

// demoNet is a few in-process engines that pass items to each other.
type demoNet struct {
	nodes   []*engine.Engine
	s       *series.Series
	pool    uint64
	offline map[int]bool
	// missed holds, per offline node, the items it did not take, and
	// built what it built while offline, both in order.
	missed map[int][]demoItem
	built  map[int][]demoItem
	out    io.Writer
	quiet  bool
}

func (d *demoNet) say(format string, a ...any) {
	if !d.quiet {
		fmt.Fprintf(d.out, format+"\n", a...)
	}
}

// take hands one item to node i. A refusal (a spend that conflicts with
// what the node holds, an item it already has) is the node's answer, not
// the demo's failure.
func (d *demoNet) take(i int, it demoItem) {
	e, id := d.nodes[i], d.s.ID()
	switch {
	case it.tx != nil:
		_, _ = e.HoldCreditTx(id, it.tx, false)
	case it.ce != nil:
		_, _ = e.AddCreditEntry(id, it.ce, creditpool.Sender{})
	case it.pe != nil:
		_, _ = e.AddPoolPage(id, []*poolentry.Entry{it.pe}, creditpool.Sender{})
	case it.layer != nil:
		_, _, _ = e.AddLayer(id, d.s.PoolID(d.pool), *it.layer)
	}
}

// pass hands an item node from made to every other node online, and keeps
// it for the nodes offline (or, from an offline node, for its return).
func (d *demoNet) pass(from int, it demoItem) {
	if d.offline[from] {
		d.built[from] = append(d.built[from], it)
		return
	}
	for i := range d.nodes {
		switch {
		case i == from:
		case d.offline[i]:
			d.missed[i] = append(d.missed[i], it)
		default:
			d.take(i, it)
		}
	}
}

// back brings node i online: it takes what it missed, and the others take
// what it built while offline.
func (d *demoNet) back(i int) {
	delete(d.offline, i)
	for _, it := range d.missed[i] {
		d.take(i, it)
	}
	for _, it := range d.built[i] {
		for j := range d.nodes {
			if j != i && !d.offline[j] {
				d.take(j, it)
			}
		}
	}
	delete(d.missed, i)
	delete(d.built, i)
}

// tip returns node i's selected tip, height and weight of the pool.
func (d *demoNet) tip(i int) (hash.Hash, uint64, weight.Weight) {
	cp, ok := d.nodes[i].CreditPools(d.s.ID())
	if !ok {
		return hash.Hash{}, 0, weight.Zero
	}
	t, h, _ := cp.Selected(d.pool)
	_, w, _ := cp.TopK(d.pool, 0)
	return t, h, w
}

// status prints node 0's view of the pool and whether the online nodes
// agree on it.
func (d *demoNet) status(label string) (hash.Hash, weight.Weight) {
	t, h, w := d.tip(0)
	agree, on := true, 0
	for i := range d.nodes {
		if d.offline[i] {
			continue
		}
		on++
		ot, _, ow := d.tip(i)
		agree = agree && ot == t && ow.Cmp(w) == 0
	}
	d.say("  %-30s pool tip %s  height %d  weight %-8s %d nodes online agree: %v",
		label, t.Short(), h, w, on, agree)
	return t, w
}

// submit hands a payment to node i, as `poon pay` does (SubmitTx), and
// passes it on.
func (d *demoNet) submit(i int, t *tx.Tx) error {
	if _, err := d.nodes[i].SubmitTx(t); err != nil {
		return err
	}
	d.pass(i, demoItem{tx: t})
	return nil
}

// build has node i build the next credit entry of each of serials from
// their pending payments, then the pool's next pool entry listing them,
// as `poon build credit` and `poon build pool` do; it takes each in and
// passes it on.
func (d *demoNet) build(i int, serials ...uint64) (hash.Hash, error) {
	ctx, e, id := context.Background(), d.nodes[i], d.s.ID()
	for _, m := range serials {
		ce, ch, err := e.BuildCreditEntry(ctx, id, d.s.Credit(m), 0, 1<<16)
		if err != nil {
			return hash.Hash{}, fmt.Errorf("demo: credit entry of credit %d: %w", m, err)
		}
		if _, err := e.AddCreditEntry(id, ce, creditpool.Sender{}); err != nil {
			return hash.Hash{}, err
		}
		d.say("    node %d builds credit entry %s of credit %d with %d payment(s)", i, ch.Short(), m, len(ce.Txs))
		d.pass(i, demoItem{ce: ce})
	}
	pe, ph, err := e.BuildPoolEntry(ctx, id, d.s.PoolID(d.pool), 0, 1<<16)
	if err != nil {
		return hash.Hash{}, fmt.Errorf("demo: pool entry: %w", err)
	}
	if _, err := e.AddPoolPage(id, []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
		return hash.Hash{}, err
	}
	d.say("    node %d builds pool entry %s listing %d credit entr(ies)", i, ph.Short(), len(serials))
	d.pass(i, demoItem{pe: pe})
	return ph, nil
}

// work has node i grind a leveled layer on pool entry ph, as `poon work
// -level 1 -target ph` does, take it in and pass it on.
func (d *demoNet) work(i int, ph hash.Hash, start, tries uint64) {
	e, id := d.nodes[i], d.s.ID()
	l, err := e.GrindLeveled(context.Background(), id, layer.LevelPoolEntry, ph, start, tries, engine.Grind{})
	if err != nil {
		return
	}
	if _, counted, err := e.AddLayer(id, d.s.PoolID(d.pool), l); err != nil || !counted {
		return
	}
	d.say("    node %d adds a pool entry layer of strength %d on %s", i, l.Strength(d.s.Hash()), ph.Short())
	d.pass(i, demoItem{layer: &l})
}

// settlement prints what node i reads of payment t (`poon pay -status`'s
// read, S8-06): its level, whether a selected pool entry holds it, and
// bar_X(p).
func (d *demoNet) settlement(i int, who string, t *tx.Tx) engine.Settlement {
	st, _ := d.nodes[i].Settlement(d.s.ID(), t.Credit, t.TID(d.s.Hash()))
	d.say("  node %d reads %s: level %s, selected %v, bar %s", i, who, st.Level(), st.Selected, st.Bar)
	return st
}

func demo(out io.Writer, quiet bool) error {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	d := &demoNet{
		s: s, pool: 1, out: out, quiet: quiet,
		offline: map[int]bool{}, missed: map[int][]demoItem{}, built: map[int][]demoItem{},
	}
	for i := 0; i < 4; i++ {
		e := engine.New(engine.DefaultConfig())
		e.AddSeries(s)
		if err := e.FollowPool(s.ID(), d.pool); err != nil {
			return err
		}
		d.nodes = append(d.nodes, e)
	}
	d.say("Series %s: %d credits of %d units, pool size %d. Following pool 1 (credits 4 to 7) on the credit path.",
		s.ID().Short(), s.Credits(), s.Supply(), s.PoolSize())
	d.say("Four full nodes pass every item to each other in process.\n")

	d.say("1. Alice claims credit 4, Bob claims credit 5. Each claim goes in its credit's first credit entry.")
	ca, cb := k.Claim(4, testutil.P("alice", 100)), k.Claim(5, testutil.P("bob", 100))
	if err := d.submit(0, ca); err != nil {
		return err
	}
	if err := d.submit(1, cb); err != nil {
		return err
	}
	p1, err := d.build(2, 4, 5)
	if err != nil {
		return err
	}
	d.work(3, p1, 0, 4000)
	d.status("after the claims")

	d.say("\n2. Node 3 goes offline. Alice pays the store 30 units; Bob pays Dave 40.")
	d.offline[3] = true
	pay := k.Spend(4, []testutil.In{k.Out(ca, 0, "alice")}, testutil.P("store", 30), testutil.P("alice2", 70))
	bob := k.Spend(5, []testutil.In{k.Out(cb, 0, "bob")}, testutil.P("dave", 40), testutil.P("bob2", 60))
	if err := d.submit(0, pay); err != nil {
		return err
	}
	if err := d.submit(1, bob); err != nil {
		return err
	}
	p2, err := d.build(0, 4, 5)
	if err != nil {
		return err
	}
	d.work(1, p2, 1<<32, 4000)
	d.work(2, p2, 2<<32, 4000)
	_, honest := d.status("after the payments")
	d.settlement(2, "the store's payment", pay)

	d.say("\n3. Offline, node 3 takes Alice's second spend of credit 4 and grinds its own pool entry on the claims.")
	rivalTx := k.Spend(4, []testutil.In{k.Out(ca, 0, "alice")}, testutil.P("alice-hidden", 100))
	if err := d.submit(3, rivalTx); err != nil {
		return err
	}
	rival, err := d.build(3, 4)
	if err != nil {
		return err
	}
	for i := uint64(0); i < 64; i++ {
		d.work(3, rival, (10+i)<<32, 20000)
		if _, _, w := d.tip(3); w.Greater(honest) {
			break
		}
	}
	d.say("  node 3 comes back online; each side passes the other what it built.")
	d.back(3)
	won, wonW := d.status("after the rival")
	if won != rival {
		return fmt.Errorf("demo: the rival never overtook")
	}
	if st := d.settlement(0, "the store's payment", pay); st.Selected {
		return fmt.Errorf("demo: the store's payment is still selected under the rival")
	}
	d.settlement(0, "Bob's payment to Dave", bob)

	d.say("\n4. The store's side adds work to its pool entry until its history is heavier again.")
	var back hash.Hash
	var backW weight.Weight
	for i := uint64(0); i < 64; i++ {
		d.work(2, p2, (100+i)<<32, 20000)
		if back, backW = d.status("store defending"); back == p2 {
			break
		}
	}
	st := d.settlement(0, "the store's payment", pay)
	fmt.Fprintf(out, "\nSummary: honest weight %s, rival won at %s, final weight %s; store's payment selected again: %v (level %s).\n",
		honest, wonW, backW, st.Selected, st.Level())
	if !st.Selected {
		return fmt.Errorf("demo: the honest history did not return")
	}
	return nil
}
