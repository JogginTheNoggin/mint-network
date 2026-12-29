package wire_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-05 (D309): batch asks and replies round-trip; an unknown kind, a
// reply over MaxBatchReply releases, or trailing bytes are malformed.
func TestBatchAskRoundTrips(t *testing.T) {
	for k := wire.BatchByNumber; k <= wire.BatchVersions; k++ {
		a := wire.BatchAsk{Kind: k, Serial: 7, From: 8, Nonce: 9}
		got, err := wire.DecodeBatchAsk(a.Encode())
		if err != nil || got != a {
			t.Fatalf("kind %d: %+v %v", k, got, err)
		}
	}
	rep := wire.BatchReply{Releases: [][]byte{{1, 2}, {}, {3}}}
	got, err := wire.DecodeBatchReply(rep.Encode())
	if err != nil || len(got.Releases) != 3 || !bytes.Equal(got.Releases[0], []byte{1, 2}) || len(got.Releases[1]) != 0 {
		t.Fatalf("reply %+v %v", got, err)
	}
	big := wire.BatchReply{Releases: make([][]byte, wire.MaxBatchReply+1)}
	// An unknown kind decodes, not known (W-40); trailing bytes do not
	// (W-42).
	for _, k := range []uint8{0, 4, 255} {
		a, err := wire.DecodeBatchAsk(wire.BatchAsk{Kind: k}.Encode())
		if err != nil || a.Known() {
			t.Fatalf("kind %d: known %v, %v", k, a.Known(), err)
		}
	}
	if _, err := wire.DecodeBatchAsk(append(wire.BatchAsk{Kind: 1}.Encode(), 0)); !errors.Is(err, wire.ErrMalformed) {
		t.Fatalf("trailing: %v", err)
	}
	for name, b := range map[string][]byte{
		"too many": big.Encode(),
		"trailing": append(rep.Encode(), 0),
		"cut":      rep.Encode()[:5],
	} {
		if _, err := wire.DecodeBatchReply(b); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

// What decodes re-encodes to the same bytes.
func FuzzBatchReply(f *testing.F) {
	f.Add(wire.BatchReply{Releases: [][]byte{{1}, {2, 3}}}.Encode())
	f.Add(wire.BatchAsk{Kind: 3, Serial: 1}.Encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if rep, err := wire.DecodeBatchReply(b); err == nil && !bytes.Equal(rep.Encode(), b) {
			t.Fatal("reply re-encodes differently")
		}
		if a, err := wire.DecodeBatchAsk(b); err == nil && !bytes.Equal(a.Encode(), b) {
			t.Fatal("ask re-encodes differently")
		}
	})
}
