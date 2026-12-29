package p2p_test

import (
	"net"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
)

// A handshake that ends after a host has begun to stop must not add its
// peer: Run closes the peers it holds once, so a peer added after that is
// never closed and Run waits for it forever (ORANGE-061, found in a churn
// cluster run where a stopped node never came back).
func TestOrange061HandshakeDuringStop(t *testing.T) {
	a := startNode(t, "a", nil)
	b := startNode(t, "b", nil)

	release := make(chan struct{})
	var once sync.Once
	reached := make(chan struct{})
	defer p2p.SetBeforeRegister(func() {
		once.Do(func() { close(reached) })
		<-release
	})()

	go b.h.Connect(a.h.Addr())
	select {
	case <-reached:
	case <-time.After(10 * time.Second):
		t.Fatal("handshake never finished")
	}

	// Stop b while the handshake is held, and wait until b has closed its
	// listener, which it does in the same step as closing its peers.
	b.cancel()
	deadline := time.Now().Add(10 * time.Second)
	for {
		c, err := net.DialTimeout("tcp", b.h.Addr(), time.Second)
		if err != nil {
			break
		}
		c.Close()
		if time.Now().After(deadline) {
			t.Fatal("b never closed its listener")
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	close(release)

	select {
	case <-b.done:
	case <-time.After(10 * time.Second):
		a.stop() // lets b's stray peer end, so the test can clean up
		<-b.done
		t.Fatal("b did not stop: a peer added during its stop was never closed")
	}
}
