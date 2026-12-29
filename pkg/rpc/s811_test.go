package rpc_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// S8-11, RK13.1 and BC3.25 (D374): a walk of the handler's own route
// table, not a hand list. With no token every route is refused; the
// view-only token is refused on every route that is not a GET, and opens
// every GET (the S8-10 reads included). A route added later is walked
// too.
func TestS811ViewTokenWalksTheRouteTable(t *testing.T) {
	f := newFixture(t)
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	view := strings.Repeat("9", 64)
	h := rpc.NewHandler(f.n, tok)
	h.SetViewToken(view)
	srv := httptest.NewServer(h)
	defer srv.Close()
	routes := h.Routes()
	gets, writes := 0, 0
	for _, r := range routes {
		method, path, ok := strings.Cut(r, " ")
		if !ok {
			t.Fatalf("route %q names no method", r)
		}
		path = strings.ReplaceAll(strings.ReplaceAll(path, "{id}", "x"), "{", "")
		ask := func(token string) int {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			req, _ := http.NewRequestWithContext(ctx, method, srv.URL+path, strings.NewReader("{}"))
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				// Only a stream (watch) answers no status in time, and it
				// starts only once the token is checked.
				return 0
			}
			resp.Body.Close()
			return resp.StatusCode
		}
		if st := ask(""); st != http.StatusUnauthorized {
			t.Errorf("%s with no token: %d", r, st)
		}
		st := ask(view)
		switch method {
		case http.MethodGet:
			gets++
			if st == http.StatusUnauthorized || st == http.StatusForbidden {
				t.Errorf("%s refused the view token: %d", r, st)
			}
		default:
			writes++
			if st != http.StatusForbidden {
				t.Errorf("%s with the view token: %d, want 403", r, st)
			}
		}
	}
	if gets < 20 || writes < 25 {
		t.Fatalf("walked %d GETs and %d writes of %d routes", gets, writes, len(routes))
	}
	for _, want := range []string{"GET /v1/settlement", "GET /v1/credit/holdings", "POST /v1/build/credit"} {
		found := false
		for _, r := range routes {
			found = found || r == want
		}
		if !found {
			t.Errorf("%s is not in the route table", want)
		}
	}
}
