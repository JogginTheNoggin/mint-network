package p2p_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

var feats6 = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 6}}

// layersFixture is a node a holding batches up to n-1 of an explicit
// series, and the next batch with a credit entry and a pool entry of one
// of its pools, as a peer would push them.
type layersFixture struct {
	a      *tnode
	id     hash.Hash
	sec    wire.Section
	newest series.Release
	ce     *credit.Entry
	ceHash hash.Hash
	pe     *poolentry.Entry
	pid    hash.Hash
	full   *series.Series
}

func newLayersFixture(t *testing.T, name string) layersFixture {
	t.Helper()
	return newLayersFixtureWith(t, name, nil)
}

// newLayersFixtureWith is newLayersFixture with the node's config edited.
func newLayersFixtureWith(t *testing.T, name string, edit func(*p2p.Config)) layersFixture {
	t.Helper()
	const n = 2
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, n+1, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, name, p, x[:n], edit)
	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	h := full.Hash()
	k := x[n].Batch.StartPool
	pid := full.PoolID(k)
	serial, _ := full.PoolRange(k)
	claim := testutil.NewKeys(full).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), full, serial, credit.Root(h, pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(full, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), full, heads, poolentry.Root(h, pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	hd, ok := a.n.Engine().Versions(s.ID())
	if !ok {
		t.Fatal("no batch versions")
	}
	eventually(t, "the node to index the pools it holds", func() bool { return !hd.Indexing() })
	return layersFixture{a: a, id: s.ID(), sec: wire.SeriesSection(p.Issuer, s.ID()), newest: x[n], ce: ce, ceHash: ce.Hash(full), pe: pe, pid: pid, full: full}
}

// grind returns n distinct layers on target at level v.
func (f layersFixture) grind(t *testing.T, v layer.Level, target hash.Hash, n int) []layer.Leveled {
	t.Helper()
	out := make([]layer.Leveled, 0, n)
	var next uint64
	for len(out) < n {
		l, ok := layer.GrindLeveled(f.full.Hash(), v, target, next, f.full.MinLayerStrength(), 1<<26)
		if !ok {
			t.Fatal("no layer")
		}
		out = append(out, l)
		next = l.Nonce + 1
	}
	return out
}

// counted returns the nonces tn counted on target at level v, in order.
func counted(tn *tnode, id, pid hash.Hash, v layer.Level, target hash.Hash) []uint64 {
	var out []uint64
	for {
		ns, more := tn.n.Engine().LayersPage(id, pid, v, target, len(out), wire.MaxLayersReply)
		out = append(out, ns...)
		if !more || len(ns) == 0 {
			return out
		}
	}
}

// askLayersRaw sends a layers ask from r and reads its reply.
func askLayersRaw(t *testing.T, r *rawPeer, sec wire.Section, a wire.LayersAsk) (wire.LayersReply, bool) {
	t.Helper()
	body := a.Encode()
	rid := wire.RequestID(wire.TypeLayersAsk, sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersAsk, Section: sec, RequestID: rid}, Body: body})
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no layers reply: %v", err)
		}
		if m.Type != wire.TypeLayersReply || m.RequestID != rid {
			continue
		}
		rep, err := wire.DecodeLayersReply(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		return rep, m.More()
	}
}

// pushHeld pushes f's batch, credit entry and pool entry from r and waits
// until the node holds the credit entry and the pool entry.
func (f layersFixture) pushHeld(t *testing.T, r *rawPeer) {
	t.Helper()
	push := func(ty wire.Type, body []byte) {
		r.write(wire.Message{Header: wire.Header{Type: ty, Section: f.sec}, Body: body})
	}
	push(wire.TypeRelease, f.newest.Encode())
	eventually(t, "the node to hold the batch", func() bool {
		r.readUntil(time.Now().Add(5 * time.Millisecond))
		return f.a.n.Engine().HoldsPoolID(f.id, f.pid)
	})
	for {
		push(wire.TypeCreditEntry, f.ce.Encode())
		push(wire.TypePoolEntry, f.pe.Encode())
		ok := false
		for end := time.Now().Add(time.Second); time.Now().Before(end); {
			r.readUntil(time.Now().Add(20 * time.Millisecond))
			if f.holdsCredit() && f.holdsPoolEntry() {
				ok = true
				break
			}
		}
		if ok {
			return
		}
	}
}

