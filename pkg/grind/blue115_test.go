package grind

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
)

// blue115Registry is a CPU with 8 logical cores and a GPU whose fast
// grinder searches on the device but hashes on the CPU (HostNew), as the
// OpenCL grinder does. searches counts the GPU search's calls.
func blue115Registry(withCPU bool, searches *atomic.Int64) (*Registry, []Device) {
	r := &Registry{}
	r.RegisterProbe(func() []Device {
		devs := []Device{{ID: "gpu:0", Kind: GPU, Name: "test"}}
		if withCPU {
			devs = append([]Device{{ID: "cpu", Kind: CPU, Name: "test", Threads: 8}}, devs...)
		}
		return devs
	})
	r.Register(Grinder{Name: "cpu-midstate", Kind: CPU, Hash: hash.SHA256, New: func(_ Device, id hash.ID) (hash.NewHasher, error) {
		return hash.GrinderFor(id), nil
	}})
	r.Register(Grinder{Name: "gpu-test", Kind: GPU, Hash: hash.SHA256, HostNew: true,
		New: func(_ Device, id hash.ID) (hash.NewHasher, error) { return hash.GrinderFor(id), nil },
		SearchContext: func(Device, hash.ID) (layer.SearchContext, error) {
			return func(_ context.Context, _ hash.Hash, from, n uint64) (uint64, int) {
				searches.Add(1)
				return from, 0
			}, nil
		},
		Chunk: func(Device, hash.ID) uint64 { return 1 << 20 },
	})
	return r, r.Detect()
}

// RED-237 (BLUE-115, D626): with a GPU whose grinder hashes on the CPU,
// auto picks the CPU and its fast grinder, since leveled grinding runs only
// the plan's hasher; asking for the GPU gives a plan that runs that hasher
// on the CPU's every core but one, and says so; with no CPU listed it
// takes the machine's cores.
func TestBlue115AutoPicksWhatTheEngineRuns(t *testing.T) {
	var searches atomic.Int64
	r, devs := blue115Registry(true, &searches)
	for _, d := range devs {
		if want := d.Kind == CPU; (len(d.AutoFor) == 1) != want {
			t.Fatalf("auto_for %+v", devs)
		}
	}
	p, err := r.Choose(devs, hash.SHA256, Auto, 0)
	if err != nil || p.Device != "cpu" || p.Grinder != "cpu-midstate" || p.Threads != 7 {
		t.Fatalf("auto: %+v %v", p, err)
	}
	p, err = r.Choose(devs, hash.SHA256, "gpu:0", 0)
	if err != nil || p.Device != "gpu:0" || p.Threads != 7 || p.Engine(nil).Workers != 7 || !strings.Contains(p.Reason, "the CPU runs its hasher on 7 threads") {
		t.Fatalf("gpu: %+v %v", p, err)
	}
	if p, err := r.Choose(devs, hash.SHA256, "gpu:0", 20); err != nil || p.Threads != 8 {
		t.Fatalf("gpu capped by the CPU's cores: %+v %v", p, err)
	}
	old := threadsOf
	threadsOf = func() int { return 5 }
	defer func() { threadsOf = old }()
	r, devs = blue115Registry(false, &searches)
	if p, err := r.Choose(devs, hash.SHA256, Auto, 0); err != nil || p.Device != "gpu:0" || p.Threads != 4 {
		t.Fatalf("gpu only: %+v %v", p, err)
	}
}

// RED-237 (BLUE-115, D626): bench measures the plan's hasher on its
// threads, the path jobs run, not the grinder's search.
func TestBlue115BenchMeasuresTheEnginePath(t *testing.T) {
	var searches atomic.Int64
	r, devs := blue115Registry(true, &searches)
	p, err := r.Choose(devs, hash.SHA256, "gpu:0", 1)
	if err != nil || p.search == nil {
		t.Fatalf("plan %+v %v", p, err)
	}
	var uses atomic.Int64
	nh := p.newHasher
	p.newHasher = func(prefix ...[]byte) (hash.Hasher, error) {
		h, err := nh(prefix...)
		return countHasher{h, &uses}, err
	}
	b, err := RunBench(context.Background(), p, 50*time.Millisecond)
	if err != nil || b.Tries == 0 || searches.Load() != 0 || uses.Load() == 0 {
		t.Fatalf("bench %+v %v: %d searches, %d hashes", b, err, searches.Load(), uses.Load())
	}
}
