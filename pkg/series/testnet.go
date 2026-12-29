package series

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// The built-in testnet series (D219, D221): series everyone treats as
// worthless, for trying the software and for the alpha releases, while
// the built-in default series is kept for the real network. They are test
// series (Params.Test), so their ids can never equal a real series' id
// and nothing done on them counts on the real network. Like the default
// series they are node policy, not a consensus rule, and every value
// below is inside their ids. Test nodes and real nodes also stay apart
// because they follow different series: a peer that follows none of a
// node's series is not kept as a contact.
const (
	// TestnetID is the testnet series' id: the default series' rules as a
	// test series, pinned by a test, so it never changes by accident. A
	// reset needs a new testnet series in a release; the old one is left.
	TestnetID = "d07782af88bc341c7dec87a568e262a21da55eda675da33fd3b76c0350d387b2"

	// QuickTestnetID is the quick testnet series' id, pinned the same way.
	QuickTestnetID = "be24976f1464853b6fced585b3bcc3014ef41947171d94c1bdeb3225412f7383"
)

// Testnet returns the testnet series' params: exactly the default
// series' rules (Reserve), as a test series. What works there works on
// the real network, and nothing done there counts on it.
func Testnet() Params {
	p := Reserve()
	p.Test = true
	return p
}

// QuickTestnet returns the quick testnet series' params, a test series for
// fast experiments: the default series' shape with low floors so a laptop
// claims and pays in seconds (entries 12 bits, layers 16 bits), threshold
// and k-of-policies types (no hashlock, Q6) and every key algorithm, so
// each can be tried. poon series new -testnet starts from it.
func QuickTestnet() Params {
	p := Reserve()
	p.MinLayerStrength, p.MinEntryStrength = 16, 12
	p.PolicyTypes = []policy.TypeID{policy.TypeThreshold, policy.TypeKOfPolicies}
	// Listed one by one, not from the registry, so a later algorithm
	// never changes the id.
	p.KeyAlgs = []policy.AlgID{
		policy.AlgEd25519, policy.AlgECDSAP256, policy.AlgECDSAP384, policy.AlgECDSAP521,
		policy.AlgECDSASecp256k1, policy.AlgSchnorrSecp256k1,
		policy.AlgMLDSA44, policy.AlgMLDSA65, policy.AlgMLDSA87,
		policy.AlgSLHDSASHA2128s, policy.AlgSLHDSASHA2256s,
	}
	p.Test = true
	return p
}

// IsTestnet reports whether id is the built-in testnet series' id, in full.
func IsTestnet(id hash.Hash) bool { return id.String() == TestnetID }

// IsQuickTestnet reports whether id is the quick testnet series' id, in
// full.
func IsQuickTestnet(id hash.Hash) bool { return id.String() == QuickTestnetID }
