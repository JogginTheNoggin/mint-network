package p2p_test

import (
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-202 (C31, D345): while batch 2 has a rival of 4,096 pools, a pool
// this node holds a tip of (batch 1's) keeps its own half of each round's
// weight asks: it is weighed every round, not once in every
// (1 + 4,097) / 64 rounds behind the rival pools. A peer stating it
// heavier is chased within a few checks.
func TestBlue090AFollowedPoolIsWeighedEachRoundWhileRivalsExist(t *testing.T) {
	t.Parallel()
	const every = 300 * time.Millisecond
	p := testutil.ExplicitParams(1, 4096, 4)
	p.AllowClosed, p.AllowRotation = false, false
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range x[:2] {
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	b, err := ry.NextBatch(4096, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	rival := testutil.SignBatch(ry, b, "issuer")
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) { c.CheckEvery = every })
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	// A history of batch 1's pool, held here: a followed pool.
	k0 := x[1].Batch.StartPool
	run, _ := a.n.Engine().Series(id)
	pid0, links := poolBranch(t, run, k0, 0, "carol", 2)
	// The one peer: it pushes the history and the rival, then answers
	// weight asks.
	r := dialRawWith(t, a, []wire.Section{sec}, feats11)
	verified(t, a, r)
	pusher := r
	hd, _ := a.n.Engine().Versions(id)
	for _, l := range links {
		for _, ce := range l.ces {
			pusher.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: ce})
		}
		pusher.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: l.pe})
	}
	eventually(t, "a to hold batch 1's pool history", func() bool { _, ok := hd.PoolEntry(links[len(links)-1].h); return ok })
	pusher.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: rival.Encode()})
	eventuallyFor(t, 20*time.Second, "a to hold both versions of batch 2", func() bool { return len(hd.VersionsOf(2)) == 2 })
	var mu sync.Mutex
	weighs, extAsks := 0, 0
	stop := time.Now().Add(10 * every)
	for time.Now().Before(stop) {
		m, _, err := r.readUntil(time.Now().Add(20 * time.Millisecond))
		if err != nil {
			continue
		}
		switch m.Type {
		case wire.TypeWeightAsk:
			wa, err := wire.DecodeWeightAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			// Heavier on the followed pool only: the rival pools' asks
			// start no chases, so only the round's shares decide.
			rep := wire.WeightReply{Status: wire.WeightNotHeld, Pool: wa.Pool}
			mu.Lock()
			if wa.Pool == pid0 {
				weighs++
				rep = wire.WeightReply{Status: wire.WeightHeld, Pool: wa.Pool, Stated: weight.OfStrength(200).Bytes()}
			}
			mu.Unlock()
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
		case wire.TypeExtensionAsk:
			ea, err := wire.DecodeExtensionAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			if ea.Pool == pid0 {
				extAsks++
			}
		}
	}
	if weighs < 5 {
		t.Fatalf("the followed pool was weighed %d times in 10 checks while rivals exist, want about one a check", weighs)
	}
	if extAsks == 0 {
		t.Fatal("the followed pool stated heavier was not chased")
	}
}
