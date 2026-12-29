package p2p_test

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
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

// versionsState is what a node selects of series id: its selected batch
// version of each number, and of every version held, each pool's tip and
// the version's pool weight, as one string to compare.
func versionsState(tn *tnode, id hash.Hash) string {
	hd, ok := tn.n.Engine().Versions(id)
	if !ok {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "tip %s\n", hd.Tip())
	held := hd.Held()
	slices.SortFunc(held, func(x, y hash.Hash) int { return strings.Compare(x.String(), y.String()) })
	for _, bid := range held {
		cp, ok := hd.Pools(bid)
		if !ok {
			continue
		}
		tips := cp.Tips()
		slices.SortFunc(tips, func(x, y hash.Hash) int { return strings.Compare(x.String(), y.String()) })
		fmt.Fprintf(&b, "%s weight %s tips %v\n", bid, cp.Weight(), tips)
	}
	return b.String()
}

// Step 6, whole step (Black, R27 D; D344): order independence. Three
// nodes are given the same items, each by its own peer and in its own
// order (as built, reversed, and shuffled): a rival version B of batch 1,
// two rival histories of A's pool, and a history of one of B's pools that
// makes B heavier. Items that come before what they build on wait and are
// taken once it comes; each peer pushes its items again in the same order
// until its node holds them all. All three end on the same selected
// versions, the same pool tips and the same weights: B, and in A's pool
// the heavier history.
func TestStep6OrderIndependence(t *testing.T) {
	step6Order(t, nil)
}

// Step 7, whole step (Black R60 D): the step 6 order test passes with
// every step 7 setting at its floor on each of the three nodes
// (step7At).
func TestStep6OrderIndependenceAtStep7Floors(t *testing.T) {
	step6Order(t, func(t *testing.T, name string, p series.Params, x []series.Release, id hash.Hash) *tnode {
		pol := step7At(t, true, nodepolicy.SeriesInfo{Params: p, Releases: x}, id)
		return startNodePolicy(t, name, pol, engine.PoolKey{Series: id, Index: 1}, func(c *p2p.Config) {
			fc := p2p.FromPolicy(pol)
			c.TopK = fc.TopK
		})
	})
}

// step6Order is TestStep6OrderIndependence on nodes start makes (nil:
// chainNode's).
func step6Order(t *testing.T, start func(t *testing.T, name string, p series.Params, x []series.Release, id hash.Hash) *tnode) {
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
	type item struct {
		t    wire.Type
		body []byte
	}
	var items []item
	var entries []hash.Hash
	items = append(items, item{wire.TypeRelease, b.Encode()})
	for _, hist := range [][]chainLink{a1, a2, b1} {
		for _, l := range hist {
			for _, ce := range l.ces {
				items = append(items, item{wire.TypeCreditEntry, ce})
			}
			items = append(items, item{wire.TypePoolEntry, l.pe})
			entries = append(entries, l.h)
		}
	}
	rev := slices.Clone(items)
	slices.Reverse(rev)
	shuf := slices.Clone(items)
	rand.New(rand.NewSource(7)).Shuffle(len(shuf), func(i, j int) { shuf[i], shuf[j] = shuf[j], shuf[i] })
	var nodes []*tnode
	var id hash.Hash
	for i, order := range [][]item{items, rev, shuf} {
		id = sa.ID()
		var tn *tnode
		if start == nil {
			tn, _ = chainNode(t, fmt.Sprintf("n%d", i), p, x, nil)
		} else {
			tn = start(t, fmt.Sprintf("n%d", i), p, x, id)
		}
		sec := wire.SeriesSection(p.Issuer, id)
		r := dialRawWith(t, tn, []wire.Section{sec}, feats11)
		verified(t, tn, r)
		hd, _ := tn.n.Engine().Versions(id)
		holdsAll := func() bool {
			if len(hd.VersionsOf(1)) != 2 {
				return false
			}
			for _, e := range entries {
				if _, ok := hd.PoolEntry(e); !ok {
					return false
				}
			}
			return true
		}
		eventuallyFor(t, 60*time.Second, fmt.Sprintf("node %d to hold every item", i), func() bool {
			if holdsAll() {
				return true
			}
			for _, it := range order {
				r.write(wire.Message{Header: wire.Header{Type: it.t, Section: sec}, Body: it.body})
			}
			for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end) && !holdsAll(); {
				r.readUntil(time.Now().Add(20 * time.Millisecond))
			}
			return holdsAll()
		})
		nodes = append(nodes, tn)
	}
	bid := b.Batch.ID(h)
	for i, tn := range nodes {
		if _, sel, _ := selectedAt(tn, id, 1); sel != bid {
			t.Fatalf("node %d selects %s at batch 1, want B %s", i, sel.Short(), bid.Short())
		}
		if got := selTipOf(t, tn, id, a.Batch.ID(h), a.Batch.StartPool); got != a2[len(a2)-1].h {
			t.Fatalf("node %d selects %s in A's pool, want the heavier history's tip %s", i, got.Short(), a2[len(a2)-1].h.Short())
		}
	}
	want := versionsState(nodes[0], id)
	for i, tn := range nodes[1:] {
		if got := versionsState(tn, id); got != want {
			t.Fatalf("node %d, given the items in another order, ends elsewhere:\n%s\nnode 0:\n%s", i+1, got, want)
		}
	}
}

// selTipOf is a node's selected tip of pool k of batch version bid.
func selTipOf(t *testing.T, tn *tnode, id, bid hash.Hash, k uint64) hash.Hash {
	t.Helper()
	hd, _ := tn.n.Engine().Versions(id)
	cp, ok := hd.Pools(bid)
	if !ok {
		return hash.Hash{}
	}
	tip, _, err := cp.Selected(k)
	if err != nil {
		return hash.Hash{}
	}
	return tip
}
