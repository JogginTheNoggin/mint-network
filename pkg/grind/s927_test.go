package grind

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S9-27 (D505): a pending job with no level builds on the credit path, a
// credit entry for the claim and the pool entry naming it, and builds no
// pool-wide entry; a tip job then grinds pool-entry layers on the pool's
// selected credit-path tip, as level pool-entry with target tip (no
// pool_id) does.
func TestS927TipAndPendingJobsAreOnTheCreditPath(t *testing.T) {
	f := newFixture(t)
	first, _ := f.s.PoolRange(1)
	if _, err := f.n.HandleTx(f.k.Claim(first, testutil.P("alice", 100)), engine.Local); err != nil {
		t.Fatal(err)
	}
	sid := f.s.ID()
	pj, err := f.m.Start(Spec{Target: TargetPending, Series: &sid})
	if err != nil {
		t.Fatal(err)
	}
	pj = f.waitFor(t, pj.ID, func(j Job) bool { return j.Entries == 2 && j.State == StateWaiting })
	f.m.Stop(pj.ID)
	_, tip, err := f.n.Engine().SelectedPoolTip(sid, 1)
	if err != nil {
		t.Fatalf("no credit-path tip after the pending job: %v", err)
	}

	for _, s := range []Spec{
		{Target: TargetTip, Pools: []uint64{1}, For: "2s"},
		{Target: TargetTip, Level: "pool-entry", For: "2s"},
	} {
		tj, err := f.m.Start(s)
		if err != nil {
			t.Fatalf("%+v: %v", s, err)
		}
		tj = f.waitFor(t, tj.ID, func(j Job) bool { return j.Done() })
		if tj.State != StateDone || tj.Layers < 1 || tj.Tries == 0 {
			t.Fatalf("tip job %+v", tj)
		}
		if _, now, _ := f.n.Engine().SelectedPoolTip(sid, 1); now != tip {
			t.Fatalf("the tip moved from %s to %s", tip.Short(), now.Short())
		}
	}

	// A tip at a level takes no pool_id, and only pool-entry has one.
	pid := f.s.PoolID(1)
	for _, bad := range []Spec{
		{Target: TargetTip, Level: "pool-entry", Series: &sid, PoolID: &pid},
		{Target: TargetTip, Level: "credit-entry"},
		{Target: TargetTip, Level: "transaction"},
	} {
		if err := Check(bad); err == nil {
			t.Errorf("%+v passed", bad)
		}
	}
}
