package grind

import (
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-236 (BLUE-114, D624): on a series of engine.ListAll pools or more
// followed whole, a pending job with nothing in use says the series is too
// large to list, not that no followed pool matches; once a claim is
// pending in pool 70,000 it builds the claim's credit entry and pool entry
// there, from the pools in use on the credit path.
func TestBlue114PendingJobWorksALargeSeriesFollowedWhole(t *testing.T) {
	p := testutil.WithCredits(testutil.ExampleParams(), 4*(engine.ListAll+5000))
	s := testutil.MustSeries(p)
	if s.PoolCount() < engine.ListAll+5000 {
		t.Fatalf("%d pools", s.PoolCount())
	}
	id := s.ID()
	dir := t.TempDir()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p}}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	pol.RPC.Listen = "off"
	pol.NoSync = true
	if err := nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol); err != nil {
		t.Fatal(err)
	}
	n, err := node.Open(dir, node.Options{})
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(n, Default, Defaults{Threads: 2}, nil)
	t.Cleanup(func() { m.Close(); n.Close() })
	f := &fixture{n: n, s: s, k: testutil.NewKeys(s), m: m}

	j, err := m.Start(Spec{Target: TargetPending, Series: &id})
	if err != nil {
		t.Fatal(err)
	}
	j = f.waitFor(t, j.ID, func(j Job) bool { return j.State == StateWaiting })
	if j.Reason != "no pool of this series is in use yet" {
		t.Fatalf("idle on a large series: %+v", j)
	}

	const k = 70000
	first, _ := s.PoolRange(k)
	if _, err := n.HandleTx(f.k.Claim(first, testutil.P("alice", 100)), engine.Local); err != nil {
		t.Fatal(err)
	}
	f.waitFor(t, j.ID, func(j Job) bool { return j.Entries == 2 })
	if _, _, err := n.Engine().SelectedPoolTip(id, k); err != nil {
		t.Fatalf("no credit-path tip in pool %d after the pending job: %v", k, err)
	}
}
