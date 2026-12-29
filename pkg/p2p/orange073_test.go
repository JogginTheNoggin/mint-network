package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// lateChain has host a take a chain of n pool entries after the item
// net's first, each with one empty credit entry after the last of its
// credit, then starts host b, which holds none of them, and pushes one
// more into a. a passes it on; b lacks what it builds on and asks a, a
// step at a time, back to what b holds. It returns when b holds the last
// pool entry (0: not within d) and how many asks a was sent.
func lateChain(t *testing.T, n int, d time.Duration) (time.Duration, bool) {
	t.Helper()
	in := newItemNet(t, 1, nil)
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	k := in.x[1].Batch.StartPool
	first, _ := run.PoolRange(k)
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	heads.Set(first, in.ce)
	last := map[uint64]hash.Hash{first: in.ce}
	prev := in.pe
	keys := testutil.NewKeys(run)
	r := in.raw(t, 0)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: in.sec}, Body: body})
	}
	var tip []byte
	for i := 0; i <= n; i++ {
		serial := first + uint64(i)%run.PoolSize()
		before, ok := last[serial]
		var txs []*tx.Tx
		if !ok {
			// A credit's first entry holds its claim.
			before = credit.Root(in.h, in.pid, serial)
			txs = []*tx.Tx{keys.Claim(serial, testutil.P("bob", 100))}
		}
		ce, ch, err := credit.Build(context.Background(), run, serial, before, txs, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		pe, ph, err := poolentry.Build(context.Background(), run, heads, prev, []*credit.Entry{ce}, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		heads.Set(serial, ch)
		last[serial], prev = ch, ph
		if i == n {
			tip = pe.Encode()
			push(wire.TypeCreditEntry, ce.Encode())
			break
		}
		push(wire.TypeCreditEntry, ce.Encode())
		push(wire.TypePoolEntry, pe.Encode())
	}
	holds := func(tn *tnode, ph hash.Hash) bool {
		hd, ok := tn.n.Engine().Versions(in.id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(in.batch)
		if !ok {
			return false
		}
		kk, ok := cp.PoolIndex(in.pid)
		return ok && cp.HoldsPool(kk, ph)
	}
	tipHash := prev
	b, _ := chainNode(t, "b", testutil.OpenChainParams(), in.x, nil)
	b.connect(a)
	// b is reached by a's passes once it is verified for the series: the
	// tip's credit entry, pushed again, shows it (its credit's earlier
	// entries are asked for like the rest).
	linkedFor(t, in.sec, [2]*tnode{b, a})
	start := time.Now()
	push(wire.TypePoolEntry, tip)
	for time.Since(start) < d {
		if holds(b, tipHash) {
			return time.Since(start), true
		}
		time.Sleep(time.Millisecond)
	}
	return 0, false
}

// ORANGE-073: a host that joins late takes a pool entry that builds on a
// chain it does not hold, by asking the sender back along the chain: each
// answer that itself waits asks for what is older, and the items that
// waited are taken in again as their answers arrive. Before, the item
// that waited and each answer that waited were dropped, and nothing sent
// them again.
func TestCreditAsksBringAChainBack(t *testing.T) {
	t.Parallel()
	if _, ok := lateChain(t, 3, 10*time.Second); !ok {
		t.Fatal("the late host never took the new pool entry")
	}
}

// TestOrange073LateChain (ORANGE073=1) times lateChain for chains of
// O73_CHAIN pool entries (default 50).
func TestOrange073LateChain(t *testing.T) {
	if testing.Short() || envInt("ORANGE073", 0) == 0 {
		t.Skip("ORANGE-073 measurement: set ORANGE073=1")
	}
	n := envInt("O73_CHAIN", 50)
	took, ok := lateChain(t, n, 60*time.Second)
	t.Logf("chain of %d pool entries behind: taken by asks %v in %v", n, ok, took)
}
