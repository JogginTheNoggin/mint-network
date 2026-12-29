package wire_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-13 (D337): an item split into parts joins back to the same bytes,
// each part carrying the item's header with type 85, and a part fits one
// frame whenever its data does.
func TestCreditPartsJoinToTheItem(t *testing.T) {
	body := bytes.Repeat([]byte{1, 2, 3, 4, 5, 6, 7}, 100)
	m := wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, RequestID: [32]byte{9}}, Body: body}
	parts := wire.SplitCreditItem(m, 64)
	if len(parts) != (len(body)+63)/64 {
		t.Fatalf("%d parts", len(parts))
	}
	var got []byte
	for _, p := range parts {
		if p.Type != wire.TypeCreditPart || p.RequestID != m.RequestID {
			t.Fatalf("part header %+v", p.Header)
		}
		c, err := wire.DecodeCreditPart(p.Body)
		if err != nil || c.Kind != wire.TypePoolEntry || c.Total != uint64(len(body)) || c.Offset != uint64(len(got)) {
			t.Fatalf("part %+v %v", c, err)
		}
		if len(p.Body) > wire.CreditPartRoom+64 {
			t.Fatalf("a part of %d bytes", len(p.Body))
		}
		got = append(got, c.Data...)
	}
	if !bytes.Equal(got, body) {
		t.Fatal("the parts join to other bytes")
	}
}

// S6-13 (D337): a part with no data, of a kind that may not go in parts,
// or reaching past its total is malformed.
func TestCreditPartRefused(t *testing.T) {
	ok := wire.CreditPart{Kind: wire.TypeCreditEntry, Total: 10, Offset: 8, Data: []byte{1, 2}}
	if _, err := wire.DecodeCreditPart(ok.Encode()); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]wire.CreditPart{
		"no data":     {Kind: wire.TypeCreditEntry, Total: 10},
		"a release":   {Kind: wire.TypeRelease, Total: 10, Data: []byte{1}},
		"past total":  {Kind: wire.TypeCreditEntry, Total: 10, Offset: 9, Data: []byte{1, 2}},
		"offset past": {Kind: wire.TypePoolEntry, Total: 10, Offset: 11, Data: []byte{1}},
	} {
		if _, err := wire.DecodeCreditPart(c.Encode()); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := wire.DecodeCreditPart([]byte{15, 0, 0}); !errors.Is(err, wire.ErrMalformed) {
		t.Fatalf("cut: %v", err)
	}
}

// What decodes re-encodes to the same bytes.
func FuzzCreditPart(f *testing.F) {
	f.Add(wire.CreditPart{Kind: wire.TypeCreditEntry, Total: 3, Data: []byte{1, 2, 3}}.Encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if c, err := wire.DecodeCreditPart(b); err == nil && !bytes.Equal(c.Encode(), b) {
			t.Fatal("part re-encodes differently")
		}
	})
}
