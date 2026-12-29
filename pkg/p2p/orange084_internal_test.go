package p2p

import (
	"bytes"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// ORANGE-084: one message written to many peers has its stated form
// worked out once; another message, or the same one after statedFor, is
// worked out again; each copy keeps its own header.
func TestAStatedFormIsWorkedOutOncePerMessage(t *testing.T) {
	var c statedCache
	worked := 0
	work := func(m wire.Message) (wire.Message, bool) {
		worked++
		out := m
		out.Type, out.Body = wire.TypeStatedItem, append([]byte{byte(m.Type)}, m.Body...)
		return out, true
	}
	now := time.Now()
	m := wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: []byte("a credit entry")}
	for i := 0; i < 32; i++ {
		cp := m
		cp.RequestID[0] = byte(i)
		got, ok := c.get(cp, now, work)
		if !ok || got.Type != wire.TypeStatedItem || got.RequestID != cp.RequestID || !bytes.Equal(got.Body[1:], m.Body) {
			t.Fatalf("copy %d: %v %v", i, ok, got)
		}
	}
	if worked != 1 {
		t.Fatalf("worked out %d times for 32 peers; want once", worked)
	}
	other := wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry}, Body: []byte("a credit entry")}
	c.get(other, now, work)
	c.get(m, now.Add(statedFor), work)
	if worked != 3 {
		t.Fatalf("worked out %d times; want 3: another body, and the first again after statedFor", worked)
	}
}
