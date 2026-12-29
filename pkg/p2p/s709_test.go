package p2p_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/registry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// writeRegistry writes, in dir, a registry naming batches.json and that
// batch file listing rs, and returns the registry's path.
func writeRegistry(t *testing.T, dir string, rs []series.Release) string {
	t.Helper()
	reg, err := registry.EncodeWithBatches(nil, "batches.json")
	if err != nil {
		t.Fatal(err)
	}
	b, err := registry.EncodeBatches(rs)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "registry.json")
	if err := os.WriteFile(path, reg, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "batches.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// badRelease is r signed by a key that is not the issuer's.
func badRelease(t *testing.T, p series.Params, before []series.Release, r series.Release) series.Release {
	t.Helper()
	s, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range before {
		if _, err := s.AddRelease(b); err != nil {
			t.Fatal(err)
		}
	}
	return testutil.SignBatch(s, r.Batch, "mallory")
}

// S7-09 (G18.1, D354): with batch_sources.registry on, a node reads the
// batch file its registry names and takes the batches it lacks, each
// checked in full as one from a peer: a release that does not check is
// refused and the file's other releases are still taken. With it off,
// nothing is read. A registry that is offline or lists only bad releases
// changes nothing the node takes from peers.
func TestS709RegistryBatchesAreCheckedAndTaken(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 4, func(uint64) uint64 { return 1 })
	bad := badRelease(t, p, x[:2], x[2])
	dir := t.TempDir()
	reg := writeRegistry(t, dir, []series.Release{x[3], bad, x[2]})

	a, s := chainNode(t, "a", p, x[:2], func(c *p2p.Config) {
		c.Registries, c.RegistryBatches = []string{reg}, true
	})
	id := s.ID()
	res := a.h.LoadBatches(context.Background())
	if res.Locations != 1 || res.Taken != 2 || res.Bad != 1 || batches(a, id) != 4 {
		t.Fatalf("registry on: %+v, %d batches", res, batches(a, id))
	}
	// Read again: everything held, nothing checked again.
	if res := a.h.LoadBatches(context.Background()); res.Taken != 0 || res.Bad != 0 {
		t.Fatalf("read again: %+v", res)
	}

	// Off: the same registry gives nothing.
	off, _ := chainNode(t, "off", p, x[:2], func(c *p2p.Config) { c.Registries = []string{reg} })
	if res := off.h.LoadBatches(context.Background()); res.Locations != 0 || batches(off, id) != 2 {
		t.Fatalf("registry off: %+v, %d batches", res, batches(off, id))
	}

	// Offline, then lying: nothing taken, and a peer's release still is.
	lying := t.TempDir()
	missing := filepath.Join(lying, "gone.json")
	liar := writeRegistry(t, lying, []series.Release{bad})
	b, _ := chainNode(t, "b", p, x[:2], func(c *p2p.Config) {
		c.Registries, c.RegistryBatches = []string{missing, liar}, true
	})
	if res := b.h.LoadBatches(context.Background()); res.Taken != 0 || res.Bad != 1 || batches(b, id) != 2 {
		t.Fatalf("offline and lying registries: %+v", res)
	}
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, b, []wire.Section{sec}, feats8)
	verified(t, b, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: x[2].Encode()})
	eventually(t, "b to take batch 2 from its peer", func() bool { return batches(b, id) == 3 })
}

// S7-09, Black's amendment to S7-02 (R55 D, R59 D): an outside batch is
// never preferred to a version from peers. A rival version of batch 1
// read from a registry is held in the batch versions and weighed there,
// and the node ends selecting what a twin node selects when a peer sends
// it the same rival.
func TestS709AnOutsideRivalIsWeighedAsAPeersIs(t *testing.T) {
	p := testutil.OpenChainParams()
	p.MaxPools = 3
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, 2)
	rival := vs[1]
	reg := writeRegistry(t, t.TempDir(), []series.Release{rival})

	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		c.Registries, c.RegistryBatches = []string{reg}, true
	})
	id := s.ID()
	if res := a.h.LoadBatches(context.Background()); res.Taken != 1 {
		t.Fatalf("rival from the registry: %+v", res)
	}
	hd, _ := a.n.Engine().Versions(id)
	if n := len(hd.VersionsOf(1)); n != 2 {
		t.Fatalf("%d versions of batch 1 held, want 2", n)
	}

	twin, _ := chainNode(t, "twin", p, x, nil)
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, twin, []wire.Section{sec}, feats8)
	verified(t, twin, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: rival.Encode()})
	thd, _ := twin.n.Engine().Versions(id)
	eventually(t, "the twin to hold the rival", func() bool { return len(thd.VersionsOf(1)) == 2 })
	_, got, _ := selectedAt(a, id, 1)
	_, want, _ := selectedAt(twin, id, 1)
	if got != want {
		t.Fatalf("selected %s from the registry, %s from a peer", got.Short(), want.Short())
	}
}

// S7-09 and RED-207: batch files are read through the public-address
// dialer built for their own location, never the registry's, with no
// redirect followed; a file location that is not a regular file is
// refused at once, and the next location is still read.
func TestS709BatchFilesUseThePublicDialerAndNeverBlock(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	good, err := registry.EncodeBatches(x[2:])
	if err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/b.json", http.StatusFound)
		default:
			w.Write(good)
		}
	}))
	defer srv.Close()

	// A file registry naming a loopback batch file: with local peers not
	// allowed, no request reaches it.
	dir := t.TempDir()
	reg, err := registry.EncodeWithBatches(nil, srv.URL+"/b.json")
	if err != nil {
		t.Fatal(err)
	}
	regPath := filepath.Join(dir, "registry.json")
	if err := os.WriteFile(regPath, reg, 0o600); err != nil {
		t.Fatal(err)
	}
	a, s := chainNode(t, "a", p, x[:2], func(c *p2p.Config) {
		c.Registries, c.RegistryBatches = []string{regPath}, true
		c.AllowLocalPeers = false
	})
	id := s.ID()
	if res := a.h.LoadBatches(context.Background()); res.Taken != 0 || hits.Load() != 0 || batches(a, id) != 2 {
		t.Fatalf("loopback batch file: %+v, %d requests", res, hits.Load())
	}

	// With local peers allowed: a redirect is not followed; a FIFO is
	// refused at once, and the issuer site after it is still read.
	var sites []string
	fifo := filepath.Join(dir, "fifo.json")
	if ok, err := mkfifo(fifo); err != nil {
		t.Fatal(err)
	} else if ok {
		sites = append(sites, fifo)
	}
	sites = append(sites, srv.URL+"/redirect", srv.URL+"/b.json")
	b, _ := chainNode(t, "b", p, x[:2], func(c *p2p.Config) {
		c.IssuerSites, c.AllowLocalPeers = sites, true
	})
	start := time.Now()
	res := b.h.LoadBatches(context.Background())
	if time.Since(start) > 10*time.Second {
		t.Fatalf("LoadBatches took %v", time.Since(start))
	}
	if res.Locations != 1 || res.Taken != 1 || batches(b, id) != 3 || hits.Load() != 2 {
		t.Fatalf("redirect, FIFO, good site: %+v, %d requests", res, hits.Load())
	}
}
