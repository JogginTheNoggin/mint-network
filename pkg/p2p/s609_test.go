package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// feats11 lists weight and top K asks and stated entry weights on credit
// items (S6-09, S6-10, D340).
var feats11 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.WeightAskVersion}, {Name: wire.FeatureEntryWeights, Ver: wire.CreditStatVersion}, {Name: wire.FeatureScope5, Ver: 1}}

// rootBranch builds a one pool entry history of in's pool from the pool
// root, claiming its first serial to name: a rival to in's own.
func rootBranch(t *testing.T, in *itemNet, name string) (*credit.Entry, *poolentry.Entry, hash.Hash) {
	t.Helper()
	run, _ := in.nodes[0].n.Engine().Series(in.id)
	k := in.x[1].Batch.StartPool
	serial, _ := run.PoolRange(k)
	ce, _, err := credit.Build(context.Background(), run, serial, credit.Root(in.h, in.pid, serial), []*tx.Tx{testutil.NewKeys(run).Claim(serial, testutil.P(name, 100))}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, ph, err := poolentry.Build(context.Background(), run, heads, poolentry.Root(in.h, in.pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	return ce, pe, ph
}

// askWeight sends a weight ask from r and returns its reply.
func askWeight(t *testing.T, r *rawPeer, sec wire.Section, a wire.WeightAsk) wire.WeightReply {
	t.Helper()
	body := a.Encode()
	rid := wire.RequestID(wire.TypeWeightAsk, sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightAsk, Section: sec, RequestID: rid}, Body: body})
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no weight reply: %v", err)
		}
		if m.Type == wire.TypeWeightReply && m.RequestID == rid {
			rep, err := wire.DecodeWeightReply(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			return rep
		}
	}
}

// selTip is tn's selected pool entry of in's pool.
func selTip(tn *tnode, in *itemNet) hash.Hash {
	hd, ok := tn.n.Engine().Versions(in.id)
	if !ok {
		return hash.Hash{}
	}
	cp, ok := hd.Pools(in.batch)
	if !ok {
		return hash.Hash{}
	}
	k, _ := cp.PoolIndex(in.pid)
	tip, _, _ := cp.Selected(k)
	return tip
}

// S6-09 (HD 5.10, 5.11, D340): a weight ask is answered with the node's
// own computed weight of its selected history, k 0 or not; the tips of
// its inactive histories only when node policy answers top K, at most
// p2p.top_k of them, heaviest first, never the selected tip; and a pool
// it does not hold is "not held".
func TestS609AWeightAskIsAnsweredWithTheWeightAndTopKOnlyWhenOn(t *testing.T) {
	for _, topK := range []int{0, 1} {
		in := newItemNet(t, 1, func(c *p2p.Config) { c.TopK = topK })
		pes := pushChain(t, in, 4)
		a := in.nodes[0]
		pusher := in.raw(t, 0)
		var branches []hash.Hash
		for _, name := range []string{"xan", "yul"} {
			ce, pe, ph := rootBranch(t, in, name)
			pusher.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ce.Encode()})
			pusher.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: pe.Encode()})
			branches = append(branches, ph)
		}
		hd, _ := a.n.Engine().Versions(in.id)
		eventually(t, "a to hold both branches", func() bool {
			_, x := hd.PoolEntry(branches[0])
			_, y := hd.PoolEntry(branches[1])
			return x && y
		})
		if tip := selTip(a, in); tip != pes[len(pes)-1] {
			t.Fatalf("a selected %s, not its longest history", tip.Short())
		}
		r := dialRawWith(t, a, []wire.Section{in.sec}, feats11)
		verified(t, a, r)
		cp, _ := hd.Pools(in.batch)
		k, _ := cp.PoolIndex(in.pid)
		_, own, _ := cp.TopK(k, 0)
		for _, kk := range []uint8{0, 5} {
			rep := askWeight(t, r, in.sec, wire.WeightAsk{K: kk, Pool: in.pid})
			w, _ := weight.FromBytes(rep.Stated)
			if rep.Status != wire.WeightHeld || w.Cmp(own) != 0 {
				t.Fatalf("top_k %d, k %d: status %d, stated %s (own %s)", topK, kk, rep.Status, w, own)
			}
			want := min(int(kk), topK)
			if len(rep.Tips) != want || !rep.CheckTips() {
				t.Fatalf("top_k %d, k %d: %d tips, want %d", topK, kk, len(rep.Tips), want)
			}
			for _, tp := range rep.Tips {
				if tp.Tip != branches[0] && tp.Tip != branches[1] {
					t.Fatalf("listed %s, not an inactive tip", tp.Tip.Short())
				}
				tw, _ := weight.FromBytes(tp.Weight)
				if cw, _ := cp.WeightOf(tp.Tip); cw.Cmp(tw) != 0 {
					t.Fatalf("tip stated %s, its history weighs %s", tw, cw)
				}
			}
		}
		if rep := askWeight(t, r, in.sec, wire.WeightAsk{K: 1, Pool: hash.Hash{9}}); rep.Status != wire.WeightNotHeld || len(rep.Tips) != 0 {
			t.Fatalf("a pool not held: status %d", rep.Status)
		}
	}
}

