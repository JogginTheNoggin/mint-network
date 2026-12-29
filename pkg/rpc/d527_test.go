package rpc_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// D527: /v1/work/leveled at level batch grinds a batch layer on the batch
// version the target names and takes it in as POST /v1/batch/layer does,
// so it counts toward the version's weight and the layers read lists it.
// A batch has no tip and names no pool or credit; a target that is not a
// held batch version is a conflict, and a series with no batch versions
// (an implied one) is not found.
func TestD527WorkLeveledBatch(t *testing.T) {
	cf := newChainFixture(t)
	id := cf.s.ID()
	target := cf.bid(cf.x[1])
	five := uint64(5)
	for name, err := range map[string]error{
		"no target":  second(cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Level: engine.LevelBatch, Tries: 10})),
		"a pool":     second(cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Pool: 1, Level: engine.LevelBatch, Target: target, Tries: 10})),
		"a serial":   second(cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Serial: &five, Level: engine.LevelBatch, Target: target, Tries: 10})),
		"no tries":   second(cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Level: engine.LevelBatch, Target: target})),
		"tries over": second(cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Level: engine.LevelBatch, Target: target, Tries: 1 << 50})),
	} {
		if code(err) != rpc.CodeBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: hash.Hash{3}, Level: engine.LevelBatch, Target: target, Tries: 10}); code(err) != rpc.CodeNotFound {
		t.Fatalf("unknown series: %v", err)
	}
	if _, err := cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Level: engine.LevelBatch, Target: hash.Hash{9}, Tries: 10}); code(err) != rpc.CodeConflict {
		t.Fatalf("a target not held: %v", err)
	}

	r, err := cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Level: engine.LevelBatch, Target: target, Tries: 1 << 24})
	if err != nil {
		t.Fatal(err)
	}
	if r.Level != engine.LevelBatch || r.Target != target || r.Strength < cf.s.MinLayerStrength() || r.Switched || r.Reloading {
		t.Fatalf("reply: %+v", r)
	}
	ll, err := cf.c.LevelLayers(id, engine.LevelBatch, target, 0, 0, 0)
	if err != nil || !ll.Held || ll.Count != 1 || ll.Weight.IsZero() || ll.Pool != nil {
		t.Fatalf("batch layers: %+v %v", ll, err)
	}
	vs, err := cf.c.BatchVersions(id, 1, 1)
	if err != nil || len(vs.Batches) != 1 {
		t.Fatalf("versions of batch 1: %+v %v", vs, err)
	}
	for _, v := range vs.Batches[0].Versions {
		if v.ID == target && v.LayerCount != 1 {
			t.Fatalf("the layer does not count toward the version: %+v", v)
		}
	}

	// An implied series has no batch versions, so no batch layers.
	f := newFixture(t)
	if _, err := f.c.WorkLeveled(rpc.LeveledWorkRequest{Series: f.s.ID(), Level: engine.LevelBatch, Target: hash.Hash{1}, Tries: 10}); code(err) != rpc.CodeNotFound {
		t.Fatalf("implied series: %v", err)
	}
}
