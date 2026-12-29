package rpc_test

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// chainFixture is a node running batches 0 and 1 (x) of an open explicit
// chain, following every pool, with a rival chain y forking at the root.
type chainFixture struct {
	*fixture
	x, y []series.Release
}

func newChainFixture(t *testing.T) *chainFixture {
	t.Helper()
	p := testutil.OpenChainParams()
	cf := &chainFixture{
		x: testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 }),
		y: testutil.ChainReleases(p, 2, func(uint64) uint64 { return 2 }),
	}
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range cf.x {
		if _, err := s.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	id := s.ID()
	dir := t.TempDir()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: cf.x}}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	pol.RPC.Listen = "off"
	if err := nodepolicy.Save(filepath.Join(dir, nodepolicy.FileName), pol); err != nil {
		t.Fatal(err)
	}
	n, err := node.Open(dir, node.Options{})
	if err != nil {
		t.Fatal(err)
	}
	tok, err := rpc.LoadOrCreateToken(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rpc.NewHandler(n, tok))
	cf.fixture = &fixture{t: t, dir: dir, s: s, k: testutil.NewKeys(s), n: n, srv: srv,
		c: rpc.NewClient(strings.TrimPrefix(srv.URL, "http://"), tok)}
	t.Cleanup(func() { srv.Close(); n.Close() })
	return cf
}

func (cf *chainFixture) bid(r series.Release) hash.Hash { return r.Batch.ID(cf.s.Hash()) }

