package p2p_test

import (
	"context"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// An item kept under a batch-of ask is taken in once another item of its
// pool is, though its version came from another peer: the ask is
// forgotten only after what waits on it is taken (ORANGE-075 P1; RED-177
// made forgetting an ask drop what waits on it).
func TestBatchWaitsTakenBeforeTheAskIsForgotten(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, generous)
	id := s.ID()
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ry.AddRelease(x[0]); err != nil {
		t.Fatal(err)
	}
	b, err := ry.NextBatch(2, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	y := testutil.SignBatch(ry, b, "issuer")
	if _, err := ry.AddRelease(y); err != nil {
		t.Fatal(err)
	}
	h := ry.Hash()
	k := b.StartPool + 1 // a pool only the rival has
	pid := ry.PoolID(k)
	serial, _ := ry.PoolRange(k)
	ce, _, err := credit.Build(context.Background(), ry, serial, credit.Root(h, pid, serial), []*tx.Tx{testutil.NewKeys(ry).Claim(serial, testutil.P("alice", 100))}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(ry, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), ry, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	hd, _ := a.n.Engine().Versions(id)
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	sec := wire.SeriesSection(p.Issuer, id)
	fs := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 2}}
	r1 := dialRawWith(t, a, []wire.Section{sec}, fs)
	verified(t, a, r1)
	push := func(r *rawPeer, ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	// The credit entry of a pool a holds in no version: kept, and a asks
	// r1 for its batch, which r1 never answers.
	push(r1, wire.TypeCreditEntry, ce.Encode())
	asked := false
	for end := time.Now().Add(2 * time.Second); !asked && time.Now().Before(end); {
		m, _, err := r1.readUntil(time.Now().Add(50 * time.Millisecond))
		if err == nil && m.Type == wire.TypeCreditAsk {
			if q, err := wire.DecodeCreditAsk(m.Body); err == nil && q.Kind == wire.AskBatchOf {
				asked = true
			}
		}
	}
	if !asked {
		t.Fatal("a did not ask for the batch")
	}
	// Another peer pushes the rival release.
	r2 := dialRawWith(t, a, []wire.Section{sec}, fs)
	verified(t, a, r2)
	push(r2, wire.TypeRelease, y.Encode())
	eventually(t, "a to hold the rival", func() bool { return hd.Has(b.ID(h)) })
	// r1 pushes the pool entry: its pool is known, so the batch-of ask is
	// forgotten, and the credit entry kept under it is taken.
	push(r1, wire.TypePoolEntry, pe.Encode())
	mh := ce.Hash(ry)
	eventually(t, "a to take the credit entry kept under the batch-of ask", func() bool {
		_, ok := hd.CreditEntry(mh)
		return ok
	})
}

// lateLine is lateChain with hops hosts that join late, in a line: b
// connects to a, c to b, and so on. Each takes the new pool entry by
// asking the host before it back along the chain; since D282 a host does
// not pass on what it was answered, so each hop asks for the chain again.
// It returns when each late host held the new pool entry (0: not within
// d), in order along the line.
//
// Each late host connects through a proxy that delays every byte by
// delay each way, so a round trip costs 2×delay as between real hosts.
func lateLine(t *testing.T, n, hops int, delay, d time.Duration) []time.Duration {
	t.Helper()
	out, _ := lateLineWith(t, n, hops, delay, d, nil)
	return out
}

// lateLineWith is lateLine with the late hosts' Config edited by edit;
// it also returns the hosts, the first one first.
func lateLineWith(t *testing.T, n, hops int, delay, d time.Duration, edit func(*p2p.Config)) ([]time.Duration, []*tnode) {
	t.Helper()
	return lateLineEach(t, n, hops, delay, d, edit, nil)
}

// lateLineEach is lateLineWith with host a's Config also edited by editA.
func lateLineEach(t *testing.T, n, hops int, delay, d time.Duration, edit, editA func(*p2p.Config)) ([]time.Duration, []*tnode) {
	t.Helper()
	// Host a takes the whole chain from a raw peer at once: its inbox
	// holds it all, so none is dropped as full (ORANGE-079).
	roomy := func(c *p2p.Config) {
		c.QueueLimit = 1 << 14
		if editA != nil {
			editA(c)
		}
	}
	in := newItemNet(t, 1, roomy)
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
	tipCE := last[first+uint64(n)%run.PoolSize()]
	eventually(t, "a to take the chain", func() bool {
		hd, _ := a.n.Engine().Versions(in.id)
		_, ok := hd.CreditEntry(tipCE)
		return ok
	})
	line := []*tnode{a}
	for i := 0; i < hops; i++ {
		x, _ := chainNode(t, string(rune('b'+i)), testutil.OpenChainParams(), in.x, edit)
		to := line[len(line)-1].h.Addr()
		if delay > 0 {
			to = delayProxy(t, to, delay)
		}
		if err := x.h.Connect(to); err != nil {
			t.Fatal(err)
		}
		line = append(line, x)
	}
	for i, x := range line[1:] {
		linkedFor(t, in.sec, [2]*tnode{x, line[i]})
	}
	start := time.Now()
	push(wire.TypePoolEntry, tip)
	out := make([]time.Duration, hops)
	left := hops
	for time.Since(start) < d && left > 0 {
		for i, x := range line[1:] {
			if out[i] == 0 && holds(x, tipHash) {
				out[i] = time.Since(start)
				left--
			}
		}
		time.Sleep(time.Millisecond)
	}
	return out, line
}

// TestOrange075LateLine (ORANGE075=1) times lateLine for O75_CHAIN pool
// entries (default 50) and O75_HOPS late hosts (default 3).
func TestOrange075LateLine(t *testing.T) {
	if testing.Short() || envInt("ORANGE075", 0) == 0 {
		t.Skip("ORANGE-075 measurement: set ORANGE075=1")
	}
	n, hops := envInt("O75_CHAIN", 50), envInt("O75_HOPS", 3)
	delay := time.Duration(envInt("O75_DELAY_MS", 0)) * time.Millisecond
	out := lateLine(t, n, hops, delay, 120*time.Second)
	t.Logf("chain of %d behind, %d late hosts in a line, %v each way: each held the new pool entry after %v (0: not in 120 s)", n, hops, delay, out)
}

// proxyBytes counts the bytes every delayProxy hands on, both ways
// (ORANGE-079).
var proxyBytes atomic.Int64

// proxyTypes counts the frames and bytes every delayProxy hands on, by
// message type, both ways, and the credit and pool entries among them
// handed on again: the same body's end seen before (ORANGE-084).
var proxyTypes = struct {
	sync.Mutex
	n, b            map[uint16]int64
	again, againLen int64
	seen            map[string]bool
}{n: map[uint16]int64{}, b: map[uint16]int64{}, seen: map[string]bool{}}

// resetProxyTypes clears proxyTypes.
func resetProxyTypes() {
	proxyTypes.Lock()
	defer proxyTypes.Unlock()
	clear(proxyTypes.n)
	clear(proxyTypes.b)
	clear(proxyTypes.seen)
	proxyTypes.again, proxyTypes.againLen = 0, 0
}

// tallyFrames reads the frames out of a stream's bytes as they pass.
type tallyFrames struct{ buf []byte }

func (f *tallyFrames) add(b []byte) {
	f.buf = append(f.buf, b...)
	for len(f.buf) >= 7 {
		size := int(f.buf[0])<<24 | int(f.buf[1])<<16 | int(f.buf[2])<<8 | int(f.buf[3])
		if len(f.buf) < 4+size {
			return
		}
		ty := uint16(f.buf[5])<<8 | uint16(f.buf[6])
		proxyTypes.Lock()
		proxyTypes.n[ty]++
		proxyTypes.b[ty] += int64(4 + size)
		if ty == uint16(wire.TypeStatedItem) || ty == uint16(wire.TypeCreditEntry) || ty == uint16(wire.TypePoolEntry) {
			// The body's end: past the header, whose request id
			// differs from answer to answer.
			k := string(f.buf[4+size-min(size, 100) : 4+size])
			if proxyTypes.seen[k] {
				proxyTypes.again++
				proxyTypes.againLen += int64(4 + size)
			}
			proxyTypes.seen[k] = true
		}
		proxyTypes.Unlock()
		f.buf = f.buf[4+size:]
	}
}

// delayProxy listens on a free address and passes each connection to
// target, every read delivered delay later, each way. It returns its
// address.
func delayProxy(t *testing.T, target string, delay time.Duration) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	pipe := func(dst, src net.Conn) {
		type chunk struct {
			at time.Time
			b  []byte
		}
		ch := make(chan chunk, 4096)
		var tf tallyFrames
		go func() {
			defer close(ch)
			for {
				b := make([]byte, 32<<10)
				n, err := src.Read(b)
				proxyBytes.Add(int64(n))
				if n > 0 {
					tf.add(b[:n])
					ch <- chunk{time.Now().Add(delay), b[:n]}
				}
				if err != nil {
					return
				}
			}
		}()
		for c := range ch {
			time.Sleep(time.Until(c.at))
			if _, err := dst.Write(c.b); err != nil {
				break
			}
		}
		dst.Close()
		src.Close()
		io.Copy(io.Discard, src)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			u, err := net.Dial("tcp", target)
			if err != nil {
				c.Close()
				continue
			}
			go pipe(u, c)
			go pipe(c, u)
		}
	}()
	return ln.Addr().String()
}
