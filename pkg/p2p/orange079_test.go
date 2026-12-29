package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// ORANGE-079 P1: a late host with 64 KiB to keep waiting items takes a
// chain of 800. Its bounds push out about 25 chain answers; each entry
// of an answer asked again that an old ask still named set off the next
// ask again, so all went at once, their answers overflowed the inbox,
// and what was dropped was never asked for again: the host never took
// the chain. At most resumeWindow are now open at once.
func TestALateHostTakesALongChainWithLittleRoom(t *testing.T) {
	if testing.Short() {
		t.Skip("a long chain")
	}
	small := func(c *p2p.Config) { c.WaitBytes = 64 << 10 }
	out, line := lateLineWith(t, 800, 1, time.Millisecond, 60*time.Second, small)
	if out[0] == 0 {
		t.Fatalf("a late host with 64 KiB never took a chain of 800:\n%s", line[1].log)
	}
	t.Logf("took it after %v", out[0])
}

// TestOrange079Catchup (ORANGE079=1) times one late host taking a chain
// of O79_CHAIN pool entries (default 300) behind host a, through a proxy
// delaying O79_DELAY_MS each way (default 25, at least 1), with
// O79_KIB of wait bytes (0: the default), and counts the bytes the proxy
// handed on both ways.
func TestOrange079Catchup(t *testing.T) {
	if testing.Short() || envInt("ORANGE079", 0) == 0 {
		t.Skip("ORANGE-079 measurement: set ORANGE079=1")
	}
	n, kib := envInt("O79_CHAIN", 300), envInt("O79_KIB", 0)
	delay := time.Duration(max(envInt("O79_DELAY_MS", 25), 1)) * time.Millisecond
	edit := func(c *p2p.Config) {
		if kib > 0 {
			c.WaitBytes = kib << 10
		}
	}
	var editA func(*p2p.Config)
	before := proxyBytes.Load()
	resetProxyTypes()
	out, _ := lateLineEach(t, n, 1, delay, 60*time.Second, edit, editA)
	t.Logf("chain of %d, %d KiB, %v each way: took it after %v, %d bytes through the proxy (0: not in 60 s)", n, kib, delay, out[0], proxyBytes.Load()-before)
	proxyTypes.Lock()
	for ty, b := range proxyTypes.b {
		t.Logf("type %d (%s): %d frames, %d bytes", ty, wire.Type(ty), proxyTypes.n[ty], b)
	}
	t.Logf("credit and pool entries sent again: %d frames, %d bytes", proxyTypes.again, proxyTypes.againLen)
	proxyTypes.Unlock()
}

// fanCatchup has k hosts, in a line, take a chain of n pool entries, each
// with one credit entry, then one late host x connect to all k through
// proxies delaying each byte by delay each way. A raw peer pushes one
// more pool entry into the first; it returns when x held it (0: not
// within d) and the bytes the proxies handed on from the connect.
func fanCatchup(t *testing.T, n, k int, delay, d time.Duration, edit func(*p2p.Config)) (time.Duration, int64) {
	t.Helper()
	return fanCatchupWith(t, n, k, delay, d, edit, nil)
}

// fanCatchupWith is fanCatchup with each late host's link through a
// ctlProxy, handed to act, when act is not nil, as the pool entry is
// pushed (ORANGE-080).
func fanCatchupWith(t *testing.T, n, k int, delay, d time.Duration, edit func(*p2p.Config), act func([]*ctlProxy)) (time.Duration, int64) {
	t.Helper()
	roomy := func(c *p2p.Config) { c.QueueLimit = 1 << 14 }
	in := newItemNet(t, k, roomy)
	a := in.nodes[0]
	run, _ := a.n.Engine().Series(in.id)
	pk := in.x[1].Batch.StartPool
	first, _ := run.PoolRange(pk)
	heads, err := poolentry.HeadsOf(run, pk)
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
		push(wire.TypeCreditEntry, ce.Encode())
		if i == n {
			tip = pe.Encode()
			break
		}
		push(wire.TypePoolEntry, pe.Encode())
	}
	tipHash := prev
	tipCE := last[first+uint64(n)%run.PoolSize()]
	for _, tn := range in.nodes {
		eventuallyFor(t, 60*time.Second, "every host to take the chain", func() bool {
			hd, _ := tn.n.Engine().Versions(in.id)
			_, ok := hd.CreditEntry(tipCE)
			return ok
		})
	}
	x, _ := chainNode(t, "x", testutil.OpenChainParams(), in.x, edit)
	// Bytes count from the connect: since D318 the late host starts on
	// the chain then, from the tip each host sends it, not when the new
	// pool entry is pushed.
	before := proxyBytes.Load()
	var ps []*ctlProxy
	for _, tn := range in.nodes {
		to := ""
		if act == nil {
			to = delayProxy(t, tn.h.Addr(), delay)
		} else {
			c := newCtlProxy(t, tn.h.Addr(), delay)
			ps, to = append(ps, c), c.addr
		}
		if err := x.h.Connect(to); err != nil {
			t.Fatal(err)
		}
	}
	for _, tn := range in.nodes {
		linkedFor(t, in.sec, [2]*tnode{x, tn})
	}
	start := time.Now()
	push(wire.TypePoolEntry, tip)
	if act != nil {
		go act(ps)
	}
	for time.Since(start) < d {
		hd, ok := x.n.Engine().Versions(in.id)
		if ok {
			if cp, ok := hd.Pools(in.batch); ok {
				if kk, ok := cp.PoolIndex(in.pid); ok && cp.HoldsPool(kk, tipHash) {
					return time.Since(start), proxyBytes.Load() - before
				}
			}
		}
		time.Sleep(time.Millisecond)
	}
	return 0, proxyBytes.Load() - before
}

// TestOrange079Fan (ORANGE079=1) times fanCatchup for O79_CHAIN pool
// entries (default 300), O79_PEERS hosts holding them (default 3),
// O79_DELAY_MS each way (default 25) and O79_KIB of wait bytes (0: the
// default).
func TestOrange079Fan(t *testing.T) {
	if testing.Short() || envInt("ORANGE079", 0) == 0 {
		t.Skip("ORANGE-079 measurement: set ORANGE079=1")
	}
	n, k, kib := envInt("O79_CHAIN", 300), envInt("O79_PEERS", 3), envInt("O79_KIB", 0)
	delay := time.Duration(max(envInt("O79_DELAY_MS", 25), 1)) * time.Millisecond
	var edit func(*p2p.Config)
	if kib > 0 {
		edit = func(c *p2p.Config) { c.WaitBytes = kib << 10 }
	}
	took, b := fanCatchup(t, n, k, delay, 60*time.Second, edit)
	t.Logf("chain of %d, %d peers, %d KiB, %v each way: took it after %v, %d bytes through the proxies (0: not in 60 s)", n, k, kib, delay, took, b)
}
