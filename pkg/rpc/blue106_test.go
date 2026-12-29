package rpc_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// RED-228 (BLUE-106, D608) refused work on a held kind 1 offer, a
// pool-wide layer on an entry. Since CO-05b (D615) kind 1 is an unknown
// kind: the book keeps none, from a peer or from this node, and the post
// request's entry and find_pool are unknown fields, so nothing can be
// worked on.
func TestBlue106KindOneIsNotKept(t *testing.T) {
	f := newFixture(t)
	book, err := bounty.Open(bounty.Config{Take: true, Post: true, MaxAmount: 100, Budget: 100}, "")
	must(t, err)
	o := bounty.Offer{Kind: 1, Series: f.s.ID(), Entry: hash.Hash{2}, Strength: 8, Amount: 10, Count: 1, OpenSeconds: 600, Salt: 1}
	if book.Receive("peer", o) {
		t.Fatal("the book kept a kind 1 offer from a peer")
	}
	if _, err := book.Post(o); err == nil {
		t.Fatal("the book posted a kind 1 offer")
	}
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	srv := httptest.NewServer(rpc.NewHandler(f.n, tok))
	defer srv.Close()
	for _, body := range []string{
		`{"series":"` + f.s.ID().String() + `","pool":1,"entry":"` + strings.Repeat("ab", 32) + `","strength":8,"amount":10,"count":1}`,
		`{"series":"` + f.s.ID().String() + `","level":"batch","target":"` + strings.Repeat("ab", 32) + `","strength":8,"amount":10,"count":1,"find_pool":true}`,
	} {
		req, _ := http.NewRequest("POST", srv.URL+"/v1/bounty/post", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		resp, err := http.DefaultClient.Do(req)
		must(t, err)
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(b), "unknown field") {
			t.Fatalf("%s: HTTP %d %s", body, resp.StatusCode, b)
		}
	}
}
