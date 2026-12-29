package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-219 (Black R78 D terms; met by BLUE-100, D511, and BLUE-101,
// D521): a peer stays connected, states a heavier weight it does not
// back, and answers every extension with "follows" and no pool entry.
// Its chase falls due again and again (gaps of 1, 2 and 4 checks). Each
// due chase asks from this node's tip, but only the first one starts a
// layered search: it reaches the pool root without counting the stated
// weight, so the mark skips the rest inside the bound (8 checks). Before
// D511, every due chase paged the whole history from the pool root.
func TestRED219ADueChaseDoesNotPageTheHistoryEachTime(t *testing.T) {
	t.Parallel()
	const every = 300 * time.Millisecond
	cs := creditKinds[0].series(t, 2)
	a := cs.node(t, "a", func(c *p2p.Config) {
		c.CheckEvery = every
	})
	items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
	cs.feed(t, a, items, tip)
	_ = tip
	stated := weight.OfStrength(200)
	if !stated.Greater(cs.poolWeightOf(a)) {
		t.Fatal("the stated weight is not heavier")
	}
	r := dialRawWith(t, a, []wire.Section{cs.sec}, feats11)
	defer r.c.Close()
	verified(t, a, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: cs.sec}, Body: items[len(items)-1].body})
	tipAsks, layered := 0, 0
	// Under 8 checks: inside the mark's bound, with the chase due about
	// four times.
	end := time.Now().Add(7*every + every/2)
	for time.Now().Before(end) {
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil {
			continue
		}
		switch m.Type {
		case wire.TypeWeightAsk:
			q, err := wire.DecodeWeightAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			rep := wire.WeightReply{Status: wire.WeightHeld, Pool: q.Pool, Stated: stated.Bytes()}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: cs.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		case wire.TypeExtensionAsk:
			q, err := wire.DecodeExtensionAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			if q.Variant == wire.ExtWithLayers {
				layered++
			} else {
				tipAsks++
			}
			rep := wire.ExtensionReply{Status: wire.ExtFollows, Pool: q.Pool, Anchor: q.Anchor, Stated: stated.Bytes()}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: cs.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		}
	}
	if tipAsks < 3 {
		t.Fatalf("the chase asked from the tip %d times, want at least 3 (it was not due again)", tipAsks)
	}
	if layered != 1 {
		t.Fatalf("%d layered asks over %d due chases, want 1 search (a history of 3 pool entries is one page)", layered, tipAsks)
	}
}
