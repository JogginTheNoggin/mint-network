package p2p_test

import (
	"crypto/rand"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// W-43 (D313): an asker with more queued layers asks than the answerer's
// request budget fetches every one of them without running over that
// budget. Scaled 20 times: a 3 s window stands for the minute, the
// answerer's budget is 30 asks in it (600 a minute) and the asker's pace
// 15 (its default, 300 a minute); 45 targets stand for 900. The answerer
// is the default tracker with that window: no ask may be over budget,
// and every target is asked for, none dropped.
func TestLayersAsksStayUnderTheAnswerersBudget(t *testing.T) {
	t.Parallel()
	const (
		window  = 3 * time.Second
		budget  = 30
		pace    = 15
		targets = 45
	)
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		c.RequestPaceWindow = window
		c.AskPace = pace
	})
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats6)
	verified(t, a, r)

	cfg := tracking.DefaultConfig()
	cfg.Windows.Budget = window
	cfg.Budgets[tracking.KindRequest] = budget
	tr, err := tracking.New(cfg, "")
	if err != nil {
		t.Fatal(err)
	}
	ts := make([]hash.Hash, targets)
	for i := range ts {
		rand.Read(ts[i][:])
	}
	if !a.h.WantLayers(r.id.String(), id, s.PoolID(1), layer.LevelPoolEntry, ts) {
		t.Fatal("no peer")
	}
	asked := map[hash.Hash]bool{}
	deadline := time.Now().Add(30 * time.Second)
	for len(asked) < targets {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("%d of %d targets asked: %v", len(asked), targets, err)
		}
		if m.Type != wire.TypeLayersAsk {
			continue
		}
		ask, err := wire.DecodeLayersAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		if ok, _ := tr.Budget("asker", tracking.KindRequest, time.Now()); !ok {
			t.Fatalf("ask %d over the answerer's budget", len(asked)+1)
		}
		asked[ask.Target] = true
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: wire.LayersReply{}.Encode()})
	}
}
