package p2p_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Step 6a (D276): a credit entry, pool entry and leveled layer pushed to a
// node in a series it follows are taken into its batch versions and passed
// on to its peers that list the feature, whose versions weigh them too. An
// item of a pool id no held version has is dropped with no offence and is
// not passed on (C8, C10).
func TestCreditItemsAreTakenAndPassedOn(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	b, _ := chainNode(t, "b", p, x, nil)
	b.connect(a)
	eventually(t, "a and b connected", func() bool { return len(a.h.Peers()) > 0 && len(b.h.Peers()) > 0 })
	id := s.ID()
	run, _ := a.n.Engine().Series(id)
	h := run.Hash()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
	verified(t, a, r)

	k := x[1].Batch.StartPool
	pid := run.PoolID(k)
	serial, _ := run.PoolRange(k)
	claim := testutil.NewKeys(run).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), run, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), run, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, pe.Hash(h), 0, run.MinLayerStrength(), 1<<26)
	if !ok {
		t.Fatal("no layer")
	}
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body})
	}
	// A pool entry layer of a pool id no version holds: dropped, no
	// offence.
	var stray hash.Hash
	stray[0] = 0x55
	push(wire.TypeLeveled, wire.EncodeLeveled(stray, l))
	push(wire.TypeCreditEntry, ce.Encode())
	push(wire.TypePoolEntry, pe.Encode())
	push(wire.TypeLeveled, wire.EncodeLeveled(pid, l))

	// weighs: the pool of batch 1 weighs at least the layer, which only
	// the layer, on a held pool entry, makes it.
	weighs := func(tn *tnode) bool {
		hd, ok := tn.n.Engine().Versions(id)
		if !ok {
			return false
		}
		cp, ok := hd.Pools(x[1].Batch.ID(h))
		return ok && cp.Weight().Cmp(l.Weight(h)) >= 0
	}
	layered := weighs
	eventuallyFor(t, 10*time.Second, "a to weigh the pool items", func() bool { return weighs(a) && layered(a) })
	eventuallyFor(t, 10*time.Second, "b to weigh the items a passed on", func() bool { return weighs(b) && layered(b) })
	if strings.Contains(a.log.String(), "invalid item") || strings.Contains(b.log.String(), "invalid item") {
		t.Fatalf("an offence was counted; a:\n%s\nb:\n%s", a.log, b.log)
	}
}
