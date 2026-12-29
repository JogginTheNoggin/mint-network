package node_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// poolItems builds, under s, a claim credit entry of the first credit of
// pool k and the pool entry from the pool root that includes it.
func poolItems(t *testing.T, s *series.Series, k uint64) (*credit.Entry, *poolentry.Entry) {
	t.Helper()
	h := s.Hash()
	serial, _ := s.PoolRange(k)
	pid := s.PoolID(k)
	claim := testutil.NewKeys(s).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	return ce, pe
}

// Black's C14 test (D274; it replaces D273's RED-171 test, whose gate
// C14 removes): chains A (running) and B (rival) have equal batch layers,
// none. Pool items make B heavier, and the node switches to B. After a
// restart it still runs B, with B's pool items taken in again from their
// log. More pool items then make A heavier, and the node switches back,
// and keeps running A over later starts.
func TestC14PoolWeightSwitchSurvivesRestart(t *testing.T) {
	sf := newSwitchFixture(t)
	n := sf.open()
	for _, r := range sf.y {
		if res, err := n.AddRelease(r); err != nil || !res.Rival || res.Switched {
			t.Fatalf("rival batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	h := sf.s.Hash()
	var local creditpool.Sender
	// send takes in a claim and its pool entry in pool k under chain rs,
	// then pool-entry layers until the node switches; it fails if the
	// node has not switched after max layers.
	send := func(n *node.Node, rs []series.Release, max int) {
		t.Helper()
		sv, err := sf.s.Version(rs)
		if err != nil {
			t.Fatal(err)
		}
		k := rs[1].Batch.StartPool
		ce, pe := poolItems(t, sv, k)
		res, err := n.AddCreditEntry(sf.id, ce, local)
		if err != nil || res.Results[0].Unknown {
			t.Fatalf("credit entry: %+v %v", res, err)
		}
		switched := res.Switched
		if res, err = n.AddPoolPage(sf.id, []*poolentry.Entry{pe}, local); err != nil || res.Results[0].Unknown || res.Results[0].Pool.Missing {
			t.Fatalf("pool entry: %+v %v", res, err)
		}
		switched = switched || res.Switched
		strength := sv.MinLayerStrength()
		for i := 0; !switched; i++ {
			if i == max {
				t.Fatalf("%d pool-entry layers did not switch the node", max)
			}
			l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, strength, 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			strength = l.Strength(h) + 1
			if res, err = n.AddLayer(sf.id, sv.PoolID(k), l); err != nil || !res.Counted {
				t.Fatalf("pool-entry layer %d: %+v %v", i, res, err)
			}
			switched = res.Switched
		}
	}
	// weighs reports whether the versions of chain rs hold pool weight.
	weighs := func(n *node.Node, rs []series.Release) bool {
		hd, _ := n.Engine().Versions(sf.id)
		cp, ok := hd.Pools(sf.bid(rs[1]))
		return ok && !cp.Weight().IsZero()
	}
	send(n, sf.y, 0)
	if sf.running(t, n) != sf.bid(sf.x[1]) {
		// The running series changes on the reload; node.json has B.
		t.Fatal("the switch changed the running series before the reload")
	}
	pol, err := nodepolicy.Load(filepath.Join(sf.dir, nodepolicy.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := pol.Series[1].Releases; got[len(got)-1].Batch.ID(h) != sf.bid(sf.y[1]) {
		t.Fatal("node.json does not run B")
	}
	n.Close()
	for i := 0; i < 2; i++ {
		n = sf.open()
		if sf.running(t, n) != sf.bid(sf.y[1]) {
			t.Fatalf("start %d after the switch to B does not run B", i)
		}
		if !weighs(n, sf.y) {
			t.Fatalf("start %d: B's pool items were not taken in again", i)
		}
		if i == 0 {
			n.Close()
		}
	}
	// A heavier by its pools: the node switches back.
	send(n, sf.x, 30)
	n.Close()
	for i := 0; i < 2; i++ {
		n = sf.open()
		if sf.running(t, n) != sf.bid(sf.x[1]) {
			t.Fatalf("start %d after the switch back does not run A", i)
		}
		if !weighs(n, sf.x) || !weighs(n, sf.y) {
			t.Fatalf("start %d: the pool items of A or B were not taken in again", i)
		}
		n.Close()
	}
}

// RED-172 (D273): a pool entry and a pool-entry layer of a pool of the
// running chain past the first IndexPools of its batch are taken and
// weighed once the node's background indexing reaches the pool; until
// then they are Unknown with Indexing set, and they never ask for a batch.
func TestBlue065RunningPoolsPastIndexPoolsAreWeighed(t *testing.T) {
	p := testutil.OpenChainParams()
	p.MaxPools = 2000
	x := testutil.ChainReleases(p, 2, func(k uint64) uint64 {
		if k == 0 {
			return 1
		}
		return 1100
	})
	s0, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	id := s0.ID()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = append(pol.Series, nodepolicy.SeriesInfo{Params: p, Releases: x})
		pol.Follow = append(pol.Follow, nodepolicy.Follow{Series: &id})
	})
	n := f.open()
	defer n.Close()
	s, _ := n.Engine().Series(id)
	h := s.Hash()
	k := x[1].Batch.StartPool + 1050
	pid := s.PoolID(k)
	ce, pe := poolItems(t, s, k)
	var local creditpool.Sender
	noAsk := func(rs []seriesver.Result) {
		t.Helper()
		for _, r := range rs {
			for _, w := range r.Want {
				if w.Kind == seriesver.WantBatchOf {
					t.Fatalf("an item of a running pool asked for a batch: %+v", r)
				}
			}
		}
	}
	deadline := time.Now().Add(30 * time.Second)
	var res node.PoolsAdded
	for {
		if res, err = n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil {
			t.Fatal(err)
		}
		noAsk(res.Results)
		if !res.Results[0].Unknown {
			break
		}
		if !res.Results[0].Indexing {
			t.Fatalf("pool entry of a running pool Unknown with indexing done: %+v", res.Results[0])
		}
		if time.Now().After(deadline) {
			t.Fatal("the running batch's pools were not indexed in 30 s")
		}
		time.Sleep(time.Millisecond)
	}
	if r := res.Results[0]; !r.Pool.Missing || r.Batch != x[1].Batch.ID(h) {
		t.Fatalf("pool entry of running pool 1,050: %+v", r)
	}
	l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, s.MinLayerStrength(), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	// Before the pool entry is held: routed to its pool, not counted.
	lr, err := n.AddLayer(id, pid, l)
	if err != nil || lr.Results[0].Unknown || lr.Results[0].Batch != x[1].Batch.ID(h) {
		t.Fatalf("pool-entry layer: %+v %v", lr, err)
	}
	noAsk(lr.Results)
	if cr, err := n.AddCreditEntry(id, ce, local); err != nil || cr.Results[0].Unknown {
		t.Fatalf("credit entry: %+v %v", cr, err)
	}
	if res, err = n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil || res.Results[0].Unknown || res.Results[0].Pool.Missing {
		t.Fatalf("pool entry after its credit entry: %+v %v", res, err)
	}
	if lr, err = n.AddLayer(id, pid, l); err != nil || !lr.Counted {
		t.Fatalf("pool-entry layer once its pool entry is held: %+v %v", lr, err)
	}
	hd, _ := n.Engine().Versions(id)
	cp, ok := hd.Pools(x[1].Batch.ID(h))
	if !ok || cp.Weight().IsZero() {
		t.Fatal("the running batch's pools weigh nothing")
	}
}
