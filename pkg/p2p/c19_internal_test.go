package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Black's C19 (R26 D): a stream of small re-takes cannot starve a roll
// larger than what they leave of each second. The chase loop is run on a
// clock of its own, as Black's simulation did: 102 re-takes a tick of
// 100 ms from 5,000 kept, each of 1,000 steps, against a rate of 200,000
// steps a second, and one roll of 300,000. Refused re-takes go to the
// back; one refused for being over what was left is held, and has the
// next second. Without the hold the large roll was never taken in 10
// minutes; with it, it is taken within a few seconds and the small ones
// go on after it.
func TestC19ASmallReTakeStreamDoesNotStarveADeepRoll(t *testing.T) {
	const rate = 200_000
	var c chaseSteps
	type item struct {
		x     hash.Hash
		steps uint64
	}
	var q []item
	for i := range 5000 {
		q = append(q, item{hash.Hash{byte(i), byte(i >> 8), 0x19}, 1000})
	}
	big := item{hash.Hash{0xb1, 0x19}, 300_000}
	q = append(q[:2500], append([]item{big}, q[2500:]...)...)
	steps := map[hash.Hash]uint64{}
	for _, it := range q {
		steps[it.x] = it.steps
	}
	try := func(x hash.Hash, now time.Time) bool {
		if c.spendFor(steps[x], rate, now, x) {
			c.release(x)
			return true
		}
		if c.holdFor(x, wire.Message{}, "p") {
			return false
		}
		q = append(q, item{x, steps[x]})
		return false
	}
	start := time.Unix(1_000_000, 0)
	tookBig, smallAfter := time.Duration(0), 0
	for now := start; now.Sub(start) < 10*time.Minute; now = now.Add(chaseItemEvery) {
		if c.held() {
			if hd, _ := c.due(now); hd != nil {
				if try(hd.x, now) && hd.x == big.x {
					tookBig = now.Sub(start)
				}
			}
			continue
		}
		for n := 0; n < 102 && len(q) > 0; n++ {
			it := q[0]
			q = q[1:]
			if try(it.x, now) {
				if it.x == big.x {
					tookBig = now.Sub(start)
				} else if tookBig > 0 {
					smallAfter++
				}
			}
			// Small re-takes keep coming: one taken is kept again.
			if it.x != big.x {
				q = append(q, item{it.x, it.steps})
			}
		}
		if tookBig > 0 && smallAfter > 0 {
			break
		}
	}
	if tookBig == 0 {
		t.Fatal("the deep roll was never taken in 10 minutes: the small re-takes starved it")
	}
	if tookBig > 30*time.Second {
		t.Fatalf("the deep roll was taken only after %v", tookBig)
	}
	if smallAfter == 0 {
		t.Fatal("the small re-takes did not go on once the deep roll was taken")
	}
	if c.held() {
		t.Fatal("a hold is left after the deep roll was taken")
	}
}

// C19: a held re-take handed and not tried within a second (its peer
// gone, or its entry no longer over the budget) is let go, and the
// others spend again.
func TestC19AHoldNotTriedIsLetGo(t *testing.T) {
	var c chaseSteps
	now := time.Unix(2_000_000, 0)
	x, y := hash.Hash{0x19, 1}, hash.Hash{0x19, 2}
	if !c.spendFor(900, 1000, now, y) || c.spendFor(500, 1000, now, x) || !c.holdFor(x, wire.Message{}, "p") {
		t.Fatal("a roll over what was left was not held")
	}
	if c.spendFor(1, 1000, now.Add(1500*time.Millisecond), y) {
		t.Fatal("another re-take spent while a roll was held")
	}
	hd, _ := c.due(now.Add(1500 * time.Millisecond))
	if hd == nil || hd.x != x {
		t.Fatal("the held roll was not handed in its second")
	}
	if hd, _ := c.due(now.Add(2600 * time.Millisecond)); hd != nil || c.held() {
		t.Fatal("a hold handed and not tried within a second was kept")
	}
	if !c.spendFor(1, 1000, now.Add(2600*time.Millisecond), y) {
		t.Fatal("the others did not spend again once the hold was let go")
	}
}
