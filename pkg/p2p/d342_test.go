package p2p_test

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D342 (ORANGE-080, C18.1): a slow peer's late answer to an ask handed on
// is a late answer, not a push. r and c both push the newest pool entry;
// a asks r for the one before it, r says nothing, and past hedge the ask
// goes to c, whose chain answer a takes as requested and does not pass
// on. r's chain answer, late, is then not passed on as a push of an
// item taken as requested (which cost the late host's uploads in
// TestALateHostLeavesASlowPeerForAQuickerOne).
func TestD342ASlowPeersLateAnswerIsNotPassedOn(t *testing.T) {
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
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	r := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	c := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	other := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	verifiedN(t, a, 3, r, c, other)
	hd, _ := a.n.Engine().Versions(in.id)
	// askedFor waits for an ask for pes[2] on q.
	askedFor := func(q *rawPeer, d time.Duration) bool {
		t.Helper()
		for deadline := time.Now().Add(d); ; {
			m, _, err := q.readUntil(deadline)
			if err != nil {
				return false
			}
			if m.Type != wire.TypeCreditAsk {
				continue
			}
			if ask, err := wire.DecodeCreditAsk(m.Body); err == nil && ask.Kind == wire.AskPoolEntries && slices.Contains(ask.Hashes, pes[2]) {
				return true
			}
		}
	}
	r.write(msg(types[6], bodies[6], hash.Hash{}))
	r.write(msg(types[7], bodies[7], hash.Hash{}))
	if !askedFor(r, 15*time.Second) {
		t.Fatalf("no ask of r for the pool entry before the one pushed\n%s", a.log)
	}
	c.write(msg(types[6], bodies[6], hash.Hash{}))
	c.write(msg(types[7], bodies[7], hash.Hash{}))
	if !askedFor(c, 15*time.Second) {
		t.Fatalf("the ask r did not answer was not handed on to c\n%s", a.log)
	}
	for i := 0; i < 6; i++ {
		c.write(msg(types[i], bodies[i], pes[2]))
	}
	eventually(t, "a to take c's chain answer and the pushed pool entry", func() bool {
		_, ok := hd.PoolEntry(pes[3])
		return ok
	})
	// r's answer, late.
	for i := 0; i < 6; i++ {
		r.write(msg(types[i], bodies[i], pes[2]))
	}
	for deadline := time.Now().Add(2 * time.Second); ; {
		m, _, err := other.readUntil(deadline)
		if err != nil {
			break
		}
		if slices.ContainsFunc(bodies[:6], func(b []byte) bool { return bytes.Equal(m.Body, b) }) {
			t.Fatalf("a slow peer's late answer was passed on as a push\n%s", a.log)
		}
	}
}
