package rpc_test

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// S9-28 (D522): /v1/build on the credit path with previous and txs builds
// a rival: a credit entry holding txs, all of one credit, on that credit's
// head after pool entry previous (root, before-claim:N or a pool entry
// hash), and a pool entry on previous naming it. A rival claim is kept
// while lighter. previous alone, txs of two credits, before-claim of
// another credit, a parent not held and before-claim of an unclaimed
// credit are refused, and nothing pool-wide is built.
func TestS928BuildWithPreviousAndTxsBuildsARivalOnTheCreditPath(t *testing.T) {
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
	keys := testutil.NewKeys(s)

	_, err = c.SubmitTx(keys.Claim(first, P("alice", 100)))
	must(t, err)
	b, err := c.BuildPending(pool, 0)
	must(t, err)
	if b.Pool == nil || !b.Pool.Selected {
		t.Fatalf("alice's claim: %+v", b)
	}
	// Layers on alice's pool entry, so a one-entry rival is the lighter.
	for i := range 4 {
		_, err := c.WorkTip(pool, b.Pool.Hash, uint64(i)<<24, rpc.DefaultWorkTries(s), rpc.GrindOptions{})
		must(t, err)
	}
	for _, par := range []string{"before-claim:" + strconv.FormatUint(first, 10), "root"} {
		r, err := c.BuildCreditOn(pool, 0, par, []*tx.Tx{keys.Claim(first, P("mallory", 100))})
		if err != nil || len(r.Credits) != 1 || *r.Credits[0].Serial != first || r.Pool == nil || r.Pool.Credits != 1 || r.Pool.Selected || r.Credits[0].Hash == b.Credits[0].Hash {
			t.Fatalf("a rival claim on %s: %+v %v", par, r, err)
		}
	}
	// On alice's pool entry, credit first+1's head is its root: its claim
	// goes there, and that pool entry extends the selected tip.
	r, err := c.BuildCreditOn(pool, 0, b.Pool.Hash.String(), []*tx.Tx{keys.Claim(first+1, P("bob", 100))})
	if err != nil || r.Pool == nil || !r.Pool.Selected {
		t.Fatalf("a claim on alice's pool entry: %+v %v", r, err)
	}
	for name, cs := range map[string]struct {
		par  string
		txs  []*tx.Tx
		code string
	}{
		"previous alone":            {"root", nil, rpc.CodeBadRequest},
		"txs of two credits":        {"root", []*tx.Tx{keys.Claim(first+2, P("carol", 100)), keys.Claim(first+3, P("carol", 100))}, rpc.CodeBadRequest},
		"before-claim of another":   {"before-claim:" + strconv.FormatUint(first+1, 10), []*tx.Tx{keys.Claim(first, P("carol", 100))}, rpc.CodeBadRequest},
		"a parent not held":         {hash.Hash{1}.String(), []*tx.Tx{keys.Claim(first, P("carol", 100))}, rpc.CodeConflict},
		"before an unclaimed claim": {"before-claim:" + strconv.FormatUint(first+2, 10), []*tx.Tx{keys.Claim(first+2, P("carol", 100))}, rpc.CodeConflict},
		"a credit of another pool":  {"root", []*tx.Tx{keys.Claim(0, P("carol", 100))}, rpc.CodeBadRequest},
	} {
		if _, err := c.BuildCreditOn(pool, 0, cs.par, cs.txs); code(err) != cs.code {
			t.Errorf("%s: %v, want %s", name, err, cs.code)
		}
	}
}
