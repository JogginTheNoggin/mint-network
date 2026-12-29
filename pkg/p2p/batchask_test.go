package p2p_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// versionsOfOne returns n versions of batch 1 of the explicit series p on
// batch 0 of base: the running chain's (one pool), then rivals of 2, 3,
// ... pools.
func versionsOfOne(t *testing.T, p series.Params, base []series.Release, n int) []series.Release {
	t.Helper()
	out := []series.Release{base[1]}
	for i := 1; len(out) < n; i++ {
		ry, err := series.New(p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ry.AddRelease(base[0]); err != nil {
			t.Fatal(err)
		}
		b, err := ry.NextBatch(uint64(i+1), p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		r := testutil.SignBatch(ry, b, "issuer")
		if _, err := ry.AddRelease(r); err != nil {
			t.Fatalf("rival %d: %v", i, err)
		}
		out = append(out, r)
	}
	return out
}

// feats5Batch was a hello at credit-items 5, the batch asks' version;
// since S9-23 (D498) a raw peer is at the floor, where a versions reply
// (kind 3) states a weight after each release (S6-11): askRaw and the
// serving helpers below read and write that form.
var feats5Batch = []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.CreditItemsFloor}}

// askRaw sends a batch ask from r and reads its reply.
func askRaw(t *testing.T, r *rawPeer, sec wire.Section, a wire.BatchAsk) (wire.BatchReply, bool) {
	t.Helper()
	body := a.Encode()
	rid := wire.RequestID(wire.TypeBatchAsk, sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchAsk, Section: sec, RequestID: rid}, Body: body})
	deadline := time.Now().Add(10 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("no batch reply: %v", err)
		}
		if m.Type != wire.TypeBatchReply || m.RequestID != rid {
			continue
		}
		rep, err := wire.DecodeBatchReplyFor(m.Body, a.Kind == wire.BatchVersions)
		if err != nil {
			t.Fatal(err)
		}
		return rep, m.More()
	}
}

// S6-05 (G14.3, D309), the serving half of the done test: a node asked
// for batch k, for its newest batch, and for every version of k it holds
// answers each; the versions come a bounded page at a time, with the more
// marker until the last.
func TestBatchAskIsAnsweredInPages(t *testing.T) {
	const n = wire.MaxBatchReply + 3
	p := testutil.OpenChainParams()
	p.MaxPools = n + 1
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, n)
	a, s := chainNode(t, "a", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	q := dialRawWith(t, a, []wire.Section{sec}, feats5Batch)
	r := dialRawWith(t, a, []wire.Section{sec}, feats5Batch)
	verifiedN(t, a, 2, q, r)
	for _, v := range vs[1:] {
		q.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: v.Encode()})
	}
	hd, ok := a.n.Engine().Versions(id)
	if !ok {
		t.Fatal("no batch versions")
	}
	eventuallyFor(t, 20*time.Second, "a to hold every version", func() bool { return len(hd.VersionsOf(1)) == n })

	rep, more := askRaw(t, r, sec, wire.BatchAsk{Kind: wire.BatchByNumber, Serial: 1, Nonce: 1})
	if len(rep.Releases) != 1 || more || !bytes.Equal(rep.Releases[0], x[1].Encode()) {
		t.Fatalf("by number: %d releases, more %v", len(rep.Releases), more)
	}
	rep, _ = askRaw(t, r, sec, wire.BatchAsk{Kind: wire.BatchNewest, Nonce: 2})
	if len(rep.Releases) != 1 || !bytes.Equal(rep.Releases[0], x[1].Encode()) {
		t.Fatalf("newest: %d releases", len(rep.Releases))
	}
	got := map[string]bool{}
	from := uint32(0)
	for page := 0; ; page++ {
		rep, more := askRaw(t, r, sec, wire.BatchAsk{Kind: wire.BatchVersions, Serial: 1, From: from, Nonce: uint64(10 + page)})
		if len(rep.Releases) > wire.MaxBatchReply {
			t.Fatalf("a page of %d", len(rep.Releases))
		}
		for _, b := range rep.Releases {
			got[string(b)] = true
		}
		from += uint32(len(rep.Releases))
		if !more {
			break
		}
		if page > n {
			t.Fatal("pages never end")
		}
	}
	for i, v := range vs {
		if !got[string(v.Encode())] {
			t.Fatalf("version %d missing from the pages (%d got)", i, len(got))
		}
	}
	rep, more = askRaw(t, r, sec, wire.BatchAsk{Kind: wire.BatchByNumber, Serial: 7, Nonce: 3})
	if len(rep.Releases) != 0 || more {
		t.Fatalf("a batch not held: %d releases", len(rep.Releases))
	}
}

