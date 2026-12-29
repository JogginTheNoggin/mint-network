package p2p_test

import (
	"bytes"
	"context"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

var P = testutil.P

var (
	exSeries = testutil.ExampleSeries()
	exKeys   = testutil.NewKeys(exSeries)
	exKey    = engine.PoolKey{Series: exSeries.ID(), Index: 1}
)

// tnode is a node and its host in a test.
type tnode struct {
	t      *testing.T
	name   string
	n      *node.Node
	h      *p2p.Host
	cancel context.CancelFunc
	done   chan struct{}
	log    *syncBuf
	key    engine.PoolKey

	mu     sync.Mutex
	events []node.Event
	// restarted is set once restart stopped this node and closed it.
	restarted bool
}

// restart stops tn's host, closes its node, calls between (when set) on
// the node's directory, and opens and runs the node again on that
// directory, with Config edited by edit.
func (tn *tnode) restart(edit func(*p2p.Config), between func(dir string)) *tnode {
	tn.t.Helper()
	dir := tn.n.Dir()
	tn.stop()
	if err := tn.n.Close(); err != nil {
		tn.t.Fatal(err)
	}
	tn.restarted = true
	if between != nil {
		between(dir)
	}
	n, err := node.Open(dir, node.Options{})
	if err != nil {
		tn.t.Fatal(err)
	}
	return runNode(tn.t, tn.name, n, tn.key, edit)
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// startNode opens a node that follows pool 1 of the example series and
// runs a host for it on a loopback port.
func startNode(t *testing.T, name string, edit func(*p2p.Config)) *tnode {
	t.Helper()
	return startNodeIn(t, name, exSeries, edit)
}

// startNodeIn is startNode for pool 1 of series s.
func startNodeIn(t *testing.T, name string, s *series.Series, edit func(*p2p.Config)) *tnode {
	t.Helper()
	id := s.ID()
	return startNodeWith(t, name, s, nodepolicy.Follow{Series: &id, Pools: []uint64{1}}, edit)
}

// startNodeWith is startNodeIn with the given follow rule; the node's key
// is still pool 1.
func startNodeWith(t *testing.T, name string, s *series.Series, follow nodepolicy.Follow, edit func(*p2p.Config)) *tnode {
	t.Helper()
	return startNodeInfo(t, name, nodepolicy.SeriesInfo{Params: s.Params()}, follow, edit)
}

// startNodeInfo is startNodeWith for the series node.json lists as info,
// such as a variable series with its issuer witness.
func startNodeInfo(t *testing.T, name string, info nodepolicy.SeriesInfo, follow nodepolicy.Follow, edit func(*p2p.Config)) *tnode {
	t.Helper()
	s, err := series.New(info.Params)
	if err != nil {
		t.Fatal(err)
	}
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{info}
	pol.Follow = []nodepolicy.Follow{follow}
	return startNodePolicy(t, name, pol, engine.PoolKey{Series: s.ID(), Index: 1}, edit)
}

// startNodePolicy starts a node on node policy pol (with its RPC off and
// no sync), keyed on pool key.
func startNodePolicy(t *testing.T, name string, pol nodepolicy.Policy, key engine.PoolKey, edit func(*p2p.Config)) *tnode {
	t.Helper()
	pol.RPC.Listen = "off"
	pol.NoSync = true
	dir := t.TempDir()
	if err := nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol); err != nil {
		t.Fatal(err)
	}
	n, err := node.Open(dir, node.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return runNode(t, name, n, key, edit)
}

// runNode runs a host for node n on a loopback port.
func runNode(t *testing.T, name string, n *node.Node, key engine.PoolKey, edit func(*p2p.Config)) *tnode {
	t.Helper()
	tn := &tnode{t: t, name: name, n: n, done: make(chan struct{}), log: &syncBuf{}, key: key}
	n.Observe(func(ev node.Event) {
		tn.mu.Lock()
		tn.events = append(tn.events, ev)
		tn.mu.Unlock()
	})
	addr := freeAddr(t)
	// Every test node is on loopback, so peers must be allowed to name it.
	cfg := p2p.Config{Listen: addr, Advertise: addr, AllowLocalPeers: true, CheckEvery: -1, ManageEvery: -1, PingEvery: -1,
		FollowTimeout: 500 * time.Millisecond, Log: tn.log}
	if edit != nil {
		edit(&cfg)
	}
	h, err := p2p.New(n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	tn.h = h
	ctx, cancel := context.WithCancel(context.Background())
	tn.cancel = cancel
	ready := make(chan struct{})
	go func() {
		defer close(tn.done)
		if err := h.Run(ctx, func() { close(ready) }); err != nil {
			t.Error(err)
			close(ready)
		}
	}()
	<-ready
	t.Cleanup(func() {
		if tn.restarted {
			return // stopped and closed by restart
		}
		tn.stop()
		n.Close()
		if t.Failed() {
			t.Logf("%s log:\n%s", name, tn.log)
		}
	})
	return tn
}

// freeAddr returns a loopback address with a port free a moment ago, so a
// node can advertise the address it listens on.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

func (tn *tnode) stop() {
	tn.cancel()
	<-tn.done
}

func (tn *tnode) connect(o *tnode) {
	tn.t.Helper()
	if err := tn.h.Connect(o.h.Addr()); err != nil {
		tn.t.Fatalf("%s → %s: %v", tn.name, o.name, err)
	}
}

// state is the pool's selected credit-path tip, which two converged
// nodes agree on.
func (tn *tnode) state() string {
	_, tip, err := tn.n.Engine().SelectedPoolTip(tn.key.Series, tn.key.Index)
	if err != nil {
		return err.Error()
	}
	return "tip " + tip.Short()
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSelfConnectionIsRefused(t *testing.T) {
	a := startNode(t, "a", nil)
	if err := a.h.Connect(a.h.Addr()); err == nil {
		t.Fatal("connected to self")
	}
	if len(a.h.Peers()) != 0 {
		t.Fatal("self listed as a peer")
	}
}

func TestPeersListed(t *testing.T) {
	a, b := startNode(t, "a", nil), startNode(t, "b", nil)
	a.connect(b)
	eventually(t, "both sides to list the peer", func() bool { return len(a.h.Peers()) == 1 && len(b.h.Peers()) == 1 })
	pa := a.h.Peers()[0]
	if pa.ID != b.h.ID().String() || !pa.Outbound || len(pa.Coverage) != 1 {
		t.Fatalf("peer info %+v", pa)
	}
	if b.h.Peers()[0].Outbound {
		t.Fatal("inbound peer listed as outbound")
	}
	// A second connection to the same node is refused or replaces the
	// first; either way one remains.
	b.h.Connect(a.h.Addr())
	time.Sleep(50 * time.Millisecond)
	eventually(t, "one connection", func() bool { return len(a.h.Peers()) == 1 && len(b.h.Peers()) == 1 })
}

func TestFromPolicy(t *testing.T) {
	pol := nodepolicy.Default()
	c := p2p.FromPolicy(pol)
	if c.Listen != nodepolicy.DefaultP2PListen || c.CheckEvery != 0 || c.ChunkSize != p2p.DefaultConfig().ChunkSize {
		t.Fatalf("defaults: %+v", c)
	}
	pol.P2P = nodepolicy.P2P{Listen: "off", Peers: []string{"x:1"}, ChunkSize: 7, CheckSeconds: -1}
	c = p2p.FromPolicy(pol)
	if c.Listen != "" || len(c.Peers) != 1 || c.ChunkSize != 7 || c.CheckEvery != time.Hour { // -1 cannot turn the check off (D153)
		t.Fatalf("set: %+v", c)
	}
	pol.P2P.CheckSeconds = 5
	if c := p2p.FromPolicy(pol); c.CheckEvery != 5*time.Second {
		t.Fatal(c.CheckEvery)
	}
	pol.P2P.Registries, pol.P2P.NoRelay, pol.P2P.HopLimit, pol.P2P.PingSeconds = []string{"r"}, true, 3, -1
	if c := p2p.FromPolicy(pol); len(c.Registries) != 1 || !c.NoRelay || c.HopLimit != 3 || c.PingEvery >= 0 {
		t.Fatalf("%+v", c)
	}
	// The parts limits (D339): defaults, and node.json's values in MiB
	// and KiB a second.
	if c := p2p.FromPolicy(pol); c.PartsPushed != 1<<30 || c.PartsMemory != 256<<20 || c.PartsMinRate != 16<<10 {
		t.Fatalf("parts defaults: %d %d %d", c.PartsPushed, c.PartsMemory, c.PartsMinRate)
	}
	pol.P2P.PartsPushedMiB, pol.P2P.PartsMemoryMiB, pol.P2P.PartsMinRateKiB = 128, 32, 2
	if c := p2p.FromPolicy(pol); c.PartsPushed != 128<<20 || c.PartsMemory != 32<<20 || c.PartsMinRate != 2<<10 {
		t.Fatalf("parts set: %d %d %d", c.PartsPushed, c.PartsMemory, c.PartsMinRate)
	}
	if c := p2p.FromPolicy(pol); c.TopK != 0 {
		t.Fatalf("top K on by default: %d", c.TopK)
	}
	pol.P2P.TopK = 8
	if c := p2p.FromPolicy(pol); c.TopK != 8 {
		t.Fatalf("top K set: %d", c.TopK)
	}
}

// Inbound connections cannot take the slots kept for peers the node dials
// itself (decision D75).
func TestInboundCannotFillOutboundSlots(t *testing.T) {
	a := startNode(t, "a", func(c *p2p.Config) { c.MaxPeers = 3; c.MaxOutbound = 1 })
	b, c, d, e := startNode(t, "b", nil), startNode(t, "c", nil), startNode(t, "d", nil), startNode(t, "e", nil)
	b.connect(a)
	c.connect(a)
	eventually(t, "two inbound peers", func() bool { return len(a.h.Peers()) == 2 })
	d.h.Connect(a.h.Addr())
	time.Sleep(100 * time.Millisecond)
	if n := len(a.h.Peers()); n != 2 {
		t.Fatalf("a third inbound connection was kept: %d peers", n)
	}
	a.connect(e)
	eventually(t, "the outbound slot to be used", func() bool { return len(a.h.Peers()) == 3 })
}

// A node with no pool in common is not a peer. It may stay connected as an
// unlisted node, as a wallet would, and is sent nothing; with no room for
// unlisted nodes it is disconnected.
func TestUnlistedConnections(t *testing.T) {
	t.Parallel()
	other := testutil.MustSeries(testutil.WithCredits(testutil.ExampleParams(), 16))
	cov := []wire.Section{wire.SeriesSection(hash.Zero, other.ID())}

	a := startNode(t, "a", nil)
	r := dialRaw(t, a, cov)
	eventually(t, "the follow request to time out", func() bool {
		ps := a.h.Peers()
		return len(ps) == 1 && len(ps[0].Categories) == 0
	})
	// A pending transaction a takes goes to its peers (type 10), never to
	// the unlisted node.
	_, err := a.n.HandleTx(exKeys.Claim(4, P("alice", 100)), engine.Local)
	must(t, err)
	if _, _, err := r.readUntil(time.Now().Add(300 * time.Millisecond)); err == nil {
		t.Fatal("an unlisted node was forwarded to")
	}

	b := startNode(t, "b", func(c *p2p.Config) { c.UnlistedConns = -1 })
	dialRaw(t, b, cov).expectClosed()
}
