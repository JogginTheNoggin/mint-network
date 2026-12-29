package p2p_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
)

// readDirect are the bounds node.Open (or the series checks it calls,
// Policy.Accepted) reads straight from the policy's field rather than
// through a config helper: each names that field, and the guard checks
// the field is read in pkg/node or pkg/nodepolicy outside limits.go.
var readDirect = map[string]string{
	"switch_settle_seconds": "SwitchSettleSeconds",
	"series_ceiling":        "SeriesCeiling",
	"pool_ceiling":          "PoolCeiling",
}

// BLUE-105 (RED-227, Black R93 D term 3): every nodepolicy Bound reaches
// the node the daemon runs: p2p.FromPolicy (the host), BookLimits (the
// peer book), TrackingConfig (the tracker), the node's own config
// (EngineConfig since CO-10, D623, with CreditConfig and VersionsConfig;
// the pool-wide EntryCacheBytes and HistoryConfig went with their keys in
// CO-12d, D621), the
// bounty market (BountyConfig, with both sides on), or a field node.Open
// reads directly (readDirect). C50.1 builds its host from the first three,
// so a new bound that reaches none of these fails here instead of going
// untested at its floor and ceiling.
func TestBlue105EveryBoundReachesTheNode(t *testing.T) {
	read := selectorsIn(t, filepath.Join("..", "node"), filepath.Join("..", "nodepolicy"))
	for _, b := range nodepolicy.Bounds() {
		at := func(v int) nodepolicy.Policy {
			p := nodepolicy.Default()
			set := map[string]int{"bounty.post": 1, "bounty.take": 1}
			set[b.Name] = v
			if _, err := p.SetLimits(set); err != nil {
				t.Fatalf("%s = %d: %v", b.Name, v, err)
			}
			return p
		}
		lo, hi := at(b.Min), at(b.Max)
		host := func(p nodepolicy.Policy) p2p.Config { c := p2p.FromPolicy(p); c.Log = nil; return c }
		own := func(p nodepolicy.Policy) []any {
			bc, on := p.BountyConfig()
			return []any{p.EngineConfig(seriesver.Config{}), p.CreditConfig(creditpool.Config{}), p.VersionsConfig(seriesver.Config{}), bc, on}
		}
		switch {
		case !reflect.DeepEqual(host(lo), host(hi)), lo.BookLimits() != hi.BookLimits(),
			!reflect.DeepEqual(lo.TrackingConfig(), hi.TrackingConfig()), !reflect.DeepEqual(own(lo), own(hi)):
			if f, ok := readDirect[b.Name]; ok {
				t.Errorf("%s reaches a config helper now: drop it from readDirect (%s)", b.Name, f)
			}
		default:
			f, ok := readDirect[b.Name]
			if !ok {
				t.Errorf("%s reaches none of FromPolicy, BookLimits, TrackingConfig, the node's config or BountyConfig: wire it, or name the field node.Open reads in readDirect", b.Name)
			} else if !read[f] {
				t.Errorf("%s: readDirect names %s, which nothing in pkg/node or pkg/nodepolicy reads", b.Name, f)
			}
		}
	}
}

// selectorsIn returns the selector names used in the non-test Go files of
// dirs, leaving out nodepolicy's limits.go (where every bound is set).
func selectorsIn(t *testing.T, dirs ...string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	fset := token.NewFileSet()
	for _, d := range dirs {
		es, err := os.ReadDir(d)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range es {
			n := e.Name()
			if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || (filepath.Base(d) == "nodepolicy" && n == "limits.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(d, n), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(x ast.Node) bool {
				if s, ok := x.(*ast.SelectorExpr); ok {
					out[s.Sel.Name] = true
				}
				return true
			})
		}
	}
	return out
}
