package p2p_test

import (
	"fmt"
	"math/rand"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Black R53 D backlog (D423): a stronger order test than
// TestStep6OrderIndependence. Each of three nodes is fed the same items by
// two peers at once, each peer pushing its own half (every other item) in
// the node's own order (as built, reversed, shuffled), and the items
// include layers: a pool entry layer on the tip of A's shorter history,
// which makes it heavier than the longer rival, and one on the tip of the
// history that makes rival version B heavier. So the weights differ by
// more than entry count, and a layer that comes before its pool entry is
// dropped (G9.2) and counts only when it comes again, or is asked for,
// once its target is held. All three end on the same selected versions,
// pool tips and weights: B, and in A's pool the shorter history the layer
// made heavier. B's layer is the stronger, so B stays heavier than A with
// A's layer counted.
func TestTwoPeersAtOnceWithLayersOrderIndependence(t *testing.T) {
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
	ka, kb := a.Batch.StartPool, b.Batch.StartPool+1
	_, a1 := poolBranch(t, sa, ka, 0, "alice", 3)
	_, a2 := poolBranch(t, sa, ka, 0, "bob", 5) // the same serial: rivals
	_, b1 := poolBranch(t, sb, kb, 0, "carol", 8)
	min := sa.MinLayerStrength()
	grind := func(target hash.Hash, strength int) layer.Leveled {
		l, ok := layer.GrindLeveled(h, layer.LevelPoolEntry, target, 0, strength, 1<<28)
		if !ok {
			t.Fatal("no layer")
		}
		return l
	}
	la := grind(a1[len(a1)-1].h, min+10)
	lb := grind(b1[len(b1)-1].h, min+12)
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
	items = append(items,
		item{wire.TypeLeveled, wire.EncodeLeveled(sa.PoolID(ka), la)},
		item{wire.TypeLeveled, wire.EncodeLeveled(sb.PoolID(kb), lb)})
	rev := slices.Clone(items)
	slices.Reverse(rev)
	shuf := slices.Clone(items)
	rand.New(rand.NewSource(53)).Shuffle(len(shuf), func(i, j int) { shuf[i], shuf[j] = shuf[j], shuf[i] })
	id := sa.ID()
	bid, aid := b.Batch.ID(h), a.Batch.ID(h)
	aTip := a1[len(a1)-1].h
	var nodes []*tnode
	for i, order := range [][]item{items, rev, shuf} {
		tn, _ := chainNode(t, fmt.Sprintf("n%d", i), p, x, nil)
		sec := wire.SeriesSection(p.Issuer, id)
		r1 := dialRawWith(t, tn, []wire.Section{sec}, feats11)
		r2 := dialRawWith(t, tn, []wire.Section{sec}, feats11)
		verifiedN(t, tn, 2, r1, r2)
		halves := [2][]item{}
		for j, it := range order {
			halves[j%2] = append(halves[j%2], it)
		}
		hd, _ := tn.n.Engine().Versions(id)
		done := func() bool {
			if len(hd.VersionsOf(1)) != 2 {
				return false
			}
			for _, e := range entries {
				if _, ok := hd.PoolEntry(e); !ok {
					return false
				}
			}
			// Both layers counted: A's shorter history is selected.
			if _, sel, _ := selectedAt(tn, id, 1); sel != bid {
				return false
			}
			return selTipOf(t, tn, id, aid, ka) == aTip
		}
		eventuallyFor(t, 90*time.Second, fmt.Sprintf("node %d to hold every item and count the layers", i), func() bool {
			if done() {
				return true
			}
			var wg sync.WaitGroup
			for j, r := range []*rawPeer{r1, r2} {
				wg.Add(1)
				go func(r *rawPeer, half []item) {
					defer wg.Done()
					for _, it := range half {
						r.write(wire.Message{Header: wire.Header{Type: it.t, Section: sec}, Body: it.body})
					}
					for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); {
						r.readUntil(time.Now().Add(20 * time.Millisecond))
					}
				}(r, halves[j])
			}
			wg.Wait()
			return done()
		})
		nodes = append(nodes, tn)
	}
	want := versionsState(nodes[0], id)
	for i, tn := range nodes[1:] {
		if got := versionsState(tn, id); got != want {
			t.Fatalf("node %d, fed by two peers in another order, ends elsewhere:\n%s\nnode 0:\n%s", i+1, got, want)
		}
	}
	// The layer, not the entry count, chose A's history: the longer
	// rival's tip is held but not selected.
	hd, _ := nodes[0].n.Engine().Versions(id)
	cp, _ := hd.Pools(aid)
	wa, _ := cp.WeightOf(aTip)
	wb, _ := cp.WeightOf(a2[len(a2)-1].h)
	if !wa.Greater(wb) {
		t.Fatalf("A's shorter history weighs %s, the longer %s: the layer did not decide", wa, wb)
	}
}
