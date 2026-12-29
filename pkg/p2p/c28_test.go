package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C28 (Black, CREDIT-ROUND-50D; D340): a page's first pool entry and
// its credit entries always go, whatever the item and byte caps, so a
// reply never names as last a pool entry it did not send. Caps that fit
// only the first credit entry (items), or no item at all (bytes), still
// bring the whole history one pool entry a page, each with its credit
// entries, and no gap.
func TestC28AFirstPoolEntryGoesWithItsCreditEntriesWhateverTheCaps(t *testing.T) {
	in := newItemNet(t, 1, nil)
	want := historyOf(t, in, pushChain(t, in, 6))
	r := dialRawWith(t, in.nodes[0], []wire.Section{in.sec}, feats10)
	verified(t, in.nodes[0], r)
	root := poolentry.Root(in.h, in.pid)
	for _, c := range []struct {
		name         string
		items, bytes int
	}{{"items", 2, 1 << 30}, {"bytes", 1 << 20, 1}} {
		restore := p2p.SetExtCaps(c.items, c.bytes)
		anchor, got, ces := root, [][]byte(nil), 0
		for asks := 0; ; asks++ {
			if asks > len(want) {
				restore()
				t.Fatalf("%s cap: more asks than pool entries", c.name)
			}
			p, c2, _, rep := askExt(t, r, in.sec, wire.ExtensionAsk{Variant: wire.ExtWithCredits, Pool: in.pid, Anchor: anchor, Limit: 8})
			if rep.Status != wire.ExtFollows || len(p) != 1 {
				restore()
				t.Fatalf("%s cap: status %d, %d pool entries (want one a page)", c.name, rep.Status, len(p))
			}
			if l := want[len(got)]; rep.Last != l.h || c2 != len(l.ces) {
				restore()
				t.Fatalf("%s cap, page %d: last %s (want %s), %d credit entries (want %d)", c.name, asks, rep.Last.Short(), l.h.Short(), c2, len(l.ces))
			}
			got, ces, anchor = append(got, p...), ces+c2, rep.Last
			if !rep.More {
				break
			}
		}
		restore()
		if len(got) != len(want) {
			t.Fatalf("%s cap: %d pool entries of %d", c.name, len(got), len(want))
		}
		for i := range want {
			if string(got[i]) != string(want[i].pe) {
				t.Fatalf("%s cap: pool entry %d out of order", c.name, i)
			}
		}
	}
}

// C28 (D340), the asker's side: a node pages on from a reply's last pool
// entry only once it holds it. A peer whose reply names a pool entry it
// did not send is not asked again from it: paging that peer for the
// pool stops, left to the next check, and nothing after the gap is
// taken. Since C32 the next page waits up to the ask's wait for Last
// to be brought and held (its items may be taken after the reply), so
// the paging stops once that wait passes; the wait is cut short here.
func TestC28AnAskerPagesOnlyFromALastPoolEntryItHolds(t *testing.T) {
	defer p2p.SetExtTTL(time.Second)()
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 6))
	root := poolentry.Root(in.h, in.pid)
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
	r := dialRawWith(t, b, []wire.Section{in.sec}, feats10)
	verified(t, b, r)
	before := p2p.ExtAsks(b.h)
	ok := false
	for _, p := range b.h.Peers() {
		ok = ok || b.h.Extend(p.ID, in.id, in.pid, wire.ExtWithCredits, 2)
	}
	if !ok {
		t.Fatal("no peer to ask")
	}
	// The first page names hist[1] as last but sends only hist[0].
	deadline := time.Now().Add(10 * time.Second)
	var m wire.Message
	for {
		var err error
		if m, _, err = r.readUntil(deadline); err != nil {
			t.Fatalf("no extension ask: %v", err)
		}
		if m.Type == wire.TypeExtensionAsk {
			break
		}
	}
	a, err := wire.DecodeExtensionAsk(m.Body)
	if err != nil || a.Anchor != root {
		t.Fatalf("ask from %s: %v", a.Anchor.Short(), err)
	}
	for _, ce := range hist[0].ces {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec, RequestID: m.RequestID}, Body: ce})
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec, RequestID: m.RequestID}, Body: hist[0].pe})
	rep := wire.ExtensionReply{Status: wire.ExtFollows, More: true, Pool: in.pid, Anchor: root, Last: hist[1].h, Stated: []byte{1, 0, 0, 0, 0, 0, 0, 0, 0}}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	hd, _ := b.n.Engine().Versions(in.id)
	eventually(t, "b to take the pool entry sent", func() bool { _, ok := hd.PoolEntry(hist[0].h); return ok })
	eventually(t, "b to stop paging", func() bool { return p2p.ExtStopped(b.h) == 1 })
	end := time.Now().Add(300 * time.Millisecond)
	for {
		m, _, err := r.readUntil(end)
		if err != nil {
			break
		}
		if m.Type == wire.TypeExtensionAsk {
			t.Fatal("b asked again from a pool entry it does not hold")
		}
	}
	if got := p2p.ExtAsks(b.h) - before; got != 1 {
		t.Fatalf("%d asks, want 1", got)
	}
}
