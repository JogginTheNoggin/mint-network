package p2p_test

import (
	"net"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// endless writes n parts of per bytes of a pool entry whose total is
// 2^62, so it never ends (RED-197).
func endless(r *rawPeer, sec wire.Section, n, per int) {
	for i := 0; i < n; i++ {
		c := wire.CreditPart{Kind: wire.TypePoolEntry, Total: 1 << 62, Offset: uint64(i * per), Data: make([]byte, per)}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditPart, Section: sec}, Body: c.Encode()})
	}
}

// filesIn returns how many files dir holds.
func filesIn(t *testing.T, dir string) int {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return len(es)
}

// drain reads r for d, answering the node's follow requests and pings.
func drain(r *rawPeer, d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
	}
}

// RED-197 (D338): a peer not verified for the section never puts parts on
// disk: an endless item from it past what a join holds in memory is let
// go, and what it held is given back. A verified peer's goes to disk.
func TestBlue087AnUnverifiedPeersPartsNeverGoToDisk(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(60)) // given back after the node stops
	dir := t.TempDir()
	f, _ := partsSetupIn(t, dir)
	u := dialRawWith(t, f.a, nil, feats9) // follows nothing: never verified
	endless(u, f.sec, 20, 50)
	drain(u, 300*time.Millisecond)
	if n := filesIn(t, dir); n != 0 {
		t.Fatalf("%d parts files from an unverified peer", n)
	}
	eventually(t, "the unverified peer's join to be given back", func() bool { _, all := p2p.PartsHeld(f.a.h); return all == 0 })
	v := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verified(t, f.a, v)
	endless(v, f.sec, 4, 50)
	eventually(t, "a verified peer's parts to go to disk", func() bool { v.readUntil(time.Now().Add(5 * time.Millisecond)); return filesIn(t, dir) == 1 })
}

// RED-197, C27 (1), (3) (D338): each part is charged to its sender's
// entry budget as it comes. A verified honest peer pushes a legal item
// several times its range's share, and past PartsPushed, faster than its
// budget: the read waits for room in the budget rather than letting the
// item go, the item takes the over-share slot, and it is taken in bounded
// time with no new push.
func TestBlue087AnItemPastTheShareAndTheBudgetIsTaken(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(40))
	dir := t.TempDir()
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) {
		c.PartsOver, c.PartsDir = partsOver, dir
		cfg := tracking.DefaultConfig()
		cfg.Budgets[tracking.KindEntry] = 3
		cfg.Windows.Budget = time.Second
		c.Tracker, _ = tracking.New(cfg, "")
	})
	held := f.holdsCredit
	p2p.SetPartsBounds(f.a.h, 300, 120) // share 80; the item is 312 bytes
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verified(t, f.a, r)
	pushBatch(t, f, r)
	start := time.Now()
	sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 40) // 8 parts
	eventuallyFor(t, 20*time.Second, "a to take the item past its share and budget", func() bool {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
		return held()
	})
	if d := time.Since(start); d < time.Second {
		t.Fatalf("8 parts on a budget of 3 a second taken in %v: not charged as they came", d)
	}
	if strings.Contains(f.a.log.String(), "let an item sent in parts go") {
		t.Fatalf("an honest item was let go\n%s", f.a.log)
	}
	eventually(t, "the join to be given back", func() bool { _, all := p2p.PartsHeld(f.a.h); return all == 0 && filesIn(t, dir) == 0 })
}

// C27.1 (a) (D338): over-share joins of different ranges read in turns. A
// verified liar trickles an endless item just above PartsMinRate and holds
// its range's over-share turn; an honest verified peer from another range
// pushes a legal item about four times the share. The honest item is
// taken in bounded time while the liar is still sending.
func TestBlue087ATricklingLiarCannotHoldOutAnHonestItem(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(40))
	t.Cleanup(p2p.SetTurnSlice(300 * time.Millisecond))
	dir := t.TempDir()
	f, held := partsSetupIn(t, dir)
	p2p.SetPartsBounds(f.a.h, 300, 120) // share 80; the item is 312 bytes
	p2p.SetPartsMinRate(f.a.h, 1000)
	liar := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 2, liar, r)
	pushBatch(t, f, r)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			c := wire.CreditPart{Kind: wire.TypePoolEntry, Total: 1 << 50, Offset: uint64(i * 50), Data: make([]byte, 50)}
			if wire.WriteFrameFor(liar.c, wire.Message{Header: wire.Header{Type: wire.TypeCreditPart, Section: f.sec}, Body: c.Encode()}, liar.scope5) != nil {
				return
			}
			liar.readUntil(time.Now().Add(40 * time.Millisecond)) // 50 bytes each: 1250 B/s
		}
	}()
	defer func() { close(stop); <-done }()
	eventually(t, "the liar to hold its over-share turn", func() bool { return filesIn(t, dir) == 1 })
	sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 40)
	eventuallyFor(t, 15*time.Second, "a to take the honest item while the liar trickles", func() bool {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
		return held()
	})
	select {
	case <-done:
		t.Fatalf("the liar stopped sending before the honest item was taken\n%s", f.a.log)
	default:
	}
}

