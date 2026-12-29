package p2p_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// step7At returns a node policy with every step 7 setting at its floor
// (floor) or its ceiling: the bounded ones (credit.keep_versions,
// credit.max_pending, credit.pending_per_credit, credit.pending_age_seconds,
// p2p.top_k, series_ceiling), the outside batch sources
// (all off, manual import off too, at the floor; all on, with the most
// issuer sites, at the ceiling) and the follow rule (S7-01: batch 1 only
// at the floor, the whole series at the ceiling).
func step7At(t *testing.T, floor bool, info nodepolicy.SeriesInfo, id hash.Hash) nodepolicy.Policy {
	t.Helper()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{info}
	set := map[string]int{}
	for _, b := range []nodepolicy.Bound{
		nodepolicy.BoundCreditKeepVersions, nodepolicy.BoundCreditMaxPending, nodepolicy.BoundCreditPendingPerCredit, nodepolicy.BoundCreditPendingAge,
		nodepolicy.BoundTopK, nodepolicy.BoundSeriesCeiling,
	} {
		set[b.Name] = b.Max
		if floor {
			set[b.Name] = b.Min
		}
	}
	if _, err := pol.SetLimits(set); err != nil {
		t.Fatal(err)
	}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	if floor {
		pol.BatchSources = nodepolicy.BatchSources{NoImport: true}
		pol.Follow = []nodepolicy.Follow{{Series: &id, Batches: []uint64{1}}}
	} else {
		sites := make([]string, nodepolicy.MaxIssuerSites)
		dir := t.TempDir()
		for i := range sites {
			sites[i] = fmt.Sprintf("%s/absent-%d.json", dir, i)
		}
		pol.BatchSources = nodepolicy.BatchSources{Registry: true, IssuerSites: sites}
	}
	if err := pol.Validate(); err != nil {
		t.Fatalf("step 7 settings at the floor %v: %v", floor, err)
	}
	return pol
}

// Step 7, whole step (G17.4; Black R59 D, R60 D). Every step 7 setting at
// its floor, then at its ceiling, on a node that connects to one peer
// holding a heavier history: a rival version B of batch 1 made heavier by
// a history in one of its pools, and in A's pool two rival histories, the
// heavier one inactive once B is selected. Nothing is pushed to the node:
// it fetches the rival version and the histories from its peer by the
// chase (C29), and ends selecting what its peer selects, B and its pool
// tips, and still holds A's heavier history. Neither end stops it, and no
// setting limits by depth. (p2p.top_k at its floor of 1 still lets the
// heavier rival be kept and selected: C9.3.)
func TestStep7WholeStepAtEveryFloorAndCeiling(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, 2)
	a, b := x[1], vs[1]
	sa, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range x {
		if _, err := sa.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	sb, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []series.Release{x[0], b} {
		if _, err := sb.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	h := sa.Hash()
	_, a1 := poolBranch(t, sa, a.Batch.StartPool, 0, "alice", 3)
	_, a2 := poolBranch(t, sa, a.Batch.StartPool, 0, "bob", 5) // the same serial: rivals
	_, b1 := poolBranch(t, sb, b.Batch.StartPool+1, 0, "carol", 8)

	// The peer: given every item, it selects B and its pool's history.
	peer, s := chainNode(t, "peer", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, peer, []wire.Section{sec}, feats11)
	verified(t, peer, r)
	var entries []hash.Hash
	push := func() {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: b.Encode()})
		for _, hist := range [][]chainLink{a1, a2, b1} {
			for _, l := range hist {
				for _, ce := range l.ces {
					r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: ce})
				}
				r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: l.pe})
			}
		}
	}
	for _, hist := range [][]chainLink{a1, a2, b1} {
		for _, l := range hist {
			entries = append(entries, l.h)
		}
	}
	holdsAll := func(tn *tnode) bool {
		hd, ok := tn.n.Engine().Versions(id)
		if !ok || len(hd.VersionsOf(1)) != 2 {
			return false
		}
		for _, e := range entries {
			if _, ok := hd.PoolEntry(e); !ok {
				return false
			}
		}
		return true
	}
	eventuallyFor(t, 60*time.Second, "the peer to hold every item", func() bool {
		if holdsAll(peer) {
			return true
		}
		push()
		for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end) && !holdsAll(peer); {
			r.readUntil(time.Now().Add(20 * time.Millisecond))
		}
		return holdsAll(peer)
	})
	bid := b.Batch.ID(h)
	eventuallyFor(t, 30*time.Second, "the peer to select B", func() bool {
		_, sel, _ := selectedAt(peer, id, 1)
		return sel == bid
	})
	bTip := b1[len(b1)-1].h

	for _, floor := range []bool{true, false} {
		end := map[bool]string{true: "floor", false: "ceiling"}[floor]
		t.Run(end, func(t *testing.T) {
			pol := step7At(t, floor, nodepolicy.SeriesInfo{Params: p, Releases: x}, id)
			tn := startNodePolicy(t, "n-"+end, pol, engine.PoolKey{Series: id, Index: 1}, func(c *p2p.Config) {
				fc := p2p.FromPolicy(pol)
				c.TopK = fc.TopK
				c.RegistryBatches, c.IssuerSites = fc.RegistryBatches, fc.IssuerSites
				// The regular check on, as on a running node (C29); the
				// test helpers turn it off.
				c.CheckEvery = 300 * time.Millisecond
			})
			if want := pol.P2P.TopK; want == 0 {
				t.Fatal("p2p.top_k not set")
			}
			tn.connect(peer)
			// The heavier histories, A's (bob's) and B's (carol's), and
			// the rival version; the lighter rival in A's pool is the
			// peer's to list when weighed (top K), not the chase's.
			heavier := func() bool {
				hd, ok := tn.n.Engine().Versions(id)
				if !ok || len(hd.VersionsOf(1)) != 2 {
					return false
				}
				for _, hist := range [][]chainLink{a2, b1} {
					for _, l := range hist {
						if _, ok := hd.PoolEntry(l.h); !ok {
							return false
						}
					}
				}
				return true
			}
			eventuallyFor(t, 60*time.Second, "the node to fetch the rival version and the heavier histories from its peer", heavier)
			eventuallyFor(t, 30*time.Second, "the node to select B, and B's heavier pool", func() bool {
				_, sel, _ := selectedAt(tn, id, 1)
				return sel == bid && selTipOf(t, tn, id, bid, b.Batch.StartPool+1) == bTip
			})
			if got, want := selTipOf(t, tn, id, a.Batch.ID(h), a.Batch.StartPool), a2[len(a2)-1].h; got != want {
				t.Fatalf("in A's pool the node selects %s, want the heavier history's tip %s", got.Short(), want.Short())
			}
			hd, _ := tn.n.Engine().Versions(id)
			if hd.Tip() != func() hash.Hash { phd, _ := peer.n.Engine().Versions(id); return phd.Tip() }() {
				t.Fatal("the node and its peer select different tips")
			}
		})
	}
}
