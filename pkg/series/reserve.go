package series

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// The default reserve series (D170), adopted by the owner on 2026-11-04 from
// the "Reserve Currency Default Series" document: what poon init follows
// when it is given no series. It is node policy, not a consensus rule:
// any node may follow any series, and every value below is inside the
// series id, so none can change.
const (
	// ReserveMaxWitness is the reserve series' witness ceiling, 128 KiB,
	// and the ceiling poon series new and poon crypto use when none is given.
	ReserveMaxWitness = 128 * 1024

	// ReserveID is the reserve series' id, pinned: a test checks that
	// Reserve() still builds it, so the series can never change by
	// accident, and poon names this id "the built-in reserve series" only
	// when it matches in full (look-alike ids share a prefix).
	ReserveID = "f4e267b272073f4d0f277e6760f01b43ac50426b30645b160f4b1898063aa241"
)

// Reserve returns the default series' params (owner, 2026-11-17, Q3 of
// the Credit-series list): 32 batches of 32 pools of 32 credits (32,768
// credits) of 10^14 units, every batch implied (32 pools in each, open
// claims only, no issuer, no rotation), SHA-512/256, entry floor 20 bits
// and layer floor 24 bits, threshold policies only (D228), Ed25519,
// ML-DSA-65, ML-DSA-87, SLH-DSA-SHA2-128s and SLH-DSA-SHA2-256s keys and
// a 128 KiB witness ceiling. Every entry hash weighs.
func Reserve() Params {
	return Params{
		HashID:           hash.SHA512_256,
		Supply:           100_000_000_000_000,
		PoolSize:         32,
		MinLayerStrength: 24,
		MinEntryStrength: 20,
		PolicyTypes:      []policy.TypeID{policy.TypeThreshold},
		KeyAlgs: []policy.AlgID{
			policy.AlgEd25519, policy.AlgMLDSA65, policy.AlgMLDSA87,
			policy.AlgSLHDSASHA2128s, policy.AlgSLHDSASHA2256s,
		},
		MaxWitness: ReserveMaxWitness,
		MinPools:   32,
		MaxPools:   32,
		MaxBatches: 32,
		AllowOpen:  true,
	}
}

// IsReserve reports whether id is the built-in reserve series' id, in full.
func IsReserve(id hash.Hash) bool { return id.String() == ReserveID }
