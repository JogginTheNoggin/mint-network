package p2p

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// BenchmarkInboxDeep: what a queued message costs to take out of an inbox
// queue that holds q, as a burst of pushed pool items fills one (step
// 6a). Each round takes the queue's share (1 for unlisted senders, 8 for
// priority ones).
func BenchmarkInboxDeep(b *testing.B) {
	for _, q := range []int{64, 1024} {
		for _, c := range []peers.Category{peers.CatPriority, peers.CatUnlisted} {
			b.Run(fmt.Sprintf("queued=%d/cat=%d", q, c), func(b *testing.B) {
				in := newInbox([4]int{8, 4, 2, 1}, q, DefaultQueueBytes)
				ctx := context.Background()
				m := wire.Message{Body: make([]byte, wire.LeveledSize)}
				b.ResetTimer()
				for done := 0; done < b.N; {
					for i := 0; i < q; i++ {
						in.put(c, job{m: m, size: 100})
					}
					for left := q; left > 0; {
						left -= len(in.round(ctx))
					}
					done += q
				}
			})
		}
	}
}

// ORANGE-072: the queues keep their order and their byte counts as they
// are taken a share at a time.
func TestInboxKeepsOrder(t *testing.T) {
	in := newInbox([4]int{3, 1, 1, 1}, 100, DefaultQueueBytes)
	for i := 0; i < 50; i++ {
		in.put(peers.CatPriority, job{size: i + 1})
		if i%7 == 0 {
			in.put(peers.CatUnlisted, job{size: 1000 + i})
		}
	}
	var pri, unl []int
	added := false
	for len(pri) < 51 || len(unl) < 8 {
		for _, j := range in.round(context.Background()) {
			if j.size >= 1000 {
				unl = append(unl, j.size)
			} else {
				pri = append(pri, j.size)
			}
		}
		if len(pri) >= 20 && !added {
			in.put(peers.CatPriority, job{size: 51})
			added = true
		}
	}
	for i, s := range pri {
		if s != i+1 {
			t.Fatalf("priority job %d is %d", i, s)
		}
	}
	for i := 1; i < len(unl); i++ {
		if unl[i] <= unl[i-1] {
			t.Fatalf("unlisted out of order: %v", unl)
		}
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.bytes != [4]int{} {
		t.Fatalf("bytes left %v", in.bytes)
	}
}

// ORANGE-073: the open asks counted by kind follow the asks held, so a
// pushed entry is hashed to match them only while one of its kind is
// open.
func TestAskedCountsFollowAsks(t *testing.T) {
	p := &peer{asked: map[askKey]time.Time{}}
	add := func(kind uint8, b byte) {
		p.asked[askKey{kind, hash.Hash{b}}] = time.Now()
		p.askedN[kind]++
	}
	add(wire.AskCreditEntries, 1)
	add(wire.AskCreditEntries, 2)
	add(wire.AskPoolEntries, 3)
	if !p.asking(wire.AskCreditEntries) || !p.asking(wire.AskPoolEntries) || p.asking(wire.AskBatchOf) {
		t.Fatalf("counts %v", p.askedN)
	}
	if p.answered(wire.AskCreditEntries, hash.Hash{9}) {
		t.Fatal("an entry not asked for answered an ask")
	}
	if !p.answered(wire.AskCreditEntries, hash.Hash{1}) || p.askedN[wire.AskCreditEntries] != 2 {
		t.Fatalf("an answer not yet taken: %v", p.askedN)
	}
	p.forget(wire.AskCreditEntries, hash.Hash{1})
	p.forget(wire.AskCreditEntries, hash.Hash{2})
	p.forget(wire.AskCreditEntries, hash.Hash{2})
	p.forget(wire.AskPoolEntries, hash.Hash{3})
	if p.asking(wire.AskCreditEntries) || p.asking(wire.AskPoolEntries) || len(p.asked) != 0 || p.askedN != [wire.AskReleases + 1]int{} {
		t.Fatalf("all answered: counts %v, %d held", p.askedN, len(p.asked))
	}
}
