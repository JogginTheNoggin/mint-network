package p2p_test

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S9-23 (S8-20, the retire plan's step 2; the owner's W-51 answer, D495;
// D498): a node keeps no peer below the credit-items floor. It refuses
// one at the hello, with a clear reason in its log, and marks no address
// bad and adds no flag (Black R44 D note 1, White W-52). Every kept peer
// takes type 84, so no release goes as 14 or 19, and every release,
// rivals included, still reaches every peer at the floor.

// floorReason is the log reason of a refusal at the hello.
var floorReason = fmt.Sprintf("peer below credit-items %d: upgrade", wire.CreditItemsFloor)

// dialBelowFloor dials tn with a hello that lists exactly fs (not raised
// to the floor, as dialRaw's are), reads tn's hello back, and reports
// whether tn then closed the connection within d.
func dialBelowFloor(t *testing.T, tn *tnode, fs []wire.Feature, d time.Duration) (closed bool, local string) {
	t.Helper()
	c, err := net.Dial("tcp", tn.h.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var id hash.Hash
	rand.Read(id[:])
	hello := wire.Hello{Protocol: 1, NodeID: id, Agent: "old", Features: fs}
	if err := wire.WriteFrame(c, wire.Message{Header: wire.Header{Type: wire.TypeHello}, Body: hello.Encode()}); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(c)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	m, _, err := wire.ReadFrame(r, wire.MaxHelloFrame)
	if err != nil || m.Type != wire.TypeHello {
		t.Fatalf("no hello back: %v %v", m.Type, err)
	}
	theirs, err := wire.DecodeHello(m.Body)
	if err != nil {
		t.Fatal(err)
	}
	five := wire.Has(fs, wire.FeatureScope5, 1) && wire.Has(theirs.Features, wire.FeatureScope5, 1)
	c.SetReadDeadline(time.Now().Add(d))
	for {
		if _, _, err := wire.ReadFrameFor(r, wire.MaxFrame, five); err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				return false, c.LocalAddr().String()
			}
			return true, c.LocalAddr().String()
		}
	}
}

// floorsWithout returns wire.Floors without the feature name: a hello at
// every floor but that one.
func floorsWithout(name string) []wire.Feature {
	var out []wire.Feature
	for _, f := range wire.Floors {
		if f.Name != name {
			out = append(out, f)
		}
	}
	return out
}

// noMark fails t if tn's tracker marked addr bad or flagged it.
func noMark(t *testing.T, tn *tnode, addr string) {
	t.Helper()
	rep, _ := tn.h.TrackerReport(addr)
	if !rep.Status.Allowed() || len(rep.Flags) != 0 || rep.Status.FlagTotal != 0 {
		t.Fatalf("%s is marked: %+v", addr, rep)
	}
}

// A peer below the floor, or one that lists no credit-items at all, is
// refused at the hello with the reason in the log, is never kept, and is
// not marked bad and not flagged; a peer at every floor is kept. W-71
// (D515): so is one that leaves out scope5, discovery5 or scope-lists
// (layers-by-arrival was retired, W-74, D604). Inbound here, outbound below.
func TestS923APeerBelowTheFloorIsRefusedAtTheHello(t *testing.T) {
	t.Parallel()
	a := startNode(t, "a", nil)
	rest := floorsWithout(wire.FeatureCreditItems)
	with := func(ver uint16) []wire.Feature {
		return append([]wire.Feature{{Name: wire.FeatureCreditItems, Ver: ver}}, rest...)
	}
	cases := []struct {
		name   string
		fs     []wire.Feature
		reason string
	}{
		{"no credit-items", rest, floorReason},
		{"credit-items 1", with(1), floorReason},
		{"credit-items 6 (takes 19, not 84)", with(6), floorReason},
		{"credit-items 7 (takes 84)", with(wire.BatchVersion), floorReason},
		{"one below the floor", with(wire.CreditItemsFloor - 1), floorReason},
	}
	for _, f := range rest {
		cases = append(cases, struct {
			name   string
			fs     []wire.Feature
			reason string
		}{"no " + f.Name, floorsWithout(f.Name), fmt.Sprintf("peer below %s %d: upgrade", f.Name, f.Ver)})
	}
	for _, c := range cases {
		before := strings.Count(a.log.String(), c.reason)
		closed, addr := dialBelowFloor(t, a, c.fs, 5*time.Second)
		if !closed {
			t.Fatalf("%s: the connection was kept", c.name)
		}
		if n := len(a.h.Peers()); n != 0 {
			t.Fatalf("%s: %d peers kept", c.name, n)
		}
		noMark(t, a, addr)
		if got := strings.Count(a.log.String(), c.reason); got != before+1 {
			t.Fatalf("%s: the reason %q is logged %d times, was %d:\n%s", c.name, c.reason, got, before, a.log)
		}
	}
	if strings.Contains(a.log.String(), "peer offence") {
		t.Fatalf("a refusal at the hello was an offence:\n%s", a.log)
	}
	// At every floor: kept.
	if closed, _ := dialBelowFloor(t, a, wire.Floors, time.Second); closed {
		t.Fatal("a peer at the floor was refused")
	}
}

