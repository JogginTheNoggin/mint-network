package p2p_test

import (
	"bytes"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// feats9 lists credit items in parts (S6-13, D337).
var feats9 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.CreditPartsVersion}, {Name: wire.FeatureScope5, Ver: 1}}

// partsOver is the item size past which these tests' node sends parts:
// small, so items a test builds stand for one larger than a frame.
const partsOver = 128

// partsSetup starts a node holding batches 0 and 1 of an open chain,
// which sends items over partsOver in parts, and builds a credit entry
// and a pool entry of batch 2's first pool, each larger than partsOver.
// Batch 2 is pushed to the node before an item is sent.
func partsSetup(t *testing.T) (f layersFixture, held func() bool) {
	t.Helper()
	return partsSetupIn(t, "")
}

// partsSetupIn is partsSetup with the node's parts directory dir.
func partsSetupIn(t *testing.T, dir string) (f layersFixture, held func() bool) {
	t.Helper()
	f = newLayersFixtureWith(t, "a", func(c *p2p.Config) { c.PartsOver, c.PartsDir = partsOver, dir })
	if len(f.ce.Encode()) <= partsOver || len(f.pe.Encode()) <= partsOver {
		t.Fatalf("items of %d and %d bytes: not over %d", len(f.ce.Encode()), len(f.pe.Encode()), partsOver)
	}
	return f, f.holdsCredit
}

// pushBatch pushes f's batch from r and waits until the node holds it.
func pushBatch(t *testing.T, f layersFixture, r *rawPeer) {
	t.Helper()
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: f.sec}, Body: f.newest.Encode()})
	eventually(t, "the node to hold the batch", func() bool {
		r.readUntil(time.Now().Add(5 * time.Millisecond))
		return f.a.n.Engine().HoldsPoolID(f.id, f.pid)
	})
}

// sendParts writes item body of type ty to r as parts of per bytes.
func sendParts(r *rawPeer, sec wire.Section, ty wire.Type, body []byte, per int) {
	for _, m := range wire.SplitCreditItem(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: body}, per) {
		r.write(m)
	}
}

// readItem reads from r until an item of type ty comes, whole or joined
// from parts (checking each part follows the last), and returns its body
// and how many parts it came in.
func readItem(t *testing.T, r *rawPeer, ty wire.Type) ([]byte, int) {
	t.Helper()
	var buf []byte
	parts := 0
	deadline := time.Now().Add(15 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("waiting for a %s: %v", ty, err)
		}
		switch m.Type {
		case ty:
			if parts > 0 {
				t.Fatalf("a whole %s inside an item's parts", ty)
			}
			return m.Body, 0
		case wire.TypeCreditPart:
			c, err := wire.DecodeCreditPart(m.Body)
			if err != nil || c.Kind != ty || c.Offset != uint64(len(buf)) {
				t.Fatalf("part %+v %v after %d bytes", c, err, len(buf))
			}
			buf, parts = append(buf, c.Data...), parts+1
			if uint64(len(buf)) == c.Total {
				return buf, parts
			}
		default:
			if parts > 0 {
				t.Fatalf("a %s inside an item's parts", m.Type)
			}
		}
	}
}

// S6-13 (G14.7, D337): a credit entry and a pool entry too large for one
// frame (here, over PartsOver) cross in parts both ways. A peer at the
// parts version sends them as parts, and the node takes them; the node
// passes them on as parts to a peer at that version. (A peer below it,
// once sent them whole, is not kept since S9-23, D498: see the end of
// TestS613APartThatDoesNotFollowItsItemIsRefused.)
func TestS613ItemsTooLargeForAFrameCrossInParts(t *testing.T) {
	f, held := partsSetup(t)
	a, sec, ce, pe := f.a, f.sec, f.ce, f.pe
	r := dialRawWith(t, a, []wire.Section{sec}, feats9)
	o9 := dialRawWith(t, a, []wire.Section{sec}, feats9)
	verifiedN(t, a, 2, r, o9)
	pushBatch(t, f, r)
	eventuallyFor(t, 15*time.Second, "a to take the items sent in parts", func() bool {
		sendParts(r, sec, wire.TypeCreditEntry, ce.Encode(), 50)
		sendParts(r, sec, wire.TypePoolEntry, pe.Encode(), 50)
		for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end) && !held(); {
			r.readUntil(time.Now().Add(20 * time.Millisecond))
		}
		return held()
	})
	for _, want := range []struct {
		ty   wire.Type
		body []byte
	}{{wire.TypeCreditEntry, ce.Encode()}, {wire.TypePoolEntry, pe.Encode()}} {
		if got, n := readItem(t, o9, want.ty); n < 2 || !bytes.Equal(got, want.body) {
			t.Fatalf("%s to a peer at the parts version: %d parts, same bytes %v", want.ty, n, bytes.Equal(got, want.body))
		}
	}
}

