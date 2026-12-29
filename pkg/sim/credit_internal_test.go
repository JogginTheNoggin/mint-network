package sim

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// twoApart makes a network of two nodes whose link is cut, so node 0
// builds alone and node 1 hears nothing by flooding.
func twoApart(t *testing.T, s *series.Series) *Sim {
	t.Helper()
	sm, err := New(Config{Seed: 1, Nodes: 2, MinLatency: 10, MaxLatency: 10, Series: s})
	if err != nil {
		t.Fatal(err)
	}
	sm.Isolate(0)
	return sm
}

// reconnect restores the link between the two nodes with no catch-up.
func (s *Sim) reconnect() {
	delete(s.down, 0)
	s.links[key(0, 1)].cut = false
}

// lastOf returns the last item of kind node n took.
func (n *Node) lastOf(kind msgKind) msg {
	var out msg
	for _, k := range n.creditState().order {
		if it := n.cr.items[k]; it.kind == kind {
			out = it
		}
	}
	return out
}

// S9-05 (D429): an item that reaches a node before what it rests on
// waits and is not lost. A layer on a pool entry not yet held waits for
// it; a pool entry whose credit entry has not arrived is parked and the
// credit entry is asked of the sender; once it comes all three are
// taken and the node selects what the builder selects.
func TestCreditItemWaitsForWhatItRestsOn(t *testing.T) {
	s := testutil.ExampleSeries()
	sm := twoApart(t, s)
	if _, err := NewCreditWallets(sm, 2).Claim(0, nil, 1); err != nil {
		t.Fatal(err)
	}
	a, b := sm.Node(0), sm.Node(1)
	if built, ok := a.BuildCredit(nil, 0); built != 1 || !ok {
		t.Fatalf("built %d credit entries, pool entry %v", built, ok)
	}
	if _, ok := a.WorkCredit(nil, 0, layer.LevelPoolEntry, 8); !ok {
		t.Fatal("no layer")
	}
	tip, wt := sm.PoolTip(0, nil, 0)
	sm.reconnect()
	b.receive(0, a.lastOf(msgLeveled))
	b.receive(0, a.lastOf(msgPoolEntry))
	if st := b.CreditStats(); st.Parked != 2 || st.PoolEntries != 0 || sm.Stats().Fetches == 0 {
		t.Fatalf("before the credit entry: %+v, fetches %d", st, sm.Stats().Fetches)
	}
	sm.Settle(Second)
	if got, w := sm.PoolTip(1, nil, 0); got != tip || w.Cmp(wt) != 0 {
		t.Fatalf("node 1 selects %v/%v, node 0 %v/%v", got.Short(), w, tip.Short(), wt)
	}
	if st := b.CreditStats(); st.CreditEntries != 1 || st.PoolEntries != 1 || st.Layers[layer.LevelPoolEntry] != 1 {
		t.Fatalf("after the credit entry: %+v", st)
	}
}

// S9-05 (D431, C10): a credit entry of a rival version's pool that
// arrives before the rival release is parked, never refused, and taken
// once the release comes.
func TestCreditItemWaitsForItsRelease(t *testing.T) {
	s, rel, err := RivalSeries()
	if err != nil {
		t.Fatal(err)
	}
	rival, err := s.Version([]series.Release{s.Releases()[0], rel})
	if err != nil {
		t.Fatal(err)
	}
	sm := twoApart(t, s)
	a, b := sm.Node(0), sm.Node(1)
	sm.Release(0, rel)
	if _, err := NewCreditWallets(sm, 2).Claim(0, rival, rel.Batch.StartPool*s.Params().PoolSize); err != nil {
		t.Fatal(err)
	}
	if built, _ := a.BuildCredit(rival, rel.Batch.StartPool); built != 1 {
		t.Fatalf("built %d credit entries in the rival's pool", built)
	}
	sm.reconnect()
	b.receive(0, a.lastOf(msgCreditEntry))
	if st := b.CreditStats(); st.Parked != 1 || st.CreditEntries != 0 {
		t.Fatalf("before the release: %+v", st)
	}
	b.receive(0, a.lastOf(msgRelease))
	if st := b.CreditStats(); st.Releases != 1 || st.CreditEntries != 1 {
		t.Fatalf("after the release: %+v", st)
	}
}
