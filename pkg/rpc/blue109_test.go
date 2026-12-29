package rpc_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-231 (BLUE-109, D614): device, threads and for on POST /v1/build
// were read only by the pool-wide build. On the credit path each is an
// unknown field (D597), on the default build and on a rival build
// (previous and txs) alike, and a build without them still builds.
func TestBlue109BuildRefusesTheOldGrindOptions(t *testing.T) {
	dir := t.TempDir()
	s := writePolicy(t, dir, "off")
	n, err := node.Open(dir, node.Options{})
	must(t, err)
	tok, _ := rpc.LoadOrCreateToken(dir)
	srv := httptest.NewServer(rpc.NewHandler(n, tok))
	t.Cleanup(func() { srv.Close(); n.Close() })
	c := rpc.NewClient(strings.TrimPrefix(srv.URL, "http://"), tok)
	first, _ := s.PoolRange(1)
	_, err = c.SubmitTx(testutil.NewKeys(s).Claim(first, P("alice", 100)))
	must(t, err)

	post := func(body string) (int, string) {
		req, _ := http.NewRequest("POST", srv.URL+"/v1/build", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		must(t, err)
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp.StatusCode, string(b)
	}
	head := `{"series":"` + s.ID().String() + `","pool":1`
	for _, extra := range []string{`"for":"30s"`, `"device":"nosuch"`, `"threads":99999`, `"device":"cpu","threads":1`} {
		for _, shape := range []string{"", `,"previous":"root","txs":["00"]`} {
			code, body := post(head + shape + "," + extra + "}")
			if code != http.StatusBadRequest || !strings.Contains(body, "unknown field") {
				t.Errorf("build with %s%s: HTTP %d %s", extra, shape, code, body)
			}
		}
	}
	// The claim is still pending: nothing above built it. A plain build
	// builds it, as before.
	b, err := c.BuildPending(rpc.PoolRef{Series: s.ID(), Pool: 1}, 0)
	if err != nil || len(b.Credits) != 1 || b.Pool == nil {
		t.Fatalf("plain build after the refusals: %+v %v", b, err)
	}
}
