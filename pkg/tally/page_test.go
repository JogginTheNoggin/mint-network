package tally_test

import (
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S6-07 (D312): Page gives the counted layers' nonces in the order they
// were counted, a page at a time; a repeat is not listed twice, and a
// forgotten target has none.
func TestPageKeepsArrivalOrder(t *testing.T) {
	tl := tally.New(testutil.ExampleSeries().Hash(), 0)
	target := hash.Hash{7}
	order := []uint64{5, 1, 9, 3, 7}
	for _, n := range order {
		if _, err := tl.Add(layer.Leveled{Level: layer.LevelPoolEntry, Target: target, Nonce: n}); err != nil {
			t.Fatal(err)
		}
	}
	tl.Add(layer.Leveled{Level: layer.LevelPoolEntry, Target: target, Nonce: 1}) // a repeat
	ns, more := tl.Page(layer.LevelPoolEntry, target, 0, 2)
	if !slices.Equal(ns, []uint64{5, 1}) || !more {
		t.Fatalf("first page %v %v", ns, more)
	}
	ns, more = tl.Page(layer.LevelPoolEntry, target, 2, 10)
	if !slices.Equal(ns, []uint64{9, 3, 7}) || more {
		t.Fatalf("last page %v %v", ns, more)
	}
	if ns, more := tl.Page(layer.LevelPoolEntry, target, 5, 10); ns != nil || more {
		t.Fatal("a page past the end")
	}
	if ns, _ := tl.Page(layer.LevelCreditEntry, target, 0, 10); ns != nil {
		t.Fatal("another level's layers")
	}
	tl.Forget(layer.LevelPoolEntry, target)
	if ns, _ := tl.Page(layer.LevelPoolEntry, target, 0, 10); ns != nil {
		t.Fatal("a forgotten target's layers")
	}
}
