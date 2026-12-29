package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-10 (G14.4, D340): to a peer that lists entry weights at version 2,
// each credit and pool entry of an answer comes as a stated item, with
// the item's request id and its stated entry weight: the sender's own own(m) or
// own(p) and Total, which pass the cheap checks (a pool entry's figure at
// least the sum of its credit entries'; no figure below Total layers at
// the minimum layer strength). A peer that does not list it gets none.
func TestS610CreditItemsComeWithTheirStatedEntryWeights(t *testing.T) {
	in := newItemNet(t, 1, nil)
	pushChain(t, in, 4)
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	hd, _ := a.n.Engine().Versions(in.id)
	cp, _ := hd.Pools(in.batch)
	minW := weight.OfStrength(run.MinLayerStrength())
	root := poolentry.Root(in.h, in.pid)
	for _, fs := range [][]wire.Feature{feats11, feats10} {
		r := dialRawWith(t, a, []wire.Section{in.sec}, fs)
		verified(t, a, r)
		a2 := wire.ExtensionAsk{Variant: wire.ExtWithCredits, Pool: in.pid, Anchor: root}
		body := a2.Encode()
		rid := wire.RequestID(wire.TypeExtensionAsk, in.sec, body)
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: in.sec, RequestID: rid}, Body: body})
		var credits weight.Sum
		stats, items := 0, 0
		for deadline := time.Now().Add(10 * time.Second); ; {
			m, _, err := r.readUntil(deadline)
			if err != nil {
				t.Fatalf("no extension reply: %v", err)
			}
			if m.RequestID != rid {
				continue
			}
			if m.Type == wire.TypeExtensionReply {
				break
			}
			var st *wire.EntryStat
			if m.Type == wire.TypeStatedItem {
				si, err := wire.DecodeStatedItem(m.Body)
				if err != nil {
					t.Fatal(err)
				}
				if minW.MulUint64(uint64(si.Stat.Total)).Greater(si.Stat.Weight) {
					t.Fatalf("a figure below Total at the minimum: %+v", si.Stat)
				}
				st, stats = &si.Stat, stats+1
				m.Type, m.Body = si.Type, si.Body
			}
			if m.Type != wire.TypeCreditEntry && m.Type != wire.TypePoolEntry {
				continue
			}
			items++
			if st == nil {
				if len(fs) == len(feats11) {
					t.Fatalf("a %s with no stated entry weight", m.Type)
				}
				continue
			}
			var x hash.Hash
			var w weight.Weight
			var total uint32
			if m.Type == wire.TypeCreditEntry {
				e, _ := credit.Decode(m.Body)
				x = e.Hash(run)
				w, total, _ = cp.CreditStat(x)
				credits.Add(st.Weight)
			} else {
				e, _ := poolentry.Decode(m.Body)
				x = e.Hash(in.h)
				w, total, _ = cp.PoolStat(x)
				if cs := credits.Weight(); cs.Greater(st.Weight) {
					t.Fatalf("pool entry figure %s below its credit entries' %s", st.Weight, cs)
				}
			}
			if st.Weight.Cmp(w) != 0 || st.Total != total {
				t.Fatalf("stat %+v for %s, own figures %s/%d", st, x.Short(), w, total)
			}
		}
		if len(fs) == len(feats11) && (items == 0 || stats != items) {
			t.Fatalf("%d stated entry weights for %d items", stats, items)
		}
		if len(fs) == len(feats10) && stats != 0 {
			t.Fatalf("%d stated entry weights to a peer below version 2", stats)
		}
	}
}

