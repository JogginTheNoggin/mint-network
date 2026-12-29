package rpc_test

import (
	"strings"
	"testing"

	"net/http/httptest"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// BLUE-104 (RED-226, D603): POST /v1/grind with a tx:TID target, or a hash
// with no level, is refused (400) and starts nothing; tip still starts.
func TestBlue104GrindRefusesNoLevelTargets(t *testing.T) {
	dir := t.TempDir()
	writePolicy(t, dir, "off")
	n, err := node.Open(dir, node.Options{})
	must(t, err)
	tok, _ := rpc.LoadOrCreateToken(dir)
	h := rpc.NewHandler(n, tok)
	m := grind.NewManager(n, grind.Default, grind.Defaults{Threads: 1}, nil)
	h.SetGrind(m)
	srv := httptest.NewServer(h)
	t.Cleanup(func() { srv.Close(); m.Close(); n.Close() })
	c := rpc.NewClient(strings.TrimPrefix(srv.URL, "http://"), tok)
	for _, sp := range []grind.Spec{
		{Target: grind.TargetTx + hash.Hash{1}.String()},
		{Target: hash.Hash{2}.String()},
	} {
		if _, err := c.GrindStart(sp); code(err) != rpc.CodeBadRequest || !strings.Contains(err.Error(), "pool-wide path") {
			t.Fatalf("%+v: %v", sp, err)
		}
	}
	if js, err := c.GrindJobs(); err != nil || len(js) != 0 {
		t.Fatalf("jobs %+v %v", js, err)
	}
	if _, err := c.GrindStart(grind.Spec{Target: grind.TargetTip, For: "1s"}); err != nil {
		t.Fatal(err)
	}
}