// C27.1 (b) (D338): at the disk's reserve, the join whose range holds the
// most disk is let go first, not the newest. A liar has filled the disk
// close to the reserve with an endless item and trickles on; an honest
// verified peer's item from another range needs the rest: the liar's join
// is let go and its file removed, and the honest item is taken. The liar
// trickles for two rate windows first, so the reserve compares it on its
// trickle, not on the burst that filled the disk: on that burst alone a
// loaded machine could judge the honest item, slowed by the node itself,
// the slower (Black's R52 note; D344).
func TestBlue087AtTheReserveTheRangeHoldingMostDiskGoesFirst(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(40))
	t.Cleanup(p2p.SetRateWindow(300 * time.Millisecond))
	t.Cleanup(p2p.SetTurnSlice(200 * time.Millisecond))
	dir := t.TempDir()
	const disk = 4000 // the reserve is 2%, 80 bytes
	t.Cleanup(p2p.SetDiskSpace(func(d string) (uint64, uint64, error) { return diskFree(d, disk) }))
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) { c.PartsOver, c.PartsDir, c.PartsReserve = partsOver, dir, 1 })
	held := f.holdsCredit
	p2p.SetPartsBounds(f.a.h, 300, 120)
	liar := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 2, liar, r)
	pushBatch(t, f, r)
	liar.silent = true           // nothing written between two parts of its item
	endless(liar, f.sec, 73, 50) // 3,650 bytes: 270 left above the reserve
	eventually(t, "the liar's file to fill the disk", func() bool {
		liar.readUntil(time.Now().Add(5 * time.Millisecond))
		free, _, _ := diskFree(dir, disk)
		return free <= 350
	})
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 73; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			c := wire.CreditPart{Kind: wire.TypePoolEntry, Total: 1 << 62, Offset: uint64(i * 50), Data: make([]byte, 50)}
			if wire.WriteFrameFor(liar.c, wire.Message{Header: wire.Header{Type: wire.TypeCreditPart, Section: f.sec}, Body: c.Encode()}, liar.scope5) != nil {
				return
			}
			liar.readUntil(time.Now().Add(250 * time.Millisecond))
		}
	}()
	defer func() { close(stop); <-done }()
	drain(r, 900*time.Millisecond) // the liar trickles past two windows
	sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 40)
	eventuallyFor(t, 15*time.Second, "a to take the honest item at the reserve", func() bool {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
		return held()
	})
	if !strings.Contains(f.a.log.String(), "the slowest on disk") {
		t.Fatalf("the liar's join was not the one let go\n%s", f.a.log)
	}
}

// diskFree is the free space the test's disk seam reports for dir.
func diskFree(dir string, disk uint64) (uint64, uint64, error) {
	var used uint64
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if fi, err := e.Info(); err == nil {
			used += uint64(fi.Size())
		}
	}
	return disk - min(used, disk), disk, nil
}

// C27 (4) (D338): a verified honest peer that sends a legal item over its
// share at half PartsMinRate is cut once; its catch-up on the
// reconnect (here a new connection from the same address) sends it again
// at the same rate, now needed at half, and it is taken. While it sends
// the parts it answers nothing: on a loaded machine the node's follow
// request could come mid-item, and its answer between two parts is
// malformed; and the second try waits until the second connection itself
// is verified (Black's R52 note; D344).
func TestBlue087AHalfRateSenderFinishesOnItsNextTry(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(40))
	t.Cleanup(p2p.SetPartsTiming(100*time.Millisecond, time.Minute))
	f, held := partsSetup(t)
	p2p.SetPartsBounds(f.a.h, 300, 120) // share 80; the item is 312 bytes
	p2p.SetPartsMinRate(f.a.h, 1000)
	slow := func(r *rawPeer) {
		r.silent = true // nothing written between two parts
		defer func() { r.silent = false }()
		for _, m := range wire.SplitCreditItem(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: f.sec}, Body: f.ce.Encode()}, 40) {
			r.write(m)
			end := time.Now().Add(80 * time.Millisecond) // 40 bytes each: 500 B/s
			for time.Now().Before(end) {
				if _, _, err := r.readUntil(end); err != nil {
					if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
						return
					}
				}
			}
		}
	}
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verified(t, f.a, r)
	pushBatch(t, f, r)
	slow(r)
	r.expectClosed()
	if held() {
		t.Fatal("taken on the first try at half the rate: the test did not cut it")
	}
	// The first connection gone, so the one verified peer counted next
	// is the second, not the first not yet dropped.
	eventually(t, "a to drop the first connection", func() bool { return len(f.a.h.Peers()) == 0 })
	r2 := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 1, r2)
	slow(r2)
	eventuallyFor(t, 10*time.Second, "a to take the item on its next try", func() bool {
		r2.readUntil(time.Now().Add(20 * time.Millisecond))
		return held()
	})
}

