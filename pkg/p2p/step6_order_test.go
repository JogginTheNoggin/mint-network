package p2p_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-18 (G15.3, D303, D316): previous before next. A peer pushes a new batch,
// then a credit entry and a pool entry of one of its pools and a layer on
// that pool entry, back to back. The node passes all four on, though the
// items reached the work loop before the release was checked, in the
// order they build: the batch first, then the credit entry, the pool
// entry, and its layer.
func TestItemsArePassedOnPreviousBeforeNext(t *testing.T) {
	const n = 2
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, n+1, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x[:n], nil)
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
	newest := x[n]
	k := newest.Batch.StartPool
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
	l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, full.MinLayerStrength(), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}

	hd, ok := a.n.Engine().Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	eventually(t, "a to index the pools it holds", func() bool { return !hd.Indexing() })
	sec := wire.SeriesSection(p.Issuer, id)
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	r := dialRawWith(t, a, []wire.Section{sec}, feats)
	o := dialRawWith(t, a, []wire.Section{sec}, feats)
	verifiedN(t, a, 2, r, o)
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	// Each before what it needs: the layer, the pool entry, the credit
	// entry, then the batch.
	push(wire.TypeRelease, newest.Encode())
	push(wire.TypeCreditEntry, ce.Encode())
	push(wire.TypePoolEntry, pe.Encode())
	push(wire.TypeLeveled, wire.EncodeLeveled(pid, l))

	// The node passes on what it keeps, and keeps an item only once what
	// it needs is held, so the items go out in the order they build; and
	// the batch goes before them all: an item of a batch the worker took
	// and has not announced waits for the announcement, and an item sent
	// while releases wait in the peer's queue goes behind them (S6-18,
	// D316). An item that reached the work loop while the batch's pools were still
	// being indexed is dropped and sent again, as an honest sender does
	// once asked (C8).
	pos := map[string]int{}
	order := 0
	deadline := time.Now().Add(30 * time.Second)
	for len(pos) < 4 {
		m, _, err := o.readUntil(time.Now().Add(500 * time.Millisecond))
		if err != nil {
			if time.Now().After(deadline) {
				t.Fatalf("passed on %v: %v\n%s", pos, err, a.log)
			}
			push(wire.TypeCreditEntry, ce.Encode())
			push(wire.TypePoolEntry, pe.Encode())
			push(wire.TypeLeveled, wire.EncodeLeveled(pid, l))
			continue
		}
		kind := ""
		switch {
		case m.Type.IsRelease() && string(m.Body) == string(newest.Encode()):
			kind = "release"
		case m.Type == wire.TypeCreditEntry:
			kind = "credit-entry"
		case m.Type == wire.TypePoolEntry:
			kind = "pool-entry"
		case m.Type == wire.TypeLeveled:
			kind = "layer"
		}
		if _, ok := pos[kind]; kind != "" && !ok {
			pos[kind] = order
			order++
		}
	}
	if !(pos["release"] < pos["credit-entry"] && pos["credit-entry"] < pos["pool-entry"] && pos["pool-entry"] < pos["layer"]) {
		t.Fatalf("passed on out of order: %v\n%s", pos, a.log)
	}
	if strings.Contains(a.log.String(), "invalid item") {
		t.Fatalf("an offence was counted:\n%s", a.log)
	}
}
