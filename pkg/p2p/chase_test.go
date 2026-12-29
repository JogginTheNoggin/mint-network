package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// verified reads from r, answering the node's follow requests, until tn
// has placed r itself in a category: not any peer, as before CU-01 (a
// test with a verified peer already went on before r was listed, and
// Extend found no peer r).
func verified(t *testing.T, tn *tnode, r *rawPeer) {
	t.Helper()
	id := r.id.String()
	eventually(t, "the raw peer to be verified", func() bool {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
		for _, p := range tn.h.Peers() {
			if p.ID == id && len(p.Categories) > 0 {
				return true
			}
		}
		return false
	})
}

// verifiedN waits until n of tn's peers are verified.
func verifiedN(t *testing.T, tn *tnode, n int, rs ...*rawPeer) {
	t.Helper()
	eventually(t, "the raw peers to be verified", func() bool {
		for _, r := range rs {
			r.readUntil(time.Now().Add(5 * time.Millisecond))
		}
		got := 0
		for _, p := range tn.h.Peers() {
			if len(p.Categories) > 0 {
				got++
			}
		}
		return got >= n
	})
}

// reply sends a one-chunk reply to m.
func (r *rawPeer) reply(m wire.Message, t wire.Type, body []byte, stated weight.Weight) {
	r.write(wire.Message{Header: wire.Header{Type: t, Section: m.Section, RequestID: m.RequestID,
		Chunk: 1, Flags: wire.FlagLast}, Body: body})
}

// largeSender plays a sender of one history whose first entry it claims is
// size bytes. Its entry hash weighs, so over a node that holds nothing the
// work check passes on it alone (G3.6); it shows one layer if asked. It answers
// parts requests with first (the first part) and then filler.
type largeSender struct {
	r       *rawPeer
	size    uint64
	first   []byte
	offsets []uint64  // of the parts requests, in order
	full    bool      // a whole history was asked for
	layers  bool      // layers were asked for
	eh      hash.Hash // the large entry, the same over every serve
	// skip, if set, is asked of each parts request by its number from 0;
	// true leaves it unanswered.
	skip func(n int) bool
	// chunks, if set, is how many parts of 64 KiB one reply holds, as a
	// real sender's reply holds up to partsReply bytes; pause, if set, is
	// waited before each reply, by its offset.
	chunks int
	pause  func(off uint64) time.Duration
}
