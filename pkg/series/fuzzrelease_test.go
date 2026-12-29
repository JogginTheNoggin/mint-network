package series_test

import (
	"bytes"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// FuzzDecodeRelease checks the batch and release decoder (S9-14, G26.4,
// D442): DecodeRelease, and the DecodeBatch inside it, never panic; what
// they accept re-encodes to the same bytes, so a batch has one byte form
// and one id; and the series' full check of what decodes never panics.
// A release is also the body of the wire's release messages (types 14
// and 19), so this covers those bodies too.
func FuzzDecodeRelease(f *testing.F) {
	for _, r := range testutil.MultiBatchReleases() {
		f.Add(r.Encode())
	}
	f.Add([]byte{})
	f.Add(make([]byte, 64))
	f.Fuzz(func(t *testing.T, b []byte) {
		r, err := series.DecodeRelease(b)
		if err != nil {
			return
		}
		if !bytes.Equal(r.Encode(), b) {
			t.Fatal("re-encoding differs")
		}
		s := testutil.MustSeries(testutil.MultiBatchParams())
		s.AddRelease(r)
	})
}
