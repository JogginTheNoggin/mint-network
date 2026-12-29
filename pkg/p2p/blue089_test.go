package p2p_test

import (
	"math/bits"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-200 (D343): a liar that answers "not from" at this node's tip, and
// from any entry before it re-sends the held entries up to the tip with
// "more" and the tip as Last, is not paged forever: Last is an anchor
// this paging asked from already, so the page ends there. A page that
// brought nothing new does not reset the chase's wait, so it keeps
// doubling: a handful of asks, never one a reply.
func TestBlue089AHeldTipResentFromBeforeEndsThePaging(t *testing.T) {
	t.Parallel()
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 6))
	const every = 300 * time.Millisecond
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, func(c *p2p.Config) { c.CheckEvery = every })
	pushLinks(t, in, b, hist[:4])
	tip := hist[3].h
	eventually(t, "b to select its fourth pool entry", func() bool { return selTip(b, in) == tip })
	liar := dialRawWith(t, b, []wire.Section{in.sec}, feats11)
	verified(t, b, liar)
	// The liar states heavier for this pool only: b's other pool, which
	// the regular check's sweep now asks about each round once the asks
	// have room (D446), would be a second chase, whose asks are not the
	// paging this test counts.
	s := peerServer{only: in.pid}
	stop := make(chan struct{})
	done := make(chan struct{})
	start := time.Now()
	go func() {
		defer close(done)
		s.run(liar, in.sec, weight.OfStrength(220).Bytes(), stop, func(m wire.Message, a wire.ExtensionAsk, n int) {
			rep := wire.ExtensionReply{Pool: a.Pool, Anchor: a.Anchor, Stated: weight.OfStrength(220).Bytes()}
			from := -1
			for i, l := range hist[:3] {
				if l.h == a.Anchor {
					from = i + 1
				}
			}
			if from < 0 {
				rep.Status = wire.ExtNotFrom
			} else {
				for _, l := range hist[from:4] {
					for _, ce := range l.ces {
						liar.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec, RequestID: m.RequestID}, Body: ce})
					}
					liar.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec, RequestID: m.RequestID}, Body: l.pe})
				}
				rep.Status, rep.More, rep.Last = wire.ExtFollows, true, tip
			}
			liar.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		})
	}()
	time.Sleep(15 * every)
	close(stop)
	<-done
	s.mu.Lock()
	asks := s.asks
	s.mu.Unlock()
	// Each chase asks from the tip ("not from") and once from the entry
	// before (the held tip again): two asks, at its weight reply and each
	// time it is due, at 1, 2, 4, 8… checks. Reset on every page, it
	// would be two a check; following Last, two a round trip.
	checks := int(time.Since(start) / every)
	if limit := 2 * (2 + bits.Len(uint(checks))); asks > limit {
		t.Fatalf("the liar was asked %d times in %d checks (at most %d)", asks, checks, limit)
	}
	if asks < 2 {
		t.Fatalf("the liar was asked %d times, want its chase asked", asks)
	}
}