// RED-197 (C26 (4), D338): an item whose parts stop coming ends its
// connection once it falls behind PartsMinRate, and what it held is given
// back.
func TestBlue087AStalledItemEndsItsConnection(t *testing.T) {
	t.Cleanup(p2p.SetPartsTiming(200*time.Millisecond, time.Second))
	f, _ := partsSetup(t)
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verified(t, f.a, r)
	endless(r, f.sec, 1, 50)
	start := time.Now()
	r.expectClosed()
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("closed after %v", d)
	}
	eventually(t, "the join to be given back", func() bool { _, all := p2p.PartsHeld(f.a.h); return all == 0 })
}

// RED-197 (C26 (1), (2), D338): a pushed item let go for want of disk has
// its sender connected again once there is room, so its catch-up sends
// the tip again; here a new connection sends it, and it is taken. An item
// in answer to an ask (a request id) is not: its ask stays open, to time
// out and be asked again, and its connection stays.
func TestBlue087APushedItemLetGoForRoomIsSentAgain(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(60)) // given back after the node stops
	t.Cleanup(p2p.SetPartsTiming(30*time.Second, 100*time.Millisecond))
	var free atomic.Uint64
	t.Cleanup(p2p.SetDiskSpace(func(string) (uint64, uint64, error) { return free.Load(), 1 << 40, nil }))
	dir := t.TempDir()
	f, held := partsSetupIn(t, dir)
	free.Store(1 << 40)
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verified(t, f.a, r)
	pushBatch(t, f, r)
	q := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 2, r, q)
	free.Store(0)
	sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 50)
	var rid hash.Hash
	rid[0] = 1
	for _, m := range wire.SplitCreditItem(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: f.sec, RequestID: rid}, Body: f.ce.Encode()}, 50) {
		q.write(m)
	}
	drain(r, 300*time.Millisecond)
	drain(q, 10*time.Millisecond)
	if held() {
		t.Fatal("an item was taken from parts the node had no disk for")
	}
	free.Store(1 << 40)
	r.expectClosed() // connected again for its tips
	if _, _, err := q.readUntil(time.Now().Add(500 * time.Millisecond)); err != nil {
		if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
			t.Fatalf("the peer whose answer was let go was disconnected: %v", err)
		}
	}
	r2 := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 2, q, r2)
	sendParts(r2, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 50)
	sendParts(r2, f.sec, wire.TypePoolEntry, f.pe.Encode(), 50)
	eventuallyFor(t, 15*time.Second, "a to take the item sent again", func() bool {
		r2.readUntil(time.Now().Add(20 * time.Millisecond))
		return held()
	})
}

// W-54 (D339): parts past the entry budget wait for room and earn their
// sender no offence. Two verified connections tracked as one address
// push parts at once on a budget of 3 a second: the reads wait, and no
// flag is added.
func TestW54PartsPastTheBudgetEarnNoOffence(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(1 << 20))
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) {
		c.PartsOver = partsOver
		cfg := tracking.DefaultConfig()
		cfg.Budgets[tracking.KindEntry] = 3
		cfg.Windows.Budget = time.Second
		cfg.LoopbackAsOne = true
		c.Tracker, _ = tracking.New(cfg, "")
	})
	r1 := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	r2 := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 2, r1, r2)
	endless(r1, f.sec, 12, 20)
	endless(r2, f.sec, 12, 20)
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		r1.readUntil(time.Now().Add(10 * time.Millisecond))
		r2.readUntil(time.Now().Add(10 * time.Millisecond))
	}
	now := time.Now()
	for _, key := range f.a.h.Tracker().Keys() {
		if st := f.a.h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged %.1f for parts past the budget\n%s", key, st.FlagTotal, f.a.log)
		}
	}
}

