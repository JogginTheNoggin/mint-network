package wire_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D314: a scope list round-trips; an empty list, one over MaxScopeList,
// a depth past 5 and trailing bytes are malformed; ScopeListOf reads a
// list only from a hello that lists the feature.
func TestScopeListForms(t *testing.T) {
	ss := []wire.Section5{
		{Depth: 2, Issuer: hash.Hash{1}, Series: hash.Hash{2}},
		wire.BatchSection5(hash.Hash{1}, hash.Hash{2}, hash.Hash{3}),
		{Depth: 5, Issuer: hash.Hash{1}, Series: hash.Hash{2}, Batch: hash.Hash{3}, Pool: hash.Hash{4}, Serial: 9},
	}
	b := wire.EncodeScopeList(ss)
	got, err := wire.DecodeScopeList(b)
	if err != nil || len(got) != 3 || got[0] != ss[0] || got[1] != ss[1] || got[2] != ss[2] {
		t.Fatalf("%v %v", got, err)
	}
	for name, bad := range map[string][]byte{
		"empty":    {0},
		"trailing": append(bytes.Clone(b), 0),
		"depth 6":  {1, 6},
		"short":    b[:len(b)-1],
		"over":     wire.EncodeScopeList(make([]wire.Section5, wire.MaxScopeList+1)),
	} {
		if _, err := wire.DecodeScopeList(bad); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("%s taken", name)
		}
	}
	h := wire.Hello{Ext: []wire.Ext{{Tag: wire.ExtScopeList, Value: b}}}
	if _, ok := wire.ScopeListOf(h); ok {
		t.Fatal("a list read without the feature")
	}
	h.Features = []wire.Feature{{Name: wire.FeatureScopeLists, Ver: 1}}
	if l, ok := wire.ScopeListOf(h); !ok || len(l) != 3 {
		t.Fatal("the list not read")
	}
	h.Ext[0].Value = []byte{0}
	if _, ok := wire.ScopeListOf(h); ok {
		t.Fatal("a list that does not decode read")
	}
	msg := wire.BatchSection5(hash.Hash{1}, hash.Hash{2}, hash.Hash{3})
	if !msg.CoveredBy(ss[2:]) || msg.CoveredBy([]wire.Section5{wire.BatchSection5(hash.Hash{1}, hash.Hash{2}, hash.Hash{7})}) {
		t.Fatal("batch matching")
	}
	if got, err := wire.DecodeHello(wire.Hello{Protocol: 1, Features: h.Features, Ext: []wire.Ext{{Tag: wire.ExtScopeList, Value: b}}}.Encode()); err != nil || len(got.Ext) != 1 {
		t.Fatalf("hello with a scope list: %v", err)
	}
}

// D314: what decodes re-encodes to the same bytes.
func FuzzScopeList(f *testing.F) {
	f.Add(wire.EncodeScopeList([]wire.Section5{wire.BatchSection5(hash.Hash{1}, hash.Hash{2}, hash.Hash{3})}))
	f.Fuzz(func(t *testing.T, b []byte) {
		if ss, err := wire.DecodeScopeList(b); err == nil && !bytes.Equal(wire.EncodeScopeList(ss), b) {
			t.Fatal("re-encodes differently")
		}
	})
}
