package p2p

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-193 (D326): pendingOf finds the stand-ins of a reply's batch scopes
// in time linear in the reply, not batch scopes times parts.
func TestBlue083PendingOfIsLinear(t *testing.T) {
	id := func(tag byte, i int) hash.Hash {
		var h hash.Hash
		h[0] = tag
		binary.BigEndian.PutUint32(h[1:], uint32(i))
		return h
	}
	var iss, ser hash.Hash
	ser[0] = 1
	// batches named in s5; the first half are stand-ins in ss, the rest
	// are not; the parts are padded with other pool scopes.
	lists := func(batches, parts int) ([]wire.Section, []wire.Section5) {
		var s5 []wire.Section5
		var ss []wire.Section
		for i := 0; i < batches; i++ {
			b := wire.BatchSection5(iss, ser, id(2, i))
			s5 = append(s5, b)
			if i < batches/2 {
				ss = append(ss, pendingBatch(b))
			}
		}
		for len(ss) < parts {
			ss = append(ss, wire.Section{Depth: 3, Issuer: iss, Series: ser, Pool: id(3, len(ss))})
		}
		s5 = append(s5, wire.Section5{Depth: 4, Issuer: iss, Series: ser, Batch: id(2, 0), Pool: id(3, 0)})
		return ss, s5
	}

	ss, s5 := lists(8, 20)
	got := pendingOf(ss, s5)
	if len(got) != 4 {
		t.Fatalf("pending %v, want the 4 stand-ins", got)
	}
	for i := 0; i < 4; i++ {
		if !got[id(2, i)] {
			t.Fatalf("batch %d not pending", i)
		}
	}
	if pendingOf(ss, nil) != nil || pendingOf(nil, s5) != nil {
		t.Fatal("pendingOf without batch scopes or parts is not nil")
	}

	timed := func(batches, parts int) time.Duration {
		ss, s5 := lists(batches, parts)
		best := time.Duration(1 << 62)
		for r := 0; r < 3; r++ {
			start := time.Now()
			if n := len(pendingOf(ss, s5)); n != batches/2 {
				t.Fatalf("%d pending, want %d", n, batches/2)
			}
			best = min(best, time.Since(start))
		}
		return best
	}
	small, large := timed(250, 4096), timed(4000, 65536)
	// 16 times the reply: linear is about 16 times the time, the old
	// product 256 times.
	if large > 64*small+50*time.Millisecond {
		t.Fatalf("4,000 batch scopes over 65,536 parts took %v, 250 over 4,096 took %v", large, small)
	}
	t.Logf("small %v, large %v", small, large)
}
