package layer

import (
	"bytes"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
)

// FuzzDecodeLeveled checks the leveled layer decoder (S9-14, G26.4, D442):
// it accepts exactly the LeveledSize-byte inputs whose level is one of the
// four, and what it accepts re-encodes to the same bytes.
func FuzzDecodeLeveled(f *testing.F) {
	f.Add(Leveled{Level: LevelTx, Target: [32]byte{1}, Nonce: 7}.Encode())
	f.Add(make([]byte, LeveledSize))
	f.Add([]byte{4})
	f.Fuzz(func(t *testing.T, b []byte) {
		r := encoding.NewReader(b)
		l := DecodeLeveledFrom(r)
		err := r.Finish()
		if want := len(b) == LeveledSize && b[0] <= uint8(LevelTx); (err == nil) != want {
			t.Fatalf("%d bytes, level byte %v: err %v", len(b), b[:min(1, len(b))], err)
		}
		if err == nil && !bytes.Equal(l.Encode(), b) {
			t.Fatal("re-encoding differs")
		}
	})
}
