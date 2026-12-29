package series_test

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

func u64(v uint64) []byte { return binary.BigEndian.AppendUint64(nil, v) }

// batchID works batch_id out from SB 3.1 by hand.
func batchID(seriesID hash.Hash, b series.Batch) hash.Hash {
	m := append([]byte("PO-batch"), seriesID[:]...)
	m = append(m, u64(b.Serial)...)
	m = append(m, b.Previous[:]...)
	for _, v := range []uint64{b.PoolCount, b.StartPool, b.EndPool, b.StartCredit, b.EndCredit} {
		m = append(m, u64(v)...)
	}
	m = append(m, b.Issuer[:]...)
	m = append(m, b.ClaimAddress[:]...)
	return sha256.Sum256(m)
}

// poolID works pool_id out from SB 3.4 by hand.
func poolID(batchID hash.Hash, k, size uint64) hash.Hash {
	m := append([]byte("PO-pool"), batchID[:]...)
	m = append(m, u64(k)...)
	m = append(m, u64(k*size)...)
	m = append(m, u64((k+1)*size-1)...)
	return sha256.Sum256(m)
}

// Every batch of a series with no issuer is implied and exists as soon as
// the series does (SB 4.2): the ids chain, each pool's id hangs off its
// batch's id, and no release is ever taken.
func TestImpliedChain(t *testing.T) {
	p := testutil.ExampleParams()
	p.MaxBatches = 5
	s := testutil.MustSeries(p)
	if s.Batches() != 5 || s.Credits() != 40 || s.PoolCount() != 10 || s.Grows() {
		t.Fatalf("%d batches, %d credits", s.Batches(), s.Credits())
	}
	prev := hash.Zero
	for k := uint64(0); k < 5; k++ {
		b, ok := s.Batch(k)
		want := series.Batch{Series: s.ID(), Serial: k, Previous: prev, PoolCount: 2,
			StartPool: 2 * k, EndPool: 2*k + 1, StartCredit: 8 * k, EndCredit: 8*k + 7}
		if !ok || b != want {
			t.Fatalf("batch %d: %+v", k, b)
		}
		id, _ := s.BatchID(k)
		if id != batchID(s.ID(), b) || id != b.ID(s.Hash()) {
			t.Fatalf("batch %d id", k)
		}
		for _, pool := range []uint64{2 * k, 2*k + 1} {
			if s.PoolID(pool) != poolID(id, pool, 4) {
				t.Fatalf("pool %d id", pool)
			}
			if bp, ok := s.BatchOfPool(pool); !ok || bp.Serial != k {
				t.Fatalf("pool %d in batch %d", pool, bp.Serial)
			}
		}
		if s.NeedsRelease(k) {
			t.Fatalf("batch %d needs a release", k)
		}
		prev = id
	}
	if _, ok := s.Batch(5); ok || s.PoolID(10) != hash.Zero {
		t.Fatal("a batch past max_batches exists")
	}
	if err := s.CheckCredit(s.Credit(39)); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckCredit(s.Credit(40)); !errors.Is(err, series.ErrNoSerial) {
		t.Fatalf("serial 40: %v", err)
	}
	b, _ := s.Unsigned(1)
	r := series.Release{Batch: b, Witness: testutil.IssuerWitness(s)}
	if _, err := s.AddRelease(r); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("a release of an implied batch: %v", err)
	}
}

