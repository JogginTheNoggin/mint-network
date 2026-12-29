package node_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// RED-173 (D275): a batch version's pool item log holds no more than its
// pools do. Credit entries the pending set turns away are written (a pool
// entry may name one), but each Prune, on PruneDue, after a start and
// after Holder.Prune, writes the log again with what the pools still
// hold, so sending the same entries again after a Prune does not grow it
// past that bound and a start brings back only what was held. A pool
// entry naming an entry the pending set turned away is still held after a
// restart, and the log of a version not held is removed on start.
func TestBlue066PoolItemLogsKeepWhatThePoolsHold(t *testing.T) {
	const maxPending = 40
	undo := node.SetVersionsConfig(seriesver.Config{Pools: creditpool.Config{MaxPending: maxPending}})
	defer undo()
	sf := newSwitchFixture(t)
	n := sf.open()
	s, _ := n.Engine().Series(sf.id)
	h := s.Hash()
	b1 := sf.bid(sf.x[1])
	k := sf.x[1].Batch.StartPool
	pid := s.PoolID(k)
	first, last := s.PoolRange(k)

	// 300 valid first entries over the pool's credits: rivals of each
	// other, so the pending set keeps a few and turns the rest away.
	var ces []*credit.Entry
	keys := testutil.NewKeys(s)
	start := map[uint64]uint64{}
	for i := 0; len(ces) < 300; i++ {
		serial := first + uint64(i)%(last-first+1)
		claim := keys.Claim(serial, testutil.P("alice", 100))
		ce, _, err := credit.Build(context.Background(), s, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, start[serial], 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		start[serial] = ce.Nonce + 1
		ces = append(ces, ce)
	}
	var local creditpool.Sender
	var lastAway *credit.Entry
	send := func(n *node.Node) (pending, loose int) {
		t.Helper()
		for i, ce := range ces {
			res, err := n.AddCreditEntry(sf.id, ce, local)
			if err != nil {
				t.Fatalf("credit entry %d: %v", i, err)
			}
			switch r := res.Results[0]; {
			case r.Pool.Known:
			case r.Pool.Pending:
				pending++
			default:
				loose++
				lastAway = ce
			}
		}
		return pending, loose
	}
	path := filepath.Join(sf.dir, node.PoolItemsDirName, sf.id.String(), b1.String()+".log")
	records := func() int {
		t.Helper()
		lg, op, err := store.Open(path, store.Options{})
		if err != nil {
			t.Fatal(err)
		}
		lg.Close()
		return len(op.Records)
	}

	pending, loose := send(n)
	if pending == 0 || loose <= 2*maxPending {
		t.Fatalf("pending %d, turned away %d: the test proves nothing", pending, loose)
	}
	// An entry the pending set turned away, and a pool entry naming it.
	// The last turned away: taken after the last Prune, so still held.
	away := lastAway
	if hd, _ := n.Engine().Versions(sf.id); away == nil || !func() bool {
		cp, _ := hd.Pools(b1)
		return cp.HoldsCredit(k, away.Hash(s))
	}() {
		t.Fatal("no entry turned away is held")
	}
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), s, heads, poolentry.Root(h, pid), []*credit.Entry{away}, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if res, err := n.AddPoolPage(sf.id, []*poolentry.Entry{pe}, local); err != nil || res.Results[0].Unknown || res.Results[0].Pool.Missing {
		t.Fatalf("pool entry naming an entry turned away: %+v %v", res, err)
	}
	n.Close()
	bound := pending + maxPending + 2 // the pending set, the loose since the last Prune, the pool entry
	if got := records(); got > bound {
		t.Fatalf("the log holds %d records after %d entries; the pools hold at most %d", got, len(ces), bound)
	}

	// A file of a version not held.
	var other hash.Hash
	other[0] = 0xab
	stray := filepath.Join(sf.dir, node.PoolItemsDirName, sf.id.String(), other.String()+".log")
	if err := os.WriteFile(stray, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		n = sf.open()
		if _, err := os.Stat(stray); !os.IsNotExist(err) {
			t.Fatalf("start %d: the log of a version not held is still there: %v", i, err)
		}
		hd, _ := n.Engine().Versions(sf.id)
		cp, _ := hd.Pools(b1)
		if !cp.HoldsPool(k, pe.Hash(h)) {
			t.Fatalf("start %d: the pool entry naming an entry turned away was lost", i)
		}
		// The start brought back the pending set and the pool entry's
		// history, not every entry ever taken.
		if got, want := records(), pending+2; got > want {
			t.Fatalf("start %d: the log holds %d records after the start, more than the %d held", i, got, want)
		}
		send(n) // the same entries again: new to the pools after the start
		n.Close()
		if got := records(); got > bound {
			t.Fatalf("start %d: sending the same entries again grew the log to %d records", i, got)
		}
	}
}