// S6-05, the asking half: a node asks a peer for every version of batch
// 1, takes each page, asks for the next while the peer says there is
// more, and ends holding every version the peer sent.
func TestBatchAskFetchesEveryVersion(t *testing.T) {
	const n = wire.MaxBatchReply + 3
	p := testutil.OpenChainParams()
	p.MaxPools = n + 1
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, n)
	b, s := chainNode(t, "b", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, b, []wire.Section{sec}, feats5Batch)
	verified(t, b, r)
	if !b.h.AskBatch(r.id.String(), id, wire.BatchVersions, 1) {
		t.Fatal("the ask was not sent")
	}
	deadline := time.Now().Add(20 * time.Second)
	for asks := 0; ; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("after %d asks: %v\n%s", asks, err, b.log)
		}
		if m.Type != wire.TypeBatchAsk {
			continue
		}
		a, err := wire.DecodeBatchAsk(m.Body)
		if err != nil || a.Kind != wire.BatchVersions || a.Serial != 1 {
			t.Fatalf("ask %+v %v", a, err)
		}
		asks++
		end := min(int(a.From)+wire.MaxBatchReply, n)
		var rep wire.BatchReply
		for _, v := range vs[a.From:end] {
			rep.Releases = append(rep.Releases, v.Encode())
		}
		flags := wire.FlagLast
		if end < n {
			flags |= wire.FlagMore
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: flags}, Body: rep.EncodeFor(true)})
		if end == n {
			if asks != 2 {
				t.Fatalf("%d asks for %d versions", asks, n)
			}
			break
		}
	}
	hd, _ := b.n.Engine().Versions(id)
	eventuallyFor(t, 20*time.Second, "b to hold every version", func() bool { return len(hd.VersionsOf(1)) == n })
}

// A peer below credit-items version 5 is never sent a batch ask: since
// S9-23 (D498) it is not kept at all, refused at the hello, so no ask
// can go to it.
func TestBatchAskOnlyToPeersThatAnswer(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	b, _ := chainNode(t, "b", p, x, nil)
	if closed, _ := dialBelowFloor(t, b, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 4}}, 5*time.Second); !closed {
		t.Fatal("a peer at credit-items 4 was kept")
	}
	if n := len(b.h.Peers()); n != 0 {
		t.Fatalf("%d peers kept", n)
	}
}

// serveVersions answers r's batch asks from node tn with pages of vs,
// as an honest peer holding them, until the last page; it returns how
// many asks it answered.
func serveVersions(t *testing.T, tn *tnode, r *rawPeer, sec wire.Section, vs []series.Release) int {
	t.Helper()
	n := len(vs)
	deadline := time.Now().Add(30 * time.Second)
	for asks := 0; ; {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			t.Fatalf("after %d asks: %v\n%s", asks, err, tn.log)
		}
		if m.Type != wire.TypeBatchAsk {
			continue
		}
		a, err := wire.DecodeBatchAsk(m.Body)
		if err != nil || a.Kind != wire.BatchVersions {
			t.Fatalf("ask %+v %v", a, err)
		}
		asks++
		end := min(int(a.From)+wire.MaxBatchReply, n)
		var rep wire.BatchReply
		for _, v := range vs[a.From:end] {
			rep.Releases = append(rep.Releases, v.Encode())
		}
		flags := wire.FlagLast
		if end < n {
			flags |= wire.FlagMore
		}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: flags}, Body: rep.EncodeFor(true)})
		if end == n {
			return asks
		}
	}
}

