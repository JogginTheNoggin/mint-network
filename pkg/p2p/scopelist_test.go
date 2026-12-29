package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// heardKinds returns the kinds of message r is sent within d: "release",
// "credit-entry" and "pool-entry".
func heardKinds(r *rawPeer, d time.Duration) map[string]bool {
	out := map[string]bool{}
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		m, _, err := r.readUntil(end)
		if err != nil {
			break
		}
		switch {
		case m.Type.IsRelease():
			out["release"] = true
		case m.Type == wire.TypeCreditEntry:
			out["credit-entry"] = true
		case m.Type == wire.TypePoolEntry:
			out["pool-entry"] = true
		}
	}
	return out
}

// S6-12 (G14.6, D314): the hello carries the node's scope list in the
// five-field form, and a peer is matched on its own list: the items of a
// pool go to a peer whose list names that pool or its batch, not to one
// whose list names another batch's pool, while every follower of the
// series still gets the batch (G16.2); a peer without the feature, or
// with a list that does not decode, is served as now.
func TestScopeListsMatchPeersByBatch(t *testing.T) {
	t.Parallel()
	f := newLayersFixture(t, "a")
	bid := f.newest.Batch.ID(f.full.Hash())
	iss, id := f.sec.Issuer, f.sec.Series
	older, ok := f.full.ReleaseOf(1)
	if !ok {
		t.Fatal("no batch 1")
	}
	otherPool := wire.Section5{Depth: 4, Issuer: iss, Series: id, Batch: older.Batch.ID(f.full.Hash()), Pool: f.full.PoolID(older.Batch.StartPool)}

	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 6}, {Name: wire.FeatureScopeLists, Ver: 1}}
	list := func(ss ...wire.Section5) []wire.Ext {
		return []wire.Ext{{Tag: wire.ExtScopeList, Value: wire.EncodeScopeList(ss)}}
	}
	cov := []wire.Section{f.sec}
	pusher := dialRawWith(t, f.a, cov, feats[:1])
	inPool := dialRawExt(t, f.a, cov, feats, list(wire.Section5{Depth: 4, Issuer: iss, Series: id, Batch: bid, Pool: f.pid}))
	inBatch := dialRawExt(t, f.a, cov, feats, list(wire.BatchSection5(iss, id, bid)))
	other := dialRawExt(t, f.a, cov, feats, list(otherPool))
	plain := dialRawWith(t, f.a, cov, feats[:1])
	junk := dialRawExt(t, f.a, cov, feats, []wire.Ext{{Tag: wire.ExtScopeList, Value: []byte{0}}})
	verifiedN(t, f.a, 6, pusher, inPool, inBatch, other, plain, junk)

	ss, ok := wire.ScopeListOf(inPool.theirs)
	if !ok || len(ss) != 1 || ss[0] != f.sec.To5(bid) {
		t.Fatalf("the node's hello lists %v %v, want its series", ss, ok)
	}
	f.pushHeld(t, pusher)
	all := map[string]bool{"release": true, "credit-entry": true, "pool-entry": true}
	for _, c := range []struct {
		name string
		r    *rawPeer
		want map[string]bool
	}{
		{"the pool", inPool, all},
		{"its batch", inBatch, all},
		{"another batch's pool", other, map[string]bool{"release": true}},
		{"no feature", plain, all},
		{"a list that does not decode", junk, all},
	} {
		got := heardKinds(c.r, 2*time.Second)
		if len(got) != len(c.want) {
			t.Fatalf("%s: sent %v, want %v", c.name, got, c.want)
		}
		for k := range c.want {
			if !got[k] {
				t.Fatalf("%s: sent %v, want %v", c.name, got, c.want)
			}
		}
	}
}