// The node that dials refuses too: a build below the floor (its hello
// edited to list credit-items 6) is not kept by the node that connects
// to it, which logs the reason and marks nothing, and the old build keeps
// nothing either, since the link is closed.
func TestS923AnOldBuildIsRefusedWhenDialled(t *testing.T) {
	t.Parallel()
	old := startNode(t, "old", func(c *p2p.Config) {
		p2p.SetHelloEdit(c, func(h *wire.Hello) {
			// A copy: h.Features may be the shared wire.OwnFeatures.
			fs := slices.Clone(h.Features)
			for i, f := range fs {
				if f.Name == wire.FeatureCreditItems {
					fs[i].Ver = 6
				}
			}
			h.Features = fs
		})
	})
	a := startNode(t, "a", nil)
	if err := a.h.Connect(old.h.Addr()); err == nil {
		t.Fatal("a kept a peer below the floor")
	}
	if !strings.Contains(a.log.String(), floorReason) {
		t.Fatalf("no reason in the log:\n%s", a.log)
	}
	noMark(t, a, old.h.Addr())
	eventually(t, "neither node to keep the link", func() bool { return len(a.h.Peers()) == 0 && len(old.h.Peers()) == 0 })
}

// Every release reaches every peer at the floor, rivals included, and
// none goes as 14 or 19: node a holds an explicit chain of three batches
// and a rival batch 1. A raw peer at the floor (reading the wire as it
// is) is sent all four as type 84 on connect; node b, at the floor with
// only batch 0, takes the chain, and node c, at the floor with the
// chain, takes the rival.
func TestS923EveryReleaseReachesEveryPeerAtTheFloorAs84(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	rs := testutil.MustSeries(p)
	if _, err := rs.AddRelease(x[0]); err != nil {
		t.Fatal(err)
	}
	b1, err := rs.NextBatch(2, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	rival := testutil.SignBatch(rs, b1, "issuer")
	full := testutil.MustSeries(p)
	id, h := full.ID(), full.Hash()
	a := startNodeInfo(t, "a", nodepolicy.SeriesInfo{Params: p, Releases: x}, nodepolicy.Follow{Series: &id}, nil)
	hd, ok := a.n.Engine().Versions(id)
	if !ok {
		t.Fatal("a has no batch versions")
	}
	if _, err := hd.AddRelease(rival); err != nil {
		t.Fatal(err)
	}
	want := map[hash.Hash]bool{rival.Batch.ID(h): true}
	for _, r := range x {
		want[r.Batch.ID(h)] = true
	}

	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.CreditItemsFloor}, {Name: wire.FeatureScope5, Ver: 1}})
	if r.unbatch {
		t.Fatal("the raw peer at the floor would not read the wire as it is")
	}
	got := map[hash.Hash]bool{}
	deadline := time.Now().Add(15 * time.Second)
	for len(got) < len(want) {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("releases taken %d of %d: %v\n%s", len(got), len(want), err, a.log)
		}
		if m.Type.IsRelease() {
			t.Fatalf("a release went as type %s to a peer at the floor", m.Type)
		}
		if m.Type != wire.TypeBatch {
			continue
		}
		_, body, err := wire.DecodeBatch(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		rel, err := series.DecodeRelease(body)
		if err != nil {
			t.Fatal(err)
		}
		got[rel.Batch.ID(h)] = true
	}
	for bid := range want {
		if !got[bid] {
			t.Fatalf("batch %s did not reach the raw peer", bid.Short())
		}
	}

	// Node b, at the floor with only batch 0, takes the chain; node c,
	// at the floor with the chain, takes the rival into its versions.
	b := startNodeInfo(t, "b", nodepolicy.SeriesInfo{Params: p, Releases: x[:1]}, nodepolicy.Follow{Series: &id}, nil)
	b.connect(a)
	eventuallyFor(t, 30*time.Second, "b to take the chain", func() bool { return batches(b, id) == uint64(len(x)) })
	c := startNodeInfo(t, "c", nodepolicy.SeriesInfo{Params: p, Releases: x}, nodepolicy.Follow{Series: &id}, nil)
	c.connect(a)
	eventuallyFor(t, 30*time.Second, "c to hold the rival", func() bool {
		ch, ok := c.n.Engine().Versions(id)
		return ok && ch.Has(rival.Batch.ID(h))
	})
	for _, tn := range []*tnode{b, c} {
		if strings.Contains(tn.log.String(), "refused at the hello") {
			t.Fatalf("%s refused a peer at the floor:\n%s", tn.name, tn.log)
		}
	}
}

// The retire plan's step 3, first part (D516): a release that comes as
// type 14 or 19 is no longer taken. It is ignored like an unknown type:
// not an offence, no mark, and the link stays. The same release sent as
// type 84 is taken.
func TestD516AReleaseAs14Or19IsNotTaken(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x[:1], nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, a, []wire.Section{sec}, wire.Floors)
	verified(t, a, r)
	for _, ty := range []wire.Type{wire.TypeRelease, wire.TypeAnswerRelease} {
		r.writeWire(wire.Message{Header: wire.Header{Type: ty, Section: sec}, Body: x[1].Encode()})
	}
	for end := time.Now().Add(time.Second); time.Now().Before(end); {
		r.readUntil(time.Now().Add(50 * time.Millisecond))
		if batches(a, id) != 1 {
			t.Fatal("a release sent as type 14 or 19 was taken")
		}
	}
	if n := len(a.h.Peers()); n != 1 {
		t.Fatalf("%d peers: the link did not stay", n)
	}
	if strings.Contains(a.log.String(), "peer offence") {
		t.Fatalf("a type 14 or 19 was an offence:\n%s", a.log)
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: x[1].Encode()}) // as 84
	eventuallyFor(t, 15*time.Second, "a to take the release sent as 84", func() bool {
		r.readUntil(time.Now().Add(20 * time.Millisecond))
		return batches(a, id) == 2
	})
}
