package poolentry_test

import (
	"bytes"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// FuzzDecode checks that Decode never panics and that whatever it accepts
// re-encodes to the same bytes, so a pool entry has one byte form and one
// hash (G26.4, RK1.3).
func FuzzDecode(f *testing.F) {
	s := testutil.ExampleSeries()
	pool := s.PoolID(0)
	f.Add((&poolentry.Entry{Pool: pool, Previous: poolentry.Root(s.Hash(), pool), Credits: []hash.Hash{{1}, {2}}, HeadRoot: hash.Hash{3}, Nonce: 9}).Encode())
	f.Add((&poolentry.Entry{Pool: pool}).Encode())
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		got, err := poolentry.Decode(b)
		if err != nil {
			return
		}
		if !bytes.Equal(got.Encode(), b) {
			t.Fatal("re-encoding differs")
		}
		got.Hash(s.Hash())
	})
}
