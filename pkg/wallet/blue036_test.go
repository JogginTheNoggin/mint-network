package wallet_test

import (
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
)

// RED-105: a payment's leg of a series this process never built reads
// back; RED-104: a leg of another pool than the payment says is refused
// (D241: a credit_id names its pool).
func TestBlue036LegRead(t *testing.T) {
	var id hash.Hash
	id[0], id[31] = 0x36, 0xb1
	tr := &tx.Tx{Inputs: []tx.Input{{Index: 2}}, Outputs: []tx.Output{{Amount: 7}}}
	tr.Credit.Pool, tr.Credit.Serial = id, 9
	leg := wallet.UnsignedLeg{Serial: 9, Pool: id, Tx: tr.Encode()}
	u := wallet.Unsigned{Series: id, Legs: []wallet.UnsignedLeg{leg}}
	got, err := u.DecodeLeg(0)
	if err != nil || got.Credit.Serial != 9 || got.Outputs[0].Amount != 7 {
		t.Fatalf("leg: %+v %v", got, err)
	}
	u.Legs[0].Pool[5] ^= 1
	if _, err := u.DecodeLeg(0); err == nil || !strings.Contains(err.Error(), "but the payment says pool") {
		t.Fatalf("another series: %v", err)
	}
}
