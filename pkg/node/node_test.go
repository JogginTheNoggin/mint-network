package node_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

var P = testutil.P

type fixture struct {
	t   *testing.T
	dir string
	s   *series.Series
	k   *testutil.Keys
	key engine.PoolKey
}

// newFixture writes a node policy that knows the example series and
// follows pool 1 (serials 4 to 7).
func newFixture(t *testing.T, edit ...func(*nodepolicy.Policy)) *fixture {
	t.Helper()
	s := testutil.ExampleSeries()
	id := s.ID()
	p := nodepolicy.Default()
	p.Series = []nodepolicy.SeriesInfo{{Params: s.Params()}}
	p.Follow = []nodepolicy.Follow{{Series: &id, Pools: []uint64{1}}}
	p.RPC.Listen = "off"
	for _, f := range edit {
		f(&p)
	}
	dir := t.TempDir()
	if err := nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), p); err != nil {
		t.Fatal(err)
	}
	return &fixture{t: t, dir: dir, s: s, k: testutil.NewKeys(s), key: engine.PoolKey{Series: id, Index: 1}}
}

func (f *fixture) open() *node.Node {
	f.t.Helper()
	n, err := node.Open(f.dir, node.Options{})
	if err != nil {
		f.t.Fatal(err)
	}
	return n
}

func TestSecondNodeOnSameDirIsRefused(t *testing.T) {
	f := newFixture(t)
	n := f.open()
	defer n.Close()
	if _, err := node.Open(f.dir, node.Options{}); !errors.Is(err, nodepolicy.ErrLocked) {
		t.Fatalf("err = %v", err)
	}
}

func TestClosedNode(t *testing.T) {
	f := newFixture(t)
	n := f.open()
	n.Close()
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := n.HandleTx(f.k.Claim(4, P("a", 100)), engine.Local); !errors.Is(err, node.ErrClosed) {
		t.Fatalf("err = %v", err)
	}
	if _, _, err := n.BuildCredit(context.Background(), f.s.ID(), 4, 0); !errors.Is(err, node.ErrClosed) {
		t.Fatalf("credit build: err = %v", err)
	}
	// The lock is released: the directory opens again.
	f.open().Close()
}

func TestRefusedItemsAreNotStored(t *testing.T) {
	f := newFixture(t)
	n := f.open()
	defer func() { n.Close() }()
	c := f.k.Claim(4, P("alice", 100))
	n.HandleTx(c, engine.Local)
	if _, err := n.HandleTx(c, engine.Pushed); err == nil {
		t.Fatal("second copy kept")
	}
	// Serial 0 is in pool 0, which is not followed.
	if _, err := n.HandleTx(f.k.Claim(0, P("alice", 100)), engine.Pushed); !errors.Is(err, engine.ErrNotFollowed) {
		t.Fatalf("err = %v", err)
	}
	// The one kept is held per credit and written to the pending log
	// (CO-12b, D617); there are no pool logs (CO-12d, D621).
	if got := n.Engine().CreditPendingTotal(); got != 1 {
		t.Fatalf("%d held per credit", got)
	}
	if _, err := os.Stat(filepath.Join(f.dir, "pools")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a pools directory was made: %v", err)
	}
	n.Close()
	n = f.open()
	if got := n.Engine().CreditPendingTotal(); got != 1 {
		t.Fatalf("%d held per credit after a restart, want the one kept", got)
	}
}

func TestFollowRules(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(p *nodepolicy.Policy)
		pools int
	}{
		{"whole series", func(p *nodepolicy.Policy) { p.Follow[0].Pools = nil }, 2},
		{"one credit", func(p *nodepolicy.Policy) { p.Follow[0].Pools, p.Follow[0].Credits = nil, []uint64{2} }, 1},
		{"unknown series", func(p *nodepolicy.Policy) { h := hash.Hash{1}; p.Follow[0].Series = &h }, 0},
		{"series not accepted", func(p *nodepolicy.Policy) { p.Issuers.Any = false }, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t, c.edit)
			var log bytes.Buffer
			n, err := node.Open(f.dir, node.Options{Log: &log})
			if err != nil {
				t.Fatal(err)
			}
			defer n.Close()
			if got := len(n.Engine().FollowedPools()); got != c.pools {
				t.Fatalf("%d pools followed, want %d (log %q)", got, c.pools, log.String())
			}
		})
	}
}

func TestBadFollowRule(t *testing.T) {
	f := newFixture(t, func(p *nodepolicy.Policy) { p.Follow[0].Pools = []uint64{9} })
	if _, err := node.Open(f.dir, node.Options{}); !errors.Is(err, nodepolicy.ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	// The failed open released the lock.
	p, _ := nodepolicy.Load(filepath.Join(f.dir, nodepolicy.FileName))
	p.Follow[0].Pools = []uint64{1}
	nodepolicy.Save(filepath.Join(f.dir, nodepolicy.FileName), p)
	f.open().Close()
}

func TestMissingPolicy(t *testing.T) {
	if _, err := node.Open(t.TempDir(), node.Options{}); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v", err)
	}
}

// CO-12d (D621, D596): a data directory an older build left, holding a
// pool log beside the credit path's logs, starts with the same credit
// state, and the pool log is neither read nor changed. Nothing in it is
// converted.
func TestCO12dAnOldPoolLogIsNotRead(t *testing.T) {
	f := newFixture(t)
	n := f.open()
	c4 := f.k.Claim(4, P("alice", 100))
	if _, err := n.HandleTx(c4, engine.Local); err != nil {
		t.Fatal(err)
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(f.dir, "pools", f.s.ID().String())
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dir, "1.log")
	junk := []byte("a pool log an older build wrote, not read since CO-12d")
	if err := os.WriteFile(old, junk, 0o600); err != nil {
		t.Fatal(err)
	}
	n = f.open()
	pending := n.Engine().CreditPending(f.s.ID(), c4.Credit)
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].TID != c4.TID(f.s.Hash()) {
		t.Fatalf("held per credit after the start: %v", pending)
	}
	if b, err := os.ReadFile(old); err != nil || !bytes.Equal(b, junk) {
		t.Fatalf("the old pool log changed: %q %v", b, err)
	}
}