// S6-09 (HD 5.10, D340): K orders what is fetched, never what is
// selected. A node asks a peer answering top K at 1 for its weight and
// top K: it fetches the one inactive history listed, by hash, and never
// the one past K; it takes the peer's selected history, which no top K
// lists, and selects it on the weight it computes. At the next weight
// reply it checks the listed tip's stated weight against what its
// entries weigh here, and finds nothing stated above.
func TestS609KOrdersWhatIsFetchedNeverWhatIsSelected(t *testing.T) {
	in := newItemNet(t, 1, func(c *p2p.Config) { c.TopK = 1 })
	pes := pushChain(t, in, 6)
	a := in.nodes[0]
	pusher := in.raw(t, 0)
	var branches []hash.Hash
	for _, name := range []string{"xan", "yul"} {
		ce, pe, ph := rootBranch(t, in, name)
		pusher.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ce.Encode()})
		pusher.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: pe.Encode()})
		branches = append(branches, ph)
	}
	hda, _ := a.n.Engine().Versions(in.id)
	eventually(t, "a to hold both branches", func() bool {
		_, x := hda.PoolEntry(branches[0])
		_, y := hda.PoolEntry(branches[1])
		return x && y
	})
	cpa, _ := hda.Pools(in.batch)
	k, _ := cpa.PoolIndex(in.pid)
	top, _, _ := cpa.TopK(k, 2)
	if len(top) != 2 {
		t.Fatalf("a holds %d inactive histories", len(top))
	}
	listed, past := top[0].Hash, top[1].Hash
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, func(c *p2p.Config) { c.TopK = 1 })
	b.connect(a)
	eventually(t, "b connected", func() bool { return len(b.h.Peers()) > 0 })
	var aid string
	for _, p := range b.h.Peers() {
		aid = p.ID
	}
	eventually(t, "b to weigh a", func() bool { return b.h.Weigh(aid, in.id, in.pid, 4) })
	hdb := func() bool { _, ok := b.n.Engine().Versions(in.id); return ok }
	eventually(t, "b to hold the series", hdb)
	hd, _ := b.n.Engine().Versions(in.id)
	tip := pes[len(pes)-1]
	eventuallyFor(t, 30*time.Second, "b to take the listed history and a's selected one", func() bool {
		_, x := hd.PoolEntry(listed)
		_, y := hd.PoolEntry(tip)
		return x && y
	})
	eventually(t, "b to select a's selected history", func() bool { return selTip(b, in) == tip })
	if _, ok := hd.PoolEntry(past); ok {
		t.Fatal("b fetched the history past K")
	}
	eventually(t, "b to weigh a again", func() bool { return b.h.Weigh(aid, in.id, in.pid, 4) })
	time.Sleep(200 * time.Millisecond)
	if bad, short, _ := p2p.WeightCounts(b.h); bad != 0 || short != 0 {
		t.Fatalf("an honest peer: %d replies contradicting themselves, %d tips stated above", bad, short)
	}
}

