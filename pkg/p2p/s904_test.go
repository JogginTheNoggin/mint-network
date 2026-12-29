package p2p_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
)

// S9-04 (D512; Black R76 D amendment 2, C5 and C7): once the pool-wide
// pushes and finders stop, something pruned is still fetched again, with
// its layers, from a peer on the credit path only. b holds, in pool 1 of
// the example series (implied), a history of three pool entries and
// nine lighter rivals from the pool root, eight of them with a layer;
// two Prunes drop the ninth, r, past DefaultKeepInactive. a holds r and
// counts layers on it until r is heavier than anything b holds. The
// nodes run at the default (no pool-wide push or finder since D512) and,
// apart, with every pool-wide type off (D401). They connect and nothing
// is pushed by hand: b fetches r again and its layers, and selects it at
// a's weight. The check runs every 300 ms here, to keep the test short;
// at the default minute the chase no longer doubles its wait while a
// page raises the weight (D509).
func TestS904PrunedIsFetchedAgainWithItsLayers(t *testing.T) {
	t.Parallel()
	s904Pruned(t)
}

func s904Pruned(t *testing.T) {
	s := exSeries
	id, h := s.ID(), s.Hash()
	const k = 1
	pid := s.PoolID(k)
	ctx := context.Background()
	whole := nodepolicy.Follow{Series: &id}
	edit := func(c *p2p.Config) {
		c.CheckEvery = 300 * time.Millisecond
	}
	a := startNodeWith(t, "a", s, whole, edit)
	b := startNodeWith(t, "b", s, whole, edit)
	heads, err := poolentry.HeadsOf(s, k)
	if err != nil {
		t.Fatal(err)
	}
	root := poolentry.Root(h, pid)
	build := func(prev hash.Hash, start uint64) *poolentry.Entry {
		t.Helper()
		pe, _, err := poolentry.Build(ctx, s, heads, prev, nil, start, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		return pe
	}
	var local creditpool.Sender
	take := func(tn *tnode, pes ...*poolentry.Entry) {
		t.Helper()
		for _, pe := range pes {
			if res, err := tn.n.AddPoolPage(id, []*poolentry.Entry{pe}, local); err != nil || res.Results[0].Unknown {
				t.Fatalf("%s: pool entry: %+v %v", tn.name, res, err)
			}
		}
	}
	grind := func(tn *tnode, target hash.Hash, start uint64) uint64 {
		t.Helper()
		l, err := tn.n.Engine().GrindLeveled(ctx, id, layer.LevelPoolEntry, target, start, 1<<16, engine.Grind{})
		if err != nil {
			t.Fatal(err)
		}
		if res, err := tn.n.AddLayer(id, pid, l); err != nil || !res.Counted {
			t.Fatalf("%s: layer: %+v %v", tn.name, res, err)
		}
		return l.Nonce + 1
	}

	// The selected history, three deep.
	var sel []*poolentry.Entry
	prev := root
	for i := range 3 {
		pe := build(prev, uint64(i+1)<<40)
		sel = append(sel, pe)
		prev = pe.Hash(h)
	}
	take(b, sel...)
	// Nine one-entry rivals; the first eight get a layer each at b.
	var rivals []*poolentry.Entry
	for i := range 9 {
		rivals = append(rivals, build(root, uint64(100+i)<<40))
	}
	r := rivals[8]
	take(b, rivals...)
	for _, e := range rivals[:8] {
		grind(b, e.Hash(h), 0)
	}
	cp, ok := b.n.Engine().CreditPools(id)
	if !ok {
		t.Fatal("b has no credit pools")
	}
	cp.Prune() // every entry taken since the last Prune is kept once (C7)
	cp.Prune()
	if cp.HoldsPool(k, r.Hash(h)) {
		t.Fatal("b still holds r after two Prunes: the test proves nothing")
	}

	// a holds the selected history and r, and makes r heavier than
	// anything b holds.
	_, bw0 := impliedTip(b, id, k)
	take(a, sel...)
	take(a, r)
	var start uint64
	for i := 0; ; i++ {
		if tip, w := impliedTip(a, id, k); tip == r.Hash(h) && w.Cmp(bw0) > 0 {
			break
		}
		if i == 200 {
			t.Fatal("two hundred layers did not make r heavier at a than b's history")
		}
		start = grind(a, r.Hash(h), start)
	}

	b.connect(a)
	eventuallyFor(t, 2*time.Minute, "b to fetch r again and select it at a's weight", func() bool {
		at, aw := impliedTip(a, id, k)
		bt, bw := impliedTip(b, id, k)
		return at == r.Hash(h) && bt == at && bw.Cmp(aw) == 0
	}, a, b)
	if !cp.HoldsPool(k, r.Hash(h)) {
		t.Fatal("b selects r but does not hold it")
	}
}
