package rpc_test

import (
	"encoding/json"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/vectors"
)

// headProofSeed is the vectors' head proof of credit 1 after P2 as a
// proof file.
func headProofSeed(t testing.TB) rpc.HeadProof {
	v := vectors.ComputeEntries()
	return rpc.HeadProof{Format: rpc.HeadProofFormat, Series: testutil.ExampleSeries().ID(), Proof: v.Proof, PoolEntry: v.PoolEntries[1].Encoding}
}

// The seed is a real proof: CheckHeadProof takes it, so the fuzz target
// starts from the accepting path.
func TestHeadProofSeedChecks(t *testing.T) {
	if _, err := rpc.CheckHeadProof(testutil.ExampleSeries(), headProofSeed(t)); err != nil {
		t.Fatal(err)
	}
}

// FuzzDecodeProof checks the proof file decoder and checkers (S9-14,
// G26.4, D442): DecodeProof never panics on any bytes, sets at most one
// result, and CheckHeadProof or CheckCreditProof on what it reads never
// panics.
func FuzzDecodeProof(f *testing.F) {
	hp := headProofSeed(f)
	b, err := json.Marshal(hp)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(b)
	cp := rpc.CreditProof{Kind: rpc.CreditProofKind, Format: rpc.CreditProofFormat, Series: hp.Series, Head: hp, Anchor: hp.Proof.PoolEntry}
	if b, err = json.Marshal(cp); err != nil {
		f.Fatal(err)
	}
	f.Add(b)
	f.Add([]byte(`{"format":1}`))
	f.Add([]byte(`{}`))
	s := testutil.ExampleSeries()
	f.Fuzz(func(t *testing.T, b []byte) {
		h, c, err := rpc.DecodeProof(b)
		if err != nil {
			if h != nil || c != nil {
				t.Fatal("a result with an error")
			}
			return
		}
		if (h == nil) == (c == nil) {
			t.Fatal("not exactly one result")
		}
		if h != nil {
			rpc.CheckHeadProof(s, *h)
		} else {
			rpc.CheckCreditProof(s, *c, hash.Zero)
		}
	})
}
