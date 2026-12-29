package wire_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-02 (D328): a release goes as a batch push and comes back as the
// type it stands for, pushed or in answer; a bad mark or an empty
// release is malformed.
func TestBatchPushStandsForARelease(t *testing.T) {
	rel := []byte{1, 2, 3}
	for _, ty := range []wire.Type{wire.TypeRelease, wire.TypeAnswerRelease} {
		m := wire.Message{Header: wire.Header{Type: ty}, Body: rel}
		b := wire.AsBatch(m)
		if b.Type != wire.TypeBatch || !bytes.Equal(m.Body, rel) {
			t.Fatalf("%s: as %s, body %v", ty, b.Type, m.Body)
		}
		back, refs, err := wire.FromBatch(b)
		if err != nil || back.Type != ty || !bytes.Equal(back.Body, rel) || refs != nil {
			t.Fatalf("%s: back %s %v %v", ty, back.Type, back.Body, err)
		}
	}
	if m := wire.AsBatch(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry}}); m.Type != wire.TypePoolEntry {
		t.Fatal("a pool entry became a batch")
	}
	// Mark 2 names pools by number and stands for an answer.
	refs := []wire.PoolRef{{Pool: [32]byte{7}, Number: 9}, {Pool: [32]byte{8}, Number: 1 << 40}}
	back, got, err := wire.FromBatch(wire.Message{Header: wire.Header{Type: wire.TypeBatch}, Body: wire.EncodeBatchPools(refs, rel)})
	if err != nil || back.Type != wire.TypeAnswerRelease || !bytes.Equal(back.Body, rel) || len(got) != 2 || got[1] != refs[1] {
		t.Fatalf("mark 2: %s %v %v %v", back.Type, back.Body, got, err)
	}
	for _, b := range [][]byte{nil, {0}, {3, 1}, {2, 0, 0, 1}, wire.EncodeBatchPools(refs, nil)} {
		if _, _, err := wire.DecodeBatch(b); !errors.Is(err, wire.ErrMalformed) {
			t.Fatalf("%v: %v", b, err)
		}
	}
	if wire.TypeBatch.String() != "batch" {
		t.Fatal(wire.TypeBatch.String())
	}
}

func FuzzBatch(f *testing.F) {
	f.Add(wire.EncodeBatch(wire.BatchPushed, []byte{1}))
	f.Add(wire.EncodeBatch(wire.BatchAnswer, []byte{1, 2}))
	f.Add(wire.EncodeBatchPools([]wire.PoolRef{{Number: 3}}, []byte{1}))
	f.Fuzz(func(t *testing.T, b []byte) {
		mark, refs, rel, err := wire.DecodeBatchPools(b)
		if err != nil {
			return
		}
		var again []byte
		if mark == wire.BatchAnswerPools {
			again = wire.EncodeBatchPools(refs, rel)
		} else {
			again = wire.EncodeBatch(mark, rel)
		}
		if !bytes.Equal(again, b) {
			t.Fatal("batch push re-encodes differently")
		}
	})
}

// D329: a versions reply in the weighted form carries a stated weight per
// release; a non-minimal weight is malformed; the plain form is as before.
func TestWeightedBatchReply(t *testing.T) {
	rep := wire.BatchReply{Releases: [][]byte{{1}, {2}}, Weights: [][]byte{{5}, nil}}
	got, err := wire.DecodeBatchReplyFor(rep.EncodeFor(true), true)
	if err != nil || len(got.Weights) != 2 || !bytes.Equal(got.Weights[0], []byte{5}) || len(got.Weights[1]) != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	if !bytes.Equal(rep.EncodeFor(false), wire.BatchReply{Releases: rep.Releases}.Encode()) {
		t.Fatal("the plain form changed")
	}
	bad := wire.BatchReply{Releases: [][]byte{{1}}, Weights: [][]byte{{0, 5}}}
	if _, err := wire.DecodeBatchReplyFor(bad.EncodeFor(true), true); !errors.Is(err, wire.ErrMalformed) {
		t.Fatalf("non-minimal weight: %v", err)
	}
}

func FuzzWeightedBatchReply(f *testing.F) {
	f.Add(wire.BatchReply{Releases: [][]byte{{1}}, Weights: [][]byte{{5}}}.EncodeFor(true))
	f.Fuzz(func(t *testing.T, b []byte) {
		if rep, err := wire.DecodeBatchReplyFor(b, true); err == nil && !bytes.Equal(rep.EncodeFor(true), b) {
			t.Fatal("weighted reply re-encodes differently")
		}
	})
}