// A series with an issuer whose fields follow (SB 4.3): batch 0 is
// implied, every later one needs the issuer's release, and one release
// of batch k proves every batch before it.
func TestImpliedWithIssuer(t *testing.T) {
	s := testutil.MustSeries(testutil.IssuedParams(2, 4, 100))
	if s.Batches() != 1 || s.Credits() != 8 || !s.Grows() || s.NeedsRelease(0) || !s.NeedsRelease(1) {
		t.Fatalf("%d batches, %d credits", s.Batches(), s.Credits())
	}
	if err := s.CheckCredit(s.Credit(8)); !errors.Is(err, series.ErrWaiting) {
		t.Fatalf("a credit of batch 1 before its release: %v", err)
	}
	if err := s.CheckCredit(s.Credit(800)); !errors.Is(err, series.ErrNoSerial) {
		t.Fatalf("past the last batch: %v", err)
	}
	// Batch 0 needs no release.
	if _, err := s.AddRelease(testutil.Release(s, 0)); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("a release of batch 0: %v", err)
	}
	// A far batch first: batches 1 to 40 exist with it.
	r := testutil.Release(s, 40)
	if took, err := s.AddRelease(r); err != nil || !took {
		t.Fatalf("batch 40: %v %v", took, err)
	}
	if s.Batches() != 41 || s.Credits() != 41*8 {
		t.Fatalf("%d batches after batch 40", s.Batches())
	}
	if err := s.CheckCredit(s.Credit(41*8 - 1)); err != nil {
		t.Fatal(err)
	}
	// An earlier release is known; the same again takes nothing.
	if took, err := s.AddRelease(testutil.Release(s, 3)); err != nil || took {
		t.Fatalf("an earlier release: %v %v", took, err)
	}
	if took, err := s.AddRelease(r); err != nil || took {
		t.Fatalf("the same release: %v %v", took, err)
	}
	if rs := s.Releases(); len(rs) != 1 || rs[0].Batch.Serial != 40 {
		t.Fatalf("releases held: %d", len(rs))
	}
	if !s.Holds(r) {
		t.Fatal("does not hold batch 40")
	}
	// The wrong signer, and fields that do not follow, are refused.
	b, _ := s.Unsigned(41)
	if _, err := s.AddRelease(testutil.SignBatch(s, b, "mallory")); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("the wrong signer: %v", err)
	}
	bad := b
	bad.ClaimAddress = hash.Hash{1}
	if _, err := s.AddRelease(testutil.SignBatch(s, bad, "issuer")); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("fields that do not follow: %v", err)
	}
	// The witness signs "PO-batch" ∥ batch_id, nothing else: a witness over
	// another batch's message fails.
	other := testutil.Release(s, 42)
	other.Batch = b
	if _, err := s.AddRelease(other); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("another batch's witness: %v", err)
	}
	past := b
	past.Serial = 100
	if _, err := s.AddRelease(testutil.SignBatch(s, past, "issuer")); !errors.Is(err, series.ErrRelease) {
		t.Fatal("a batch past max_batches")
	}
	// A rebuilt series takes the same release.
	again := testutil.MustSeries(testutil.IssuedParams(2, 4, 100))
	if _, err := again.AddRelease(r); err != nil || again.Batches() != 41 {
		t.Fatalf("rebuilt: %v", err)
	}
}

// The release message is "PO-batch" ∥ batch_id exactly (B1.5).
func TestReleaseMessage(t *testing.T) {
	id := hash.Hash{1, 2, 3}
	if m := series.ReleaseMessage(id); string(m) != "PO-batch"+string(id[:]) {
		t.Fatalf("%x", m)
	}
}

// A check of a far release stops when its context ends, and says nothing
// of the release; a later check passes.
func TestCheckReleaseContextCancels(t *testing.T) {
	p := testutil.IssuedParams(1, 1, series.NoLimit)
	p.Alias = "cancel test" // a series of its own, so no other test warmed its chain
	s := testutil.MustSeries(p)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b := series.Batch{Series: s.ID(), Serial: 1 << 22, PoolCount: 1, StartPool: 1 << 22, EndPool: 1 << 22,
		StartCredit: 1 << 22, EndCredit: 1 << 22}
	r := testutil.SignBatch(s, b, "issuer")
	if err := s.CheckReleaseContext(ctx, r); !errors.Is(err, context.Canceled) {
		t.Fatalf("an ended check: %v", err)
	}
	if s.Batches() != 1 {
		t.Fatal("an ended check took the release")
	}
}

