package wire_test

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D312: what decodes re-encodes to the same bytes.
func FuzzLayersReply(f *testing.F) {
	f.Add(wire.LayersReply{Nonces: []uint64{1, 2}}.Encode())
	f.Add(wire.LayersAsk{Level: 2, From: 1}.Encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if rep, err := wire.DecodeLayersReply(b); err == nil && !bytes.Equal(rep.Encode(), b) {
			t.Fatal("reply re-encodes differently")
		}
		if a, err := wire.DecodeLayersAsk(b); err == nil && !bytes.Equal(a.Encode(), b) {
			t.Fatal("ask re-encodes differently")
		}
	})
}

// D312: the layers ask and reply round-trip; an unknown level decodes
// (answered with none, W-40); trailing bytes and a reply over
// MaxLayersReply are malformed (W-41, W-42).
func TestLayersAskForms(t *testing.T) {
	a := wire.LayersAsk{Pool: hash.Hash{1}, Level: layer.LevelTx, Target: hash.Hash{2}, From: 7, Nonce: 9}
	b := a.Encode()
	if len(b) != 2*hash.Size+13 {
		t.Fatalf("ask of %d bytes", len(b))
	}
	got, err := wire.DecodeLayersAsk(b)
	if err != nil || got != a || !got.Known() {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := wire.DecodeLayersAsk(append(b, 0)); !errors.Is(err, wire.ErrMalformed) {
		t.Fatal("trailing bytes taken")
	}
	if _, err := wire.DecodeLayersAsk(b[:len(b)-1]); !errors.Is(err, wire.ErrMalformed) {
		t.Fatal("short ask taken")
	}
	a.Level = 9
	if got, err := wire.DecodeLayersAsk(a.Encode()); err != nil || got.Known() {
		t.Fatalf("unknown level: %v %v", got.Known(), err)
	}

	rep := wire.LayersReply{Nonces: []uint64{3, 1, 2}}
	r, err := wire.DecodeLayersReply(rep.Encode())
	if err != nil || !slices.Equal(r.Nonces, rep.Nonces) {
		t.Fatalf("%v %v", r, err)
	}
	if r, err := wire.DecodeLayersReply(wire.LayersReply{}.Encode()); err != nil || len(r.Nonces) != 0 {
		t.Fatalf("empty reply: %v", err)
	}
	full := wire.LayersReply{Nonces: make([]uint64, wire.MaxLayersReply)}
	if _, err := wire.DecodeLayersReply(full.Encode()); err != nil {
		t.Fatal(err)
	}
	over := wire.LayersReply{Nonces: make([]uint64, wire.MaxLayersReply+1)}
	if _, err := wire.DecodeLayersReply(over.Encode()); !errors.Is(err, wire.ErrMalformed) {
		t.Fatal("a reply over the cap taken")
	}
	if _, err := wire.DecodeLayersReply(append(rep.Encode(), 0)); !errors.Is(err, wire.ErrMalformed) {
		t.Fatal("trailing bytes taken")
	}
	if wire.TypeLayersAsk.IsDiscovery() || wire.TypeLayersReply.IsDiscoveryReply() || !wire.TypeLayersAsk.IsLayersAsk() {
		t.Fatal("types 82 and 83 in another family")
	}
}
