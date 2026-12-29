package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// D536 (CU-02's cause): a release this node takes after a peer connects
// but before the peer is verified went by neither the connect's releases
// (sent before it was taken) nor Announce (only to verified peers), and
// nothing sent it later while the link stayed up. Now the releases taken
// in that window go out once the peer is verified. The raw peer holds
// its answer to the node's follow request until the release is taken,
// so the window is made, not waited for.
func TestD536AReleaseTakenWhileAPeerIsVerifiedReachesIt(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	a, s := chainNode(t, "a", p, x[:2], nil)
	sec := wire.SeriesSection(p.Issuer, s.ID())
	r := dialRawWith(t, a, []wire.Section{sec}, nil)
	r.silent = true
	serial := func(m wire.Message) (uint64, bool) {
		if !m.Type.IsRelease() {
			return 0, false
		}
		rel, err := series.DecodeRelease(m.Body)
		if err != nil {
			t.Fatal(err)
		}
		return rel.Batch.Serial, true
	}
	// The connect's releases and the follow request, unanswered.
	var ask wire.Message
	for end := time.Now().Add(15 * time.Second); ask.Type != wire.TypeFollowReq; {
		m, _, err := r.readUntil(end)
		if err != nil {
			t.Fatalf("no follow request: %v", err)
		}
		if n, ok := serial(m); ok && n == x[2].Batch.Serial {
			t.Fatal("batch 2 sent before it was taken")
		}
		if m.Type == wire.TypeFollowReq && sec.Contains(m.Section) {
			ask = m
		}
	}
	if a.h.Covers(r.id, sec) {
		t.Fatal("the raw peer is verified before it answered")
	}
	// Taken and announced while the raw peer is not yet verified.
	if _, err := a.n.AddRelease(x[2]); err != nil {
		t.Fatal(err)
	}
	a.h.Released(x[2], "")
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeFollowYes, Section: ask.Section, RequestID: ask.RequestID,
		Chunk: 1, Flags: wire.FlagLast}, Body: wire.FollowReply{}.EncodeFor(r.disc5)})
	r.silent = false
	for end := time.Now().Add(15 * time.Second); ; {
		m, _, err := r.readUntil(end)
		if err != nil {
			t.Fatalf("batch 2 never reached the peer verified after it was taken: %v", err)
		}
		if n, ok := serial(m); ok && n == x[2].Batch.Serial {
			return
		}
	}
}
