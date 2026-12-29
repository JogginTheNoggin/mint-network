package wire_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-09, S6-10 (D340): the weight ask, its reply and the stated item
// round-trip; more than MaxTopK tips, a leading zero and trailing bytes
// are malformed; CheckTips refuses tips out of order, repeated, heavier
// than the stated weight, or the zero hash.
func TestWeightAskForms(t *testing.T) {
	a := wire.WeightAsk{K: 7, Pool: hash.Hash{1}}
	if got, err := wire.DecodeWeightAsk(a.Encode()); err != nil || got != a {
		t.Fatalf("ask %+v %v", got, err)
	}
	r := wire.WeightReply{Status: wire.WeightHeld, Pool: hash.Hash{1}, Stated: []byte{9}, Tips: []wire.TopTip{{Tip: hash.Hash{2}, Weight: []byte{9}}, {Tip: hash.Hash{3}, Weight: []byte{4}}}}
	gr, err := wire.DecodeWeightReply(r.Encode())
	if err != nil || gr.Status != r.Status || len(gr.Tips) != 2 || gr.Tips[1].Tip != r.Tips[1].Tip || !bytes.Equal(gr.Stated, r.Stated) || !gr.CheckTips() {
		t.Fatalf("reply %+v %v", gr, err)
	}
	many := wire.WeightReply{Stated: []byte{1}}
	for i := 0; i <= wire.MaxTopK; i++ {
		many.Tips = append(many.Tips, wire.TopTip{Tip: hash.Hash{byte(i + 1)}})
	}
	for name, b := range map[string][]byte{
		"too many":     many.Encode(),
		"leading zero": wire.WeightReply{Stated: []byte{0, 1}}.Encode(),
		"tip zero":     wire.WeightReply{Tips: []wire.TopTip{{Weight: []byte{0}}}}.Encode(),
		"trailing":     append(r.Encode(), 0),
	} {
		if _, err := wire.DecodeWeightReply(b); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("reply %s: %v", name, err)
		}
	}
	if _, err := wire.DecodeWeightAsk(append(a.Encode(), 0)); !errors.Is(err, wire.ErrMalformed) {
		t.Fatalf("ask trailing: %v", err)
	}
	for name, tips := range map[string][]wire.TopTip{
		"out of order": {{Tip: hash.Hash{2}, Weight: []byte{4}}, {Tip: hash.Hash{3}, Weight: []byte{9}}},
		"repeated":     {{Tip: hash.Hash{2}, Weight: []byte{4}}, {Tip: hash.Hash{2}, Weight: []byte{4}}},
		"heavier":      {{Tip: hash.Hash{2}, Weight: []byte{1, 0}}},
		"zero hash":    {{Weight: []byte{1}}},
	} {
		if (wire.WeightReply{Stated: []byte{9}, Tips: tips}).CheckTips() {
			t.Fatalf("tips %s pass", name)
		}
	}
	s := wire.StatedItem{Type: wire.TypePoolEntry, Stat: wire.EntryStat{Weight: weight.OfStrength(20), Total: 3}, Body: []byte{1, 2, 3}}
	gs, err := wire.DecodeStatedItem(s.Encode())
	if err != nil || gs.Type != s.Type || !bytes.Equal(gs.Body, s.Body) || gs.Stat.Total != 3 || gs.Stat.Weight.Cmp(s.Stat.Weight) != 0 {
		t.Fatalf("stated item %+v %v", gs, err)
	}
	bad := s
	bad.Type = wire.TypeLeveled
	if _, err := wire.DecodeStatedItem(bad.Encode()); !errors.Is(err, wire.ErrMalformed) {
		t.Fatalf("stated layer: %v", err)
	}
	if !wire.TypeWeightReply.IsWeightAsk() || wire.TypeStatedItem.IsWeightAsk() || wire.TypeWeightAsk.String() != "weight-ask" || wire.TypeWeightReply.String() != "weight-reply" || wire.TypeStatedItem.String() != "stated-item" {
		t.Fatal("type names")
	}
}

// What decodes re-encodes to the same bytes.
func FuzzWeightAsk(f *testing.F) {
	f.Add(wire.WeightAsk{K: 2}.Encode())
	f.Add(wire.WeightReply{Stated: []byte{3}, Tips: []wire.TopTip{{Tip: hash.Hash{1}, Weight: []byte{2}}}}.Encode())
	f.Add(wire.StatedItem{Type: wire.TypeCreditEntry, Stat: wire.EntryStat{Weight: weight.OfStrength(3), Total: 1}, Body: []byte{4}}.Encode())
	f.Fuzz(func(t *testing.T, b []byte) {
		if a, err := wire.DecodeWeightAsk(b); err == nil && !bytes.Equal(a.Encode(), b) {
			t.Fatal("ask re-encodes differently")
		}
		if r, err := wire.DecodeWeightReply(b); err == nil && !bytes.Equal(r.Encode(), b) {
			t.Fatal("reply re-encodes differently")
		}
		if s, err := wire.DecodeStatedItem(b); err == nil && !bytes.Equal(s.Encode(), b) {
			t.Fatal("stated item re-encodes differently")
		}
	})
}
