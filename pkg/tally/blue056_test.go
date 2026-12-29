package tally_test

import (
	"runtime"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tally"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-159: a forgotten target's layers no longer count, a layer on it
// added again counts as new, other targets keep theirs, and forgetting
// frees the memory the layers took.
func TestBlue056Forget(t *testing.T) {
	h := testutil.ExampleSeries().Hash()
	tl := tally.New(h, 0)
	a, b := hash.Hash{1}, hash.Hash{2}
	la := layer.Leveled{Level: layer.LevelTx, Target: a, Nonce: 1}
	lb := layer.Leveled{Level: layer.LevelTx, Target: b, Nonce: 1}
	mustAdd(t, tl, la, true)
	mustAdd(t, tl, layer.Leveled{Level: layer.LevelTx, Target: a, Nonce: 2}, true)
	mustAdd(t, tl, lb, true)
	// The same target at another level is another key.
	mustAdd(t, tl, layer.Leveled{Level: layer.LevelCreditEntry, Target: a, Nonce: 1}, true)

	if n := tl.Forget(layer.LevelTx, a); n != 2 {
		t.Fatalf("forgot %d layers, want 2", n)
	}
	if got := tl.Layers(layer.LevelTx, a); !got.IsZero() {
		t.Fatalf("a forgotten target still counts %v", got)
	}
	if tl.Layers(layer.LevelTx, b).Cmp(w(lb, h)) != 0 || tl.Layers(layer.LevelCreditEntry, a).IsZero() {
		t.Fatal("forgetting one target changed another")
	}
	if n := tl.Forget(layer.LevelTx, a); n != 0 {
		t.Fatalf("forgot %d layers twice", n)
	}
	mustAdd(t, tl, la, true) // new again
	if tl.Layers(layer.LevelTx, a).Cmp(w(la, h)) != 0 {
		t.Fatal("a layer added again after forgetting did not count once")
	}
	mustAdd(t, tl, la, false)

	// Memory: 100,000 layers on 100,000 targets, all forgotten.
	big := tally.New(h, 0)
	const n = 100_000
	var before, held, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for i := range uint64(n) {
		var tg hash.Hash
		tg[0], tg[1], tg[2] = byte(i), byte(i>>8), byte(i>>16)
		if _, err := big.Add(layer.Leveled{Level: layer.LevelTx, Target: tg, Nonce: i}); err != nil {
			t.Fatal(err)
		}
	}
	runtime.GC()
	runtime.ReadMemStats(&held)
	for i := range uint64(n) {
		var tg hash.Hash
		tg[0], tg[1], tg[2] = byte(i), byte(i>>8), byte(i>>16)
		big.Forget(layer.LevelTx, tg)
	}
	if big.Targets() != 0 {
		t.Fatalf("%d targets left", big.Targets())
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	took := int64(held.HeapAlloc) - int64(before.HeapAlloc)
	left := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if took < n*32 || left > took/2 {
		t.Fatalf("the layers took %d bytes and %d stay after forgetting", took, left)
	}
	runtime.KeepAlive(big)
}
