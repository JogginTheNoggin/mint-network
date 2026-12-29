package poolentry_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/vectors"
)

// FuzzCheckProof checks the head proof checker (S9-14, G26.4, D442) on
// the vectors' proof of credit 1 after P2 (pool 0 of the example series,
// 4 credits): with any serial, head and siblings it never panics, and it
// accepts only the real proof. The siblings come from the fuzzed bytes,
// 32 to a hash, so short, long and unaligned lists are all tried.
func FuzzCheckProof(f *testing.F) {
	v := vectors.ComputeEntries()
	h := testutil.ExampleSeries().Hash()
	real := v.Proof
	root, err := hash.Parse(v.HeadRoots[1])
	if err != nil {
		f.Fatal(err)
	}
	var sib []byte
	for _, h := range real.Siblings {
		sib = append(sib, h[:]...)
	}
	f.Add(real.Serial, real.Head[:], sib)
	f.Add(uint64(4), real.Head[:], sib)
	f.Add(uint64(0), []byte{}, []byte{})
	f.Fuzz(func(t *testing.T, serial uint64, head, sibs []byte) {
		p := poolentry.Proof{Pool: real.Pool, Serial: serial, PoolEntry: real.PoolEntry}
		copy(p.Head[:], head)
		for len(sibs) >= hash.Size {
			var h hash.Hash
			copy(h[:], sibs)
			p.Siblings = append(p.Siblings, h)
			sibs = sibs[hash.Size:]
		}
		if len(sibs) > 0 {
			var h hash.Hash
			copy(h[:], sibs)
			p.Siblings = append(p.Siblings, h)
		}
		if poolentry.CheckProof(h, 0, 4, p, root) != nil {
			return
		}
		if p.Serial != real.Serial || p.Head != real.Head || len(p.Siblings) != len(real.Siblings) {
			t.Fatalf("accepted a proof that is not the real one: %+v", p)
		}
		for i := range p.Siblings {
			if p.Siblings[i] != real.Siblings[i] {
				t.Fatalf("accepted other siblings: %+v", p)
			}
		}
	})
}