// S6-10 (B1.7, D340): a stated figure never changes a verdict or a
// weight. The same pool entries are pushed to two nodes, one with stated
// entry weights far above the truth before each and one with none: both
// take them, select the same tip and compute the same weight. A stat
// below Total at the minimum layer strength, or a pool entry stated
// below the sum of its credit entries, is dropped and counted, never an
// offence.
func TestS610AStatedFigureNeverChangesAVerdictOrAWeight(t *testing.T) {
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 3))
	var nodes []*tnode
	for i, fs := range [][]wire.Feature{feats11, {{Name: wire.FeatureCreditItems, Ver: wire.WeightAskVersion}, {Name: wire.FeatureScope5, Ver: 1}}} {
		n, _ := chainNode(t, []string{"s", "u"}[i], testutil.OpenChainParams(), in.x, nil)
		r := dialRawWith(t, n, []wire.Section{in.sec}, fs)
		verified(t, n, r)
		for j, l := range hist {
			for _, ceb := range l.ces {
				if i == 0 {
					st := wire.EntryStat{Weight: weight.OfStrength(100), Total: 1}
					if j == 1 {
						st = wire.EntryStat{Weight: weight.OfStrength(1), Total: 1 << 30} // below Total at the minimum: dropped
					}
					r.write(wire.Message{Header: wire.Header{Type: wire.TypeStatedItem, Section: in.sec}, Body: wire.StatedItem{Type: wire.TypeCreditEntry, Stat: st, Body: ceb}.Encode()})
					continue
				}
				r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ceb})
			}
			if i == 0 {
				st := wire.EntryStat{Weight: weight.OfStrength(120)}
				if j == 2 {
					st.Weight = weight.OfStrength(90) // below its credit entries'
				}
				r.write(wire.Message{Header: wire.Header{Type: wire.TypeStatedItem, Section: in.sec}, Body: wire.StatedItem{Type: wire.TypePoolEntry, Stat: st, Body: l.pe}.Encode()})
				continue
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: l.pe})
		}
		nodes = append(nodes, n)
	}
	tip := hist[len(hist)-1].h
	for _, n := range nodes {
		eventually(t, "each node to select the pushed history", func() bool { return selTip(n, in) == tip })
	}
	var ws []weight.Weight
	for _, n := range nodes {
		hd, _ := n.n.Engine().Versions(in.id)
		cp, _ := hd.Pools(in.batch)
		w, _ := cp.WeightOf(tip)
		ws = append(ws, w)
	}
	if ws[0].Cmp(ws[1]) != 0 {
		t.Fatalf("stated figures changed the weight: %s against %s", ws[0], ws[1])
	}
	if _, _, bad := p2p.WeightCounts(nodes[0].h); bad != 2 {
		t.Fatalf("%d stats dropped, want 2 (Total, then the sum)", bad)
	}
	var pid string
	for _, p := range nodes[0].h.Peers() {
		pid = p.ID
	}
	if _, ok := nodes[0].h.StatedEntryWeight(pid, hist[0].h); !ok {
		t.Fatal("a stat that passed its checks was not kept")
	}
	if _, ok := nodes[0].h.StatedEntryWeight(pid, hist[2].h); ok {
		t.Fatal("a pool entry stated below its credit entries kept its stat")
	}
	now := time.Now()
	for _, key := range nodes[0].h.Tracker().Keys() {
		if st := nodes[0].h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged %.1f for stated entry weights", key, st.FlagTotal)
		}
	}
}

// extItems asks a for an extension of in's pool from its root over r and
// returns, for each credit or pool entry of the answer, the size of the
// message as written and whether it came with a stated entry weight.
func extItems(t *testing.T, in *itemNet, r *rawPeer) (sizes []int, stated []bool) {
	t.Helper()
	a2 := wire.ExtensionAsk{Variant: wire.ExtWithCredits, Pool: in.pid, Anchor: poolentry.Root(in.h, in.pid)}
	body := a2.Encode()
	rid := wire.RequestID(wire.TypeExtensionAsk, in.sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: in.sec, RequestID: rid}, Body: body})
	for deadline := time.Now().Add(10 * time.Second); ; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no extension reply: %v", err)
		}
		if m.RequestID != rid {
			continue
		}
		switch m.Type {
		case wire.TypeExtensionReply:
			return sizes, stated
		case wire.TypeStatedItem, wire.TypeCreditEntry, wire.TypePoolEntry:
			sizes, stated = append(sizes, len(m.EncodeFor(true))), append(stated, m.Type == wire.TypeStatedItem)
		}
	}
}

