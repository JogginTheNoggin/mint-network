package p2p_test

import (
	"bytes"
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// c20Setup starts a node holding batches 0 to n-2 of a growing series
// whose batches' fields follow, and three raw peers: r, the answerer, q,
// the pusher, and o, which only listens. r pushes a credit entry of batch
// n's first pool, and the node asks r for that batch. It returns the
// releases of batches 1 to n and a send function per peer.
func c20Setup(t *testing.T, n int) (a *tnode, rels []series.Release, sec wire.Section, r, q, o *rawPeer) {
	t.Helper()
	info, s := growingInfo(t)
	id := s.ID()
	full := testutil.MustSeries(s.Params())
	for k := uint64(1); k <= uint64(n); k++ {
		rel := testutil.Release(full, k)
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
		rels = append(rels, rel)
	}
	info.Releases = rels[:n-2]
	a = startNodeInfo(t, "a", info, nodepolicy.Follow{Series: &id}, nil)
	sec = wire.SeriesSection(full.Params().Issuer, id)
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	r = dialRawWith(t, a, []wire.Section{sec}, feats)
	q = dialRawWith(t, a, []wire.Section{sec}, feats)
	o = dialRawWith(t, a, []wire.Section{sec}, feats)
	verifiedN(t, a, 3, r, q, o)
	return a, rels, sec, r, q, o
}

// c20Ask has r push a credit entry of the first pool of the last
// release's batch and waits for the node's batch-of ask for it. It
// returns the credit entry's body.
func c20Ask(t *testing.T, a *tnode, rels []series.Release, sec wire.Section, r *rawPeer) []byte {
	t.Helper()
	s, _ := a.n.Engine().Series(sec.Series)
	full := testutil.MustSeries(s.Params())
	for _, rel := range rels {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	rel := rels[len(rels)-1]
	h := full.Hash()
	k := rel.Batch.StartPool
	pid := full.PoolID(k)
	serial, _ := full.PoolRange(k)
	claim := testutil.NewKeys(full).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), full, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: ce.Encode()})
	deadline := time.Now().Add(15 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no batch-of ask: %v\n%s", err, a.log)
		}
		if m.Type != wire.TypeCreditAsk {
			continue
		}
		qa, err := wire.DecodeCreditAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		if qa.Kind == wire.AskBatchOf && slices.Contains(qa.Hashes, pid) {
			return ce.Encode()
		}
	}
}

// heard reports whether o is sent rel within d.
func heard(o *rawPeer, rel series.Release, d time.Duration) bool {
	want := rel.Encode()
	deadline := time.Now().Add(d)
	for {
		m, _, err := o.readUntil(deadline)
		if err != nil {
			return false
		}
		if m.Type.IsRelease() && bytes.Equal(m.Body, want) {
			return true
		}
	}
}

// C20 (a), D305: the marked answer is held in the series' release window
// when another peer pushes the same batch. The push takes its place, and
// the release is passed on.
func TestC20PushReplacesAnAnswerHeldInTheWindow(t *testing.T) {
	defer p2p.SetReleaseWindow(time.Second)()
	const n = 4
	a, rels, sec, r, q, o := c20Setup(t, n)
	c20Ask(t, a, rels, sec, r)
	// A release taken now starts the window.
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: rels[n-2].Encode()})
	if !heard(o, rels[n-2], 5*time.Second) {
		t.Fatalf("the first release was not passed on\n%s", a.log)
	}
	// In the window: the answer, marked, then the same batch pushed.
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeAnswerRelease, Section: sec}, Body: rels[n-1].Encode()})
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: rels[n-1].Encode()})
	if !heard(o, rels[n-1], 10*time.Second) {
		t.Fatalf("a push racing an answer held in the window was not passed on\n%s", a.log)
	}
}

// C20 (b), D305: the marked answer is being checked in the series' worker
// when another peer pushes the same batch. The push waits its turn, finds
// the batch held, and passes it on.
func TestC20PushAfterAnAnswerInTheWorkerIsPassedOn(t *testing.T) {
	defer p2p.SetReleaseWindow(200 * time.Millisecond)()
	const n = 4
	a, rels, sec, r, q, o := c20Setup(t, n)
	c20Ask(t, a, rels, sec, r)
	in := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	defer p2p.SetBeforeWorkRelease(func(asked bool) {
		if asked {
			once.Do(func() {
				close(in)
				<-release
			})
		}
	})()
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeAnswerRelease, Section: sec}, Body: rels[n-1].Encode()})
	select {
	case <-in:
	case <-time.After(10 * time.Second):
		t.Fatalf("the answer never reached the worker\n%s", a.log)
	}
	// While the answer is in the worker: the same batch, pushed.
	q.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: rels[n-1].Encode()})
	time.Sleep(100 * time.Millisecond)
	close(release)
	if !heard(o, rels[n-1], 10*time.Second) {
		t.Fatalf("a push racing an answer in the worker was not passed on\n%s", a.log)
	}
}
