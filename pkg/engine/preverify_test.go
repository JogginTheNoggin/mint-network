package engine_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// counting wraps a policy type and counts calls of its satisfaction
// function, the expensive step RED-009 is about.
type counting struct {
	policy.Type
	n *atomic.Int64
}

func (c counting) Satisfy(r *policy.Registry, params, data, msg []byte) error {
	c.n.Add(1)
	return c.Type.Satisfy(r, params, data, msg)
}

// countingEngine follows the example series under a registry whose
// policy types count their satisfaction calls.
func countingEngine(t *testing.T) (*engine.Engine, *series.Series, *testutil.Keys, *atomic.Int64) {
	t.Helper()
	n := new(atomic.Int64)
	reg := policy.NewRegistry()
	for _, a := range policy.Default().Algs() {
		reg.RegisterAlg(a)
	}
	for _, ty := range policy.Default().Types() {
		reg.RegisterType(counting{ty, n})
	}
	s, err := series.NewWithRegistry(testutil.ExampleParams(), reg)
	if err != nil {
		t.Fatal(err)
	}
	e := engine.New(engine.DefaultConfig())
	e.AddSeries(s)
	if err := e.FollowSeries(s.ID()); err != nil {
		t.Fatal(err)
	}
	return e, s, testutil.NewKeys(s), n
}

// RED-009: preverifying costs signature checks only for what TakeTx
// would verify, and stops at the first bad witness. Since
// CO-12b (D617) a transaction's owners are found at its credit's head.
func TestPreverifyOnlyWhatHandleWouldVerify(t *testing.T) {
	e, s, k, n := countingEngine(t)
	first, _ := s.PoolRange(1)

	// Inputs that do not exist: no signature verified, and none remembered
	// although every witness is valid for the tid.
	ins := make([]testutil.In, 200)
	for i := range ins {
		ins[i] = testutil.In{Input: tx.Input{TID: hash.Hash{9}, Index: uint32(i)}, Owner: "alice"}
	}
	ghost := k.Spend(first, ins, testutil.P("bob", 1))
	e.PreverifyTx(ghost)
	if got := n.Load(); got != 0 || s.Remembered() != 0 {
		t.Fatalf("spend of nothing: %d satisfy calls, %d remembered", got, s.Remembered())
	}
	if _, err := e.TakeTx(ghost, engine.Pushed); err == nil || n.Load() != 0 {
		t.Fatalf("handle: %v, %d calls", err, n.Load())
	}

	// A real claim, built on the credit path, where TakeTx and
	// PreverifyTx read its owners.
	claim := k.Claim(first, testutil.P("alice", 50), testutil.P("alice2", 50))
	if _, err := e.HoldCreditTx(s.ID(), claim, true); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ce, _, err := e.BuildCreditEntry(ctx, s.ID(), s.Credit(first), 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddCreditEntry(s.ID(), ce, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}
	pe, _, err := e.BuildPoolEntry(ctx, s.ID(), s.PoolID(1), 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.AddPoolPage(s.ID(), []*poolentry.Entry{pe}, creditpool.Sender{}); err != nil {
		t.Fatal(err)
	}

	// A spend of both portions whose first witness signs another tid: one
	// satisfy call ahead, then one under the lock, and the error names a
	// bad witness.
	spend := k.Spend(first, []testutil.In{k.Out(claim, 0, "alice"), k.Out(claim, 1, "alice2")}, testutil.P("bob", 100))
	other := k.Spend(first, []testutil.In{k.Out(claim, 0, "alice"), k.Out(claim, 1, "alice2")}, testutil.P("carol", 100))
	spend.Witnesses[0] = other.Witnesses[0]
	n.Store(0)
	e.PreverifyTx(spend)
	if got := n.Load(); got != 1 {
		t.Fatalf("bad first witness: %d satisfy calls ahead, want 1", got)
	}
	if _, err := e.TakeTx(spend, engine.Pushed); !errors.Is(err, tx.ErrWitness) {
		t.Fatalf("bad witness not reported as one: %v", err)
	}
	if got := n.Load(); got != 2 {
		t.Fatalf("%d satisfy calls in all, want 2", got)
	}

	good := k.Spend(first, []testutil.In{k.Out(claim, 0, "alice"), k.Out(claim, 1, "alice2")}, testutil.P("dave", 100))

	// A valid spend is verified once ahead and remembered, so TakeTx
	// verifies nothing under the lock.
	n.Store(0)
	e.PreverifyTx(good)
	ahead := n.Load()
	if _, err := e.TakeTx(good, engine.Pushed); err != nil {
		t.Fatal(err)
	}
	if ahead != 2 || n.Load() != 2 {
		t.Fatalf("valid spend: %d ahead, %d in all, want 2 and 2", ahead, n.Load())
	}
}
