package policy_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

func TestKeyOptionsAlphabetical(t *testing.T) {
	got := policy.KeyOptions([]policy.AlgID{policy.AlgEd25519, policy.AlgECDSAP256, policy.AlgSchnorrSecp256k1, policy.AlgMLDSA65, policy.AlgSLHDSASHA2128s, policy.AlgMLDSA65, 999})
	want := []string{"ecdsa-p256-sha256", "ed25519", "ml-dsa-65", "schnorr-secp256k1-bip340", "slh-dsa-sha2-128s"}
	if len(got) != len(want) {
		t.Fatalf("got %d options, want %d", len(got), len(want))
	}
	for i, a := range got {
		if a.Name() != want[i] {
			t.Fatalf("option %d is %s, want %s", i, a.Name(), want[i])
		}
	}
	if !policy.IsQuantumSafe(policy.AlgMLDSA65) || !policy.IsQuantumSafe(policy.AlgSLHDSASHA2256s) || policy.IsQuantumSafe(policy.AlgEd25519) {
		t.Fatal("IsQuantumSafe")
	}
}
