package p2p_test

import (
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

// answerDelay is how long r takes over each answer: steady, so the hedge
// (4 times the quickest first answer, ORANGE-080) is 4 times it.
const answerDelay = 100 * time.Millisecond

// RED-183 (D293): r and c both push the newest pool entry of a chain a
// lacks; a asks r for the entries before it and defers c's ask. r walks
// the chain down with a, sending each entry asked for answerDelay after
// the ask, so the walk takes longer than the hedge: c is never asked, as
// it would be if r's ask were held only within the hedge of sending it,
// and a takes the chain. (Retimed to ORANGE-080's hedge at merge.)
func TestBlue075AnEntrySentKeepsItsAsk(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("waits past askHandoff")
	}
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
	byHash := map[hash.Hash]int{} // index into bodies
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
		byHash[ch], byHash[ph] = len(bodies), len(bodies)+1
		bodies = append(bodies, ce.Encode(), pe.Encode())
		types = append(types, wire.TypeCreditEntry, wire.TypePoolEntry)
		pes = append(pes, ph)
	}
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	r := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	c := dialRawWith(t, a, []wire.Section{in.sec}, feats)
	verifiedN(t, a, 2, r, c)
	// c's asks for pes[2], as they come.
	cAsked := make(chan struct{}, 1)
	go func() {
		deadline := time.Now().Add(40 * time.Second)
		for {
			m, _, err := c.readUntil(deadline)
			if err != nil {
				return
			}
			if m.Type != wire.TypeCreditAsk {
				continue
			}
			if q, err := wire.DecodeCreditAsk(m.Body); err == nil && slices.Contains(q.Hashes, pes[2]) {
				cAsked <- struct{}{}
				return
			}
		}
	}()
	hd, _ := a.n.Engine().Versions(in.id)

	r.write(msg(types[6], bodies[6], hash.Hash{}))
	r.write(msg(types[7], bodies[7], hash.Hash{}))
	// c pushes it too, while r's ask is fresh (under the least hedge,
	// 250 ms, as no answer has come yet), and r starts answering at once.
	time.Sleep(50 * time.Millisecond)
	c.write(msg(types[7], bodies[7], hash.Hash{}))
	// r answers each ask with the entries asked for, answerDelay later.
	start := time.Now()
	deadline := start.Add(30 * time.Second)
	for {
		if _, ok := hd.PoolEntry(pes[3]); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("a did not take the chain r walked with it\n%s", a.log)
		}
		m, _, err := r.readUntil(time.Now().Add(200 * time.Millisecond))
		if err != nil {
			continue
		}
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		q, err := wire.DecodeCreditAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(answerDelay)
		for _, x := range q.Hashes {
			if i, ok := byHash[x]; ok {
				r.write(msg(types[i], bodies[i], x))
			}
		}
	}
	eventually(t, "a to take the pushed pool entry", func() bool {
		_, ok := hd.PoolEntry(pes[3])
		return ok
	})
	took := time.Since(start)
	select {
	case <-cAsked:
		t.Fatalf("c was asked for an entry r was walking down with a (walk took %v)\n%s", took, a.log)
	default:
	}
	if hedge := 4 * answerDelay; took < hedge {
		t.Fatalf("the walk took %v, under the hedge %v: the test proves nothing", took, hedge)
	}
}
