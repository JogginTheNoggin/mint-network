package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-204 (D348): an ask with limit 0, as the regular check sends, may
// bring up to extMaxEntries pool entries a page. Its reply sent before
// a page of three, the page wait finds the page's Last on a chain from
// the anchor three steps back, and the next page is asked from it.
// Before, limit 0 looked one step back, and the paging stopped.
func TestBlue091ALimitZeroPageWaitsForAWholePage(t *testing.T) {
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 6))
	root := poolentry.Root(in.h, in.pid)
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
	r := dialRawWith(t, b, []wire.Section{in.sec}, feats10)
	verified(t, b, r)
	ok := false
	for _, p := range b.h.Peers() {
		ok = ok || b.h.Extend(p.ID, in.id, in.pid, wire.ExtWithCredits, 0)
	}
	if !ok {
		t.Fatal("no peer to ask")
	}
	next := func(d time.Duration) (wire.Message, wire.ExtensionAsk) {
		t.Helper()
		end := time.Now().Add(d)
		for {
			m, _, err := r.readUntil(end)
			if err != nil {
				t.Fatalf("no extension ask: %v", err)
			}
			if m.Type == wire.TypeExtensionAsk {
				a, err := wire.DecodeExtensionAsk(m.Body)
				if err != nil {
					t.Fatal(err)
				}
				return m, a
			}
		}
	}
	m, a := next(10 * time.Second)
	if a.Anchor != root || a.Limit != 0 {
		t.Fatalf("ask from %s, limit %d; want the root, limit 0", a.Anchor.Short(), a.Limit)
	}
	rep := wire.ExtensionReply{Status: wire.ExtFollows, More: true, Pool: in.pid, Anchor: root, Last: hist[2].h, Stated: []byte{1, 0, 0, 0, 0, 0, 0, 0, 0}}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	time.Sleep(200 * time.Millisecond)
	for l := 0; l < 3; l++ {
		for _, ce := range hist[l].ces {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec, RequestID: m.RequestID}, Body: ce})
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec, RequestID: m.RequestID}, Body: hist[l].pe})
	}
	hd, _ := b.n.Engine().Versions(in.id)
	eventually(t, "b to take the page", func() bool { _, ok := hd.PoolEntry(hist[2].h); return ok })
	if _, a := next(5 * time.Second); a.Anchor != hist[2].h {
		t.Fatalf("next page from %s, want %s", a.Anchor.Short(), hist[2].h.Short())
	}
	if n := p2p.ExtStopped(b.h); n != 0 {
		t.Fatalf("%d pagings stopped", n)
	}
}
