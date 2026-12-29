package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D509: a chase of a pool a peer states heavier keeps asking each check
// while the pool's own weight here grows between its asks, though no
// page brings a pool entry it lacked: a page of layers only is progress
// too. Before, only a new pool entry reset the doubling wait, so a
// pruned rival's layers came back minutes late at the default check.
// b holds the whole history; layers on its tip are counted between the
// asks (as a page of layers would bring them), and the peer still states
// far heavier.
func TestD509AChaseWhosePoolGainsWeightKeepsAskingEachCheck(t *testing.T) {
	t.Parallel()
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 3))
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, func(c *p2p.Config) { c.CheckEvery = 100 * time.Millisecond })
	pushLinks(t, in, b, hist)
	tip := hist[len(hist)-1].h
	r := dialRawWith(t, b, []wire.Section{in.sec}, feats11)
	verified(t, b, r)
	var s peerServer
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.run(r, in.sec, weight.OfStrength(200).Bytes(), stop, func(m wire.Message, a wire.ExtensionAsk, _ int) {
			// The same history: nothing after b's tip.
			rep := wire.ExtensionReply{Pool: a.Pool, Anchor: a.Anchor, Status: wire.ExtFollows, Stated: weight.OfStrength(200).Bytes()}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		})
	}()
	run, _ := b.n.Engine().Series(in.id)
	var next uint64
	end := time.Now().Add(3 * time.Second)
	for time.Now().Before(end) {
		l, ok := layer.GrindLeveled(in.h, layer.LevelPoolEntry, tip, next, max(run.MinLayerStrength(), 1), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		next = l.Nonce + 1
		if _, err := b.n.AddLayer(in.id, in.pid, l); err != nil {
			t.Fatal(err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	close(stop)
	<-done
	// One check apart, the chase asked 24 to 26 times in 3 s on this
	// container; with the doubling wait left as it was, 10.
	if chased, _ := p2p.CCCounts(b.h); chased < 17 {
		t.Fatalf("the chase asked %d times in 3 s while the pool gained weight each check", chased)
	}
}
