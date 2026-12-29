package rpc_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S8-15 with S8-10's build writes (RK13.2, D368): /v1/build/credit,
// /v1/build/pool and /v1/work/leveled bound every input and refuse bad
// input with a reply, never a panic; a credit not followed is not found,
// and nothing pending is nothing_pending.
func TestS815BuildWritesAreBounded(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	// Pool 1 is followed; serial 5 is in it.
	if _, err := f.c.BuildCredit(id, 5, 0); code(err) != rpc.CodeNothingPending {
		t.Fatalf("nothing pending: %v", err)
	}
	if _, err := f.c.BuildPool(id, 1, 0); code(err) != rpc.CodeNothingPending {
		t.Fatalf("nothing pending (pool): %v", err)
	}
	for name, err := range map[string]error{
		"max_tries over":      second(f.c.BuildCredit(id, 5, rpc.MaxBuildTries+1)),
		"pool max_tries over": second(f.c.BuildPool(id, 1, rpc.MaxBuildTries+1)),
		"serial out of range": second(f.c.BuildCredit(id, 1<<40, 0)),
		"pool out of range":   second(f.c.BuildPool(id, 1<<40, 0)),
		"batch with a pool":   second(f.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Pool: 1, Level: "batch", Target: hash.Hash{1}, Tries: 10})),
		"no tries":            second(f.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Pool: 1, Level: "tx", Target: hash.Hash{1}})),
		"tries over":          second(f.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Pool: 1, Level: "tx", Target: hash.Hash{1}, Tries: 1 << 50})),
		"work pool range":     second(f.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Pool: 1 << 40, Level: "tx", Target: hash.Hash{1}, Tries: 10})),
	} {
		if code(err) != rpc.CodeBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := f.c.BuildCredit(hash.Hash{3}, 1, 0); code(err) != rpc.CodeNotFound {
		t.Fatalf("unknown series: %v", err)
	}
	if _, err := f.c.BuildCredit(id, 0, 0); code(err) != rpc.CodeNotFound {
		t.Fatalf("credit of a pool not followed: %v", err)
	}
	if _, err := f.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Pool: 1, Level: "tx", Target: hash.Hash{1}, Tries: 10}); code(err) != rpc.CodeConflict {
		t.Fatalf("a target not held: %v", err)
	}
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	for _, path := range []string{"/v1/build/credit", "/v1/build/pool", "/v1/work/leveled"} {
		if st := raw(t, f, "POST", path, tok, `{"series":"zz"`); st != 400 {
			t.Errorf("%s malformed: %d", path, st)
		}
		if st := raw(t, f, "POST", path, tok, `{"unknown":1}`); st != 400 {
			t.Errorf("%s unknown field: %d", path, st)
		}
	}
}

func second[T any](_ T, err error) error { return err }
