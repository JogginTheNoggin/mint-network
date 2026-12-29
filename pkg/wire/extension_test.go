package wire_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-08 (D339): the extension ask and reply round-trip; a weight with a
// leading zero, a marker past 1 and trailing bytes are malformed. An
// unknown variant decodes, to be answered "not held" (W-55, D340).
func TestExtensionForms(t *testing.T) {
	a := wire.ExtensionAsk{Variant: wire.ExtWithLayers, Pool: hash.Hash{1}, Anchor: hash.Hash{2}, Limit: 9, Beat: []byte{3, 4}}
	got, err := wire.DecodeExtensionAsk(a.Encode())
	if err != nil || got.Variant != a.Variant || got.Pool != a.Pool || got.Anchor != a.Anchor || got.Limit != 9 || !bytes.Equal(got.Beat, a.Beat) {
		t.Fatalf("ask %+v %v", got, err)
	}
	r := wire.ExtensionReply{Status: wire.ExtNotFrom, More: true, Pool: hash.Hash{1}, Anchor: hash.Hash{2}, Last: hash.Hash{3}, Stated: []byte{9}}
	gr, err := wire.DecodeExtensionReply(r.Encode())
	if err != nil || gr.Status != r.Status || !gr.More || gr.Last != r.Last || !bytes.Equal(gr.Stated, r.Stated) {
		t.Fatalf("reply %+v %v", gr, err)
	}
	for name, b := range map[string][]byte{
		"leading zero": wire.ExtensionAsk{Beat: []byte{0, 1}}.Encode(),
		"trailing":     append(a.Encode(), 0),
		"cut":          a.Encode()[:10],
	} {
		if _, err := wire.DecodeExtensionAsk(b); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("ask %s: %v", name, err)
		}
	}
	if v, err := wire.DecodeExtensionAsk(wire.ExtensionAsk{Variant: 3}.Encode()); err != nil || v.Variant != 3 {
		t.Fatalf("variant 3: %+v %v", v, err)
	}
	bad := r.Encode()
	bad[1] = 2
	for name, b := range map[string][]byte{
		"marker 2":     bad,
		"leading zero": wire.ExtensionReply{Stated: []byte{0}}.Encode(),
		"trailing":     append(r.Encode(), 0),
	} {
		if _, err := wire.DecodeExtensionReply(b); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("reply %s: %v", name, err)
		}
	}
	if !wire.TypeExtensionAsk.IsExtension() || wire.TypeExtensionAsk.String() != "extension-ask" || wire.TypeExtensionReply.String() != "extension-reply" {
		t.Fatal("type names")
	}
}

// What decodes re-encodes to the same bytes.
func FuzzExtension(f *testing.F) {
	f.Add(wire.ExtensionAsk{Variant: 1, Limit: 3, Beat: []byte{5}}.Encode())
	f.Add(wire.ExtensionReply{Status: 2, More: true, Stated: []byte{1, 2}}.Encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if a, err := wire.DecodeExtensionAsk(b); err == nil && !bytes.Equal(a.Encode(), b) {
			t.Fatal("ask re-encodes differently")
		}
		if r, err := wire.DecodeExtensionReply(b); err == nil && !bytes.Equal(r.Encode(), b) {
			t.Fatal("reply re-encodes differently")
		}
	})
}
