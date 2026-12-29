package p2p_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// D517 (Black R80 D, backlog note): a node that still takes chain batch
// 1 when a peer's rival of batch 1 arrives (the peer sends its rivals
// right after its chain on connect) keeps the rival and takes it once
// the chain is in. Before, the worker let it go as below the next batch,
// and with one version of batch 1 held the versions check never asked
// for it. The test holds b's worker on batch 1 until both versions of
// batch 1 reached it (taken out of the queue together, or the rival held
// behind the one taken out), so one of them is always left over.
func TestD517ARivalSentDuringCatchUpIsTakenAfterTheChain(t *testing.T) {
	t.Parallel()
	p, x, b, aid, bid := rivalSetup(t)
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	if _, err := a.n.TakeRival(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	late, _ := chainNode(t, "b", p, x[:1], nil)
	held := make(chan bool, 1)
	late.h.SetChainGate(func(sid hash.Hash, k uint64, n int) {
		if sid != id || k != 1 {
			return
		}
		until := time.Now().Add(10 * time.Second)
		for n+late.h.ChainHeld(id, 1) < 2 && time.Now().Before(until) {
			time.Sleep(5 * time.Millisecond)
		}
		select {
		case held <- n+late.h.ChainHeld(id, 1) >= 2:
		default:
		}
	})
	late.connect(a)
	select {
	case ok := <-held:
		if !ok {
			t.Fatal("both versions of batch 1 never reached the worker")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the worker never reached batch 1")
	}
	hd, _ := late.n.Engine().Versions(id)
	eventuallyFor(t, 20*time.Second, "b to take the chain and keep the rival", func() bool {
		return hd.Has(aid) && hd.Has(bid)
	}, late, a)
	// A rival raced by the worker's take is another version of a held
	// batch, never an offence (RED-152).
	if strings.Contains(late.log.String(), "invalid item") {
		t.Fatalf("a rival counted as an offence:\n%s", late.log)
	}
}