// S6-13 (D337): a cut is only ever between whole items. Another message
// before an item's last part, or a part that does not start where the
// last ended, is refused, and the peer is disconnected.
func TestS613APartThatDoesNotFollowItsItemIsRefused(t *testing.T) {
	f, held := partsSetup(t)
	a, sec, ce := f.a, f.sec, f.ce
	body := ce.Encode()
	parts := wire.SplitCreditItem(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: body}, 50)
	cases := map[string]func(r *rawPeer){
		"another message inside": func(r *rawPeer) {
			r.write(parts[0])
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: body})
		},
		"a gap": func(r *rawPeer) {
			r.write(parts[0])
			r.write(parts[2])
		},
		"a first part past 0": func(r *rawPeer) { r.write(parts[1]) },
	}
	for name, send := range cases {
		t.Run(name, func(t *testing.T) {
			r := dialRawWith(t, a, []wire.Section{sec}, feats9)
			verified(t, a, r)
			send(r)
			r.expectClosed()
		})
	}
	// A peer below the parts version may not send parts at all: since
	// S9-23 (D498) it is refused at the hello, before it can send any.
	if closed, _ := dialBelowFloor(t, a, feats8, 5*time.Second); !closed {
		t.Fatal("a peer below the parts version was kept")
	}
	if held() {
		t.Fatal("an item from refused parts was taken")
	}
}

// S6-13 (D337): past what a join holds in memory, an item's parts go to a
// file in the parts directory, as a requested large entry's do (RED-022),
// and the file is gone once the item is taken. When that disk is down to
// its reserve the item is let go, not taken, with no blame on the sender:
// its connection stays, and the item sent again whole is taken.
func TestS613PartsPastMemoryGoToDiskAndAFullDiskLetsTheItemGo(t *testing.T) {
	defer p2p.SetJoinInMemory(60)()
	for _, full := range []bool{false, true} {
		name := map[bool]string{false: "room", true: "full"}[full]
		t.Run(name, func(t *testing.T) {
			var free atomic.Uint64
			free.Store(1 << 40)
			if full {
				free.Store(0)
			}
			defer p2p.SetDiskSpace(func(string) (uint64, uint64, error) { return free.Load(), 1 << 40, nil })()
			dir := t.TempDir()
			f, held := partsSetupIn(t, dir)
			r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
			verified(t, f.a, r)
			pushBatch(t, f, r)
			empty := func() bool {
				es, err := os.ReadDir(dir)
				return err == nil && len(es) == 0
			}
			if !full {
				eventuallyFor(t, 15*time.Second, "a to take the items sent in parts", func() bool {
					sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 50)
					sendParts(r, f.sec, wire.TypePoolEntry, f.pe.Encode(), 50)
					for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end) && !held(); {
						r.readUntil(time.Now().Add(20 * time.Millisecond))
					}
					return held()
				})
				eventually(t, "the parts' files to be removed", empty)
				return
			}
			sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 50)
			sendParts(r, f.sec, wire.TypePoolEntry, f.pe.Encode(), 50)
			for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end); {
				r.readUntil(time.Now().Add(20 * time.Millisecond))
			}
			if held() {
				t.Fatal("an item was taken from parts the node had no disk for")
			}
			if !empty() {
				t.Fatal("parts left on disk after the item was let go")
			}
			// Not blamed: the same connection takes the items whole.
			eventuallyFor(t, 15*time.Second, "a to take the items sent whole after", func() bool {
				r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: f.sec}, Body: f.ce.Encode()})
				r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: f.sec}, Body: f.pe.Encode()})
				for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end) && !held(); {
					r.readUntil(time.Now().Add(20 * time.Millisecond))
				}
				return held()
			})
		})
	}
}

// W-53 (D339): an item too large for one frame (here, over a lowered
// frame limit) was left out for a peer below the parts version, with one
// log line. Since S9-23 (D498) such a peer is refused at the hello, so no
// kept peer is below the version: the item goes in parts to every kept
// peer, and nothing is left out. The leaving-out code is dead (listed for
// the retire plan's step 3).
func TestW53AnItemTooLargeForAFrameIsLeftOutForAPeerBelowTheVersion(t *testing.T) {
	f, held := partsSetup(t)
	limit := len(f.ce.Encode()) // with its header the credit entry is over it; the pool entry, under
	if len(f.pe.Encode())+150 > limit {
		t.Fatalf("the pool entry of %d bytes may not fit a frame of %d: the test needs one that does", len(f.pe.Encode()), limit)
	}
	t.Cleanup(p2p.SetFrameLimit(limit))
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	o9 := dialRawWith(t, f.a, []wire.Section{f.sec}, feats9)
	verifiedN(t, f.a, 2, r, o9)
	if closed, _ := dialBelowFloor(t, f.a, feats8, 5*time.Second); !closed {
		t.Fatal("a peer below the parts version was kept")
	}
	pushBatch(t, f, r)
	eventuallyFor(t, 15*time.Second, "a to take the items", func() bool {
		sendParts(r, f.sec, wire.TypeCreditEntry, f.ce.Encode(), 50)
		sendParts(r, f.sec, wire.TypePoolEntry, f.pe.Encode(), 50)
		for end := time.Now().Add(500 * time.Millisecond); time.Now().Before(end) && !held(); {
			r.readUntil(time.Now().Add(20 * time.Millisecond))
		}
		return held()
	})
	if got, n := readItem(t, o9, wire.TypeCreditEntry); n < 2 || !bytes.Equal(got, f.ce.Encode()) {
		t.Fatalf("the credit entry to a peer at the parts version: %d parts", n)
	}
	if strings.Contains(f.a.log.String(), "left out for a peer below the parts version") {
		t.Fatalf("an item was left out with no peer below the version kept\n%s", f.a.log)
	}
}