// holdsCredit reports whether the node holds f's credit entry.
func (f layersFixture) holdsCredit() bool {
	hd, ok := f.a.n.Engine().Versions(f.id)
	if !ok {
		return false
	}
	_, ok = hd.CreditEntry(f.ceHash)
	return ok
}

// holdsPoolEntry reports whether the node holds f's pool entry. A
// caller that posts or counts work on the pool entry waits for it as
// well as for the credit entry: under a loaded run the pool entry can be
// taken in after the credit entry (the TestS809 flake, D475).
func (f layersFixture) holdsPoolEntry() bool {
	hd, ok := f.a.n.Engine().Versions(f.id)
	if !ok {
		return false
	}
	_, ok = hd.PoolEntry(f.pe.Hash(f.full.Hash()))
	return ok
}

// S6-07 (G14.3, D312): two nodes that counted the same layers in
// different orders answer a layers ask each in its own order, a bounded
// page at a time with the more marker until the last.
func TestLayersAskIsAnsweredInArrivalOrder(t *testing.T) {
	const n = wire.MaxLayersReply + 3
	f := newLayersFixture(t, "a")
	g := newLayersFixture(t, "b")
	ls := f.grind(t, layer.LevelCreditEntry, f.ceHash, n)
	rev := slices.Clone(ls)
	slices.Reverse(rev)
	for _, c := range []struct {
		f     layersFixture
		order []layer.Leveled
	}{{f, ls}, {g, rev}} {
		r := dialRawWith(t, c.f.a, []wire.Section{c.f.sec}, feats6)
		verifiedN(t, c.f.a, 1, r)
		c.f.pushHeld(t, r)
		for _, l := range c.order {
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: c.f.sec}, Body: wire.EncodeLeveled(c.f.pid, l)})
		}
		eventually(t, "the node to count every layer", func() bool {
			r.readUntil(time.Now().Add(5 * time.Millisecond))
			return len(counted(c.f.a, c.f.id, c.f.pid, layer.LevelCreditEntry, c.f.ceHash)) == n
		})
		var got []uint64
		for page := 0; ; page++ {
			rep, more := askLayersRaw(t, r, c.f.sec, wire.LayersAsk{Pool: c.f.pid, Level: layer.LevelCreditEntry, Target: c.f.ceHash, From: uint32(len(got)), Nonce: uint64(page)})
			if len(rep.Nonces) > wire.MaxLayersReply {
				t.Fatalf("a page of %d layers", len(rep.Nonces))
			}
			got = append(got, rep.Nonces...)
			if !more {
				break
			}
			if page > 3 {
				t.Fatal("too many pages")
			}
		}
		want := make([]uint64, len(c.order))
		for i, l := range c.order {
			want[i] = l.Nonce
		}
		if !slices.Equal(got, want) {
			t.Fatalf("answered %d layers not in arrival order", len(got))
		}
		// A target not held, and a level this build does not know, are
		// answered with none and no offence.
		if rep, more := askLayersRaw(t, r, c.f.sec, wire.LayersAsk{Pool: c.f.pid, Level: layer.LevelCreditEntry, Target: hash.Hash{1}, Nonce: 90}); len(rep.Nonces) != 0 || more {
			t.Fatal("layers of a target not held")
		}
		if rep, _ := askLayersRaw(t, r, c.f.sec, wire.LayersAsk{Pool: c.f.pid, Level: 9, Target: c.f.ceHash, Nonce: 91}); len(rep.Nonces) != 0 {
			t.Fatal("layers at an unknown level")
		}
	}
}

