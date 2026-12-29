package p2p_test

import (
	"bufio"
	"net"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D594: a rival version's pool whose weight ask cannot go out (the peer
// has maxWeightAsks open, or the request pace is spent) is asked once
// there is room, not skipped by the rival cursor. S9-22's nodes at the
// ceiling, a connected to b through holdProxy, which plays the loaded
// box of the S9-22 join's rare 2-minute timeout:
//   - a's answers to b's follow request are lost, as they came after b's
//     follow timeout there, so b keeps a unlisted and pushes it no tips:
//     a learns of the rival chain's heavier pool only from its own
//     regular check;
//   - b's releases are held until a's first check round has filled its
//     16 weight asks with followed pools;
//   - b's weight replies are held until a has listed the rival versions
//     for a few rounds (300 ms each), so every rival pick of those rounds
//     finds no room.
//
// Once the replies go, the rival chain's first pool (the heavier one) is
// the first of its batch 1's pools a asks, and a selects the rival chain.
// Before D594 the cursor moved past that pool in the held rounds, and
// came back to it only after a lap of the version's 2,049 pools (about
// 40 s), when the pace rarely had room: a asked a later pool of that
// batch first, and in 5 of 6 runs did not select the rival chain in 20 s.
// The order is checked, not the time, so a loaded box cannot pass it
// late or fail it slow.
func TestD594ARivalPoolWithNoRoomIsAskedOnceThereIsRoom(t *testing.T) {
	t.Parallel()
	at := func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy {
		return step8At(t, false, info, id, creditpool.RuleTransactions, pools)
	}
	a, b, id, tip := rivalPastTheBudgetNodes(t, at)
	px := newHoldProxy(t, b.h.Addr(),
		[]wire.Type{wire.TypeFollowYes, wire.TypePartialYes},
		wire.TypeBatch, wire.TypeWeightReply)
	if err := a.h.Connect(px.addr); err != nil {
		t.Fatal(err)
	}
	eventuallyFor(t, 30*time.Second, "a's first round of 16 weight asks, of followed pools", func() bool {
		return px.sent(wire.TypeWeightAsk) >= 16
	}, a, b)
	px.release(wire.TypeBatch)
	eventuallyFor(t, 30*time.Second, "a to hold the rival chain", func() bool {
		hd, ok := a.n.Engine().Versions(id)
		return ok && hd.Has(tip) && len(hd.Forked()) > 0
	}, a, b)
	time.Sleep(2 * time.Second) // a few check rounds with no room
	if n := px.sent(wire.TypeWeightAsk); n != 16 {
		t.Fatalf("a sent %d weight asks with 16 open", n)
	}
	px.release(wire.TypeWeightReply)
	// The rival batch 1's pools, by id. Batch 1 of a's own chain (x1)
	// holds pool indices 2,047 to 4,093, so its cursor reaches the rival
	// batch's first index (4,000) only at its pool 1,953, long after
	// this test.
	home, ok := a.n.Engine().PoolHome(id)
	if !ok {
		t.Fatal("a holds no pools of the series")
	}
	const y1Pools = 2049
	y1 := make(map[hash.Hash]uint64, y1Pools)
	for k := range uint64(y1Pools) {
		pid, ok := home.PoolID(engine.PoolRange{Batch: tip, Count: y1Pools}, k)
		if !ok {
			t.Fatalf("a has no id for the rival batch 1's pool %d", k)
		}
		y1[pid] = k
	}
	eventuallyFor(t, 20*time.Second, "a to select the heavier rival chain once its asks have room", func() bool {
		hd, ok := a.n.Engine().Versions(id)
		return ok && hd.Tip() == tip
	}, a, b)
	for _, pid := range px.asked() {
		if k, ok := y1[pid]; ok {
			if k != 0 {
				t.Fatalf("a first asked the rival batch 1's pool %d, past its first, the heavier one", k)
			}
			return
		}
	}
	t.Fatal("a selected the rival chain without asking for any of its batch 1's pools")
}

// holdProxy hands frames between a dialing node and target. It drops the
// dialing node's frames of the types in drop, and holds target's frames
// of the types in hold until released, then sends them in order.
type holdProxy struct {
	addr string
	mu   sync.Mutex
	held map[wire.Type][]wire.Message
	open map[wire.Type]bool
	out  net.Conn // to the dialing node
	n    map[wire.Type]int
	asks []hash.Hash // the pools of the dialing node's weight asks, in order
}

func newHoldProxy(t *testing.T, target string, drop []wire.Type, hold ...wire.Type) *holdProxy {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	px := &holdProxy{addr: l.Addr().String(), held: map[wire.Type][]wire.Message{}, open: map[wire.Type]bool{}, n: map[wire.Type]int{}}
	for _, ty := range hold {
		px.held[ty] = nil
	}
	dropped := map[wire.Type]bool{}
	for _, ty := range drop {
		dropped[ty] = true
	}
	var wg sync.WaitGroup
	t.Cleanup(func() { l.Close(); wg.Wait() })
	wg.Add(1)
	go func() {
		defer wg.Done()
		c, err := l.Accept()
		if err != nil {
			return
		}
		d, err := net.Dial("tcp", target)
		if err != nil {
			c.Close()
			return
		}
		t.Cleanup(func() { c.Close(); d.Close() })
		px.mu.Lock()
		px.out = c
		px.mu.Unlock()
		// The hello is the first frame each way, in the four-field form;
		// every frame after it is five-field.
		pipe := func(src net.Conn, write func(wire.Message, bool)) {
			defer wg.Done()
			r := bufio.NewReader(src)
			for first := true; ; first = false {
				m, _, err := wire.ReadFrameFor(r, wire.MaxFrame, !first)
				if err != nil {
					return
				}
				write(m, !first)
			}
		}
		wg.Add(2)
		go pipe(c, func(m wire.Message, five bool) {
			px.mu.Lock()
			px.n[m.Type]++
			if m.Type == wire.TypeWeightAsk {
				if wa, err := wire.DecodeWeightAsk(m.Body); err == nil {
					px.asks = append(px.asks, wa.Pool)
				}
			}
			px.mu.Unlock()
			if dropped[m.Type] {
				return
			}
			wire.WriteFrameFor(d, m, five)
		})
		go pipe(d, func(m wire.Message, five bool) {
			px.mu.Lock()
			defer px.mu.Unlock()
			if _, hold := px.held[m.Type]; hold && five && !px.open[m.Type] {
				px.held[m.Type] = append(px.held[m.Type], m)
				return
			}
			wire.WriteFrameFor(c, m, five)
		})
	}()
	return px
}

// sent counts the frames of type ty the dialing node sent.
func (px *holdProxy) sent(ty wire.Type) int {
	px.mu.Lock()
	defer px.mu.Unlock()
	return px.n[ty]
}

// asked returns the pools of the dialing node's weight asks, in order.
func (px *holdProxy) asked() []hash.Hash {
	px.mu.Lock()
	defer px.mu.Unlock()
	return slices.Clone(px.asks)
}

// release sends target's held frames of type ty, in order, and holds no
// more.
func (px *holdProxy) release(ty wire.Type) {
	px.mu.Lock()
	defer px.mu.Unlock()
	px.open[ty] = true
	for _, m := range px.held[ty] {
		wire.WriteFrameFor(px.out, m, true)
	}
	px.held[ty] = nil
}
