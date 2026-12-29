package p2p_test

import (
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

// The Rainbow R27 test-kit row (CU-12, D577): a raw peer that resends
// what the node drops. x keeps no waiting item (WaitBytes at 0), and the
// peer answers no ask, so a history pushed newest first is dropped but
// for the entry whose Previous x holds. servePeer.resend pushes again,
// oldest first, each entry x does not hold, and x takes the whole
// history from the resends alone.
func TestServePeerResendsWhatTheNodeDropped(t *testing.T) {
	t.Parallel()
	const n = 12
	in := newItemNet(t, 1, nil)
	run, _ := in.nodes[0].n.Engine().Series(in.id)
	pk := in.x[1].Batch.StartPool
	serial, _ := run.PoolRange(pk)
	heads, err := poolentry.HeadsOf(run, pk)
	if err != nil {
		t.Fatal(err)
	}
	x, _ := chainNode(t, "x", testutil.OpenChainParams(), in.x, func(c *p2p.Config) { c.WaitBytes = -1 })
	s := newServePeer(dialRawWith(t, x, []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}}), in.sec)
	verified(t, x, s.r)
	s.setAnswer(func(uint8, hash.Hash) bool { return false })
	before, prev := credit.Root(in.h, in.pid, serial), poolentry.Root(in.h, in.pid)
	var phs []hash.Hash // newest first
	for i := 0; i < n; i++ {
		var txs []*tx.Tx
		if i == 0 {
			txs = []*tx.Tx{testutil.NewKeys(run).Claim(serial, testutil.P("alice", 100))}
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
		s.holdCredit(ch, before, ce.Encode())
		s.holdPool(in.h, pe.Encode())
		before, prev = ch, ph
		phs = append([]hash.Hash{ph}, phs...)
	}
	hd, _ := x.n.Engine().Versions(in.id)
	held := func(ph hash.Hash) bool { _, ok := hd.PoolEntry(ph); return ok }
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { defer close(done); s.answerAsks(stop) }()
	t.Cleanup(func() { close(stop); <-done })
	for _, ph := range phs {
		s.push(ph)
	}
	time.Sleep(200 * time.Millisecond) // let the one pass be read
	if held(phs[0]) {
		t.Fatal("x took the whole history from one newest-first pass: nothing was dropped")
	}
	oldest := slices.Clone(phs)
	slices.Reverse(oldest)
	go s.resend(oldest, held, 500*time.Millisecond, stop)
	eventuallyFor(t, 30*time.Second, "x to take the whole history from the resends", func() bool { return held(phs[0]) }, x)
	for _, a := range s.asked() {
		if a.answered {
			t.Fatal("an ask was answered: the history came by more than resends")
		}
	}
}