// serveLayers plays the peer an entry was asked of: it answers credit
// asks with ce, and layers asks on target from ls a page at a time (or
// with the same first page each time, when repeat), and any other layers
// ask with none. It returns how many asks on target it answered once
// done reports true.
func serveLayers(t *testing.T, f layersFixture, r *rawPeer, target hash.Hash, ls []layer.Leveled, repeat bool, done func() bool) int {
	t.Helper()
	asks := 0
	deadline := time.Now().Add(30 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatalf("not done after %d asks\n%s", asks, f.a.log)
		}
		m, _, err := r.readUntil(time.Now().Add(50 * time.Millisecond))
		if err != nil {
			continue
		}
		switch m.Type {
		case wire.TypeCreditAsk:
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: f.sec}, Body: f.ce.Encode()})
		case wire.TypeLayersAsk:
			a, err := wire.DecodeLayersAsk(m.Body)
			if err != nil {
				t.Fatal(err)
			}
			var rep wire.LayersReply
			flags := wire.FlagLast
			if a.Level == layer.LevelCreditEntry && a.Target == target {
				asks++
				from := int(a.From)
				if repeat {
					from = 0
				}
				end := min(from+wire.MaxLayersReply, len(ls))
				for _, l := range ls[min(from, end):end] {
					rep.Nonces = append(rep.Nonces, l.Nonce)
				}
				if end < len(ls) || repeat {
					flags |= wire.FlagMore
				}
			}
			r.write(wire.Message{Header: wire.Header{Type: wire.TypeLayersReply, Section: f.sec, RequestID: m.RequestID, Chunk: 1, Flags: flags}, Body: rep.Encode()})
		}
	}
	return asks
}

// S6-06 (G14.3, C7.3, D312): a credit entry this node asked a peer for is
// newly held, so its layers are asked of that peer, and a target with
// more layers than one page has all of them counted. The layers are
// requested data: not passed on to another peer.
func TestTargetHeldAgainAsksAllItsLayers(t *testing.T) {
	const n = 2*wire.MaxLayersReply + 5
	f := newLayersFixture(t, "a")
	ls := f.grind(t, layer.LevelCreditEntry, f.ceHash, n)
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats6)
	o := dialRawWith(t, f.a, []wire.Section{f.sec}, feats6)
	verifiedN(t, f.a, 2, r, o)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: f.sec}, Body: f.newest.Encode()})
	eventually(t, "the node to hold the batch", func() bool {
		r.readUntil(time.Now().Add(5 * time.Millisecond))
		o.readUntil(time.Now().Add(5 * time.Millisecond))
		return f.a.n.Engine().HoldsPoolID(f.id, f.pid)
	})
	// The pool entry first: the node asks r for its credit entry, takes
	// it as requested, and asks r for the layers on it.
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: f.sec}, Body: f.pe.Encode()})
	asks := serveLayers(t, f, r, f.ceHash, ls, false, func() bool {
		return len(counted(f.a, f.id, f.pid, layer.LevelCreditEntry, f.ceHash)) == n
	})
	if asks != 3 {
		t.Fatalf("%d layers asks for %d layers, want 3 pages", asks, n)
	}
	for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); {
		m, _, err := o.readUntil(time.Now().Add(50 * time.Millisecond))
		if err == nil && m.Type == wire.TypeLeveled {
			t.Fatal("a requested layer was passed on")
		}
	}
	if strings.Contains(f.a.log.String(), "invalid item") {
		t.Fatalf("an offence was counted:\n%s", f.a.log)
	}
}

// S6-06 and C21's rule for layers (D312): a peer that answers every page
// with the same layers and the more marker is asked once more, not
// forever; every layer it sent counts once.
func TestRepeatedLayersPageEndsPaging(t *testing.T) {
	t.Parallel()
	f := newLayersFixture(t, "a")
	ls := f.grind(t, layer.LevelCreditEntry, f.ceHash, 4)
	r := dialRawWith(t, f.a, []wire.Section{f.sec}, feats6)
	verifiedN(t, f.a, 1, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: f.sec}, Body: f.newest.Encode()})
	eventually(t, "the node to hold the batch", func() bool {
		r.readUntil(time.Now().Add(5 * time.Millisecond))
		return f.a.n.Engine().HoldsPoolID(f.id, f.pid)
	})
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: f.sec}, Body: f.pe.Encode()})
	quiet := time.Time{}
	asks := serveLayers(t, f, r, f.ceHash, ls, true, func() bool {
		if len(counted(f.a, f.id, f.pid, layer.LevelCreditEntry, f.ceHash)) < len(ls) {
			return false
		}
		if quiet.IsZero() {
			quiet = time.Now().Add(time.Second)
		}
		return time.Now().After(quiet)
	})
	if asks != 2 {
		t.Fatalf("%d asks to a peer that repeats its page, want 2", asks)
	}
}
