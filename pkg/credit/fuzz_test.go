package credit_test

import (
	"bytes"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// FuzzDecode checks that Decode never panics and that whatever it accepts
// re-encodes to the same bytes, so a credit entry has one byte form and
// one hash (G26.4, RK1.3).
func FuzzDecode(f *testing.F) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	claim := k.Claim(1, testutil.P("alice", 100))
	pool := s.PoolID(0)
	f.Add((&credit.Entry{Pool: pool, Serial: 1, Previous: credit.Root(s.Hash(), pool, 1), Txs: []*tx.Tx{claim}, Nonce: 7}).Encode())
	f.Add((&credit.Entry{Pool: pool, Serial: 2, Previous: hash.Hash{1}}).Encode())
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		got, err := credit.Decode(b)
		if err != nil {
			return
		}
		if !bytes.Equal(got.Encode(), b) {
			t.Fatal("re-encoding differs")
		}
		got.Hash(s)
	})
}
