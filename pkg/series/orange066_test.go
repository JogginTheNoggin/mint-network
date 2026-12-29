package series_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// TestOrange066VersionSharesTheHeldChain builds versions from a node that
// holds a chain and from one that holds nothing, which checks every
// release, and finds them the same: rivals forking at each batch, chains
// longer than the held one, and chains whose shared part has a broken
// witness or a reordered batch, which both must refuse (ORANGE-066).
func TestOrange066VersionSharesTheHeldChain(t *testing.T) {
	p := testutil.OpenChainParams()
	const n = 12
	rs := testutil.ChainReleases(p, n+4, func(k uint64) uint64 { return 1 + k%2 })
	held := testutil.MustSeries(p)
	for _, r := range rs[:n] {
		if _, err := held.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	fresh := testutil.MustSeries(p)
	same := func(name string, chain []series.Release) {
		t.Helper()
		a, errA := held.Version(chain)
		b, errB := fresh.Version(chain)
		if (errA == nil) != (errB == nil) || (errA != nil && errA.Error() != errB.Error()) {
			t.Fatalf("%s: %v, want %v", name, errA, errB)
		}
		if errA != nil {
			return
		}
		if a.Batches() != b.Batches() || a.Credits() != b.Credits() || len(a.Releases()) != len(b.Releases()) {
			t.Fatalf("%s: %d batches, %d credits; want %d, %d", name, a.Batches(), a.Credits(), b.Batches(), b.Credits())
		}
		ia, _ := a.NewestID()
		ib, _ := b.NewestID()
		if ia != ib {
			t.Fatalf("%s: newest id differs", name)
		}
		for i, r := range a.Releases() {
			if r.Batch != b.Releases()[i].Batch {
				t.Fatalf("%s: release %d differs", name, i)
			}
		}
		for k := uint64(0); k < a.PoolCount()+1; k++ {
			if a.PoolID(k) != b.PoolID(k) {
				t.Fatalf("%s: pool %d's id differs", name, k)
			}
		}
		// A version is its own value: a release added to it is not held.
		if a.Batches() > 0 {
			next, err := a.NextBatch(1, p.Issuer, [32]byte{})
			if err == nil {
				if _, err := a.AddRelease(testutil.SignBatch(a, next, "issuer")); err != nil {
					t.Fatalf("%s: extend the version: %v", name, err)
				}
				if held.Batches() != n {
					t.Fatalf("%s: extending a version changed the held chain", name)
				}
			}
		}
	}
	for k := 0; k <= n; k++ {
		same("the held prefix", rs[:k])
		if k < n {
			alt := rs[k].Batch
			alt.ClaimAddress[0] ^= 1
			rival := append(append([]series.Release(nil), rs[:k]...), testutil.SignBatch(held, alt, "issuer"))
			same("a rival", rival)
		}
	}
	same("longer than the held chain", rs)
	for k := 0; k < n; k++ {
		broken := append([]series.Release(nil), rs[:n]...)
		w := broken[k].Witness
		w.Data = append([]byte(nil), w.Data...)
		w.Data[len(w.Data)-1] ^= 1
		broken[k].Witness = w
		same("a broken witness", broken)
	}
	swapped := append([]series.Release(nil), rs[:n]...)
	swapped[3], swapped[4] = swapped[4], swapped[3]
	same("reordered", swapped)
	if _, err := held.Version(swapped); err == nil {
		t.Fatal("a reordered chain was taken")
	}
}
