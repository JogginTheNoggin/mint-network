package p2p_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-25 and S6-26 (G16.1, G16.2, D323): a node can follow one batch of a
// series. It follows each pool of that batch; its hello's scope list and
// its direct discovery replies name the batch as one five-field scope;
// and a peer that follows the whole series reads that scope as the
// batch's pools, so it lists the node for that batch's pools only, not
// for another batch's.
func TestANodeFollowsOneBatch(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 2 })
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
	info := nodepolicy.SeriesInfo{Params: p, Releases: x}
	b := startNodeInfo(t, "b", info, nodepolicy.Follow{Series: &sid, Batches: []uint64{1}}, nil)
	a := startNodeInfo(t, "a", info, nodepolicy.Follow{Series: &sid}, nil)
	pool := func(k uint64) wire.Section {
		return wire.Section{Depth: 3, Issuer: p.Issuer, Series: sid, Pool: full.PoolID(k)}
	}
	mine := []wire.Section{pool(x[1].Batch.StartPool), pool(x[1].Batch.EndPool)}
	if x[1].Batch.EndPool != x[1].Batch.StartPool+1 {
		t.Fatal("batch 1 should have two pools")
	}
	cov := slices.Clone(b.h.Coverage())
	wire.SortSections(cov)
	want := slices.Clone(mine)
	wire.SortSections(want)
	if !slices.Equal(cov, want) {
		t.Fatalf("b follows %v, want batch 1's pools %v", cov, want)
	}
	batch := wire.BatchSection5(p.Issuer, sid, x[1].Batch.ID(h))
	eventually(t, "b to know batch 1's pools", func() bool {
		hd, ok := b.n.Engine().Versions(sid)
		return ok && len(hd.PoolsOf(batch.Batch)) == 2
	})

	// Its hello and its partial yes name the batch, as one scope.
	ser := wire.SeriesSection(p.Issuer, sid)
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 6}, {Name: wire.FeatureDiscovery5, Ver: 1}}
	r := dialRawWith(t, b, []wire.Section{ser}, feats)
	if ss, ok := wire.ScopeListOf(r.theirs); !ok || len(ss) != 1 || ss[0] != batch {
		t.Fatalf("b's hello lists %v %v, want its batch", ss, ok)
	}
	q := wire.FollowReq{Nonce: 1, Time: uint64(time.Now().Unix()), Variant: wire.NoPeers}
	ms := r.askDiscovery(ser, wire.TypeFollowReq, q.Encode())
	rep, err := wire.DecodeFollowReplyFor(ms[0].Body, true)
	if err != nil || ms[0].Type != wire.TypePartialYes || len(rep.Policies5) != 1 || rep.Policies5[0] != batch {
		t.Fatalf("b's partial yes %v %+v %v, want its batch", ms[0].Type, rep, err)
	}

	// The series follower lists b for batch 1's pools only.
	a.connect(b)
	eventually(t, "a to verify b for batch 1's pools", func() bool {
		for _, pi := range a.h.Peers() {
			if pi.Agent == "poon" && len(pi.Coverage) == 2 {
				return true
			}
		}
		return false
	})
	other := pool(x[2].Batch.StartPool)
	eventually(t, "a's book to list b for its batch's pools", func() bool {
		return len(a.h.Book().VerifiedFor(mine[0], true, nil)) == 1
	})
	if n := len(a.h.Book().VerifiedFor(other, true, nil)); n != 0 {
		t.Fatalf("a lists %d peers for another batch's pool", n)
	}
}

// W-49 (D325): a node still catching up, without the batch a peer follows
// alone, keeps that peer: the batch scope it cannot split yet stands in
// as a part not yet known, so the peer is partial, not dropped. Once the
// node takes the batch, which the peer sends on connect, a ping splits
// the scope and the node lists the peer for that batch's pools.
func TestALaggingNodeKeepsAPeerOfABatchItLacks(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 2 })
	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	sid := full.ID()
	b := startNodeInfo(t, "b", nodepolicy.SeriesInfo{Params: p, Releases: x}, nodepolicy.Follow{Series: &sid, Batches: []uint64{2}}, nil)
	fast := func(c *p2p.Config) { c.PingEvery = 200 * time.Millisecond }
	a := startNodeInfo(t, "a", nodepolicy.SeriesInfo{Params: p, Releases: x[:1]}, nodepolicy.Follow{Series: &sid}, fast)
	if hd, ok := a.n.Engine().Versions(sid); ok {
		if _, ok := hd.PoolCount(x[2].Batch.ID(full.Hash())); ok {
			t.Fatal("a holds batch 2 already")
		}
	}
	a.connect(b)
	pool := wire.Section{Depth: 3, Issuer: p.Issuer, Series: sid, Pool: full.PoolID(x[2].Batch.StartPool)}
	eventuallyFor(t, 20*time.Second, "a to list b for batch 2's pools", func() bool {
		return len(a.h.Book().VerifiedFor(pool, true, nil)) == 1
	})
	if !strings.Contains(a.log.String(), "connected") || strings.Contains(a.log.String(), "overlap") {
		t.Fatalf("a dropped b:\n%s", a.log)
	}
}
