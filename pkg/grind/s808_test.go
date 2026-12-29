package grind

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S8-08 (G20.1, G20.3): a job with a level grinds leveled layers on its
// target, each taken in and counted; one on a target the node does not
// hold waits and says why; the spec's level is checked; a schedule entry
// with a level round-trips, and one from before the change reads as the
// pool-wide target it always was.
func TestS808JobAtALevel(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	pid := f.s.PoolID(1)
	claim := f.k.Claim(4, testutil.P("alice", 100))
	if _, err := f.n.HandleTx(claim, engine.Local); err != nil {
		t.Fatal(err)
	}
	ce, _, err := f.n.BuildCreditEntry(context.Background(), id, claim.Credit, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	ceh := ce.Hash(f.s)
	j, err := f.m.Start(Spec{Target: ceh.String(), Level: "credit-entry", Series: &id, PoolID: &pid})
	if err != nil {
		t.Fatal(err)
	}
	f.waitFor(t, j.ID, func(j Job) bool { return j.Layers >= 1 && j.Tries > 0 })
	if _, err := f.m.Stop(j.ID); err != nil {
		t.Fatal(err)
	}
	cp, _ := f.n.Engine().CreditPools(id)
	if w, n, ok := cp.CreditStat(ceh); !ok || n == 0 || w.IsZero() {
		t.Fatalf("credit entry's layers not counted: %v %d %v", w, n, ok)
	}

	var ghost hash.Hash
	ghost[0] = 1
	g, err := f.m.Start(Spec{Target: ghost.String(), Level: "pool-entry", Series: &id, PoolID: &pid})
	if err != nil {
		t.Fatal(err)
	}
	got := f.waitFor(t, g.ID, func(j Job) bool { return j.State == StateWaiting })
	if !strings.Contains(got.Reason, "not held") || got.Layers != 0 {
		t.Fatalf("job on a target not held: %+v", got)
	}
	f.m.Stop(g.ID)

	for _, bad := range []Spec{
		{Target: ceh.String(), Level: "credit-entry", Series: &id},                                 // no pool id
		{Target: ceh.String(), Level: "batch", Series: &id, PoolID: &pid},                          // not a job's level
		{Target: "tip", Level: "pool-entry", Series: &id, PoolID: &pid},                            // not a hash
		{Target: ceh.String(), Level: "pool-entry", Series: &id, PoolID: &pid, Pools: []uint64{1}}, // pools
		{Target: "tip", PoolID: &pid},                                                              // pool id alone
	} {
		if err := Check(bad); err == nil {
			t.Errorf("checked: %+v", bad)
		}
	}
	if v, err := ParseLevel("tx"); err != nil || v != layer.LevelTx {
		t.Fatalf("tx: %v %v", v, err)
	}

	gj := nodepolicy.GrindJob{Target: ceh.String(), Series: &id, Level: "credit-entry", PoolID: &pid, Hours: "22-06"}
	b, _ := json.Marshal(gj)
	var back nodepolicy.GrindJob
	if err := json.Unmarshal(b, &back); err != nil || !nodepolicy.SameJob(gj, back) || Check(SpecOf(back)) != nil {
		t.Fatalf("schedule entry with a level: %s -> %+v, %v", b, back, err)
	}
	var old nodepolicy.GrindJob
	if err := json.Unmarshal([]byte(`{"target":"tip","pools":[1],"hours":"22-06"}`), &old); err != nil {
		t.Fatal(err)
	}
	if sp := SpecOf(old); sp.Level != "" || sp.PoolID != nil || Check(sp) != nil {
		t.Fatalf("an entry from before the change: %+v", sp)
	}
}
