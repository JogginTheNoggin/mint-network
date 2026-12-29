package wire_test

import (
	"bytes"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-01 (G14.1, D306): the five-field section round-trips in bytes and
// text at every depth, a depth over 5 or trailing bytes are refused, and
// coverage works at the batch level.
func TestSection5RoundTripsAndCovers(t *testing.T) {
	iss, ser, bat, pl := hash.Hash{1}, hash.Hash{2}, hash.Hash{3}, hash.Hash{4}
	other := hash.Hash{9}
	full := wire.Section5{Depth: 5, Issuer: iss, Series: ser, Batch: bat, Pool: pl, Serial: 7}
	for d := uint8(0); d <= 5; d++ {
		s := full
		s.Depth = d
		// Unset fields are zero in a decoded section.
		if d < 5 {
			s.Serial = 0
		}
		if d < 4 {
			s.Pool = hash.Hash{}
		}
		if d < 3 {
			s.Batch = hash.Hash{}
		}
		if d < 2 {
			s.Series = hash.Hash{}
		}
		if d < 1 {
			s.Issuer = hash.Hash{}
		}
		got, err := wire.DecodeSection5(s.Encode())
		if err != nil || got != s {
			t.Fatalf("depth %d: bytes round trip gave %+v, %v", d, got, err)
		}
		got, err = wire.ParseSection5(s.Text())
		if err != nil || got != s {
			t.Fatalf("depth %d: text round trip gave %+v, %v", d, got, err)
		}
	}
	if _, err := wire.DecodeSection5([]byte{6}); err == nil {
		t.Fatal("depth 6 decoded")
	}
	if _, err := wire.DecodeSection5(append(wire.Section5{}.Encode(), 0)); err == nil {
		t.Fatal("trailing bytes decoded")
	}
	if _, err := wire.ParseSection5("*/x/*/*/*"); err == nil {
		t.Fatal("a field after * parsed")
	}

	series := wire.Section5{Depth: 2, Issuer: iss, Series: ser}
	batch := wire.BatchSection5(iss, ser, bat)
	otherBatch := wire.BatchSection5(iss, ser, other)
	pool := wire.Section5{Depth: 4, Issuer: iss, Series: ser, Batch: bat, Pool: pl}
	for _, c := range []struct {
		name   string
		f, msg wire.Section5
		want   wire.Coverage
	}{
		{"series follower, batch message", series, batch, wire.Full},
		{"batch follower, its batch", batch, batch, wire.Full},
		{"batch follower, its pool", batch, pool, wire.Full},
		{"pool follower, its batch", pool, batch, wire.Partial},
		{"other batch follower", otherBatch, batch, wire.None},
		{"other batch, a pool message", otherBatch, pool, wire.None},
	} {
		if got := c.f.Covers(c.msg); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// S6-01 (D306): a four-field section converts to five fields and back
// unchanged; a batch section has no four-field form and widens to its
// series, saying so.
func TestSection5ConvertsToAndFromFourFields(t *testing.T) {
	iss, ser, bat, pl := hash.Hash{1}, hash.Hash{2}, hash.Hash{3}, hash.Hash{4}
	for _, s := range []wire.Section{
		wire.All, wire.IssuerSection(iss), wire.SeriesSection(iss, ser),
		wire.PoolSection(iss, ser, pl), wire.CreditSection(iss, ser, pl, 7),
	} {
		back, ok := s.To5(bat).To4()
		if !ok || back != s {
			t.Fatalf("%v: back as %v, %v", s, back, ok)
		}
	}
	if s, ok := wire.BatchSection5(iss, ser, bat).To4(); ok || s != wire.SeriesSection(iss, ser) {
		t.Fatalf("batch section to four fields: %v, %v", s, ok)
	}
}

func FuzzSection5(f *testing.F) {
	f.Add(wire.Section5{Depth: 5, Serial: 3}.Encode())
	f.Add([]byte{3})
	f.Fuzz(func(t *testing.T, b []byte) {
		s, err := wire.DecodeSection5(b)
		if err != nil {
			return
		}
		if !bytes.Equal(s.Encode(), b) {
			t.Fatalf("re-encoding differs")
		}
		if back, err := wire.ParseSection5(s.Text()); err != nil || back != s {
			t.Fatalf("text round trip: %+v, %v", back, err)
		}
	})
}
