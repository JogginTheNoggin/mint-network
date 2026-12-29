package wire_test

import (
	"bytes"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// FuzzCreditAsk checks the credit ask decoder (type 18; S9-14, G26.4,
// D442): it never panics, it refuses an unknown kind and a hash count of
// 0 or past MaxAskHashes, and what it accepts re-encodes to the same
// bytes.
func FuzzCreditAsk(f *testing.F) {
	f.Add(wire.CreditAsk{Kind: wire.AskCreditEntries, Hashes: []hash.Hash{{1}, {2}}}.Encode())
	f.Add(wire.CreditAsk{Kind: wire.AskReleases, Hashes: []hash.Hash{{3}}}.Encode())
	f.Add([]byte{1, 0, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		a, err := wire.DecodeCreditAsk(b)
		if err != nil {
			return
		}
		if a.Kind < wire.AskBatchOf || a.Kind > wire.AskReleases || len(a.Hashes) == 0 || len(a.Hashes) > wire.MaxAskHashes {
			t.Fatalf("accepted kind %d with %d hashes", a.Kind, len(a.Hashes))
		}
		if !bytes.Equal(a.Encode(), b) {
			t.Fatal("re-encoding differs")
		}
	})
}

// FuzzLeveled checks the leveled layer message decoder (type 17; S9-14,
// G26.4, D442): it never panics, it refuses a batch layer (a batch has no
// pool id) and a level past the four, and what it accepts re-encodes to
// the same bytes.
func FuzzLeveled(f *testing.F) {
	f.Add(wire.EncodeLeveled(hash.Hash{1}, layer.Leveled{Level: layer.LevelCreditEntry, Target: hash.Hash{2}, Nonce: 3}))
	f.Add(wire.EncodeLeveled(hash.Hash{1}, layer.Leveled{Level: layer.LevelBatch, Target: hash.Hash{2}}))
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) {
		pid, l, err := wire.DecodeLeveled(b)
		if err != nil {
			return
		}
		if l.Level == layer.LevelBatch || l.Level > layer.LevelTx {
			t.Fatalf("accepted level %d", l.Level)
		}
		if !bytes.Equal(wire.EncodeLeveled(pid, l), b) {
			t.Fatal("re-encoding differs")
		}
	})
}
