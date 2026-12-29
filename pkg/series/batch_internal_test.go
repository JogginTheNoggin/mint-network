package series

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// impliedForTest is a series with an issuer whose batches follow from it
// (one pool of 4 credits each, no batch limit), with its own id chain,
// not the one this process shares for the id (ORANGE-035), so each test
// starts from no id worked out.
func impliedForTest(t *testing.T) *Series {
	t.Helper()
	p := base()
	p.MinPools, p.MaxPools, p.MaxBatches = 1, 1, NoLimit
	p.AllowIssuer, p.Issuer = true, hash.Hash{1}
	s, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	s.batches.chain = &idChain{}
	return s
}

// naive works out batch ids 0 to n − 1 one after another.
func naive(s *Series, n uint64) []hash.Hash {
	ids := make([]hash.Hash, n)
	prev := hash.Zero
	for k := uint64(0); k < n; k++ {
		prev = s.nextID(k, prev)
		ids[k] = prev
	}
	return ids
}

// RED-070, D165: the chain keeps at most maxMarks ids, thinning its marks
// as it grows, and every id is the one the chain itself defines, in any
// order and from many callers at once.
func TestIDChainBoundedAndExact(t *testing.T) {
	defer func(b uint64, m int) { idChunk, maxMarks = b, m }(idChunk, maxMarks)
	idChunk, maxMarks = 64, 16
	s := impliedForTest(t)
	const n = 5000
	want := naive(s, n)
	ctx := context.Background()
	// Far out first: the marks thin out to stay within 16.
	if id, err := s.impliedID(ctx, n-1); err != nil || id != want[n-1] {
		t.Fatalf("batch %d: %v", n-1, err)
	}
	if c := s.batches.chain; len(c.marks) > maxMarks || c.stride <= 1 {
		t.Fatalf("%d marks at stride %d", len(c.marks), c.stride)
	}
	// Then every batch, backwards, and from several callers.
	for k := uint64(n); k >= 1; k-- {
		if id, _ := s.impliedID(ctx, k-1); id != want[k-1] {
			t.Fatalf("batch %d differs", k-1)
		}
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for k := uint64(g); k < n; k += 37 {
				if id, _ := s.impliedID(ctx, k); id != want[k] {
					t.Errorf("batch %d differs", k)
					return
				}
			}
		}(g)
	}
	wg.Wait()
	// A fresh series asked from many callers at once, far out.
	f := impliedForTest(t)
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			k := uint64(n - 1 - g*500)
			if id, _ := f.impliedID(ctx, k); id != want[k] {
				t.Errorf("batch %d differs", k)
			}
		}(g)
	}
	wg.Wait()
}

// RED-070: batch 8 million out costs time, not memory: the heap grows by
// at most the marks' 2 MiB.
func TestImpliedIDFarOutInBoundedMemory(t *testing.T) {
	if testing.Short() {
		t.Skip("8 million hashes")
	}
	ctx := context.Background()
	s := impliedForTest(t)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	if _, err := s.impliedID(ctx, 8_000_000); err != nil {
		t.Fatal(err)
	}
	// Collect first, so the check reads what the series keeps, not garbage
	// a busy machine has not swept yet (Black, R71 D).
	runtime.GC()
	runtime.ReadMemStats(&after)
	if grew := int64(after.HeapAlloc) - int64(before.HeapAlloc); grew > 16<<20 {
		t.Fatalf("the heap grew by %d bytes", grew)
	}
	if len(s.batches.chain.marks) > maxMarks {
		t.Fatalf("%d marks", len(s.batches.chain.marks))
	}
	// While one call works far out, another for a batch already known is
	// answered at once: the lock is held one chunk at a time.
	f := impliedForTest(t)
	f.impliedID(ctx, 10)
	done := make(chan struct{})
	go func() { f.impliedID(ctx, 5_000_000); close(done) }()
	time.Sleep(50 * time.Millisecond)
	start := time.Now()
	f.impliedID(ctx, 9)
	waited := time.Since(start)
	select {
	case <-done:
		t.Skip("the long call ended before the check; too fast to tell")
	default:
	}
	if waited > time.Second {
		t.Fatalf("a known batch waited %v behind a long call", waited)
	}
	<-done
}

// GUI-028: working out a far batch id stops when its context is done and
// keeps what it worked out; a later call gives the exact id.
func TestImpliedIDContextCancels(t *testing.T) {
	defer func(b uint64, m int) { idChunk, maxMarks = b, m }(idChunk, maxMarks)
	idChunk, maxMarks = 64, 16
	s := impliedForTest(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.impliedID(ctx, 1<<40); !errors.Is(err, context.Canceled) {
		t.Fatalf("grow: %v", err)
	}
	if n := s.batches.chain.next; n == 0 || n > 1+2*idChunk {
		t.Fatalf("worked out %d before stopping", n)
	}
	want := naive(s, 3000)
	if id, err := s.impliedID(context.Background(), 2999); err != nil || id != want[2999] {
		t.Fatalf("after a stop: %v", err)
	}
	if id, _ := s.impliedID(context.Background(), 2997); id != want[2997] {
		t.Fatal("batch 2997 differs")
	}

	// A real deadline stops a very far batch in good time.
	idChunk = 1 << 10
	s = impliedForTest(t)
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := s.impliedID(ctx, 1<<40); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline: %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("took %v to stop", d)
	}
	if _, err := s.UnsignedContext(ctx, 1<<40); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Unsigned: %v", err)
	}
}

// RED-075, D167: a release the node checked in an earlier process seeds
// the previous batch's id, so its next check costs no chain; every other
// batch is still worked out from the chain.
func TestTrustReleaseSeedsOnlyThatBatch(t *testing.T) {
	p := base()
	p.MinPools, p.MaxPools, p.MaxBatches = 1, 1, NoLimit
	p.AllowIssuer, p.Issuer = true, hash.Hash{1}
	p.Supply = 7777 // an id of its own, with the chain the process shares for it
	f, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	ids := naive(f, 50)
	ctx := context.Background()
	seed := Release{Batch: Batch{Series: f.ID(), Serial: 42, Previous: hash.Hash{9}}}
	TrustRelease(seed)
	if got, _ := f.impliedID(ctx, 41); got != seed.Batch.Previous {
		t.Fatal("the seed was not used")
	}
	if !ReleaseChecked(seed) || ReleaseChecked(Release{Batch: Batch{Series: f.ID(), Serial: 42, Previous: ids[41]}}) {
		t.Fatal("ReleaseChecked")
	}
	for _, k := range []uint64{40, 43, 49} {
		if got, _ := f.impliedID(ctx, k); got != ids[k] {
			t.Fatalf("batch %d is not the chain's", k)
		}
	}
	// Once the chain itself has passed the seed, the chain answers.
	if got, _ := f.impliedID(ctx, 41); got != ids[41] {
		t.Fatal("the seed outlived the chain")
	}
}

// ORANGE-035: series built from the same params share one id chain, a
// series whose batches do not follow has none, and the ids are the
// chain's.
func TestIDChainShared(t *testing.T) {
	p := base()
	p.MaxBatches = 3
	a, _ := New(p)
	b, _ := New(p)
	if a.batches.chain == nil || a.batches.chain != b.batches.chain {
		t.Fatal("the chain is not shared")
	}
	q := issued(hash.Hash{1})
	e, _ := New(q)
	if e.batches.chain != nil {
		t.Fatal("an explicit series has an id chain")
	}
	want := naive(a, 3)
	for k := uint64(0); k < 3; k++ {
		if id, _ := b.BatchID(k); id != want[k] {
			t.Fatalf("batch %d", k)
		}
	}
}