// trickle writes parts of an endless pool entry from r, n at once each
// every, until stop closes; it closes done when it ends.
func trickle(r *rawPeer, sec wire.Section, per int, every time.Duration, stop, done chan struct{}) {
	defer close(done)
	for i := 0; ; i++ {
		select {
		case <-stop:
			return
		default:
		}
		c := wire.CreditPart{Kind: wire.TypePoolEntry, Total: 1 << 62, Offset: uint64(i * per), Data: make([]byte, per)}
		if wire.WriteFrameFor(r.c, wire.Message{Header: wire.Header{Type: wire.TypeCreditPart, Section: sec}, Body: c.Encode()}, r.scope5) != nil {
			return
		}
		r.readUntil(time.Now().Add(every))
	}
}

// C27.2 (D339): at the reserve the slowest join on disk is let go first,
// not the one whose range holds the most. Four liars from four ranges
// trickle endless items at a low rate, together holding the free disk
// less half an honest item, each less than the honest item's file when
// the reserve is reached; an honest verified peer pushes at full speed.
// The honest item is taken with no new push, and a liar's join is the
// one let go.
func TestC272AtTheReserveTheSlowestJoinGoesFirst(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(40))
	t.Cleanup(p2p.SetTurnSlice(200 * time.Millisecond))
	dir := t.TempDir()
	const disk = 700 // the reserve is 2%, 14 bytes; the item is 312
	t.Cleanup(p2p.SetDiskSpace(func(d string) (uint64, uint64, error) { return diskFree(d, disk) }))
	f := newLayersFixtureWith(t, "a", func(c *p2p.Config) { c.PartsOver, c.PartsDir, c.PartsReserve = partsOver, dir, 1 })
	held := f.holdsCredit
	p2p.SetPartsBounds(f.a.h, 300, 1<<20) // share 80
	liars := make([]*rawPeer, 4)
	for i := range liars {
		liars[i] = dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	}
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 5, append(liars, r)...)
	pushBatch(t, f, r)
	stop := make(chan struct{})
	var dones []chan struct{}
	for _, l := range liars {
		done := make(chan struct{})
		dones = append(dones, done)
		go trickle(l, f.sec, 40, 400*time.Millisecond, stop, done)
	}
	defer func() {
		close(stop)
		for _, d := range dones {
			<-d
		}
	}()
	// Each liar holds 120 bytes on disk (480 in all, about the free disk
	// less half the item) before the honest item comes.
	eventually(t, "the liars to fill the disk", func() bool {
		free, _, _ := diskFree(dir, disk)
		return free <= 700-480
	})
	sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 40)
	eventuallyFor(t, 20*time.Second, "a to take the honest item at the reserve", func() bool {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
		return held()
	})
	if !strings.Contains(f.a.log.String(), "the slowest on disk") {
		t.Fatalf("no liar's join was let go\n%s", f.a.log)
	}
}

// C49 term 6 (CO-02): the credit path's wait for disk space is what poon
// doctor and the metrics read (p2p.WaitDisk, RED-022's condition D124),
// now that the pool-wide chase that set it is gone. An item pushed in
// parts below the reserve is let go and the node waits, from then; once
// the disk has room again the wait ends.
func TestCO02DiskWaitIsTheCreditPaths(t *testing.T) {
	t.Cleanup(p2p.SetJoinInMemory(60))
	t.Cleanup(p2p.SetPartsTiming(30*time.Second, 100*time.Millisecond))
	var free atomic.Uint64
	t.Cleanup(p2p.SetDiskSpace(func(string) (uint64, uint64, error) { return free.Load(), 1 << 40, nil }))
	f, held := partsSetupIn(t, t.TempDir())
	free.Store(1 << 40)
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verified(t, f.a, r)
	pushBatch(t, f, r)
	if _, ok := f.a.h.DiskWaitSince(); ok {
		t.Fatal("waiting for disk with room to spare")
	}
	free.Store(0)
	before := time.Now()
	sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 50)
	eventually(t, "a to wait for disk space", func() bool {
		drain(r, 10*time.Millisecond)
		_, ok := f.a.h.DiskWaitSince()
		return ok
	})
	if since, _ := f.a.h.DiskWaitSince(); since.Before(before.Add(-time.Second)) {
		t.Fatalf("the wait began %v, before the item was sent", since)
	}
	if held() {
		t.Fatal("an item was taken from parts the node had no disk for")
	}
	free.Store(1 << 40)
	eventually(t, "the wait to end once there is room", func() bool {
		_, ok := f.a.h.DiskWaitSince()
		return !ok
	})
}
