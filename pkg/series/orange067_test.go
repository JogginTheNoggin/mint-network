package series_test

import (
	"math/rand"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// TestOrange067ExtendIsVersion extends versions one release at a time,
// with the held chain's next release, a rival, a broken witness or a
// release of the wrong batch, from views of views, and finds each result
// the same as series.Version of the whole chain on a node that holds
// nothing: batches, credits, newest id, releases, pool ids, issuers in
// force and every error (ORANGE-067).
func TestOrange067ExtendIsVersion(t *testing.T) {
	p := testutil.ExplicitParams(1, 2, 4)
	const n = 10
	rs := testutil.ChainReleases(p, n, func(k uint64) uint64 { return 1 + k%2 })
	held := testutil.MustSeries(p)
	for _, r := range rs {
		if _, err := held.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	fresh := testutil.MustSeries(p)
	check := func(seed int64, step int, got *series.Series, errGot error, chain []series.Release) {
		t.Helper()
		want, errWant := fresh.Version(chain)
		if (errGot == nil) != (errWant == nil) || (errGot != nil && errGot.Error() != errWant.Error()) {
			t.Fatalf("seed %d step %d: %v, want %v", seed, step, errGot, errWant)
		}
		if errGot != nil {
			return
		}
		if got.Batches() != want.Batches() || got.Credits() != want.Credits() || got.PoolCount() != want.PoolCount() {
			t.Fatalf("seed %d step %d: %d batches %d credits, want %d %d", seed, step, got.Batches(), got.Credits(), want.Batches(), want.Credits())
		}
		a, _ := got.NewestID()
		b, _ := want.NewestID()
		if a != b {
			t.Fatalf("seed %d step %d: newest id", seed, step)
		}
		ra, rb := got.Releases(), want.Releases()
		for i := range rb {
			if ra[i].Batch != rb[i].Batch {
				t.Fatalf("seed %d step %d: release %d", seed, step, i)
			}
		}
		for k := uint64(0); k <= want.PoolCount(); k++ {
			if got.PoolID(k) != want.PoolID(k) {
				t.Fatalf("seed %d step %d: pool %d", seed, step, k)
			}
		}
		// The next batch each would build: the same issuer and fields.
		na, ea := got.NextBatch(1, p.Issuer, hash.Zero)
		nb, eb := want.NextBatch(1, p.Issuer, hash.Zero)
		if (ea == nil) != (eb == nil) || na != nb {
			t.Fatalf("seed %d step %d: next batch differs: %v %v", seed, step, ea, eb)
		}
	}
	rotated := 0
	for seed := int64(1); seed <= 8; seed++ {
		r := rand.New(rand.NewSource(seed))
		start := r.Intn(n)
		cur, err := held.Version(rs[:start])
		if err != nil {
			t.Fatal(err)
		}
		chain := append([]series.Release(nil), rs[:start]...)
		var keep []*series.Series // earlier versions, which must not change
		var keepChains [][]series.Release
		signer := "issuer" // the issuer in force on cur's chain
		for step := 0; step < 14; step++ {
			k := len(chain)
			var next series.Release
			nextSigner := signer
			switch op := r.Intn(8); {
			case op >= 6: // a rotation, maybe to an issuer the chain had
				nextSigner = []string{"issuer", "k1", "k2", "k3"}[r.Intn(4)]
				b, err := cur.NextBatch(1, testutil.NewKey(cur, nextSigner).Address, hash.Zero)
				if err != nil {
					nextSigner = signer
					b, _ = cur.NextBatch(1, p.Issuer, hash.Zero)
				}
				next = testutil.SignBatch(cur, b, signer)
			case op < 2 && k < n: // the held chain's next release
				next = rs[k]
			case op < 4: // a rival: another claim address
				b, err := cur.NextBatch(uint64(1+r.Intn(2)), testutil.NewKey(cur, signer).Address, hash.Hash{byte(r.Intn(256)), 1})
				if err != nil {
					t.Fatal(err)
				}
				next = testutil.SignBatch(cur, b, signer)
			case op < 5 && k < n: // a broken witness
				next = rs[k]
				w := next.Witness
				w.Data = append([]byte(nil), w.Data...)
				w.Data[0] ^= 1
				next.Witness = w
			default: // the wrong batch
				b, err := cur.NextBatch(1, testutil.NewKey(cur, signer).Address, hash.Zero)
				if err != nil {
					t.Fatal(err)
				}
				b.Serial++
				next = testutil.SignBatch(cur, b, signer)
			}
			ext, err := cur.Extend(next)
			try := append(append([]series.Release(nil), chain...), next)
			check(seed, step, ext, err, try)
			if err == nil {
				keep, keepChains = append(keep, cur), append(keepChains, chain)
				if nextSigner != signer {
					rotated++
				}
				cur, chain, signer = ext, try, nextSigner
			}
		}
		for i, s := range keep {
			check(seed, -1-i, s, nil, keepChains[i])
		}
		check(seed, -100, held, nil, rs)
	}
	if rotated < 3 {
		t.Fatalf("only %d rotations taken", rotated)
	}
	t.Logf("%d rotations taken", rotated)
}
