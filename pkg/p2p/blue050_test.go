package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// txsPushed counts the transactions r is sent within d.
func txsPushed(r *rawPeer, d time.Duration) int {
	n := 0
	until := time.Now().Add(d)
	for time.Now().Before(until) {
		m, _, err := r.readUntil(until)
		if err != nil {
			continue
		}
		if m.Type == wire.TypeTx {
			n++
		}
	}
	return n
}

// serialsIn returns the first count serials of exKey's pool.
func serialsIn(count int) []uint64 {
	var out []uint64
	for s := uint64(0); len(out) < count; s++ {
		if exSeries.PoolOf(s) == exKey.Index {
			out = append(out, s)
		}
	}
	return out
}

// RED-145 (D226): only a transaction taken while no peer could be sent it
// goes to a newly verified peer; one forwarded when it came in is never
// pushed again on a connection. Since RED-148 (D231) a stranded one goes
// to strandedFanout peers, each once, before it is forgotten.
func TestBlue050OnlyStrandedResent(t *testing.T) {
	t.Parallel()
	a := startNode(t, "a", nil)
	ss := serialsIn(2)
	_, err := a.n.HandleTx(exKeys.Claim(ss[0], P("bob", 100)), engine.Local)
	must(t, err)
	if n := a.h.StrandedCount(); n != 1 {
		t.Fatalf("%d stranded, want 1", n)
	}
	sec := poolSection()
	// txsPushed answers the node's follow requests, so the peer is
	// verified while it counts.
	r1 := dialRawWith(t, a, []wire.Section{sec}, nil)
	if n := txsPushed(r1, 1500*time.Millisecond); n != 1 {
		t.Fatalf("the first peer was sent %d transactions, want the stranded one", n)
	}
	// Taken with a peer there: forwarded, not stranded.
	_, err = a.n.HandleTx(exKeys.Claim(ss[1], P("carol", 100)), engine.Local)
	must(t, err)
	if n := txsPushed(r1, time.Second); n != 1 {
		t.Fatalf("the peer was forwarded %d transactions, want 1", n)
	}
	// The next peers get the stranded one only, until strandedFanout
	// peers had it; later ones are pushed nothing.
	for i := 2; i <= p2p.StrandedFanout+2; i++ {
		want := 0
		if i <= p2p.StrandedFanout {
			want = 1
		}
		r := dialRawWith(t, a, []wire.Section{sec}, nil)
		if n := txsPushed(r, 1500*time.Millisecond); n != want {
			t.Fatalf("connection %d was pushed %d transactions, want %d", i, n, want)
		}
		r.c.Close()
	}
	if n := a.h.StrandedCount(); n != 0 {
		t.Fatalf("%d still stranded after %d peers had it", n, p2p.StrandedFanout)
	}
}
