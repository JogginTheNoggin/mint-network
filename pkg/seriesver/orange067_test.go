package seriesver_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// TestOrange067VersionsExtendTheirParents builds the versions of a held
// chain and of rivals forking at every batch, rivals of rivals among
// them, and finds each version's pool ids the same as those of
// series.Version of its whole chain on a node that holds nothing
// (ORANGE-067).
func TestOrange067VersionsExtendTheirParents(t *testing.T) {
	const n = 8
	base, rs := chainOf(t, n)
	hd, err := seriesver.New(base, seriesver.Config{KeepVersions: 100})
	if err != nil {
		t.Fatal(err)
	}
	fresh := testutil.MustSeries(testutil.ExplicitParams(1, 2, 4))
	chains := map[hash.Hash][]series.Release{}
	for k := range rs {
		chains[rs[k].Batch.ID(base.Hash())] = rs[:k+1]
	}
	// A rival of every batch, then a rival built on each rival.
	for round := 0; round < 2; round++ {
		var add [][]series.Release
		for _, ch := range chains {
			if len(ch) > n-1 && round == 0 || len(ch) > n {
				continue
			}
			prev, err := fresh.Version(ch[:len(ch)-1])
			if round == 1 {
				prev, err = fresh.Version(ch)
			}
			if err != nil {
				t.Fatal(err)
			}
			b, err := prev.NextBatch(2, testutil.ExplicitParams(1, 2, 4).Issuer, hash.Hash{byte(len(ch)), byte(round + 1)})
			if err != nil {
				t.Fatal(err)
			}
			r := testutil.SignBatch(prev, b, "issuer")
			if round == 0 {
				add = append(add, append(append([]series.Release(nil), ch[:len(ch)-1]...), r))
			} else {
				add = append(add, append(append([]series.Release(nil), ch...), r))
			}
		}
		for _, ch := range add {
			r := ch[len(ch)-1]
			res, err := hd.AddRelease(r)
			if err != nil || res.Missing || res.Known {
				t.Fatal(res, err)
			}
			chains[res.Batch] = ch
		}
	}
	if len(chains) < 2*n {
		t.Fatalf("only %d versions", len(chains))
	}
	for id, ch := range chains {
		want, err := fresh.Version(ch)
		if err != nil {
			t.Fatal(err)
		}
		got := hd.PoolsOf(id)
		b := ch[len(ch)-1].Batch
		if uint64(len(got)) != b.EndPool-b.StartPool+1 {
			t.Fatalf("batch %d: %d pools", b.Serial, len(got))
		}
		for i, pid := range got {
			if pid != want.PoolID(b.StartPool+uint64(i)) {
				t.Fatalf("batch %d: pool %d's id differs", b.Serial, i)
			}
		}
	}
	t.Logf("%d versions", len(chains))
}
