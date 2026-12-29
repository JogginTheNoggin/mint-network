package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-198 (D341): a peer's stats go oldest first, with one look and never
// a scan. Full, a new stat is not kept while the oldest waits; once the
// oldest is past statTTL it goes for the new one. A flood past the bound
// costs about what the fill did. Keys left by stats noted again are
// compacted, so the order stays bounded.
func TestBlue088StatsGoOldestFirstWithNoScan(t *testing.T) {
	var p peer
	key := func(i int) hash.Hash {
		var x hash.Hash
		x[0], x[1], x[2], x[3] = byte(i>>24), byte(i>>16), byte(i>>8), byte(i)
		return x
	}
	t0 := time.Now()
	st := wire.EntryStat{Total: 1}
	start := time.Now()
	for i := 0; i < maxStats; i++ {
		p.keepStatLocked(key(i), st, t0)
	}
	fill := time.Since(start)
	start = time.Now()
	for i := maxStats; i < 5*maxStats; i++ {
		p.keepStatLocked(key(i), st, t0.Add(time.Second))
	}
	flood := time.Since(start)
	if len(p.stats) != maxStats {
		t.Fatalf("%d stats kept, want %d", len(p.stats), maxStats)
	}
	if _, ok := p.stats[key(maxStats)]; ok {
		t.Fatal("a new stat was kept while the oldest still waited")
	}
	if flood > 20*fill+50*time.Millisecond {
		t.Fatalf("four times the bound past it took %v against %v to fill it: a scan per stat", flood, fill)
	}
	p.keepStatLocked(key(1<<20), st, t0.Add(statTTL))
	if _, ok := p.stats[key(1<<20)]; !ok {
		t.Fatal("a new stat was not kept once the oldest was past statTTL")
	}
	if _, ok := p.stats[key(0)]; ok {
		t.Fatal("the oldest stat was kept past statTTL for a new one")
	}
	for i := 0; i < 3*maxStats; i++ {
		p.keepStatLocked(key(1), st, t0.Add(statTTL+time.Duration(i)))
	}
	if len(p.statQ) > 2*maxStats+1 {
		t.Fatalf("the order holds %d keys for %d stats", len(p.statQ), len(p.stats))
	}
}