// The worked example of SB 9: a series of explicit batches with issuer A.
// Batch 0 is closed to X, batch 1 open, batch 2 rotates to B and is closed
// to Y; then A is barred, B signs, and issuer 0 closes the series.
func TestExplicitChainSB9(t *testing.T) {
	p := testutil.ExampleParams()
	p.Supply, p.PoolSize, p.MinPools, p.MaxPools, p.MaxBatches = 1_000, 100, 2, 10, series.NoLimit
	p.AllowClosed, p.AllowIssuer, p.AllowRotation = true, true, true
	p.Issuer = testutil.NewKey(testutil.ExampleSeries(), "A").Address
	s := testutil.MustSeries(p)
	k := testutil.NewKeys(s)
	a, b, x, y := k.Addr("A"), k.Addr("B"), k.Addr("X"), k.Addr("Y")
	if s.Batches() != 0 || s.Credits() != 0 || !s.NeedsRelease(0) {
		t.Fatal("an explicit series starts with batches")
	}
	if err := s.CheckCredit(s.Credit(0)); !errors.Is(err, series.ErrWaiting) {
		t.Fatalf("credit 0 before batch 0: %v", err)
	}
	add := func(pools uint64, issuer, claim hash.Hash, signer string) series.Release {
		t.Helper()
		bt, err := s.NextBatch(pools, issuer, claim)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(s, bt, signer)
		if took, err := s.AddRelease(r); err != nil || !took {
			t.Fatalf("batch %d: %v", bt.Serial, err)
		}
		return r
	}
	r0 := add(4, a, x, "A")
	r1 := add(2, a, hash.Zero, "A")
	// A later release before its previous batch waits.
	b2, _ := s.NextBatch(10, b, y)
	skip := b2
	skip.Serial, skip.Previous = 3, hash.Hash{9}
	if _, err := s.AddRelease(testutil.SignBatch(s, skip, "A")); !errors.Is(err, series.ErrBatchWaiting) {
		t.Fatalf("a batch past the next: %v", err)
	}
	r2 := add(10, b, y, "A") // signed by A, the issuer in force; names B
	want := []series.Batch{
		{Series: s.ID(), Serial: 0, PoolCount: 4, StartPool: 0, EndPool: 3, StartCredit: 0, EndCredit: 399, Issuer: a, ClaimAddress: x},
		{Series: s.ID(), Serial: 1, Previous: r0.Batch.ID(s.Hash()), PoolCount: 2, StartPool: 4, EndPool: 5, StartCredit: 400, EndCredit: 599, Issuer: a},
		{Series: s.ID(), Serial: 2, Previous: r1.Batch.ID(s.Hash()), PoolCount: 10, StartPool: 6, EndPool: 15, StartCredit: 600, EndCredit: 1599, Issuer: b, ClaimAddress: y},
	}
	for i, w := range want {
		if got, _ := s.Batch(uint64(i)); got != w {
			t.Fatalf("batch %d:\n%+v\nwant\n%+v", i, got, w)
		}
	}
	if s.Credits() != 1600 || s.PoolCount() != 16 {
		t.Fatalf("%d credits", s.Credits())
	}
	if bp, _ := s.BatchOfPool(5); bp.Serial != 1 {
		t.Fatal("pool 5")
	}
	id1, _ := s.BatchID(1)
	if s.PoolID(4) != poolID(id1, 4, 100) {
		t.Fatal("pool 4 id")
	}
	if len(s.Releases()) != 3 {
		t.Fatal("an explicit chain keeps every release")
	}

	// Batch 3: A is no longer in force, and A can never come back (SB 6.2).
	next, _ := s.NextBatch(2, b, hash.Zero)
	if _, err := s.AddRelease(testutil.SignBatch(s, next, "A")); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("A after rotation: %v", err)
	}
	if _, err := s.NextBatch(2, a, hash.Zero); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("back to A: %v", err)
	}
	// Bad fields: too few pools, too many, a wrong start, a wrong previous.
	if _, err := s.NextBatch(1, b, hash.Zero); !errors.Is(err, series.ErrRelease) {
		t.Fatal("1 pool")
	}
	if _, err := s.NextBatch(11, b, hash.Zero); !errors.Is(err, series.ErrRelease) {
		t.Fatal("11 pools")
	}
	for name, f := range map[string]func(*series.Batch){
		"start pool":   func(b *series.Batch) { b.StartPool++; b.EndPool++ },
		"start credit": func(b *series.Batch) { b.StartCredit++ },
		"end credit":   func(b *series.Batch) { b.EndCredit-- },
		"end pool":     func(b *series.Batch) { b.EndPool++ },
		"series":       func(b *series.Batch) { b.Series = hash.Hash{1} },
	} {
		bad := next
		f(&bad)
		if _, err := s.AddRelease(testutil.SignBatch(s, bad, "B")); !errors.Is(err, series.ErrRelease) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	// A wrong previous may be another version of the batch before it, so
	// it is not this node's chain rather than invalid (RED-152).
	bad := next
	bad.Previous = hash.Hash{1}
	if _, err := s.AddRelease(testutil.SignBatch(s, bad, "B")); !errors.Is(err, series.ErrOtherChain) || errors.Is(err, series.ErrRelease) {
		t.Fatalf("previous: %v", err)
	}
	add(2, b, hash.Zero, "B")
	// Another version of a batch held is reported, never taken (step 4).
	alt, _ := s.Batch(1)
	alt.ClaimAddress = x
	if _, err := s.AddRelease(testutil.SignBatch(s, alt, "A")); !errors.Is(err, series.ErrOtherVersion) {
		t.Fatalf("another version: %v", err)
	}
	// Issuer 0 closes the series: nothing can release batch 5.
	add(2, hash.Zero, hash.Zero, "B")
	last, err := s.NextBatch(2, hash.Zero, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddRelease(testutil.SignBatch(s, last, "B")); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("after issuer 0: %v", err)
	}
	// The releases rebuild the same chain in a new series value.
	again := testutil.MustSeries(p)
	for _, r := range s.Releases() {
		if _, err := again.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	if again.Batches() != 5 || again.Credits() != s.Credits() {
		t.Fatal("rebuilt chain differs")
	}
	_ = r2
}

// A series that allows closed claims only refuses an open batch, and one
// without rotation refuses a new issuer.
func TestExplicitRules(t *testing.T) {
	p := testutil.ExplicitParams(1, 4, 10)
	p.AllowOpen, p.AllowRotation = false, false
	s := testutil.MustSeries(p)
	k := testutil.NewKeys(s)
	iss := testutil.NewKey(s, "issuer").Address
	if _, err := s.NextBatch(1, iss, hash.Zero); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("open in a closed-only series: %v", err)
	}
	if _, err := s.NextBatch(1, k.Addr("B"), k.Addr("X")); !errors.Is(err, series.ErrRelease) {
		t.Fatalf("rotation not allowed: %v", err)
	}
	bt, err := s.NextBatch(1, iss, k.Addr("X"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddRelease(testutil.SignBatch(s, bt, "issuer")); err != nil {
		t.Fatal(err)
	}
	if !testutil.MustSeries(p).CanHold(1 << 40) {
		t.Fatal("an unbounded series cannot hold a serial")
	}
	q := testutil.ExplicitParams(1, 2, 10)
	q.MaxBatches = 2
	if c, ok := q.Ceiling(); !ok || c != 40 || testutil.MustSeries(q).CanHold(40) {
		t.Fatalf("ceiling %d", c)
	}
}

// A release's JSON round-trips; the extra keys a report writes are
// ignored on read, and an unknown key is refused.
func TestReleaseJSON(t *testing.T) {
	s := testutil.MustSeries(testutil.IssuedParams(2, 4, 10))
	r := testutil.Release(s, 3)
	j, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back series.Release
	if err := json.Unmarshal(j, &back); err != nil || string(back.Encode()) != string(r.Encode()) {
		t.Fatalf("%s: %v", j, err)
	}
	b, err := series.DecodeRelease(r.Encode())
	if err != nil || b.Batch != r.Batch {
		t.Fatalf("byte form: %v", err)
	}
	if _, err := series.DecodeRelease(append(r.Encode(), 0)); err == nil {
		t.Fatal("trailing bytes")
	}
	var m map[string]any
	json.Unmarshal(j, &m)
	m["what"] = 1
	j2, _ := json.Marshal(m)
	if err := json.Unmarshal(j2, &back); err == nil {
		t.Fatal("an unknown key was read")
	}
}

// A limit of 2^64 − 1 is written "none" in JSON, so the file survives a
// tool that reads numbers as floating point; the number is read too.
func TestLimitsAsNoneInJSON(t *testing.T) {
	p := testutil.ExplicitParams(1, series.NoLimit, 4)
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{`"max_witness_size":"none"`, `"max_pools_per_batch":"none"`, `"max_batches":"none"`} {
		if !strings.Contains(string(b), k) {
			t.Fatalf("no %s in %s", k, b)
		}
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	again, _ := json.Marshal(m)
	var back series.Params
	if err := json.Unmarshal(again, &back); err != nil || !reflect.DeepEqual(back, p) {
		t.Fatalf("through a map: %v\n%+v", err, back)
	}
	num := strings.Replace(string(b), `"max_batches":"none"`, `"max_batches":18446744073709551615`, 1)
	if err := json.Unmarshal([]byte(num), &back); err != nil || back.MaxBatches != series.NoLimit {
		t.Fatalf("the number: %v", err)
	}
	for _, bad := range []string{`"max_batches":-1`, `"max_batches":"many"`, `"max_batches":1.5`} {
		if err := json.Unmarshal([]byte(strings.Replace(string(b), `"max_batches":"none"`, bad, 1)), &back); err == nil {
			t.Fatalf("%s was read", bad)
		}
	}
}
