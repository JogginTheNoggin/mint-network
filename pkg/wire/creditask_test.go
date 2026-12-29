package wire_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D278: a credit ask round-trips, and one with no hashes, too many, an
// unknown kind or bytes left over is malformed.
func TestCreditAskEncoding(t *testing.T) {
	a := wire.CreditAsk{Kind: wire.AskPoolEntries, Hashes: []hash.Hash{{1}, {2}}}
	got, err := wire.DecodeCreditAsk(a.Encode())
	if err != nil || got.Kind != a.Kind || len(got.Hashes) != 2 || got.Hashes[1] != a.Hashes[1] {
		t.Fatalf("round trip: %+v %v", got, err)
	}
	many := make([]hash.Hash, wire.MaxAskHashes+1)
	for _, bad := range [][]byte{
		wire.CreditAsk{Kind: wire.AskBatchOf}.Encode(),
		wire.CreditAsk{Kind: wire.AskBatchOf, Hashes: many}.Encode(),
		wire.CreditAsk{Kind: 9, Hashes: []hash.Hash{{1}}}.Encode(),
		append(a.Encode(), 0),
		a.Encode()[:10],
	} {
		if _, err := wire.DecodeCreditAsk(bad); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("%x: %v", bad, err)
		}
	}
	if !wire.TypeCreditAsk.IsCreditAsk() || wire.TypeCreditAsk.IsCreditItem() || wire.TypeCreditAsk.String() != "credit-ask" {
		t.Fatal("type 18")
	}
}
