package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// feats10 lists extension asks (S6-08, D339).
var feats10 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.ExtensionVersion}, {Name: wire.FeatureScope5, Ver: 1}}

// chainLink is one pool entry of a test history, with its credit entries.
type chainLink struct {
	h   hash.Hash
	pe  []byte
	ces [][]byte
}

// historyOf returns the pool entries a holds, from the pool's first after
// the root to tip pes, oldest first, with their credit entries.
func historyOf(t *testing.T, in *itemNet, pes []hash.Hash) []chainLink {
	t.Helper()
	hd, _ := in.nodes[0].n.Engine().Versions(in.id)
	var out []chainLink
	for _, x := range append([]hash.Hash{in.pe}, pes...) {
		e, ok := hd.PoolEntry(x)
		if !ok {
			t.Fatalf("pool entry %s not held", x.Short())
		}
		l := chainLink{h: x, pe: e.Encode()}
		for _, c := range e.Credits {
			ce, ok := hd.CreditEntry(c)
			if !ok {
				t.Fatalf("credit entry %s not held", c.Short())
			}
			l.ces = append(l.ces, ce.Encode())
		}
		out = append(out, l)
	}
	return out
}

// askExt sends an extension ask from r and reads what answers it: the
// pool entries' bytes in order, how many credit entries and layers came,
// and the reply.
func askExt(t *testing.T, r *rawPeer, sec wire.Section, a wire.ExtensionAsk) (pes [][]byte, ces, ls int, rep wire.ExtensionReply) {
	t.Helper()
	body := a.Encode()
	rid := wire.RequestID(wire.TypeExtensionAsk, sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: sec, RequestID: rid}, Body: body})
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no extension reply: %v", err)
		}
		if m.RequestID != rid {
			continue
		}
		switch m.Type {
		case wire.TypePoolEntry:
			pes = append(pes, m.Body)
		case wire.TypeCreditEntry:
			ces++
		case wire.TypeLeveled:
			ls++
		case wire.TypeExtensionReply:
			rep, err := wire.DecodeExtensionReply(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			return pes, ces, ls, rep
		}
	}
}

// S6-08 (HD 5.1, 5.6, D339): a node answers an extension ask from the
// pool root (the full history) a page at a time, in the selected
// history's order, with what each variant asks for, and the asker takes
// the whole history in about N / page round trips, at a page of one too
// (no depth limits). A weight to beat it does not top is "nothing
// heavier"; an anchor off its selected history is "heavier, not from
// this entry"; a pool it does not hold, "not held".
func TestS608AnExtensionIsServedAPageAtATime(t *testing.T) {
	in := newItemNet(t, 1, nil)
	const n = 30
	pes := pushChain(t, in, n)
	want := historyOf(t, in, pes)
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	// Three layers on the first pool entry, for variant 2.
	pusher := in.raw(t, 0)
	var next uint64
	for i := 0; i < 3; i++ {
		l, ok := layer.GrindLeveled(in.h, layer.LevelPoolEntry, in.pe, next, run.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		next = l.Nonce + 1
		pusher.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: in.sec}, Body: wire.EncodeLeveled(in.pid, l)})
	}
	eventually(t, "a to count the layers", func() bool { return len(counted(a, in.id, in.pid, layer.LevelPoolEntry, in.pe)) == 3 })
	r := dialRawWith(t, a, []wire.Section{in.sec}, feats10)
	verified(t, a, r)
	root := poolentry.Root(in.h, in.pid)
	for _, c := range []struct {
		variant uint8
		limit   uint16
	}{{wire.ExtPoolEntries, 8}, {wire.ExtWithCredits, 8}, {wire.ExtWithLayers, 8}, {wire.ExtPoolEntries, 1}} {
		anchor := root
		var got [][]byte
		ces, ls, asks := 0, 0, 0
		for {
			p, c2, l2, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Variant: c.variant, Pool: in.pid, Anchor: anchor, Limit: c.limit})
			asks++
			if rep.Status != wire.ExtFollows || len(p) == 0 || len(p) > int(c.limit) {
				t.Fatalf("variant %d, page %d: status %d, %d pool entries", c.variant, asks, rep.Status, len(p))
			}
			got, ces, ls = append(got, p...), ces+c2, ls+l2
			anchor = rep.Last
			if !rep.More {
				break
			}
		}
		if len(got) != len(want) {
			t.Fatalf("variant %d at %d a page: %d pool entries of %d", c.variant, c.limit, len(got), len(want))
		}
		for i := range want {
			if string(got[i]) != string(want[i].pe) {
				t.Fatalf("variant %d: pool entry %d out of order", c.variant, i)
			}
		}
		if pages := (len(want) + int(c.limit) - 1) / int(c.limit); asks != pages {
			t.Fatalf("variant %d at %d a page: %d asks for %d pool entries", c.variant, c.limit, asks, len(want))
		}
		wantCes, wantLs := 0, 0
		if c.variant >= wire.ExtWithCredits {
			for _, l := range want {
				wantCes += len(l.ces)
			}
		}
		if c.variant == wire.ExtWithLayers {
			wantLs = 3
		}
		if ces != wantCes || ls < wantLs || (c.variant != wire.ExtWithLayers && ls != 0) {
			t.Fatalf("variant %d: %d credit entries (want %d), %d layers (want %d)", c.variant, ces, wantCes, ls, wantLs)
		}
	}
	tip := want[len(want)-1].h
	stated := func() []byte {
		_, _, _, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Pool: in.pid, Anchor: tip})
		return rep.Stated
	}()
	if _, _, _, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Pool: in.pid, Anchor: root, Beat: stated}); rep.Status != wire.ExtNotHeavier {
		t.Fatalf("a weight to beat equal to the peer's: status %d", rep.Status)
	}
	if _, _, _, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Pool: in.pid, Anchor: hash.Hash{7}}); rep.Status != wire.ExtNotFrom {
		t.Fatalf("an anchor off the selected history: status %d", rep.Status)
	}
	if _, _, _, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Pool: hash.Hash{8}, Anchor: root}); rep.Status != wire.ExtNotHeld {
		t.Fatalf("a pool not held: status %d", rep.Status)
	}
	// W-55 (D340): a variant this build does not know is "not held", and
	// the asker stays connected with no offence.
	if _, _, _, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Variant: 3, Pool: in.pid, Anchor: root}); rep.Status != wire.ExtNotHeld || len(rep.Stated) != 0 {
		t.Fatalf("an unknown variant: status %d", rep.Status)
	}
	if _, _, _, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Pool: in.pid, Anchor: tip, Beat: stated}); rep.Status != wire.ExtNotHeavier {
		t.Fatalf("after an unknown variant: status %d", rep.Status)
	}
	now := time.Now()
	for _, key := range a.h.Tracker().Keys() {
		if st := a.h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged %.1f", key, st.FlagTotal)
		}
	}
}

