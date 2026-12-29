package p2p_test

import (
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// peerServer answers a node's weight and extension asks from r: every
// weight ask with stated, and each extension ask by answer, which writes
// what it likes and reports whether it replied. It counts the extension
// asks. With only set, it states stated for that pool alone and answers
// a weight ask of any other pool "not held".
type peerServer struct {
	mu   sync.Mutex
	asks int
	only hash.Hash
}

func (s *peerServer) run(r *rawPeer, sec wire.Section, stated []byte, stop chan struct{}, answer func(m wire.Message, a wire.ExtensionAsk, n int)) {
	for {
		select {
		case <-stop:
			return
		default:
		}
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil {
			continue
		}
		switch m.Type {
		case wire.TypeWeightAsk:
			a, err := wire.DecodeWeightAsk(m.Body)
			if err != nil {
				return
			}
			rep := wire.WeightReply{Status: wire.WeightHeld, Pool: a.Pool, Stated: stated}
			if s.only != (hash.Hash{}) && a.Pool != s.only {
				rep = wire.WeightReply{Status: wire.WeightNotHeld, Pool: a.Pool}
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		case wire.TypeExtensionAsk:
			a, err := wire.DecodeExtensionAsk(m.Body)
			if err != nil {
				return
			}
			s.mu.Lock()
			s.asks++
			n := s.asks
			s.mu.Unlock()
			answer(m, a, n)
		}
	}
}

// answerFrom answers an extension ask from hist, as serveExt does.
func answerFrom(r *rawPeer, sec wire.Section, root hash.Hash, hist []chainLink, m wire.Message, a wire.ExtensionAsk) {
	rep := wire.ExtensionReply{Pool: a.Pool, Anchor: a.Anchor, Stated: weight.OfStrength(200).Bytes()}
	from := -1
	if a.Anchor == root {
		from = 0
	}
	for i, l := range hist {
		if l.h == a.Anchor {
			from = i + 1
		}
	}
	if from < 0 {
		rep.Status = wire.ExtNotFrom
	} else {
		lim := int(a.Limit)
		if lim == 0 {
			lim = 64
		}
		end := min(from+lim, len(hist))
		for _, l := range hist[from:end] {
			for _, ce := range l.ces {
				r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec, RequestID: m.RequestID}, Body: ce})
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec, RequestID: m.RequestID}, Body: l.pe})
			rep.Last = l.h
		}
		rep.Status, rep.More = wire.ExtFollows, end < len(hist)
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
}

// C29 (Black, CREDIT-ROUND-51D; D342): with the regular check on, a peer
// that drops its first three extension replies, then answers, still
// brings the node onto its heavier history, with no push: the ask's
// retries and the chase, due again each check, ask until it answers.
func TestC29ARegularCheckOutlastsDroppedReplies(t *testing.T) {
	defer p2p.SetExtTTL(150 * time.Millisecond)()
	// 3 as Black asks; 6 is past the ask and its 2 retries even when no
	// chase overlaps them, so only the chase brings the history.
	for _, drops := range []int{3, 6} {
		in := newItemNet(t, 1, nil)
		hist := historyOf(t, in, pushChain(t, in, 10))
		root := poolentry.Root(in.h, in.pid)
		const every = 300 * time.Millisecond
		b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, func(c *p2p.Config) { c.CheckEvery = every })
		// b holds the first pool entry, so the check has a pool to ask about.
		pushLinks(t, in, b, hist[:1])
		r := dialRawWith(t, b, []wire.Section{in.sec}, feats11)
		verified(t, b, r)
		var s peerServer
		stop := make(chan struct{})
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.run(r, in.sec, weight.OfStrength(200).Bytes(), stop, func(m wire.Message, a wire.ExtensionAsk, n int) {
				if n <= drops {
					return // dropped
				}
				answerFrom(r, in.sec, root, hist, m, a)
			})
		}()
		tip := hist[len(hist)-1].h
		// Two waits, each on its own condition. First the peer answers
		// an ask: the asks go on at each retry and each due chase, so
		// that is bounded by the chase's doubling gaps, at worst one ask
		// a round, 2^(drops+1) checks. Then the answer brings the
		// history and b selects it.
		answered := func() bool {
			s.mu.Lock()
			defer s.mu.Unlock()
			return s.asks > drops
		}
		eventuallyFor(t, time.Duration(1<<(drops+1))*every+10*time.Second, "the peer to be asked past its dropped replies", answered)
		eventuallyFor(t, 30*time.Second, "b to take and select the peer's history", func() bool { return selTip(b, in) == tip })
		close(stop)
		<-done
		if chased, _ := p2p.CCCounts(b.h); chased == 0 {
			t.Fatalf("%d dropped: no chase asked again", drops)
		}
		s.mu.Lock()
		asks := s.asks
		s.mu.Unlock()
		if asks <= drops {
			t.Fatalf("%d extension asks, want %d dropped and then answered", asks, drops)
		}
	}
}

// C29 (RED-199, D342): a liar answering every extension ask "more", with
// a last pool entry its answer did not bring (one this node holds,
// alternating), is not paged to and fro: each such reply ends that page,
// its chase asks again only when next due, and an honest peer's heavier
// history is taken meanwhile.
func TestC29ALiarAlternatingLastsDoesNotBlockAnHonestPeer(t *testing.T) {
	t.Parallel()
	in := newItemNet(t, 1, nil)
	hist := historyOf(t, in, pushChain(t, in, 10))
	root := poolentry.Root(in.h, in.pid)
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, func(c *p2p.Config) { c.CheckEvery = 300 * time.Millisecond })
	pushLinks(t, in, b, hist[:2])
	liar := dialRawWith(t, b, []wire.Section{in.sec}, feats11)
	verified(t, b, liar)
	honest := dialRawWith(t, b, []wire.Section{in.sec}, feats11)
	verified(t, b, honest)
	var ls, hs peerServer
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		ls.run(liar, in.sec, weight.OfStrength(220).Bytes(), stop, func(m wire.Message, a wire.ExtensionAsk, n int) {
			last := hist[0].h
			if a.Anchor == hist[0].h {
				last = hist[1].h
			}
			rep := wire.ExtensionReply{Status: wire.ExtFollows, More: true, Pool: a.Pool, Anchor: a.Anchor, Last: last, Stated: weight.OfStrength(220).Bytes()}
			liar.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionReply, Section: in.sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		})
	}()
	go func() {
		defer wg.Done()
		hs.run(honest, in.sec, weight.OfStrength(200).Bytes(), stop, func(m wire.Message, a wire.ExtensionAsk, n int) {
			answerFrom(honest, in.sec, root, hist, m, a)
		})
	}()
	tip := hist[len(hist)-1].h
	start := time.Now()
	eventuallyFor(t, 30*time.Second, "b to take the honest peer's history", func() bool { return selTip(b, in) == tip })
	time.Sleep(time.Second)
	close(stop)
	wg.Wait()
	ls.mu.Lock()
	asks := ls.asks
	ls.mu.Unlock()
	// One ask when its weight reply comes and one each time its chase is
	// due (a gap of 1, 2, 4… checks): a handful, never one a reply.
	if limit := 2 + int(time.Since(start)/(300*time.Millisecond)); asks > limit {
		t.Fatalf("the liar was asked %d times in %v (at most %d)", asks, time.Since(start), limit)
	}
}
