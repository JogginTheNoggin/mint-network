package p2p_test

import (
	"net"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// CO-02 (D596): the pool-wide path's types (11 to 13, 20 to 28, 40 to 54)
// are unknown types. A peer that sends one, with any body and any request
// id, gets what any unknown type gets (D516): it is ignored, with no
// offence, no reply and the link kept. A removed number is never given to
// another message, so none of them has a name any more.
func TestCO02RemovedTypesAreUnknown(t *testing.T) {
	t.Parallel()
	a := startNode(t, "a", nil)
	sec := poolSection()
	r := dialRaw(t, a, []wire.Section{sec})
	verified(t, a, r)
	var sent []wire.Type
	for n := wire.Type(1); n < 100; n++ {
		if !removedType(n) {
			continue
		}
		if name := n.String(); name[:4] != "type" {
			t.Fatalf("removed type %d still has a name, %q", n, name)
		}
		r.write(wire.Message{Header: wire.Header{Type: n, Section: sec, RequestID: hash.Hash{byte(n)}}, Body: []byte{1, 2, 3}})
		sent = append(sent, n)
	}
	if len(sent) != 3+9+15 {
		t.Fatalf("sent %d removed types, want 27", len(sent))
	}
	// Nothing comes back for any of them, and the link stays open.
	for end := time.Now().Add(time.Second); time.Now().Before(end); {
		m, _, err := r.readUntil(end)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break
			}
			t.Fatalf("the link closed after removed types: %v", err)
		}
		if removedType(m.Type) {
			t.Fatalf("a replied to a removed type with %s", m.Type)
		}
	}
	verified(t, a, r)
}