// S8-10 (D383): the chain read lists the selected batch chain with each
// version's weights, and the versions read every held version of a
// batch, the selected one and its rivals; a batch layer shows in the
// version's layers and from(batch), and the layers read at the batch
// level pages it (D385).
func TestS810BatchVersionsAndChainReads(t *testing.T) {
	cf := newChainFixture(t)
	id := cf.s.ID()
	ch, err := cf.c.BatchChain(id, 0, 0)
	if err != nil || !ch.Weighed || ch.More || len(ch.Versions) != 2 {
		t.Fatalf("chain: %+v %v", ch, err)
	}
	for i, v := range ch.Versions {
		if v.ID != cf.bid(cf.x[i]) || !v.Selected || v.Release == nil || v.Weight == nil || v.From == nil || v.Batch != uint64(i) {
			t.Fatalf("chain version %d: %+v", i, v)
		}
	}
	if ch.Versions[1].Previous != ch.Versions[0].ID {
		t.Fatal("batch 1 does not name batch 0 as its previous")
	}
	if page, err := cf.c.BatchChain(id, 0, 1); err != nil || len(page.Versions) != 1 || !page.More {
		t.Fatalf("chain page: %+v %v", page, err)
	}

	for _, r := range cf.y {
		if res, err := cf.n.AddRelease(r); err != nil || !res.Rival {
			t.Fatalf("rival batch %d: %+v %v", r.Batch.Serial, res, err)
		}
	}
	vs, err := cf.c.BatchVersions(id, 0, 2)
	if err != nil || !vs.Weighed || len(vs.Batches) != 2 {
		t.Fatalf("versions: %+v %v", vs, err)
	}
	for k, b := range vs.Batches {
		if b.Batch != uint64(k) || len(b.Versions) != 2 {
			t.Fatalf("batch %d versions: %+v", k, b)
		}
		got := map[hash.Hash]bool{}
		for _, v := range b.Versions {
			got[v.ID] = v.Selected
		}
		if sel, ok := got[cf.bid(cf.x[k])]; !ok || !sel {
			t.Fatalf("batch %d: the running version is not listed selected: %v", k, got)
		}
		if sel, ok := got[cf.bid(cf.y[k])]; !ok || sel {
			t.Fatalf("batch %d: the rival is not listed as a rival: %v", k, got)
		}
	}

	// A batch layer on the running batch 1.
	target := cf.bid(cf.x[1])
	l, ok := layer.GrindLeveled(cf.s.Hash(), layer.LevelBatch, target, 0, cf.s.MinLayerStrength(), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	if res, err := cf.n.AddBatchLayer(id, l); err != nil || !res.Counted {
		t.Fatalf("batch layer: %+v %v", res, err)
	}
	vs, err = cf.c.BatchVersions(id, 1, 1)
	if err != nil || len(vs.Batches) != 1 {
		t.Fatalf("versions of batch 1: %+v %v", vs, err)
	}
	for _, v := range vs.Batches[0].Versions {
		if v.ID != target {
			continue
		}
		if v.LayerCount != 1 || v.Layers.IsZero() || v.Weight.Cmp(v.Layers.Add(*v.Pools)) != 0 || v.Weight.Greater(*v.From) {
			t.Fatalf("weighed version: %+v", v)
		}
	}
	ll, err := cf.c.LevelLayers(id, engine.LevelBatch, target, 0, 0, 0)
	if err != nil || !ll.Held || ll.Count != 1 || len(ll.Nonces) != 1 || ll.Nonces[0] != l.Nonce || ll.More || ll.Weight.IsZero() || ll.Pool != nil {
		t.Fatalf("batch layers: %+v %v", ll, err)
	}
	if ll, err := cf.c.LevelLayers(id, engine.LevelBatch, hash.Hash{9}, 0, 0, 0); err != nil || ll.Held || ll.Count != 0 || len(ll.Nonces) != 0 {
		t.Fatalf("layers of a batch not held: %+v %v", ll, err)
	}
	// A batch past the chain has no versions.
	if vs, err := cf.c.BatchVersions(id, 5, 1); err != nil || len(vs.Batches) != 1 || len(vs.Batches[0].Versions) != 0 {
		t.Fatalf("batch 5: %+v %v", vs, err)
	}
}

// S8-10 (D384, D385): the pool history read pages a pool's selected
// history with each pool entry's weights and the credit entries it lists,
// the heads at the tip and the rival tips; the layers read pages the
// layers on one pool entry. The view-only token reads all four reads.
func TestS810PoolHistoryAndLevelLayers(t *testing.T) {
	cf := newChainFixture(t)
	id := cf.s.ID()
	ph, err := cf.c.PoolHistory(id, 0, rpc.PoolHistoryQuery{Heads: 4})
	if err != nil || ph.Height != 0 || ph.Tip != ph.Root || !ph.OnPath || len(ph.Entries) != 0 || len(ph.Heads) != 4 {
		t.Fatalf("empty pool: %+v %v", ph, err)
	}
	for _, hd := range ph.Heads {
		if !hd.Root {
			t.Fatalf("a credit with nothing held has a head: %+v", hd)
		}
	}

	claim := cf.k.Claim(1, testutil.P("alice", cf.s.Supply()))
	if _, err := cf.c.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	ce, err := cf.c.BuildCredit(id, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	pe, err := cf.c.BuildPool(id, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	ph, err = cf.c.PoolHistory(id, 0, rpc.PoolHistoryQuery{Heads: 4, Rivals: 4})
	if err != nil || ph.Height != 1 || ph.Tip != pe.Hash || ph.More || !ph.OnPath || len(ph.Entries) != 1 || len(ph.Rivals) != 0 {
		t.Fatalf("pool history: %+v %v", ph, err)
	}
	e := ph.Entries[0]
	if e.Hash != pe.Hash || e.Previous != ph.Root || len(e.Credits) != 1 || e.Credits[0].Hash != ce.Hash ||
		e.Credits[0].Serial != 1 || e.Credits[0].Txs != 1 || e.Own.IsZero() || e.Weight.Cmp(ph.Weight) != 0 {
		t.Fatalf("pool entry: %+v", e)
	}
	for _, hd := range ph.Heads {
		if (hd.Serial == 1) == hd.Root || (hd.Serial == 1 && hd.Head != ce.Hash) {
			t.Fatalf("head: %+v", hd)
		}
	}
	if page, err := cf.c.PoolHistory(id, 0, rpc.PoolHistoryQuery{After: pe.Hash}); err != nil || !page.OnPath || len(page.Entries) != 0 || page.More {
		t.Fatalf("after the tip: %+v %v", page, err)
	}
	if page, err := cf.c.PoolHistory(id, 0, rpc.PoolHistoryQuery{After: hash.Hash{7}}); err != nil || page.OnPath || len(page.Entries) != 0 {
		t.Fatalf("after a pool entry not held: %+v %v", page, err)
	}
	if page, err := cf.c.PoolHistory(id, 0, rpc.PoolHistoryQuery{Heads: 2, HeadsFrom: 1}); err != nil || len(page.Heads) != 2 || page.Heads[0].Serial != 1 || page.Heads[1].Serial != 2 {
		t.Fatalf("heads from 1: %+v %v", page, err)
	}

	// Layers on the pool entry.
	ll, err := cf.c.LevelLayers(id, engine.LevelPoolEntry, pe.Hash, 0, 0, 0)
	if err != nil || !ll.Held || ll.Count != 0 || ll.Pool == nil || *ll.Pool != 0 {
		t.Fatalf("no layers yet: %+v %v", ll, err)
	}
	// Two layers from disjoint nonce ranges, so they differ; the reply
	// carries no layer bytes since CO-12d (S23), so the nonces are read
	// back from the layer list.
	for _, start := range []uint64{0, 1 << 22} {
		if _, err := cf.c.WorkLeveled(rpc.LeveledWorkRequest{Series: id, Pool: 0, Level: engine.LevelPoolEntry, Target: pe.Hash, Start: start, Tries: 1 << 22}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := cf.c.LevelLayers(id, engine.LevelPoolEntry, pe.Hash, 0, 0, 2)
	if err != nil || len(all.Nonces) != 2 || all.Nonces[0] == all.Nonces[1] {
		t.Fatalf("two layers: %+v %v", all, err)
	}
	nonces := all.Nonces
	ll, err = cf.c.LevelLayers(id, engine.LevelPoolEntry, pe.Hash, 0, 0, 1)
	if err != nil || ll.Count != 2 || len(ll.Nonces) != 1 || ll.Nonces[0] != nonces[0] || !ll.More || ll.Weight.IsZero() {
		t.Fatalf("layers page 1: %+v %v", ll, err)
	}
	if ll, err = cf.c.LevelLayers(id, engine.LevelPoolEntry, pe.Hash, 0, 1, 1); err != nil || len(ll.Nonces) != 1 || ll.Nonces[0] != nonces[1] || ll.More {
		t.Fatalf("layers page 2: %+v %v", ll, err)
	}
	ph2, err := cf.c.PoolHistory(id, 0, rpc.PoolHistoryQuery{})
	if err != nil || ph2.Entries[0].Layers != 2 || !ph2.Entries[0].Own.Greater(e.Own) {
		t.Fatalf("layers not in own(p): %+v %v", ph2, err)
	}

	// The view-only token reads them.
	tok, _ := rpc.LoadOrCreateToken(cf.dir)
	h := rpc.NewHandler(cf.n, tok)
	h.SetViewToken(strings.Repeat("7", 64))
	srv := httptest.NewServer(h)
	defer srv.Close()
	v := rpc.NewClient(strings.TrimPrefix(srv.URL, "http://"), strings.Repeat("7", 64))
	if _, err := v.BatchChain(id, 0, 0); err != nil {
		t.Fatalf("view chain: %v", err)
	}
	if _, err := v.BatchVersions(id, 0, 1); err != nil {
		t.Fatalf("view versions: %v", err)
	}
	if _, err := v.PoolHistory(id, 0, rpc.PoolHistoryQuery{}); err != nil {
		t.Fatalf("view pool history: %v", err)
	}
	if _, err := v.LevelLayers(id, engine.LevelPoolEntry, pe.Hash, 0, 0, 0); err != nil {
		t.Fatalf("view layers: %v", err)
	}
}

// S8-10 (D383): on a series with one version of each batch the reads
// list each batch once, selected and unweighed, with its batch body; no
// batch layers are counted there.
func TestS810ReadsOfASeriesWithOneVersionPerBatch(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	ch, err := f.c.BatchChain(id, 0, 0)
	if err != nil || ch.Weighed || len(ch.Versions) == 0 {
		t.Fatalf("chain: %+v %v", ch, err)
	}
	v := ch.Versions[0]
	if !v.Selected || v.Weight != nil || (v.Release == nil) == (v.BatchBody == nil) {
		t.Fatalf("one version: %+v", v)
	}
	vs, err := f.c.BatchVersions(id, 0, 1)
	if err != nil || vs.Weighed || len(vs.Batches[0].Versions) != 1 || vs.Batches[0].Versions[0].ID != v.ID {
		t.Fatalf("versions: %+v %v", vs, err)
	}
	if ll, err := f.c.LevelLayers(id, engine.LevelBatch, v.ID, 0, 0, 0); err != nil || ll.Count != 0 {
		t.Fatalf("batch layers: %+v %v", ll, err)
	}
	if ph, err := f.c.PoolHistory(id, 1, rpc.PoolHistoryQuery{}); err != nil || ph.PoolID != f.s.PoolID(1) || ph.Height != 0 {
		t.Fatalf("pool history: %+v %v", ph, err)
	}
	if _, err := f.c.PoolHistory(id, 0, rpc.PoolHistoryQuery{}); code(err) != rpc.CodeNotFound {
		t.Fatalf("a pool not followed: %v", err)
	}
}

// S8-10, RK13.2: every input of the batch, pool history and layers reads
// is bounded, and bad input is refused with a reply, never a panic.
func TestS810BatchAndHistoryReadsAreBounded(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	q := "series=" + id.String()
	tg := "&target=" + hash.Hash{1}.String()
	for _, path := range []string{
		"/v1/batches?series=zz",
		"/v1/batches?" + q + "&from=x",
		"/v1/batches?" + q + "&limit=0",
		"/v1/batches?" + q + "&limit=257",
		"/v1/batch/versions?" + q,
		"/v1/batch/versions?" + q + "&batch=-1",
		"/v1/batch/versions?" + q + "&batch=0&count=101",
		"/v1/batch/versions?" + q + "&batch=0&count=0",
		"/v1/pool/history?" + q,
		"/v1/pool/history?" + q + "&pool=1099511627776",
		"/v1/pool/history?" + q + "&pool=1&after=zz",
		"/v1/pool/history?" + q + "&pool=1&limit=257",
		"/v1/pool/history?" + q + "&pool=1&rivals=33",
		"/v1/pool/history?" + q + "&pool=1&heads=1025",
		"/v1/pool/history?" + q + "&pool=1&heads=1&heads_from=4",
		"/v1/pool/history?" + q + "&pool=1&heads=1&heads_from=18446744073709551615",
		"/v1/layers/level?" + q + tg,
		"/v1/layers/level?" + q + tg + "&level=heaviest",
		"/v1/layers/level?" + q + "&level=batch",
		"/v1/layers/level?" + q + tg + "&level=pool-entry",
		"/v1/layers/level?" + q + tg + "&level=tx&pool=1099511627776",
		"/v1/layers/level?" + q + tg + "&level=batch&from=-1",
		"/v1/layers/level?" + q + tg + "&level=batch&limit=4097",
	} {
		if st := raw(t, f, "GET", path, tok, ""); st != 400 {
			t.Errorf("%s: %d", path, st)
		}
	}
	if _, err := f.c.BatchChain(hash.Hash{3}, 0, 0); code(err) != rpc.CodeNotFound {
		t.Fatalf("unknown series: %v", err)
	}
	if _, err := f.c.LevelLayers(hash.Hash{3}, engine.LevelBatch, hash.Hash{1}, 0, 0, 0); code(err) != rpc.CodeNotFound {
		t.Fatalf("unknown series, layers: %v", err)
	}
	if ll, err := f.c.LevelLayers(id, "tx", hash.Hash{1}, 1, 0, 0); err != nil || ll.Level != engine.LevelTransaction || ll.Held {
		t.Fatalf("tx: %+v %v", ll, err)
	}
}
