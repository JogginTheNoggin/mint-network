// Package vectors computes the published test vectors: the exact hashes of
// a fixed series, pool, address, claim, spend, (frozen) entry and layer. Independent
// implementations can check their byte forms against them, and the golden
// test in this package catches any change to an encoding.
//
// Regenerate testdata/vectors.json with:
//
//	go test ./pkg/vectors -update
package vectors

import (
	"encoding/hex"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// Vectors are the values every implementation must reproduce.
type Vectors struct {
	SeriesEncoding string `json:"series_encoding"`
	SeriesID       string `json:"series_id"`
	Pool1ID        string `json:"pool_1_id"`
	AlicePublicKey string `json:"alice_public_key"`
	AlicePolicy    string `json:"alice_policy"`
	AliceAddress   string `json:"alice_address"`
	ClaimBody      string `json:"claim_body"`
	ClaimTID       string `json:"claim_tid"`
	ClaimEncoding  string `json:"claim_encoding"`
	SpendTID       string `json:"spend_tid"`
	Entry1Hash     string `json:"entry_1_hash"`
	Entry2Hash     string `json:"entry_2_hash"`
	LayerNonce     uint64 `json:"layer_nonce"`
	LayerHash      string `json:"layer_hash"`
	LayerStrength  int    `json:"layer_strength"`
}

// entry1Hash and entry2Hash are the pool-wide entry vectors as the
// removed pkg/entry built them over the claim and the spend (frozen,
// D625).
const (
	entry1Hash = "06209328bd2a693c0a1cd45ce35ccbef142b38caefc9d80324294ea7b4df0cc0"
	entry2Hash = "c1962b228d296307810103a1ce6e76795f54314346e2c251a46519a98e80dd5f"
)

// Compute builds the vectors from the example series. Keys come from
// testutil.NewKey labels, whose seeds are SHA-256("PoON-test-key:" + label).
func Compute() Vectors {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	alice := k.Get("alice")
	claim := k.Claim(4, testutil.P("alice", 100))
	spend := k.Spend(4, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 30), testutil.P("alice2", 70))
	// The pool-wide entry form went with CO-12e (D625): no path builds an
	// entry hash any more, so its two values are frozen here, keeping
	// testdata/vectors.json, and so TestByteFormDigest, byte for byte
	// (Black's C52.7). The layer values are still computed, over the
	// frozen h1, by the live layer code.
	h1 := hash.MustParse(entry1Hash)
	l, strength := layer.Grind(s.Hash(), h1, 0, 4000)
	return Vectors{
		SeriesEncoding: hex.EncodeToString(s.Params().Encode()),
		SeriesID:       s.ID().String(),
		Pool1ID:        s.PoolID(1).String(),
		AlicePublicKey: hex.EncodeToString(alice.Signer.Public()),
		AlicePolicy:    hex.EncodeToString(alice.Policy.Encode()),
		AliceAddress:   alice.Address.String(),
		ClaimBody:      hex.EncodeToString(claim.Body()),
		ClaimTID:       claim.TID(s.Hash()).String(),
		ClaimEncoding:  hex.EncodeToString(claim.Encode()),
		SpendTID:       spend.TID(s.Hash()).String(),
		Entry1Hash:     h1.String(),
		Entry2Hash:     entry2Hash,
		LayerNonce:     l.Nonce,
		LayerHash:      l.Hash(s.Hash()).String(),
		LayerStrength:  strength,
	}
}
