package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-203 (D348): the stated-form cache keeps no item above
// statedItemMax, never holds more than statedBytes or statedMax, drops
// the oldest first in O(1) a form, and holds nothing once its forms are
// past statedFor and swept, idle or not.
func TestBlue091StatedFormsAreBoundedInBytesAndAge(t *testing.T) {
	t.Parallel()
	var c statedCache
	work := func(m wire.Message) (wire.Message, bool) {
		out := m
		out.Type, out.Body = wire.TypeStatedItem, append([]byte{byte(m.Type)}, m.Body...)
		return out, true
	}
	now := time.Now()
	// Large items: worked out, never kept.
	for i := 0; i < 256; i++ {
		c.get(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: make([]byte, 1<<20)}, now, work)
	}
	if len(c.m) != 0 || c.bytes != 0 {
		t.Fatalf("%d large items kept (%d bytes), want none", len(c.m), c.bytes)
	}
	// Items just under the item bound, many more than fit: the bytes
	// stay under statedBytes, the newest are kept, and the order stays
	// about as long as the forms kept.
	size := statedItemMax
	var last wire.Message
	for i := 0; i < 4*statedBytes/size; i++ {
		last = wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: make([]byte, size)}
		c.get(last, now, work)
		if c.bytes > statedBytes || len(c.m) > statedMax {
			t.Fatalf("insert %d: %d bytes in %d forms (bounds %d, %d)", i, c.bytes, len(c.m), statedBytes, statedMax)
		}
		if len(c.q) > len(c.m)+1 {
			t.Fatalf("insert %d: order of %d for %d forms", i, len(c.q), len(c.m))
		}
	}
	if _, ok := c.m[statedKey{last.Type, &last.Body[0], len(last.Body)}]; !ok {
		t.Fatal("the newest form was not kept")
	}
	// Small items, many more than statedMax: the count bound holds.
	for i := 0; i < 3*statedMax; i++ {
		c.get(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry}, Body: make([]byte, 8)}, now, work)
		if len(c.m) > statedMax {
			t.Fatalf("%d forms, more than %d", len(c.m), statedMax)
		}
	}
	// Idle: the sweep past statedFor leaves nothing.
	c.sweep(now.Add(statedFor))
	if len(c.m) != 0 || c.bytes != 0 || len(c.q) != 0 {
		t.Fatalf("after the sweep: %d forms, %d bytes, order of %d", len(c.m), c.bytes, len(c.q))
	}
}
