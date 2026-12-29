package p2p_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-192 (D324): batch scopes in a peer list are split into the pools
// known here within the request's scope budget, shared by every listed
// peer, not afresh for each; and a batch named again in one list is split
// once. 64 listed peers, each naming 512 batch scopes over 4 batches of
// 64 pools, keep at most what is left of the budget in all, where each
// could keep 65,536 before. A list that names no batch is kept as it
// came.
func TestBlue082BatchScopesSplitWithinTheReplyBudget(t *testing.T) {
	p := testutil.ExplicitParams(1, 64, 4)
	p.AllowClosed, p.AllowRotation = false, false
	x := testutil.ChainReleases(p, 4, func(uint64) uint64 { return 64 })
	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	sid, h := full.ID(), full.Hash()
	a := startNodeInfo(t, "a", nodepolicy.SeriesInfo{Params: p, Releases: x}, nodepolicy.Follow{Series: &sid}, nil)
	var batches []wire.Section5
	for _, rel := range x {
		batches = append(batches, wire.BatchSection5(p.Issuer, sid, rel.Batch.ID(h)))
	}
	eventually(t, "a to know every batch's pools", func() bool {
		hd, ok := a.n.Engine().Versions(sid)
		if !ok {
			return false
		}
		for _, b := range batches {
			if len(hd.PoolsOf(b.Batch)) != 64 {
				return false
			}
		}
		return true
	})
	list := make([]wire.Section5, 512)
	for i := range list {
		list[i] = batches[i%len(batches)]
	}

	// One list: each batch split once, 256 pools, though it names 512.
	bud := &wire.ReplyBudget{Sections: 1 << 20}
	pe := wire.PeerInfo{Policies5: list}
	a.h.SplitListed(&pe, bud)
	if len(pe.Policies) != 4*64 {
		t.Fatalf("512 scopes over 4 batches of 64 pools split to %d, want 256", len(pe.Policies))
	}

	// 64 listed peers each naming the 4 batches, after the decode left
	// 1,000 scopes: what all keep is that, plus the four-field copies the
	// split replaces (4 a peer), not 256 for each peer (16,384).
	bud = &wire.ReplyBudget{Sections: 1000}
	kept := 0
	for range 64 {
		pe := wire.PeerInfo{Policies5: batches}
		a.h.SplitListed(&pe, bud)
		kept += len(pe.Policies)
	}
	if max := 1000 + 64*len(batches); kept > max || bud.Sections < 0 {
		t.Fatalf("64 listed peers kept %d scopes after the split (budget left %d), at most %d", kept, bud.Sections, max)
	}
	t.Logf("64 listed peers of 4 batch scopes kept %d scopes in all", kept)

	// A pool list whose decode spent the budget to the last (as at the
	// floor, a full five-field list): the four-field copies it counted
	// are given back, so the list is still kept.
	pools := make([]wire.Section5, 4)
	for i := range pools {
		k := x[0].Batch.StartPool + uint64(i)
		pools[i] = wire.Section{Depth: 3, Issuer: p.Issuer, Series: sid, Pool: full.PoolID(k)}.To5(x[0].Batch.ID(h))
	}
	pe = wire.PeerInfo{Policies5: pools}
	bud = &wire.ReplyBudget{Sections: 0}
	a.h.SplitListed(&pe, bud)
	if len(pe.Policies) != 4 {
		t.Fatalf("a pool list that spent the budget at decode kept %d of 4 scopes", len(pe.Policies))
	}

	// No five-field list: nothing is split, nothing spent.
	pe = wire.PeerInfo{Policies: []wire.Section{{Depth: 1, Issuer: p.Issuer}}}
	bud = &wire.ReplyBudget{Sections: 7}
	a.h.SplitListed(&pe, bud)
	if len(pe.Policies) != 1 || bud.Sections != 7 {
		t.Fatalf("a four-field list split to %v, budget %d", pe.Policies, bud.Sections)
	}
}
