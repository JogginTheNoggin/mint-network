package p2p_test

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// C18.2 (D290): a late host whose wait bytes are far below the chain it
// lacks is pushed the newest entry of that chain. Its bounds would cut
// the walk short: it pushes out the chain answers kept above, asks for
// them again once the lowest is taken, takes the whole chain and the
// pushed entry, and charges the peer nothing. At 64 KiB a chain answer
// fits; at 8 KiB not even one does.
func TestC18LongChainPastTheWaitBoundsIsTaken(t *testing.T) {
	if testing.Short() {
		t.Skip("a long chain")
	}
	for _, kib := range []int{64, 8} {
		small := func(c *p2p.Config) { c.WaitBytes = kib << 10 }
		out, line := lateLineWith(t, 300, 1, 0, 60*time.Second, small)
		if out[0] == 0 {
			t.Fatalf("a late host with %d KiB to keep waiting items never took a chain of 300:\n%s", kib, line[1].log)
		}
		now := time.Now()
		for _, key := range line[1].h.Tracker().Keys() {
			if st := line[1].h.Tracker().Status(key, now); st.FlagTotal > 0 {
				t.Fatalf("%d KiB: %s flagged: %.1f\n%s", kib, key, st.FlagTotal, line[1].log)
			}
		}
		t.Logf("%d KiB: the late host took the chain after %v", kib, out[0])
	}
}

// C18.1 (D290): a peer answers this node's ask for a pool entry with an
// entry that does not lead to it, tagged with the ask. The node takes it
// as requested and does not pass it on; once a third peer pushes it, it
// is passed on. The real chain answer that follows is not passed on.
func TestC18UnrelatedExtrasPassOnOncePushed(t *testing.T) {
	t.Parallel()
	in := newItemNet(t, 1, nil)
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	k := in.x[1].Batch.StartPool
	first, _ := run.PoolRange(k)
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	heads.Set(first, in.ce)
	last := map[uint64]hash.Hash{first: in.ce}
	prev := in.pe
	keys := testutil.NewKeys(run)
	msg := func(ty wire.Type, body []byte, rid hash.Hash) wire.Message {
		return wire.Message{Header: wire.Header{Type: ty, Section: in.sec, RequestID: rid}, Body: body}
	}
	// The chain a lacks: a credit entry and a pool entry a step.
	var bodies [][]byte
	var types []wire.Type
	var pes []hash.Hash
	for i := 0; i < 4; i++ {
		serial := first + uint64(i)
		before, ok := last[serial]
		var txs []*tx.Tx
		if !ok {
			before = credit.Root(in.h, in.pid, serial)
			txs = []*tx.Tx{keys.Claim(serial, testutil.P("bob", 100))}
		}
		ce, ch, err := credit.Build(context.Background(), run, serial, before, txs, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		heads.Set(serial, ch)
		last[serial], prev = ch, ph
		bodies = append(bodies, ce.Encode(), pe.Encode())
		types = append(types, wire.TypeCreditEntry, wire.TypePoolEntry)
		pes = append(pes, ph)
	}
	// An unrelated entry: a claim on a serial the chain never touches.
	far := first + run.PoolSize() - 1
	ceU, uh, err := credit.Build(context.Background(), run, far, credit.Root(in.h, in.pid, far), []*tx.Tx{keys.Claim(far, testutil.P("carol", 100))}, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	unrelated := ceU.Encode()

	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	r := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	c := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	other := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	verifiedN(t, a, 3, r, c, other)
	// sent reports whether other is sent any of want within d.
	sent := func(d time.Duration, want ...[]byte) bool {
		t.Helper()
		deadline := time.Now().Add(d)
		for {
			m, _, err := other.readUntil(deadline)
			if err != nil {
				return false
			}
			if slices.ContainsFunc(want, func(b []byte) bool { return bytes.Equal(m.Body, b) }) {
				return true
			}
		}
	}
	hd, _ := a.n.Engine().Versions(in.id)

	// r pushes the newest credit entry and pool entry: a asks r for the
	// pool entry before it.
	r.write(msg(types[6], bodies[6], hash.Hash{}))
	r.write(msg(types[7], bodies[7], hash.Hash{}))
	deadline := time.Now().Add(15 * time.Second)
	for asked := false; !asked; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no ask for the pool entry before the one pushed: %v\n%s", err, a.log)
		}
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		q, err := wire.DecodeCreditAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		asked = q.Kind == wire.AskPoolEntries && slices.Contains(q.Hashes, pes[2])
	}

	// r tags the unrelated entry with the ask: taken as requested, not
	// passed on.
	r.write(msg(wire.TypeCreditEntry, unrelated, pes[2]))
	eventually(t, "a to take the unrelated entry", func() bool {
		_, ok := hd.CreditEntry(uh)
		return ok
	})
	if sent(1500*time.Millisecond, unrelated) {
		t.Fatalf("an entry taken as requested was passed on\n%s", a.log)
	}
	// c pushes it: passed on now.
	c.write(msg(wire.TypeCreditEntry, unrelated, hash.Hash{}))
	if !sent(10*time.Second, unrelated) {
		t.Fatalf("an entry taken as requested was not passed on once another peer pushed it\n%s", a.log)
	}

	// The real chain answer, oldest first: taken, and not passed on.
	for i := 0; i < 6; i++ {
		r.write(msg(types[i], bodies[i], pes[2]))
	}
	eventually(t, "a to take the chain and the pushed pool entry", func() bool {
		_, ok := hd.PoolEntry(pes[3])
		return ok
	})
	if sent(2*time.Second, bodies[:6]...) {
		t.Fatalf("the chain answer to a's ask was passed on\n%s", a.log)
	}
}