// W-56 (D342): the size checks see the plain item, so an item its stat
// would take past one frame goes plain, with no stat, and is counted;
// the link stays. Here the frame limit is lowered to the largest plain
// item of the answer.
func TestW56AnItemItsStatWouldTakePastAFrameGoesPlain(t *testing.T) {
	in := newItemNet(t, 1, nil)
	pushChain(t, in, 4)
	a := in.nodes[0]
	r10 := dialRawWith(t, a, []wire.Section{in.sec}, feats10)
	verified(t, a, r10)
	plain, _ := extItems(t, in, r10)
	limit := 0
	for _, n := range plain {
		limit = max(limit, n)
	}
	if limit == 0 {
		t.Fatal("no items in the answer")
	}
	t.Cleanup(p2p.SetFrameLimit(limit))
	r := dialRawWith(t, a, []wire.Section{in.sec}, feats11)
	verified(t, a, r)
	sizes, stated := extItems(t, in, r)
	if len(sizes) != len(plain) {
		t.Fatalf("%d items, %d plain before: one was left out", len(sizes), len(plain))
	}
	nPlain := 0
	for i, n := range sizes {
		if n > limit {
			t.Fatalf("item %d of %d bytes past the frame limit of %d", i, n, limit)
		}
		if !stated[i] {
			nPlain++
		}
	}
	if nPlain == 0 || p2p.StatedPlain(a.h) != int64(nPlain) {
		t.Fatalf("%d items plain, %d counted", nPlain, p2p.StatedPlain(a.h))
	}
	// The link stays: a second ask is answered.
	if again, _ := extItems(t, in, r); len(again) != len(plain) {
		t.Fatalf("%d items on the second ask", len(again))
	}
}

// White R51 (D342): a peer below credit-items 11 is never weighed (since
// S9-23, never kept), and a
// stated item from a peer not at entry-weights 2 is ignored like an
// unknown type: not taken, never an offence, and the link stays, so the
// same items sent plain are taken.
func TestS610ItemsAndAsksOnlyAtTheirVersions(t *testing.T) {
	t.Parallel()
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 2))
	n, _ := chainNode(t, "v", testutil.OpenChainParams(), in.x, nil)
	// Since S9-23 (D498) a peer below credit-items 11 is not kept at all,
	// so it can never be weighed.
	if closed, _ := dialBelowFloor(t, n, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.ExtensionVersion}, {Name: wire.FeatureScope5, Ver: 1}}, 5*time.Second); !closed {
		t.Fatal("a peer below credit-items 11 was kept")
	}
	// feats10 is raised to the floor and lists no entry-weights.
	r := dialRawWith(t, n, []wire.Section{in.sec}, feats10)
	verified(t, n, r)
	for _, l := range hist {
		for _, ceb := range l.ces {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeStatedItem, Section: in.sec}, Body: wire.StatedItem{Type: wire.TypeCreditEntry, Stat: wire.EntryStat{Weight: weight.OfStrength(100), Total: 1}, Body: ceb}.Encode()})
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeStatedItem, Section: in.sec}, Body: wire.StatedItem{Type: wire.TypePoolEntry, Stat: wire.EntryStat{Weight: weight.OfStrength(120)}, Body: l.pe}.Encode()})
	}
	tip := hist[len(hist)-1].h
	for end := time.Now().Add(time.Second); time.Now().Before(end); {
		if selTip(n, in) == tip {
			t.Fatal("stated items from a peer not at entry-weights 2 were taken")
		}
		r.readUntil(time.Now().Add(50 * time.Millisecond))
	}
	for _, l := range hist {
		for _, ceb := range l.ces {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ceb})
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: l.pe})
	}
	eventually(t, "the items sent plain to be taken", func() bool {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
		return selTip(n, in) == tip
	})
	if _, _, bad := p2p.WeightCounts(n.h); bad != 0 {
		t.Fatalf("%d stats checked from a peer not at entry-weights 2", bad)
	}
	now := time.Now()
	for _, key := range n.h.Tracker().Keys() {
		if st := n.h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged %.1f for stated items below their version", key, st.FlagTotal)
		}
	}
}
