package p2p_test

import (
	"errors"
	"net"
	"runtime"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-191 (D321): a peer that connects answers the node's verify follow
// request (NoPeers) with a follow yes listing 500 peers of 4,096 one-byte
// scopes each, about 2 MiB. The node closes the connection as malformed
// before decoding any listed peer, and its heap barely grows. Before, the
// same body built some 2 million scopes, hundreds of MiB (and 15 MiB
// built 3 to 6 GiB).
func TestBlue081AFollowYesToTheVerifyAskCannotFillTheHeap(t *testing.T) {
	a := startNode(t, "a", nil)
	r := dialRawWith(t, a, nil, []wire.Feature{{Name: wire.FeatureDiscovery5, Ver: 1}})
	r.silent = true
	ss5 := make([]wire.Section5, 4096)
	ss := make([]wire.Section, 4096)
	ps := make([]wire.PeerInfo, 500)
	for i := range ps {
		ps[i] = wire.PeerInfo{Contact: wire.Contact{Addr: "a:1"}, Policies: ss, Policies5: ss5}
	}
	var m wire.Message
	for {
		var err error
		m, _, err = r.read()
		if err != nil {
			t.Fatalf("no follow request from the node: %v", err)
		}
		if m.Type == wire.TypeFollowReq {
			break
		}
	}
	body := wire.FollowReply{Contact: wire.Contact{Addr: "r:1"}, Peers: ps}.EncodeFor(r.disc5)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeFollowYes, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: body})
	closed := false
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		if _, _, err := r.readUntil(time.Now().Add(200 * time.Millisecond)); err != nil && !isTimeout(err) {
			closed = true
			break
		}
	}
	runtime.ReadMemStats(&after)
	grew := after.TotalAlloc - before.TotalAlloc
	t.Logf("a %d-byte follow yes to the verify ask: closed %v, %d bytes allocated", len(body), closed, grew)
	if !closed {
		t.Fatal("a follow yes listing peers to the verify ask did not close the connection")
	}
	if grew > 64<<20 {
		t.Fatalf("a %d-byte follow yes made the node allocate %d bytes", len(body), grew)
	}
}

// isTimeout reports whether err is a read deadline passing.
func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