// serveExt answers b's extension asks from r out of hist, from the pool
// root, until stop closes: an anchor not in hist (nor the root) is
// "heavier, not from this entry". It counts the asks in asks.
func serveExt(r *rawPeer, sec wire.Section, root hash.Hash, hist []chainLink, stop chan struct{}, asks *int) {
	for {
		select {
		case <-stop:
			return
		default:
		}
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil || m.Type != wire.TypeExtensionAsk {
			continue
		}
		a, err := wire.DecodeExtensionAsk(m.Body)
		if err != nil {
			return
		}
		*asks++
		rep := wire.ExtensionReply{Pool: a.Pool, Anchor: a.Anchor, Stated: []byte{1, 0, 0, 0, 0, 0, 0, 0, 0}}
		from := -1
		if a.Anchor == root {
			from = 0
		}
		for i, l := range hist {
			if l.h == a.Anchor {
				from = i + 1
			}
		}
		if from < 0 {
			rep.Status = wire.ExtNotFrom
		} else {
			end := min(from+int(a.Limit), len(hist))
			for _, l := range hist[from:end] {
				if a.Variant >= wire.ExtWithCredits {
					for _, ce := range l.ces {
						r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec, RequestID: m.RequestID}, Body: ce})
					}
				}
				r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec, RequestID: m.RequestID}, Body: l.pe})
				rep.Last = l.h
			}
			rep.Status, rep.More = wire.ExtFollows, end < len(hist)
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	}
}

// S6-08 (HD 5.1, 5.2, D339): a node on another branch of a pool steps
// back from its own leading pool entry when a heavier peer answers
// "heavier, not from this entry", finds the fork (here the pool root),
// and takes the peer's history a page at a time, at the smallest page
// too, switching to it on the weight it computes: one ask for the step
// back and one a page.
func TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory(t *testing.T) {
	in := newItemNet(t, 1, nil)
	const n = 20
	hist := historyOf(t, in, pushChain(t, in, n))
	root := poolentry.Root(in.h, in.pid)
	for _, limit := range []uint16{8, 1} {
		b, _ := chainNode(t, map[uint16]string{8: "b", 1: "c"}[limit], testutil.OpenChainParams(), in.x, nil)
		run, _ := b.n.Engine().Series(in.id)
		// b's own branch: one pool entry from the root, of another claim.
		k := in.x[1].Batch.StartPool
		serial, _ := run.PoolRange(k)
		ce, _, err := credit.Build(context.Background(), run, serial, credit.Root(in.h, in.pid, serial), []*tx.Tx{testutil.NewKeys(run).Claim(serial, testutil.P("zed", 100))}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		heads, err := poolentry.HeadsOf(run, k)
		if err != nil {
			t.Fatal(err)
		}
		f, fh, err := poolentry.Build(context.Background(), run, heads, root, []*credit.Entry{ce}, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		pusher := dialRawWith(t, b, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
		verified(t, b, pusher)
		pusher.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ce.Encode()})
		pusher.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: f.Encode()})
		hd, _ := b.n.Engine().Versions(in.id)
		eventually(t, "b to hold its own branch", func() bool { _, ok := hd.PoolEntry(fh); return ok })
		r := dialRawWith(t, b, []wire.Section{in.sec}, feats10)
		verified(t, b, r)
		stop := make(chan struct{})
		done := make(chan struct{})
		asks := 0
		go func() { defer close(done); serveExt(r, in.sec, root, hist, stop, &asks) }()
		before := p2p.ExtAsks(b.h)
		// Only r serves: the pusher, raised to the credit-items floor
		// since S9-23 (D498), is at the version but answers nothing.
		if !b.h.Extend(r.id.String(), in.id, in.pid, wire.ExtWithCredits, limit) {
			t.Fatal("no peer to ask")
		}
		tip := hist[len(hist)-1].h
		eventuallyFor(t, 30*time.Second, "b to take the peer's history", func() bool { _, ok := hd.PoolEntry(tip); return ok })
		eventually(t, "b to select it", func() bool {
			cp, ok := hd.Pools(in.batch)
			if !ok {
				return false
			}
			k, _ := cp.PoolIndex(in.pid)
			t2, _, _ := cp.Selected(k)
			return t2 == tip
		})
		close(stop)
		<-done
		pages := (len(hist) + int(limit) - 1) / int(limit)
		if got := int(p2p.ExtAsks(b.h) - before); got != 1+pages || asks != got {
			t.Fatalf("at %d a page: %d asks (served %d) for a step back and %d pages", limit, got, asks, pages)
		}
	}
}
