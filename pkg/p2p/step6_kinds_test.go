package p2p_test

import (
	"context"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-27 (G16.3, D302): the tracker counts each kind of item a peer sends,
// new or not, and a flag for an invalid item names the item's kind. A
// peer pushes a credit entry and a pool entry twice each, then a release
// signed by the wrong key; its report shows the counts by kind and a flag
// for a release.
func TestTrackerCountsAndFlagsByKind(t *testing.T) {
	const n = 3
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, n, func(uint64) uint64 { return 1 })
	// Counting items is in the standard template and up (basic counts
	// only first deliveries).
	a, s := chainNode(t, "a", p, x, func(c *p2p.Config) {
		cfg := tracking.DefaultConfig()
		cfg.Default = tracking.StandardName
		c.Tracker, _ = tracking.New(cfg, "")
	})
	id := s.ID()

	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	h := full.Hash()
	k := x[n-1].Batch.StartPool
	pid := full.PoolID(k)
	serial, _ := full.PoolRange(k)
	claim := testutil.NewKeys(full).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), full, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(full, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), full, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	next, err := full.NextBatch(1, p.Issuer, [32]byte{})
	if err != nil {
		t.Fatal(err)
	}
	forged := testutil.SignBatch(full, next, "mallory")

	hd, ok := a.n.Engine().Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}})
	verified(t, a, r)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	key := ""
	report := func() (tracking.Report, bool) {
		if key == "" {
			for _, kk := range a.h.Tracker().Keys() {
				key = kk
			}
		}
		return a.h.TrackerReport(key)
	}
	items := func() map[string]uint64 {
		rep, ok := report()
		if !ok {
			return nil
		}
		return rep.Policies[sec.Text()].Items
	}
	for range 2 {
		push(wire.TypeCreditEntry, ce.Encode())
		push(wire.TypePoolEntry, pe.Encode())
	}
	eventually(t, "a to count both kinds twice", func() bool {
		it := items()
		return it["credit-entry"] == 2 && it["pool-entry"] == 2
	})
	push(wire.TypeRelease, forged.Encode())
	eventually(t, "a to flag the forged release as a release", func() bool {
		rep, _ := report()
		for _, f := range rep.Flags {
			if f.Offence == tracking.InvalidItem && f.Kind == "release" {
				return true
			}
		}
		return false
	})
}
