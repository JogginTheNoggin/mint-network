package p2p

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-186 (D298): one sender keeps its quarter of the chase full of
// re-takes whose rolls each cost a share of the step budget, adding a new
// one for each taken. Another sender's entry with a 10-step roll, kept
// once, is still taken within a few seconds, whatever the share: the
// senders take turns, so the honest entry is tried early in each second;
// and once a held roll (C19) is taken the next turn is the next sender's,
// so when the attacker's rolls fill whole seconds the next hold is the
// honest entry's. Before, taken oldest first, it waited 7.7 s at a
// thousandth of the budget, 73 s at a hundredth and 23 minutes at a tenth.
//
// This drives the real itemChase and chaseSteps with simulated time, as
// chaseItemsLoop and takeCreditItemFree do: each 100 ms a tenth of
// p2p.chase_items_per_second is taken; a re-take refused for steps is
// held for the next second or kept again.
func TestBlue078ASenderFullOfCostlyRollsDoesNotStarveAnother(t *testing.T) {
	const (
		rate   = DefaultChaseStepRate
		limit  = DefaultChaseItemBytes
		honest = uint64(10)
	)
	for _, cost := range []uint64{rate / 2000, rate / 1000, rate / 100, rate / 10, rate / 2, rate - 5, 2 * rate} {
		took, ok := chaseRace(cost, honest, rate, limit, time.Minute)
		t.Logf("attacker rolls of %d steps: honest taken after %v", cost, took)
		if !ok || took > 3*time.Second {
			t.Errorf("attacker rolls of %d steps: the honest entry taken %v (in a minute: %v), want within 3 s", cost, took, ok)
		}
	}
}

// chaseRace keeps an attacker's quarter of the chase full of re-takes of
// cost steps each, keeps one honest re-take of honest steps, and reports
// how long until the honest one is taken, within limit.
func chaseRace(cost, honest uint64, rate, bytes int, limit time.Duration) (time.Duration, bool) {
	var c itemChase
	var s chaseSteps
	body := make([]byte, 300-waitOverhead)
	n := uint64(0)
	attack := func() {
		n++
		var x hash.Hash
		binary.LittleEndian.PutUint64(x[:], n)
		m := wire.Message{Body: body}
		m.Header.RequestID = x
		c.add(m, x, "a", bytes)
	}
	for c.byPeer["a"]+len(body)+waitOverhead <= bytes/4 {
		attack()
	}
	hx := hash.Hash{0xbe, 0x78}
	hm := wire.Message{Body: body}
	hm.Header.RequestID = hx
	// The attacker runs alone for a while first, and the honest entry
	// is kept between ticks, a little after a second has begun.
	const warm = 10*time.Second + 30*time.Millisecond

	start := time.Unix(1_000_000, 0)
	per := max(1, chaseItemRate(0)/10)
	done := false
	try := func(it chaseItem, now time.Time) {
		x := itemKey(it)
		steps := cost
		if it.from == "h" {
			steps = honest
		}
		if s.spendFor(steps, rate, now, x) {
			chaseTried(&s, &c, x, it.from)
			if it.from == "h" {
				done = true
			} else {
				attack() // the attacker keeps its quarter full
			}
			return
		}
		if !s.holdFor(x, it.m, it.from) {
			c.add(it.m, x, it.from, bytes)
		}
	}
	kept := false
	for d := time.Duration(0); d <= warm+limit; d += chaseItemEvery {
		now := start.Add(d)
		if !kept && d+chaseItemEvery > warm {
			c.add(hm, hx, "h", bytes)
			kept = true
		}
		if s.held() {
			if hd, _ := s.due(now); hd != nil {
				try(chaseItem{m: hd.m, from: hd.from, size: hd.size}, now)
			}
		} else {
			for _, it := range c.take(per) {
				try(it, now)
				if done {
					break
				}
			}
		}
		if done {
			return d + chaseItemEvery - warm, true
		}
	}
	return 0, false
}
