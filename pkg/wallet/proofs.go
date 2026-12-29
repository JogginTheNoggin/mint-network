package wallet

import (
	"os"
	"path/filepath"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/fsutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// Kept proofs (S8-07, G19.5, PoO 17.6, D377): a wallet keeps the latest
// credit proof of each credit it asks for, so it can show the credit's
// state (the credit chain, the head proof and the pool entries that place
// it) to anyone with the pool chain, with no node. They live beside the
// wallet file, not in it, so a large chain never slows a Save, and each
// replaces the last one kept for its credit. Keeping one is a wallet
// habit, never a protocol rule.

// ProofDir returns the folder the wallet at path keeps its proofs in:
// path with ".proofs" in place of its extension.
func ProofDir(path string) string {
	return path[:len(path)-len(filepath.Ext(path))] + ".proofs"
}

// ProofPath returns where the wallet at path keeps credit serial's proof
// of series id.
func ProofPath(path string, id hash.Hash, serial uint64) string {
	return filepath.Join(ProofDir(path), id.String(), strconv.FormatUint(serial, 10)+".json")
}

// KeepProof writes b, a credit proof file, as credit serial's kept proof,
// readable only by the owner, replacing the one kept before. It returns
// where it wrote it.
func KeepProof(path string, id hash.Hash, serial uint64, b []byte) (string, error) {
	p := ProofPath(path, id, serial)
	return p, fsutil.WriteFile(p, b, 0o600)
}

// KeptProof reads credit serial's kept proof.
func KeptProof(path string, id hash.Hash, serial uint64) ([]byte, error) {
	return os.ReadFile(ProofPath(path, id, serial))
}
