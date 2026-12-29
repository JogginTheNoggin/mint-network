package p2p_test

import (
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S6-15 (G14.9, D319): on a link where both hellos list `discovery5`, a
// direct partial yes and a partial pong carry the replier's scopes in the
// five-field form, each pool with its batch, and they read back to the
// same four-field scopes. A peer without the feature, once sent the
// four-field form, is refused at the hello since W-71 (D515).
func TestDiscoveryRepliesGoFiveField(t *testing.T) {
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 3, func(uint64) uint64 { return 1 })
	full, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	sid := full.ID()
	k := x[2].Batch.StartPool
	b := startNodeInfo(t, "b", nodepolicy.SeriesInfo{Params: p, Releases: x}, nodepolicy.Follow{Series: &sid, Pools: []uint64{k}}, nil)
	for _, rel := range x {
		if _, err := full.AddRelease(rel); err != nil {
			t.Fatal(err)
		}
	}
	h := full.Hash()
	ser := wire.SeriesSection(p.Issuer, sid)
	pool := wire.Section{Depth: 3, Issuer: p.Issuer, Series: sid, Pool: full.PoolID(k)}
	want5 := pool.To5(x[2].Batch.ID(h))
	eventually(t, "b to know the pool's batch", func() bool {
		hd, ok := b.n.Engine().Versions(sid)
		if !ok {
			return false
		}
		_, ok = hd.BatchOf(pool.Pool)
		return ok
	})

	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 6}, {Name: wire.FeatureDiscovery5, Ver: 1}}
	for _, c := range []struct {
		name string
		fs   []wire.Feature
		five bool
	}{{"discovery5", feats, true}} {
		n := uint64(len(c.fs)) * 10 // a request id per case
		r := dialRawWith(t, b, []wire.Section{ser}, c.fs)
		if r.disc5 != c.five {
			t.Fatalf("%s: link discovery5 %v", c.name, r.disc5)
		}
		q := wire.FollowReq{Nonce: n + 1, Time: uint64(time.Now().Unix()), Variant: wire.NoPeers}
		ms := r.askDiscovery(ser, wire.TypeFollowReq, q.Encode())
		if len(ms) != 1 || ms[0].Type != wire.TypePartialYes {
			t.Fatalf("%s: follow reply %v", c.name, ms)
		}
		if c.five {
			rep, err := wire.DecodeFollowReplyFor(ms[0].Body, true)
			if err != nil || len(rep.Policies5) != 1 || rep.Policies5[0] != want5 || len(rep.Policies) != 1 || rep.Policies[0] != pool {
				t.Fatalf("%s: partial yes %+v %v, want %v", c.name, rep, err, want5)
			}
		} else {
			rep, err := wire.DecodeFollowReply(ms[0].Body)
			if err != nil || rep.Policies5 != nil || len(rep.Policies) != 1 || rep.Policies[0] != pool {
				t.Fatalf("%s: partial yes %+v %v", c.name, rep, err)
			}
		}
		pq := wire.Ping{Nonce: n + 2, Time: uint64(time.Now().Unix())}
		ms = r.askDiscovery(ser, wire.TypePing, pq.Encode())
		if len(ms) != 1 || ms[0].Type != wire.TypePartialPong {
			t.Fatalf("%s: ping reply %v", c.name, ms)
		}
		pr, err := wire.DecodePongReply(ms[0].Body)
		if err != nil || len(pr.Policies) != 1 || pr.Policies[0] != pool || (c.five && (len(pr.Policies5) != 1 || pr.Policies5[0] != want5)) {
			t.Fatalf("%s: partial pong %+v %v", c.name, pr, err)
		}
	}
	if closed, _ := dialBelowFloor(t, b, floorsWithout(wire.FeatureDiscovery5), 5*time.Second); !closed {
		t.Fatal("a peer without discovery5 was kept")
	}
}

// askDiscovery sends a discovery request body of type ty about s and
// reads its reply chunks.
func (r *rawPeer) askDiscovery(s wire.Section, ty wire.Type, body []byte) []wire.Message {
	r.t.Helper()
	id := wire.RequestID(ty, s, body)
	r.write(wire.Message{Header: wire.Header{Type: ty, Section: s, RequestID: id}, Body: body})
	var out []wire.Message
	for {
		m, _, err := r.read()
		if err != nil {
			r.t.Fatalf("reading reply to %s: %v", ty, err)
		}
		if m.RequestID != id {
			continue
		}
		out = append(out, m)
		if m.Last() {
			return out
		}
	}
}
