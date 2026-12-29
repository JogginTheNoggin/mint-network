package poolhist_test

import (
	"context"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolhist"
)

// grow builds n pool entries on f's selected tip, each with an empty
// credit entry of credit 3 (and every seventh one of credit 1 too), and
// returns the last credit entries of credits 1 and 3.
func grow(t *testing.T, f *fixture, n int, last1, last3 hash.Hash) (hash.Hash, hash.Hash) {
	t.Helper()
	for i := 0; i < n; i++ {
		ce3, _, err := credit.Build(context.Background(), f.s, 3, last3, nil, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		ces := []*credit.Entry{ce3}
		if i%7 == 0 {
			ce1, _, err := credit.Build(context.Background(), f.s, 1, last1, nil, 0, 1<<16)
			if err != nil {
				t.Fatal(err)
			}
			ces = []*credit.Entry{ce1, ce3}
			last1 = ce1.Hash(f.s)
		}
		last3 = ce3.Hash(f.s)
		e := f.build(t, f.ph.Heads(), f.ph.Tip(), 0, ces...)
		if _, _, err := f.ph.Add(e, ces); err != nil {
			t.Fatal(err)
		}
	}
	return last1, last3
}

// RED-212 (D372), Red's "Test to keep": Settle reads from(p) and bar_X(p)
// from branch sums. It returns exactly the walk's numbers after layers on
// pool entries, credit entries and tids below and above p, and after a
// switch to a heavier branch that keeps p; and at depth 20,000 one read
// stays under 1 ms. Nothing stops at a depth.
func TestRed212SettleEqualsTheWalkWithoutWalking(t *testing.T) {
	f := newFixture(t)
	p1, p2 := f.pool1(t)
	f.add(t, p1, []*credit.Entry{f.c1}, poolhist.Extended)
	f.add(t, p2, []*credit.Entry{f.c2, f.d1}, poolhist.Extended)
	claim := f.claim.TID(f.h)
	pay := f.c2.Txs[0].TID(f.h)
	same := func(what string) {
		t.Helper()
		for _, c := range []struct {
			serial uint64
			tid    hash.Hash
		}{{1, claim}, {1, pay}, {2, f.d1.Txs[0].TID(f.h)}} {
			got, ok := f.ph.Settle(c.serial, c.tid)
			want, wok := f.ph.SettleWalk(c.serial, c.tid)
			if ok != wok || got.Pool != want.Pool || got.Credit != want.Credit || got.Own.Cmp(want.Own) != 0 ||
				got.From.Cmp(want.From) != 0 || got.Bar.Cmp(want.Bar) != 0 {
				t.Fatalf("%s: credit %d: sums %+v, walk %+v", what, c.serial, got, want)
			}
		}
	}
	same("two entries")
	_, last3 := grow(t, f, 50, f.c2.Hash(f.s), credit.Root(f.h, f.pool, 3))
	same("fifty above")
	f.layerOn(t, layer.LevelPoolEntry, p1.Hash(f.h), 4)
	f.layerOn(t, layer.LevelPoolEntry, f.ph.Tip(), 4)
	f.layerOn(t, layer.LevelCreditEntry, f.c2.Hash(f.s), 4)
	f.layerOn(t, layer.LevelTx, claim, 4)
	f.layerOn(t, layer.LevelCreditEntry, last3, 4)
	same("layers")

	// A short rival on p2 (credit 3's first entry again), made heavier
	// with layers, so the selection switches to a branch that keeps p1
	// and p2 and leaves the fifty.
	ce3, _, err := credit.Build(context.Background(), f.s, 3, credit.Root(f.h, f.pool, 3), nil, 1, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads := f.fresh(t)
	root := poolentry.Root(f.h, f.pool)
	if _, _, err := poolentry.Check(f.s, heads, root, p1, []*credit.Entry{f.c1}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := poolentry.Check(f.s, heads, p1.Hash(f.h), p2, []*credit.Entry{f.c2, f.d1}); err != nil {
		t.Fatal(err)
	}
	rival := f.build(t, heads, p2.Hash(f.h), 0, ce3)
	if _, _, err := f.ph.Add(rival, []*credit.Entry{ce3}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 64 && f.ph.Tip() != rival.Hash(f.h); i++ {
		l, ok := layer.GrindLeveled(f.h, layer.LevelPoolEntry, rival.Hash(f.h), uint64(i)<<20, 20, 1<<20)
		if ok {
			if _, err := f.t.Add(l); err == nil {
				f.ph.Touch(layer.LevelPoolEntry, rival.Hash(f.h))
				f.ph.Reselect()
			}
		}
	}
	if f.ph.Tip() != rival.Hash(f.h) {
		t.Fatal("the rival was not selected")
	}
	same("after a switch")

	// Depth 20,000.
	grow(t, f, 20000, f.c2.Hash(f.s), ce3.Hash(f.s))
	same("depth 20,000")
	t0 := time.Now()
	for i := 0; i < 100; i++ {
		f.ph.Settle(1, claim)
	}
	if d := time.Since(t0) / 100; d > time.Millisecond {
		t.Fatalf("one read at depth 20,000 took %v", d)
	}
}
