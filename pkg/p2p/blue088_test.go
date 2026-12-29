package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-198 (D341): a stat is kept only once its item is taken: from a
// peer verified for the section, for a pool held. An unverified peer's
// stated items are taken as their items, but none of its stats is kept;
// nor is a verified peer's stat for an entry of a pool not held.
func TestBlue088AStatIsKeptOnlyPastItsItemsGate(t *testing.T) {
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 1))
	n, _ := chainNode(t, "s", testutil.OpenChainParams(), in.x, nil)
	u := dialRawWith(t, n, nil, feats11) // follows nothing: never verified
	v := dialRawWith(t, n, []wire.Section{in.sec}, feats11)
	verifiedN(t, n, 1, v)
	st := wire.EntryStat{Weight: weight.OfStrength(100), Total: 1}
	send := func(r *rawPeer) {
		for _, ceb := range hist[0].ces {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeStatedItem, Section: in.sec}, Body: wire.StatedItem{Type: wire.TypeCreditEntry, Stat: st, Body: ceb}.Encode()})
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeStatedItem, Section: in.sec}, Body: wire.StatedItem{Type: wire.TypePoolEntry, Stat: wire.EntryStat{Weight: weight.OfStrength(120)}, Body: hist[0].pe}.Encode()})
	}
	// An entry of a pool not held, sent first: the worker takes v's
	// items in order, so once v's later stat is kept, this one was seen.
	run, _ := in.nodes[0].n.Engine().Series(in.id)
	far, err := credit.Decode(hist[0].ces[0])
	if err != nil {
		t.Fatal(err)
	}
	far.Pool[0] ^= 0xff
	v.write(wire.Message{Header: wire.Header{Type: wire.TypeStatedItem, Section: in.sec}, Body: wire.StatedItem{Type: wire.TypeCreditEntry, Stat: st, Body: far.Encode()}.Encode()})
	send(u)
	send(v)
	ids := map[bool]string{}
	for _, p := range n.h.Peers() {
		ids[len(p.Coverage) > 0] = p.ID
	}
	eventually(t, "the verified peer's stat to be kept", func() bool {
		v.readUntil(time.Now().Add(5 * time.Millisecond))
		_, ok := n.h.StatedEntryWeight(ids[true], hist[0].h)
		return ok
	})
	u.readUntil(time.Now().Add(100 * time.Millisecond))
	if _, ok := n.h.StatedEntryWeight(ids[false], hist[0].h); ok {
		t.Fatal("a stat from a peer not verified for the section was kept")
	}
	if _, ok := n.h.StatedEntryWeight(ids[true], far.Hash(run)); ok {
		t.Fatal("a stat for an entry of a pool not held was kept")
	}
}