// S6-09 (D340): a peer's stated weights are hints. A reply whose tips
// contradict themselves (a tip heavier than the stated weight) has its
// tips ignored and nothing is fetched by them; a tip stated heavier than
// its entries then weigh here is counted at the next reply, never an
// offence; and the node still selects only on its own computed weight.
func TestS609AStatedWeightIsCheckedAgainstTheEntriesSent(t *testing.T) {
	t.Parallel()
	in := newItemNet(t, 1, nil)
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
	r := dialRawWith(t, b, []wire.Section{in.sec}, feats11)
	verified(t, b, r)
	ce, pe, ph := rootBranch(t, in, "xan")
	var rid string
	for _, p := range b.h.Peers() {
		rid = p.ID
	}
	// next answers b's next weight ask with rep, and returns what b
	// asks after it within wait.
	next := func(rep wire.WeightReply, wait time.Duration) []wire.Message {
		t.Helper()
		if !b.h.Weigh(rid, in.id, in.pid, 4) {
			t.Fatal("no weight ask")
		}
		deadline := time.Now().Add(10 * time.Second)
		for {
			m, _, err := r.readUntil(deadline)
			if err != nil {
				t.Fatalf("no weight ask: %v", err)
			}
			if m.Type == wire.TypeWeightAsk {
				r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
				break
			}
		}
		var out []wire.Message
		for end := time.Now().Add(wait); ; {
			m, _, err := r.readUntil(end)
			if err != nil {
				return out
			}
			out = append(out, m)
		}
	}
	huge := weight.OfStrength(200).Bytes()
	small := []byte{1}
	// Contradicts itself: the tip is stated heavier than the history.
	for _, m := range next(wire.WeightReply{Pool: in.pid, Stated: small, Tips: []wire.TopTip{{Tip: ph, Weight: huge}}}, 300*time.Millisecond) {
		if m.Type == wire.TypeCreditAsk {
			t.Fatal("b fetched a tip from a reply that contradicts itself")
		}
	}
	if bad, _, _ := p2p.WeightCounts(b.h); bad != 1 {
		t.Fatalf("%d replies contradicting themselves, want 1", bad)
	}
	// Stated far above what its entries weigh: b fetches it by hash.
	asked := false
	for _, m := range next(wire.WeightReply{Pool: in.pid, Stated: huge, Tips: []wire.TopTip{{Tip: ph, Weight: huge}}}, 500*time.Millisecond) {
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		a, err := wire.DecodeCreditAsk(m.Body)
		if err != nil || a.Kind != wire.AskPoolEntries || len(a.Hashes) != 1 || a.Hashes[0] != ph {
			continue
		}
		asked = true
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec, RequestID: ph}, Body: ce.Encode()})
		r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec, RequestID: ph}, Body: pe.Encode()})
	}
	if !asked {
		t.Fatal("b did not fetch the listed tip")
	}
	hd, _ := b.n.Engine().Versions(in.id)
	eventually(t, "b to take the tip", func() bool { _, ok := hd.PoolEntry(ph); return ok })
	next(wire.WeightReply{Pool: in.pid, Stated: huge}, 200*time.Millisecond)
	if _, short, _ := p2p.WeightCounts(b.h); short != 1 {
		t.Fatalf("%d tips stated above their entries, want 1", short)
	}
	cp, _ := hd.Pools(in.batch)
	k, _ := cp.PoolIndex(in.pid)
	if _, w, _ := cp.TopK(k, 0); w.Cmp(weight.OfStrength(200)) >= 0 {
		t.Fatalf("a stated weight was counted: %s", w)
	}
	now := time.Now()
	for _, key := range b.h.Tracker().Keys() {
		if st := b.h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged %.1f for stated weights", key, st.FlagTotal)
		}
	}
}