// C21 (point 4, with point 3): an honest peer that pages a node through
// many pages is never charged for them, even at a request budget of one
// a minute: the replies answer the node's own asks. The node takes every
// version, with no cap on pages.
func TestC21ManyPagesAreNotCharged(t *testing.T) {
	const n = 3*wire.MaxBatchReply + 2
	p := testutil.OpenChainParams()
	p.MaxPools = n + 1
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, p, x, n)
	b, s := chainNode(t, "b", p, x, func(c *p2p.Config) {
		cfg := tracking.DefaultConfig()
		cfg.Budgets[tracking.KindRequest] = 1
		c.Tracker, _ = tracking.New(cfg, "")
	})
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, b, []wire.Section{sec}, feats5Batch)
	verified(t, b, r)
	if !b.h.AskBatch(r.id.String(), id, wire.BatchVersions, 1) {
		t.Fatal("the ask was not sent")
	}
	if asks := serveVersions(t, b, r, sec, vs); asks != 4 {
		t.Fatalf("%d asks for %d versions", asks, n)
	}
	hd, _ := b.n.Engine().Versions(id)
	eventuallyFor(t, 20*time.Second, "b to hold every version", func() bool { return len(hd.VersionsOf(1)) == n })
	now := time.Now()
	for _, key := range b.h.Tracker().Keys() {
		if st := b.h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged: %.1f\n%s", key, st.FlagTotal, b.log)
		}
	}
}

// C21 (points 1 and 4): a peer that answers each page with the same
// version, one that checks as a release but is not kept (it builds on a
// version of the batch before that the node lacks), and says there is
// more, is not asked again: the page brought nothing the node holds.
func TestC21RepeatedVersionNotHeldEndsPaging(t *testing.T) {
	t.Parallel()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	ry, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ry.AddRelease(x[0]); err != nil {
		t.Fatal(err)
	}
	var rival series.Release
	for _, pools := range []uint64{2, 1} {
		bt, err := ry.NextBatch(pools, p.Issuer, hash.Zero)
		if err != nil {
			t.Fatal(err)
		}
		rival = testutil.SignBatch(ry, bt, "issuer")
		if _, err := ry.AddRelease(rival); err != nil {
			t.Fatal(err)
		}
	}
	b, s := chainNode(t, "b", p, x, nil)
	id := s.ID()
	sec := wire.SeriesSection(p.Issuer, id)
	r := dialRawWith(t, b, []wire.Section{sec}, feats5Batch)
	verified(t, b, r)
	if !b.h.AskBatch(r.id.String(), id, wire.BatchVersions, 2) {
		t.Fatal("the ask was not sent")
	}
	asks := 0
	deadline := time.Now().Add(3 * time.Second)
	for {
		m, _, err := r.readUntil(deadline)
		if err != nil {
			break // quiet: no more asks
		}
		if m.Type != wire.TypeBatchAsk {
			continue
		}
		if asks++; asks > 1 {
			t.Fatalf("asked again for a page that brought nothing held (%d asks)\n%s", asks, b.log)
		}
		rep := wire.BatchReply{Releases: [][]byte{rival.Encode()}}
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeBatchReply, Section: sec, RequestID: m.RequestID, Chunk: 1, Flags: wire.FlagLast | wire.FlagMore}, Body: rep.EncodeFor(true)})
	}
	if asks != 1 {
		t.Fatalf("%d asks", asks)
	}
	hd, _ := b.n.Engine().Versions(id)
	if hd.Has(rival.Batch.ID(ry.Hash())) {
		t.Fatal("the rival was kept: the test does not show the case")
	}
}

// W-40 (D311): an ask of a kind this build does not know is answered with
// an empty last reply, and costs the asker nothing.
func TestUnknownBatchAskKindGetsAnEmptyReply(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x, nil)
	sec := wire.SeriesSection(p.Issuer, s.ID())
	r := dialRawWith(t, a, []wire.Section{sec}, feats5Batch)
	verified(t, a, r)
	rep, more := askRaw(t, r, sec, wire.BatchAsk{Kind: 9, Serial: 1, Nonce: 1})
	if len(rep.Releases) != 0 || more {
		t.Fatalf("an unknown kind: %d releases, more %v", len(rep.Releases), more)
	}
	// Still connected and answered.
	if rep, _ := askRaw(t, r, sec, wire.BatchAsk{Kind: wire.BatchNewest, Nonce: 2}); len(rep.Releases) != 1 {
		t.Fatalf("after an unknown kind: %d releases", len(rep.Releases))
	}
	now := time.Now()
	for _, key := range a.h.Tracker().Keys() {
		if st := a.h.Tracker().Status(key, now); st.FlagTotal > 0 {
			t.Fatalf("%s flagged: %.1f\n%s", key, st.FlagTotal, a.log)
		}
	}
}
