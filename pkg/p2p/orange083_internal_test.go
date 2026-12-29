package p2p

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// ORANGE-083: a pool entry missing many credit entries waits under the
// ask for each. As each comes it is taken in again and waits again on
// those still missing, where it waits already: it is not kept there
// twice. Kept again each time, its copies doubled with each credit entry
// that came (up to the bounds of what may wait), and each was checked
// again as the next came: a pool entry of 32 credit entries, its credit
// entries sent one at a time, was checked some 10,000 times.
func TestAPoolEntryWaitingOnManyIsKeptOnceUnderEach(t *testing.T) {
	h := waitHost(Config{})
	sec := wire.Section{Depth: 1, Series: hash.Hash{0x5e}}
	p := &peer{h: h, id: "r", sendq: make(chan wire.Message, 256), done: make(chan struct{})}
	p.hello.Features = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}
	h.peers[p.id] = p
	now := time.Now()
	const n = 32
	var missing []hash.Hash
	for i := range n {
		missing = append(missing, hash.Hash{0xce, byte(i)})
	}
	h.waitOn(p, sec, wire.AskCreditEntries, missing, now)
	pe := wire.Message{Header: wire.Header{Type: wire.TypePoolEntry}, Body: []byte("a pool entry naming 32 credit entries")}
	waitOnRest := func(rest []hash.Hash) {
		var want []creditpool.Want
		for _, m := range rest {
			want = append(want, creditpool.Want{Kind: creditpool.WantCreditEntry, Hash: m})
		}
		res := node.PoolsAdded{Results: []seriesver.Result{{Pool: creditpool.Result{Missing: true, Want: want}}}}
		p.keepWaiting(pe, res, hash.Hash{}, hash.Hash{}, sec, now)
	}
	waitOnRest(missing)
	checks := 0
	for i, m := range missing {
		ws := p.takeWaiting(wire.AskCreditEntries, m)
		p.forget(wire.AskCreditEntries, m)
		for range ws {
			checks++ // taken in again: checked, and waits on the rest
			waitOnRest(missing[i+1:])
		}
		if got, _ := p.waitState(); got != n-1-i {
			t.Fatalf("after %d of %d credit entries came, %d copies wait; want %d, one under each still missing", i+1, n, got, n-1-i)
		}
	}
	if checks != n {
		t.Fatalf("the pool entry was taken in again %d times; want %d, once as each credit entry came", checks, n)
	}
}
