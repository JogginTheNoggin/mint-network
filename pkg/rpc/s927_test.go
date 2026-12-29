package rpc_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S9-27 (D503 to D505): /v1/build and /v1/work default to the credit
// path. A build makes a credit entry for the claim and the pool entry
// naming it, and no pool-wide entry; previous and txs need pool_wide.
// Work with no entry grinds a pool-entry layer on the selected tip, and
// /v1/work/leveled with no target grinds on the selected tip at its level
// (credit-entry with credit_serial_id).
func TestS927BuildAndWorkDefaultToTheCreditPath(t *testing.T) {
	dir := t.TempDir()
	s := writePolicy(t, dir, "off")
	n, err := node.Open(dir, node.Options{})
	must(t, err)
	tok, _ := rpc.LoadOrCreateToken(dir)
	srv := httptest.NewServer(rpc.NewHandler(n, tok))
	t.Cleanup(func() { srv.Close(); n.Close() })
	c := rpc.NewClient(strings.TrimPrefix(srv.URL, "http://"), tok)
	pool := rpc.PoolRef{Series: s.ID(), Pool: 1}
	first, _ := s.PoolRange(1)

	if _, err := c.BuildPending(pool, 0); code(err) != rpc.CodeNothingPending {
		t.Fatalf("a build with nothing pending: %v", err)
	}
	_, err = c.SubmitTx(testutil.NewKeys(s).Claim(first, P("alice", 100)))
	must(t, err)
	b, err := c.BuildPending(pool, 0)
	must(t, err)
	if len(b.Credits) != 1 || b.Credits[0].Kind != "credit-entry" || *b.Credits[0].Serial != first || b.Pool == nil || b.Pool.Kind != "pool-entry" || !b.Pool.Selected || b.Pool.Credits != 1 {
		t.Fatalf("build %+v", b)
	}
	tries := rpc.DefaultWorkTries(s)

	// /v1/work: no entry is the pool's selected tip; an entry is a pool
	// entry.
	for _, target := range []hash.Hash{{}, b.Pool.Hash} {
		l, err := c.WorkTip(pool, target, 1<<20, tries, rpc.GrindOptions{})
		if err != nil || l.Level != "pool-entry" || l.Target != b.Pool.Hash {
			t.Fatalf("work on %s: %+v %v", target.Short(), l, err)
		}
	}
	// /v1/work/leveled: the tip at each level.
	l, err := c.WorkLeveled(rpc.LeveledWorkRequest{Series: s.ID(), Pool: 1, Level: "pool-entry", Start: 1 << 21, Tries: tries})
	if err != nil || l.Target != b.Pool.Hash {
		t.Fatalf("pool-entry tip: %+v %v", l, err)
	}
	serial := first
	l, err = c.WorkLeveled(rpc.LeveledWorkRequest{Series: s.ID(), Level: "credit-entry", Serial: &serial, Start: 1 << 22, Tries: tries})
	if err != nil || l.Target != b.Credits[0].Hash {
		t.Fatalf("credit-entry tip: %+v %v", l, err)
	}
	for name, req := range map[string]rpc.LeveledWorkRequest{
		"credit-entry with no serial": {Series: s.ID(), Pool: 1, Level: "credit-entry", Tries: tries},
		"a transaction tip":           {Series: s.ID(), Pool: 1, Level: "transaction", Tries: tries},
		"a serial at pool-entry":      {Series: s.ID(), Pool: 1, Level: "pool-entry", Serial: &serial, Tries: tries},
	} {
		if _, err := c.WorkLeveled(req); code(err) != rpc.CodeBadRequest {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A pool with no pool entry has no tip.
	if _, err := c.WorkTip(rpc.PoolRef{Series: s.ID(), Pool: 2}, hash.Hash{}, 0, tries, rpc.GrindOptions{}); err == nil {
		t.Error("work on a pool with no pool entry passed")
	}

	// previous alone is refused: on the credit path it goes with txs.
	body, _ := json.Marshal(rpc.BuildRequest{PoolRef: pool, Parent: "root"})
	req, _ := http.NewRequest("POST", srv.URL+"/v1/build", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	must(t, err)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("previous without pool_wide: HTTP %d", resp.StatusCode)
	}
	// CO-04 (D604): pool_wide on /v1/build and /v1/work is an unknown field.
	for _, path := range []string{"/v1/build", "/v1/work"} {
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(`{"series":"`+s.ID().String()+`","pool":1,"pool_wide":true}`))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		must(t, err)
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(b), "pool_wide") {
			t.Fatalf("%s with pool_wide: HTTP %d %s", path, resp.StatusCode, b)
		}
	}
}
