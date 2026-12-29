package p2p_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// red217Params is an open explicit chain whose batches may hold up to
// 8,192 pools of one credit.
func red217Params() series.Params {
	p := testutil.OpenChainParams()
	p.PoolSize, p.MaxPools = 1, 8192
	return p
}

// red217Open opens, with no host yet, a node on policy pol (RPC off, no
// sync).
func red217Open(t *testing.T, pol nodepolicy.Policy) *node.Node {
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
	return n
}

// RED-217 (D427, D428), Red's test to keep, through a node and its host:
// the node follows batches 0 and 1 by number, 2,047 pools each (4,094).
// The issuer's rival chain, batch 0 of 4,000 pools and batch 1 of 2,049
// (each within its rule's old most), is taken in and selected. The node
// then follows batch 0 only, at most 4,096 pools, and a host built on the
// engine starts. Before, the node followed 6,049 pools and p2p.New
// refused to start.
func TestRED217HostStartsAfterABatchGrewOnASwitch(t *testing.T) {
	p := red217Params()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 2047 })
	rs := testutil.MustSeries(p)
	var y []series.Release
	for _, n := range []uint64{4000, 2049} {
		b, err := rs.NextBatch(n, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(rs, b, "issuer")
		if _, err := rs.AddRelease(r); err != nil {
			t.Fatal(err)
		}
		y = append(y, r)
	}
	base := testutil.MustSeries(p)
	id := base.ID()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x}}
	pol.Follow = []nodepolicy.Follow{{Series: &id, Batches: []uint64{0, 1}}}
	if err := pol.Validate(); err != nil {
		t.Fatal(err)
	}
	n := red217Open(t, pol)
	eng := n.Engine()
	if got := eng.FollowedCount(); got != 4094 {
		t.Fatalf("followed %d pools before the switch, want 4,094", got)
	}
	hd, ok := eng.Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	for i, r := range y {
		if _, err := hd.AddRelease(r); err != nil {
			t.Fatalf("rival batch %d: %v", i, err)
		}
	}
	h := base.Hash()
	tip := y[1].Batch.ID(h)
	start := uint64(0)
	for i := 0; hd.Tip() != tip; i++ {
		if i == 40 {
			t.Fatal("forty batch layers did not select the rival")
		}
		l, ok := layer.GrindLeveled(h, layer.LevelBatch, tip, start, base.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		start = l.Nonce + 1
		if counted, _, err := hd.AddBatchLayer(l); err != nil || !counted {
			t.Fatalf("batch layer %d: %v %v", i, counted, err)
		}
	}
	if got := eng.FollowedCount(); got > engine.MaxSections || got != 4000 {
		t.Fatalf("followed %d pools after the switch, want batch 0's 4,000", got)
	}
	if nf := eng.BatchesNotFollowed(); len(nf) != 1 || nf[0].Batch != 1 || nf[0].Pools != 2049 {
		t.Fatalf("batches not followed %+v, want batch 1 of 2,049 pools", nf)
	}
	a := runNode(t, "a", n, engine.PoolKey{Series: id, Index: 1}, nil)
	if c := len(a.h.Coverage()); c == 0 || c > engine.MaxSections {
		t.Fatalf("coverage of %d sections", c)
	}
	if strings.Contains(a.log.String(), "not announced") {
		t.Fatal("coverage trimmed although the budget kept the follows within it")
	}
}

// RED-217 (D428): a host whose engine follows more separate pools than a
// node announces (here 4,200 pools of a series of 4,201, followed past
// the follow list's check) starts, announces the first 4,096 sections and
// logs once what it did not announce. Every pool is still followed and
// indexed, so the regular check's sweep still weighs a pool that was cut
// (C44, D417).
func TestRED217HostTrimsCoverageAndSweepsTheCut(t *testing.T) {
	p := red217Params()
	// The pools cut are the last by index, batch 1's: the sweep takes
	// the held versions in turn, so it comes to them in its first round.
	x := testutil.ChainReleases(p, 3, func(k uint64) uint64 { return []uint64{4096, 104, 1}[k] })
	run := testutil.MustSeries(p)
	for _, r := range x {
		if _, err := run.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	id := run.ID()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: x}}
	pol.Follow = []nodepolicy.Follow{{Series: &id, Pools: []uint64{1}}}
	n := red217Open(t, pol)
	eng := n.Engine()
	for k := uint64(0); k < 4200; k++ {
		if err := eng.FollowPool(id, k); err != nil {
			t.Fatal(err)
		}
	}
	a := runNode(t, "a", n, engine.PoolKey{Series: id, Index: 1}, func(c *p2p.Config) {
		c.CheckEvery = 20 * time.Millisecond
		c.AskPace = 1 << 16
	})
	cov := a.h.Coverage()
	if len(cov) != engine.MaxSections {
		t.Fatalf("coverage of %d sections, want %d", len(cov), engine.MaxSections)
	}
	if log := a.log.String(); strings.Count(log, "not announced") != 1 || !strings.Contains(log, "cut_pools=104") {
		t.Fatalf("want one log line naming the 104 pools cut:\n%s", log)
	}
	if got := a.h.IndexedPools(); got != 4200 {
		t.Fatalf("%d pools indexed, want all 4,200 followed", got)
	}
	kept := map[hash.Hash]bool{}
	for _, c := range cov {
		kept[c.Pool] = true
	}
	cut := map[hash.Hash]bool{}
	for k := uint64(0); k < 4200; k++ {
		if pid := run.PoolID(k); !kept[pid] {
			if !eng.Follows(engine.PoolKey{Series: id, Index: k}) {
				t.Fatalf("pool %d was cut from what is followed", k)
			}
			cut[pid] = true
		}
	}
	if len(cut) != 104 {
		t.Fatalf("%d pools cut, want 104", len(cut))
	}
	sec := wire.SeriesSection(p.Issuer, id)
	// Read with one long deadline, never a short one (verified's 20 ms
	// reads can cut a frame of the host's 4,096 follow requests), and
	// answer the follow requests and pings here, so a verifies the peer.
	r := dialRawWith(t, a, []wire.Section{sec}, feats11)
	r.silent = true
	until := time.Now().Add(60 * time.Second)
	for time.Now().Before(until) {
		m, _, err := r.readUntil(until)
		if err == nil && (m.Type == wire.TypeFollowReq || m.Type == wire.TypePing) {
			ty, body := wire.TypeFollowYes, wire.FollowReply{}.EncodeFor(r.disc5)
			if m.Type == wire.TypePing {
				ty, body = wire.TypePong, wire.PongReply{}.Encode()
			}
			r.write(wire.Message{Header: wire.Header{Type: ty, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: body})
			continue
		}
		if err != nil || m.Type != wire.TypeWeightAsk {
			continue
		}
		wa, err := wire.DecodeWeightAsk(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		if cut[wa.Pool] {
			return
		}
		// Answered, so the asks go on (at most 16 are open to a peer).
		rep := wire.WeightReply{Status: wire.WeightNotHeld, Pool: wa.Pool}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeWeightReply, Section: m.Section, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast}, Body: rep.Encode()})
	}
	t.Fatal("the regular check's sweep never weighed a pool cut from the coverage")
}
