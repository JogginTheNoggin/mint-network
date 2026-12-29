package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// catchupPool is one pool of the catch-up series, as its builder left it.
type catchupPool struct {
	batch, pid, tip, ce hash.Hash
}

// S6-20 (G15.5, D318): an empty node that connects to one peer catches up
// a series of four batches, each with a pool holding a chain of pool
// entries and layers on its tip's credit entry, and ends on the peer's
// selected version, pool tips and layers. Nothing is pushed after it
// connects: the peer sends each pool's tip behind its batch, and the node
// fetches the chain before it, the credit entries, and the layers.
func TestAnEmptyNodeCatchesUpFourBatches(t *testing.T) {
	t.Parallel()
	const batchesN, chainN, layersN = 4, 3, 5
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, batchesN, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, feats6)
	verifiedN(t, a, 1, r)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	keys := testutil.NewKeys(run)
	var pools []catchupPool
	for _, rel := range x {
		k := rel.Batch.StartPool
		pid := run.PoolID(k)
		first, _ := run.PoolRange(k)
		heads, err := poolentry.HeadsOf(run, k)
		if err != nil {
			t.Fatal(err)
		}
		last := map[uint64]hash.Hash{}
		prev := poolentry.Root(h, pid)
		var ch hash.Hash
		for i := 0; i < chainN; i++ {
			serial := first + uint64(i)%run.PoolSize()
			before, ok := last[serial]
			var txs []*tx.Tx
			if !ok {
				before = credit.Root(h, pid, serial)
				txs = []*tx.Tx{keys.Claim(serial, testutil.P("alice", 100))}
			}
			ce, c, err := credit.Build(context.Background(), run, serial, before, txs, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			heads.Set(serial, c)
			last[serial], prev, ch = c, ph, c
			push(wire.TypeCreditEntry, ce.Encode())
			push(wire.TypePoolEntry, pe.Encode())
		}
		pools = append(pools, catchupPool{batch: rel.Batch.ID(h), pid: pid, tip: prev, ce: ch})
	}
	for _, cp := range pools {
		cp := cp
		eventually(t, "a to hold every pool's chain", func() bool {
			r.readUntil(time.Now().Add(5 * time.Millisecond))
			return selectedTip(a, id, cp) == cp.tip
		})
	}
	min := max(run.MinLayerStrength(), 1)
	for _, cp := range pools {
		var next uint64
		for i := 0; i < layersN; i++ {
			l, ok := layer.GrindLeveled(h, layer.LevelCreditEntry, cp.ce, next, min, 1<<26)
			if !ok {
				t.Fatal("no layer")
			}
			next = l.Nonce + 1
			push(wire.TypeLeveled, wire.EncodeLeveled(cp.pid, l))
		}
	}
	for _, cp := range pools {
		cp := cp
		eventually(t, "a to count every layer", func() bool {
			r.readUntil(time.Now().Add(5 * time.Millisecond))
			return len(counted(a, id, cp.pid, layer.LevelCreditEntry, cp.ce)) == layersN
		})
	}

	b, _ := chainNode(t, "b", p, nil, nil)
	b.connect(a)
	eventuallyFor(t, 30*time.Second, "b to take the four batches", func() bool { return batches(b, id) == batchesN })
	for _, cp := range pools {
		cp := cp
		eventuallyFor(t, 30*time.Second, "b to take each pool's chain", func() bool {
			return selectedTip(b, id, cp) == cp.tip
		})
		eventuallyFor(t, 30*time.Second, "b to count each tip's layers", func() bool {
			return len(counted(b, id, cp.pid, layer.LevelCreditEntry, cp.ce)) == layersN
		})
	}
	ha, _ := a.n.Engine().Versions(id)
	hb, _ := b.n.Engine().Versions(id)
	if ha.Tip() != hb.Tip() {
		t.Fatalf("b selects version %s, a %s", hb.Tip(), ha.Tip())
	}
}

// selectedTip returns the tip tn selects in cp's pool, or the zero hash.
func selectedTip(tn *tnode, id hash.Hash, cp catchupPool) hash.Hash {
	var ps *creditpool.Series
	if hd, ok := tn.n.Engine().Versions(id); ok {
		if ps, ok = hd.Pools(cp.batch); !ok {
			return hash.Hash{}
		}
	} else if ps, ok = tn.n.Engine().CreditPools(id); !ok {
		return hash.Hash{} // neither kind (an implied series has credit pools, C46)
	}
	k, ok := ps.PoolIndex(cp.pid)
	if !ok {
		return hash.Hash{}
	}
	tip, _, err := ps.Selected(k)
	if err != nil {
		return hash.Hash{}
	}
	return tip
}
