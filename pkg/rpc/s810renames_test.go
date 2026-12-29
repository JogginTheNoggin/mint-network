package rpc_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// getJSON gets path with the full token and decodes the reply into a map.
func getJSON(t *testing.T, f *fixture, path string) map[string]any {
	t.Helper()
	tok, err := rpc.LoadOrCreateToken(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", f.srv.URL+path, nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %d %s", path, resp.StatusCode, body)
	}
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return m
}

// keys returns v (a JSON object) re-encoded as a map.
func keys(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// S8-10, G21.1 (D406): the routes and JSON fields carry the credit-series
// names, and the old ones are gone (Q2): a batch release and a batch layer
// are POST /v1/batch/release and /v1/batch/layer; a credit serial is
// credit_serial_id; an entry's parent is previous; a pool's branches are
// inactive_histories, also in the metrics. The two fields poon prints for
// the GUI (status and layers) keep the old name beside the new one until
// S8-18, as D382 does for the views.
func TestS810RenamedRoutesAndFields(t *testing.T) {
	f := newFixture(t)
	routes := strings.Join(rpc.NewHandler(nil, "x").Routes(), "\n")
	for _, want := range []string{"POST /v1/batch/release", "POST /v1/batch/layer"} {
		if !strings.Contains(routes, want) {
			t.Errorf("route %q missing", want)
		}
	}
	for _, old := range []string{"/v1/series/release", "/v1/series/batch-layer", "mint", "ledger", "part"} {
		if strings.Contains(routes, old) {
			t.Errorf("a route still says %q", old)
		}
	}
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	for _, old := range []string{"/v1/series/release", "/v1/series/batch-layer"} {
		if c := raw(t, f, "POST", old, tok, "{}"); c != http.StatusNotFound && c != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: %d, want gone", old, c)
		}
	}

	// The pool-wide status rows and their metrics went with CO-12d
	// (D621): status has a row a series, and the metrics none per pool.
	st := getJSON(t, f, "/v1/status")
	if st["pools"] != nil || st["replay"] != nil || st["bodies"] != nil || st["snapshots"] != nil {
		t.Fatalf("status %v", st)
	}
	if rows, _ := st["series"].([]any); len(rows) != 1 {
		t.Fatalf("status series %v", st["series"])
	}
	if _, _, body := scrape(t, f.srv.URL, tok); !strings.Contains(body, "poon_series_pending") || strings.Contains(body, "poon_pool_") || strings.Contains(body, "entry_cache") {
		t.Fatalf("metrics:\n%s", body)
	}

	// The credit path: credit_serial_id in the build and the address read.
	g := newFixture(t)
	id := g.s.ID()
	if _, err := g.c.SubmitTx(g.k.Claim(5, P("alice", 100))); err != nil {
		t.Fatal(err)
	}
	ce, err := g.c.BuildCredit(id, 5, 0)
	if err != nil {
		t.Fatal(err)
	}
	if m := keys(t, ce); m["credit_serial_id"] != float64(5) || m["serial"] != nil {
		t.Fatalf("credit build reply %v", m)
	}
	if _, err := g.c.BuildPool(id, 1, 0); err != nil {
		t.Fatal(err)
	}
	a := getJSON(t, g, "/v1/credit/address?series="+id.String()+"&id="+g.k.Addr("alice").String())
	hs, _ := a["holdings"].([]any)
	if len(hs) != 1 {
		t.Fatalf("address %v", a)
	}
	if h := hs[0].(map[string]any); h["credit_serial_id"] != float64(5) || h["serial"] != nil {
		t.Fatalf("address holding %v", h)
	}
}
