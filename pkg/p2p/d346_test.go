package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D346 (Black's R53 note, the S608 flake): a page whose reply comes
// before the node has taken the last pool entry it brought waits for it,
// up to the ask's wait, and pages on from it once taken, rather than
// stopping and leaving the rest to the next check a minute later. Here
// the page's credit entries come after its reply, so its pool entry
// cannot be taken before the reply is handled.
func TestD346APageWaitsForTheLastPoolEntryItBrought(t *testing.T) {
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 6))
	root := poolentry.Root(in.h, in.pid)
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
	r := dialRawWith(t, b, []wire.Section{in.sec}, feats10)
	verified(t, b, r)
	ok := false
	for _, p := range b.h.Peers() {
		ok = ok || b.h.Extend(p.ID, in.id, in.pid, wire.ExtWithCredits, 2)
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
				t.Fatalf("no extension ask: %v\n%s", err, b.log)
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
	if a.Anchor != root {
		t.Fatalf("ask from %s", a.Anchor.Short())
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec, RequestID: m.RequestID}, Body: hist[0].pe})
	rep := wire.ExtensionReply{Status: wire.ExtFollows, More: true, Pool: in.pid, Anchor: root, Last: hist[0].h, Stated: []byte{1, 0, 0, 0, 0, 0, 0, 0, 0}}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	hd, _ := b.n.Engine().Versions(in.id)
	time.Sleep(300 * time.Millisecond)
	if _, ok := hd.PoolEntry(hist[0].h); ok {
		t.Fatal("the pool entry was taken before its credit entries came")
	}
	for _, ce := range hist[0].ces {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec, RequestID: m.RequestID}, Body: ce})
	}
	eventually(t, "b to take the pool entry", func() bool { _, ok := hd.PoolEntry(hist[0].h); return ok })
	if _, a := next(5 * time.Second); a.Anchor != hist[0].h {
		t.Fatalf("next page from %s, want %s", a.Anchor.Short(), hist[0].h.Short())
	}
	if n := p2p.ExtStopped(b.h); n != 0 {
		t.Fatalf("%d pagings stopped", n)
	}
}

// C32 (Black's R54 D note): a reply handled before the node has taken
// any of its page's items, or only some, waits for them as D346's does,
// since an item can wait here (behind its batch, for its credit entries)
// and be taken after the reply. The peer here sends the reply first, so
// it comes first every time: with none of the page taken, and with the
// first of two pool entries taken but not the last.
func TestC32AReplyBeforeItsItemsWaitsForThem(t *testing.T) {
	t.Parallel()
	for _, before := range []int{0, 1} {
		in := newItemNet(t, 1, nil)
		hist := historyOf(t, in, pushChain(t, in, 6))
		root := poolentry.Root(in.h, in.pid)
		b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
		r := dialRawWith(t, b, []wire.Section{in.sec}, feats10)
		verified(t, b, r)
		ok := false
		for _, p := range b.h.Peers() {
			ok = ok || b.h.Extend(p.ID, in.id, in.pid, wire.ExtWithCredits, 2)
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
					t.Fatalf("before %d: no extension ask: %v\n%s", before, err, b.log)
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
		if a.Anchor != root {
			t.Fatalf("ask from %s", a.Anchor.Short())
		}
		send := func(l int) {
			for _, ce := range hist[l].ces {
				r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec, RequestID: m.RequestID}, Body: ce})
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec, RequestID: m.RequestID}, Body: hist[l].pe})
		}
		hd, _ := b.n.Engine().Versions(in.id)
		for l := 0; l < before; l++ {
			send(l)
		}
		if before > 0 {
			eventually(t, "b to take the first pool entry", func() bool { _, ok := hd.PoolEntry(hist[before-1].h); return ok })
		}
		rep := wire.ExtensionReply{Status: wire.ExtFollows, More: true, Pool: in.pid, Anchor: root, Last: hist[1].h, Stated: []byte{1, 0, 0, 0, 0, 0, 0, 0, 0}}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		time.Sleep(200 * time.Millisecond)
		for l := before; l < 2; l++ {
			send(l)
		}
		eventually(t, "b to take the page", func() bool { _, ok := hd.PoolEntry(hist[1].h); return ok })
		if _, a := next(5 * time.Second); a.Anchor != hist[1].h {
			t.Fatalf("before %d: next page from %s, want %s", before, a.Anchor.Short(), hist[1].h.Short())
		}
		if n := p2p.ExtStopped(b.h); n != 0 {
			t.Fatalf("before %d: %d pagings stopped", before, n)
		}
	}
}
