package node_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
)

// BenchmarkItemRepeat: what a pool item the node already holds costs when
// a peer pushes it again (step 6a, D276). With no seen list in front, a
// repeat goes through the node and the batch versions to answer Known:
// one lookup for a layer counted before, the entry checks for a credit or
// pool entry held. Each peer of a series passes each new item on, so a
// host takes each item once and its repeats from every other peer.
func BenchmarkItemRepeat(b *testing.B) {
	in := openItemsNode(b)
	defer in.n.Close()
	var local creditpool.Sender
	l := in.layer(1)
	if _, err := in.n.AddLayer(in.id, in.pid, l); err != nil {
		b.Fatal(err)
	}
	b.Run("layer", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			res, err := in.n.AddLayer(in.id, in.pid, l)
			if err != nil || !res.Results[0].Pool.Known {
				b.Fatal(err)
			}
		}
	})
	b.Run("credit-entry", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			res, err := in.n.AddCreditEntry(in.id, in.ce, local)
			if err != nil || !res.Results[0].Pool.Known {
				b.Fatal(err)
			}
		}
	})
	b.Run("pool-entry", func(b *testing.B) {
		page := []*poolentry.Entry{in.pe}
		for i := 0; i < b.N; i++ {
			res, err := in.n.AddPoolPage(in.id, page, local)
			if err != nil || !res.Results[0].Pool.Known {
				b.Fatal(err)
			}
		}
	})
	b.Run("new-layer", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := in.n.AddLayer(in.id, in.pid, in.layer(uint64(i)+1<<32)); err != nil {
				b.Fatal(err)
			}
		}
	})
}
