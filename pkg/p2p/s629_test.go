package p2p_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S6-29 (G16.5, D327): a node that follows one batch, with only peers
// that follow that batch, fills its priority and backup slots for each
// of the batch's pools: it learns them from one peer's list, where each
// is named by its batch scope, dials them, and places each in every pool
// of the batch. It keeps no slots at the series level; its pool peers
// send it the series' releases.
func TestANodeWithOnlyBatchPeersFillsItsSlots(t *testing.T) {
	t.Parallel()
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
	info := nodepolicy.SeriesInfo{Params: p, Releases: x}
	one := nodepolicy.Follow{Series: &sid, Batches: []uint64{1}}
	a := startNodeInfo(t, "a", info, one, func(c *p2p.Config) { c.NoRelay = true })
	b := startNodeInfo(t, "b", info, one, nil)
	c := startNodeInfo(t, "c", info, one, nil)
	a.connect(b)
	a.connect(c)
	behind := nodepolicy.SeriesInfo{Params: p, Releases: x[:2]} // batch 2 not yet
	d := startNodeInfo(t, "d", behind, one, func(c *p2p.Config) { c.Slots = peers.Slots{Priority: 2, Backup: 1} })
	d.connect(a)
	d.h.Manage() // asks a for its peers, named by batch scope
	inBook := func(addr string) bool {
		for _, r := range d.h.Book().Records() {
			if r.Addr == addr && len(r.Policies) == 2 {
				return true
			}
		}
		return false
	}
	eventually(t, "candidates from a's peer list, for both pools", func() bool {
		return inBook(b.addr()) && inBook(c.addr())
	})
	d.h.Manage() // dials them
	eventually(t, "d to fill its slots for both pools", func() bool {
		ps := d.h.Peers()
		if len(ps) != 3 {
			return false
		}
		pri := map[string]int{}
		for _, pi := range ps {
			if len(pi.Categories) != 2 {
				return false
			}
			for s, st := range pi.Categories {
				switch st.Category {
				case peers.CatPriority.String():
					pri[s]++
				case peers.CatBackup.String():
				default:
					return false
				}
			}
		}
		return len(pri) == 2 && pri[keyOf(pri, 0)] == 2 && pri[keyOf(pri, 1)] == 2
	})
	if n := len(d.h.Coverage()); n != 2 {
		t.Fatalf("d covers %d scopes, want its batch's 2 pools and no series slots", n)
	}
	eventually(t, "d to take batch 2 from its pool peers", func() bool {
		hd, ok := d.n.Engine().Versions(sid)
		if !ok {
			return false
		}
		_, ok = hd.PoolCount(x[2].Batch.ID(full.Hash()))
		return ok
	})
}

// keyOf returns the i-th key of m in no set order, or "".
func keyOf(m map[string]int, i int) string {
	for k := range m {
		if i == 0 {
			return k
		}
		i--
	}
	return ""
}
