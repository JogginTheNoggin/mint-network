package rpc_test

import (
	"net/http"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

func TestViews(t *testing.T) {
	f := newFixture(t)
	s, k := f.s, f.k
	c4 := k.Claim(4, P("alice", 100))

	// The follow reply's pools name each followed pool and its credits;
	// the pool-wide numbers went with CO-12d (D621).
	fr0, err := f.c.Follows()
	must(t, err)
	if len(fr0.Pools) != 1 || fr0.Pools[0].Pool != 1 || fr0.Pools[0].FirstSerial != 4 || fr0.Pools[0].LastSerial != 7 {
		t.Fatalf("pools %+v", fr0.Pools)
	}
	// The pool-wide reads went with CO-12a (and GET /v1/layers with CO-05,
	// D602): each is an unknown route, with no list of old names (D597).
	for _, path := range []string{"/v1/layers?entry=" + c4.TID(s.Hash()).String(), "/v1/pools", "/v1/history?pool=1", "/v1/pending", "/v1/tx?id=" + c4.TID(s.Hash()).String(), "/v1/address?id=" + k.Addr("alice").String(), "/v1/unspent", "/v1/payment?serial=4&tid=" + c4.TID(s.Hash()).String(), "/v1/holdings?serial=4"} {
		if c := raw(t, f, "GET", path, tok0(t, f), ""); c != http.StatusNotFound && c != http.StatusMethodNotAllowed {
			t.Fatalf("GET %s: %d, want gone", path, c)
		}
	}
	// Without a hub or a reload hook these say so.
	if err := f.c.Reload(); code(err) != rpc.CodeNotFound {
		t.Fatalf("reload: %v", err)
	}
	if err := f.c.Watch(t.Context(), filter.Filter{}, nil); code(err) != rpc.CodeNotFound {
		t.Fatalf("watch: %v", err)
	}
	id := s.ID()
	fr, err := f.c.Follow(rpc.FollowRequest{Series: &id, NoReload: true})
	must(t, err)
	if fr.Reloading || len(fr.Follow) != 1 || len(fr.Follow[0].Pools) != 0 {
		t.Fatalf("follow without reload %+v", fr)
	}
	// GUI-018 (D139): a replace puts the pools in place of the whole
	// series in one change; remove and replace together are refused.
	fr, err = f.c.Follow(rpc.FollowRequest{Replace: true, Series: &id, Pools: []uint64{0}, NoReload: true})
	must(t, err)
	if len(fr.Follow) != 1 || len(fr.Follow[0].Pools) != 1 || fr.Follow[0].Pools[0] != 0 {
		t.Fatalf("replace %+v", fr.Follow)
	}
	if _, err := f.c.Follow(rpc.FollowRequest{Replace: true, Remove: true, Series: &id, NoReload: true}); code(err) != rpc.CodeInvalid {
		t.Fatalf("remove and replace: %v", err)
	}
	fr, err = f.c.Follow(rpc.FollowRequest{Replace: true, Series: &id, NoReload: true})
	must(t, err)
	if len(fr.Follow) != 1 || len(fr.Follow[0].Pools) != 0 {
		t.Fatalf("replace with the whole series %+v", fr.Follow)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func tok0(t *testing.T, f *fixture) string {
	t.Helper()
	tok, err := rpc.LoadOrCreateToken(f.dir)
	must(t, err)
	return tok
}
