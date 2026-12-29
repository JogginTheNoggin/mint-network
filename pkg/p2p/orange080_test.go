package p2p_test

import (
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ctlProxy is a delayProxy whose delay can be changed, which can hold
// what it is handed (frozen), or cut every connection and stop taking
// new ones (ORANGE-080). It counts the bytes it hands on, also in
// proxyBytes.
type ctlProxy struct {
	addr   string
	delay  atomic.Int64 // nanoseconds, each way
	frozen atomic.Bool
	bytes  atomic.Int64
	ln     net.Listener
	mu     sync.Mutex
	conns  []net.Conn
}

func newCtlProxy(t *testing.T, target string, delay time.Duration) *ctlProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	c := &ctlProxy{addr: ln.Addr().String(), ln: ln}
	c.delay.Store(int64(delay))
	t.Cleanup(c.cut)
	pipe := func(dst, src net.Conn) {
		type chunk struct {
			at time.Time
			b  []byte
		}
		ch := make(chan chunk, 4096)
		go func() {
			defer close(ch)
			for {
				b := make([]byte, 32<<10)
				n, err := src.Read(b)
				if n > 0 {
					ch <- chunk{time.Now(), b[:n]}
				}
				if err != nil {
					return
				}
			}
		}()
		for k := range ch {
			time.Sleep(time.Until(k.at.Add(time.Duration(c.delay.Load()))))
			for c.frozen.Load() {
				time.Sleep(time.Millisecond)
			}
			c.bytes.Add(int64(len(k.b)))
			proxyBytes.Add(int64(len(k.b)))
			if _, err := dst.Write(k.b); err != nil {
				break
			}
		}
		dst.Close()
		src.Close()
	}
	go func() {
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			out, err := net.Dial("tcp", target)
			if err != nil {
				in.Close()
				continue
			}
			c.mu.Lock()
			c.conns = append(c.conns, in, out)
			c.mu.Unlock()
			go pipe(out, in)
			go pipe(in, out)
		}
	}()
	return c
}

// cut closes every connection through c and stops it taking new ones.
func (c *ctlProxy) cut() {
	c.ln.Close()
	c.mu.Lock()
	for _, x := range c.conns {
		x.Close()
	}
	c.mu.Unlock()
}

// busiest returns the proxy that has handed on the most bytes: the peer
// the late host walks the chain with.
func busiest(ps []*ctlProxy) *ctlProxy {
	b := ps[0]
	for _, p := range ps[1:] {
		if p.bytes.Load() > b.bytes.Load() {
			b = p
		}
	}
	return b
}

// TestOrange080Failover (ORANGE080=1): a late host, O80_PEERS (default 3)
// peers holding a chain of O80_CHAIN (default 1,000), 25 ms each way.
// O80_AT_MS (default 300) after the new entry is pushed, the peer it
// walks with (the busiest link) is, by O80_MODE: "none", left alone;
// "slow", slowed to O80_SLOW_MS each way (default 250); "freeze", made to
// hand on nothing more; "cut", disconnected.
func TestOrange080Failover(t *testing.T) {
	if testing.Short() || envInt("ORANGE080", 0) == 0 {
		t.Skip("ORANGE-080 measurement: set ORANGE080=1")
	}
	n, k := envInt("O80_CHAIN", 1000), envInt("O80_PEERS", 3)
	at := time.Duration(envInt("O80_AT_MS", 300)) * time.Millisecond
	slow := time.Duration(envInt("O80_SLOW_MS", 250)) * time.Millisecond
	mode := "none"
	switch envInt("O80_MODE", 0) {
	case 1:
		mode = "slow"
	case 2:
		mode = "freeze"
	case 3:
		mode = "cut"
	}
	var mu sync.Mutex
	var shares []int64
	act := func(ps []*ctlProxy) {
		time.Sleep(at)
		b := busiest(ps)
		mu.Lock()
		for _, p := range ps {
			shares = append(shares, p.bytes.Load())
		}
		mu.Unlock()
		switch mode {
		case "slow":
			b.delay.Store(int64(slow))
		case "freeze":
			b.frozen.Store(true)
		case "cut":
			b.cut()
		}
	}
	took, bytes := fanCatchupWith(t, n, k, 25*time.Millisecond, 60*time.Second, nil, act)
	mu.Lock()
	defer mu.Unlock()
	t.Logf("chain of %d, %d peers, %s at %v: took it after %v, %d bytes (0: not in 60 s); bytes by link at %v: %v", n, k, mode, at, took, bytes, at, shares)
}

// TestALateHostLeavesASlowPeerForAQuickerOne (ORANGE-080): the peer a
// late host walks a chain of 1,000 with slows to 250 ms each way after
// 300 ms while two others stay at 25 ms. The walk is handed on rather
// than kept with the slow peer (13.6 s before), and nothing is fetched
// twice over (2.5 MB before D292).
func TestALateHostLeavesASlowPeerForAQuickerOne(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a few seconds")
	}
	act := func(ps []*ctlProxy) {
		time.Sleep(300 * time.Millisecond)
		busiest(ps).delay.Store(int64(250 * time.Millisecond))
	}
	took, bytes := fanCatchupWith(t, 1000, 3, 25*time.Millisecond, 30*time.Second, nil, act)
	if took == 0 || took > 8*time.Second {
		t.Fatalf("took the chain after %v with the walking peer slowed (0: not in 30 s), want within 8 s", took)
	}
	// Under the race detector every step is slower and the hedge hands a
	// few more asks on (1.62-1.85 MB seen, ORANGE-081 P4): 2 MB there,
	// still well short of fetching the chain twice (2.5 MB before D292).
	bound := int64(1_600_000)
	if raceOn {
		bound = 2_000_000
	}
	if bytes > bound {
		t.Fatalf("fetched %d bytes, want the chain about once (at most %d)", bytes, bound)
	}
}

// TestALateHostLeavesAFrozenPeerForAnother (ORANGE-080): as above, but
// the walking peer stops handing on anything without leaving.
func TestALateHostLeavesAFrozenPeerForAnother(t *testing.T) {
	if testing.Short() {
		t.Skip("takes a few seconds")
	}
	act := func(ps []*ctlProxy) {
		time.Sleep(300 * time.Millisecond)
		busiest(ps).frozen.Store(true)
	}
	took, _ := fanCatchupWith(t, 1000, 3, 25*time.Millisecond, 30*time.Second, nil, act)
	if took == 0 || took > 5*time.Second {
		t.Fatalf("took the chain after %v with the walking peer frozen (0: not in 30 s), want within 5 s", took)
	}
}
