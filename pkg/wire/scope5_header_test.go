package wire_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-01 (D307): on a link where both peers list scope5, a header that
// carries a batch goes five-field and decodes to the same section and
// batch; one without goes in form 4. On any other link the bytes are
// exactly the four-field message's, batch or not: an old peer is served
// as now.
func TestScope5HeaderForms(t *testing.T) {
	iss, ser, bat, pl := hash.Hash{1}, hash.Hash{2}, hash.Hash{3}, hash.Hash{4}
	secs := []wire.Section{
		wire.All, wire.IssuerSection(iss), wire.SeriesSection(iss, ser),
		wire.PoolSection(iss, ser, pl), wire.CreditSection(iss, ser, pl, 7),
	}
	for _, s := range secs {
		for _, b := range []hash.Hash{{}, bat} {
			m := wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: s, Batch: &b, Hops: 1}, Body: []byte("body")}
			plain := m
			plain.Batch = nil
			if !bytes.Equal(m.Encode(), plain.Encode()) {
				t.Fatalf("%v batch %v: the four-field bytes depend on the batch", s, b)
			}
			got, err := wire.Decode(m.Encode())
			if err != nil || got.Section != s || got.Batch != nil {
				t.Fatalf("%v: four-field decode %+v %v", s, got.Header, err)
			}
			enc := m.EncodeFor(true)
			got, err = wire.DecodeFor(enc, true)
			if err != nil {
				t.Fatalf("%v batch %v: %v", s, b, err)
			}
			_, five := m.Scope5()
			want := hash.Hash{}
			if five {
				want = b
			}
			if got.Section != s || got.BatchID() != want || string(got.Body) != "body" || got.Hops != 1 {
				t.Fatalf("%v batch %v: decoded %+v", s, b, got.Header)
			}
			if five != (b != hash.Hash{} && s.Depth >= 2) {
				t.Fatalf("%v batch %v: five-field %v", s, b, five)
			}
			if !bytes.Equal(got.EncodeFor(true), enc) {
				t.Fatalf("%v batch %v: not one byte form", s, b)
			}
		}
	}
	// A batch section's five-field form, and its series for an old peer.
	m := wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: wire.SeriesSection(iss, ser), Batch: &bat}}
	s5, ok := m.Scope5()
	if !ok || s5 != wire.BatchSection5(iss, ser, bat) {
		t.Fatalf("batch section %+v %v", s5, ok)
	}
	if to4, ok := s5.To4(); ok || to4 != m.Section {
		t.Fatalf("its four-field form %+v %v", to4, ok)
	}
}

// A five-field section below depth 3, with a zero batch, or an unknown
// form is malformed; so is anything cut short.
func TestScope5HeaderRefused(t *testing.T) {
	iss, ser, bat := hash.Hash{1}, hash.Hash{2}, hash.Hash{3}
	// The rest of a header after its section, from a real message.
	tail := wire.Message{Header: wire.Header{Type: wire.TypeRelease}}.Encode()[4:]
	head := func(form uint8, s wire.Section5) []byte {
		b := []byte{wire.Version, 0, byte(wire.TypeRelease), form}
		b = append(b, s.Encode()...)
		return append(b, tail...)
	}
	good := head(5, wire.BatchSection5(iss, ser, bat))
	if _, err := wire.DecodeFor(good, true); err != nil {
		t.Fatalf("a good header: %v", err)
	}
	for name, b := range map[string][]byte{
		"depth 2":    head(5, wire.Section5{Depth: 2, Issuer: iss, Series: ser}),
		"zero batch": head(5, wire.Section5{Depth: 3, Issuer: iss, Series: ser}),
		"form 6":     head(6, wire.BatchSection5(iss, ser, bat)),
		"cut":        good[:10],
	} {
		if _, err := wire.DecodeFor(b, true); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

// Whatever decodes on a scope5 link encodes back to the same bytes'
// meaning: decoding the re-encoding gives the same header and body.
func FuzzScope5Header(f *testing.F) {
	m := wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: wire.PoolSection(hash.Hash{1}, hash.Hash{2}, hash.Hash{4}), Batch: &hash.Hash{3}}, Body: []byte{1}}
	f.Add(m.EncodeFor(true))
	m.Batch = nil
	f.Add(m.EncodeFor(true))
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := wire.DecodeFor(b, true)
		if err != nil {
			return
		}
		again, err := wire.DecodeFor(m.EncodeFor(true), true)
		if err != nil {
			t.Fatalf("re-encoding refused: %v", err)
		}
		if again.Section != m.Section || again.BatchID() != m.BatchID() || !bytes.Equal(again.Body, m.Body) || again.Type != m.Type {
			t.Fatalf("changed: %+v to %+v", m.Header, again.Header)
		}
	})
}
