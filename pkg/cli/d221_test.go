package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// D221: init -testnet -quick follows the testnet and the quick testnet
// series; -quick alone is refused.
func TestInitTestnetQuick(t *testing.T) {
	root := t.TempDir()
	if _, err := runErr("init", "-quick", "-root", root); err == nil {
		t.Fatal("-quick without -testnet accepted")
	}
	out := runOut(t, "init", "-testnet", "-quick", "-root", root)
	if !strings.Contains(out, "the built-in quick testnet series") {
		t.Fatalf("init -testnet -quick: %q", out)
	}
	p, err := nodepolicy.Load(filepath.Join(root, "policies", "testnet", nodepolicy.FileName))
	if err != nil || len(p.Series) != 2 || len(p.Follow) != 2 {
		t.Fatalf("policy: %v %d series", err, len(p.Series))
	}
	a, _ := series.New(p.Series[0].Params)
	b, _ := series.New(p.Series[1].Params)
	if !series.IsTestnet(a.ID()) || !series.IsQuickTestnet(b.ID()) {
		t.Fatalf("follows %s and %s", a.ID(), b.ID())
	}
}

// D221: series new -testnet makes a test series from the quick testnet's
// values; given flags override; series info shows test; init -testnet
// -series takes it, and -force may replace a policy of test series only.
func TestSeriesNewTestnet(t *testing.T) {
	var p series.Params
	must(t, json.Unmarshal([]byte(runOut(t, "series", "new", "-testnet")), &p))
	if s, _ := series.New(p); !p.Test || !series.IsQuickTestnet(s.ID()) {
		t.Fatalf("series new -testnet with no other flag: %+v", p)
	}
	raw := runOut(t, "series", "new", "-testnet", "-min-pools", "8", "-max-pools", "8", "-max-batches", "1", "-pool-size", "8", "-algs", "ml-dsa-44")
	must(t, json.Unmarshal([]byte(raw), &p))
	q := series.QuickTestnet()
	if !p.Test || p.MinPools != 8 || p.MaxBatches != 1 || p.PoolSize != 8 || len(p.KeyAlgs) != 1 || p.MinLayerStrength != q.MinLayerStrength || p.HashID != q.HashID {
		t.Fatalf("series new -testnet with flags: %+v", p)
	}
	f := filepath.Join(t.TempDir(), "my.json")
	must(t, os.WriteFile(f, []byte(raw), 0o600))
	var info struct {
		Test    bool   `json:"test"`
		Builtin string `json:"builtin"`
	}
	cli(t, &info, "series", "info", f)
	if !info.Test || info.Builtin != "" {
		t.Fatalf("series info: %+v", info)
	}
	// Without -testnet nothing changes: no test mark.
	var real series.Params
	must(t, json.Unmarshal([]byte(runOut(t, "series", "new")), &real))
	if real.Test {
		t.Fatal("series new marked a real series as a test")
	}
	root := t.TempDir()
	cli(t, nil, "init", "-testnet", "-series", f, "-policy", "mytest", "-root", root)
	// A policy of test series only may be replaced by -testnet -force...
	cli(t, nil, "init", "-testnet", "-force", "-policy", "mytest", "-root", root)
	// ...but not one that follows a real series.
	cli(t, nil, "init", "-series", f, "-default-series", "-policy", "mixed", "-root", root)
	if _, err := runErr("init", "-testnet", "-force", "-policy", "mixed", "-root", root); err == nil || !strings.Contains(err.Error(), "not a test series") {
		t.Fatalf("-testnet -force onto a mixed policy: %v", err)
	}
}

// D221: -work auto resolves to DefaultWorkTries; a count below 2^floor is
// refused; a count on a series with no floor is taken as given.
func TestWorkFlag(t *testing.T) {
	quick, _ := series.New(series.QuickTestnet())
	var w workFlag
	must(t, w.Set("auto"))
	if n, err := w.tries(quick); err != nil || n != 1<<18 {
		t.Fatalf("auto: %d %v", n, err)
	}
	must(t, w.Set("1000"))
	if _, err := w.tries(quick); err == nil || !strings.Contains(err.Error(), "-work auto") {
		t.Fatalf("1000 on a 16-bit floor: %v", err)
	}
	must(t, w.Set("65536"))
	if n, err := w.tries(quick); err != nil || n != 65536 {
		t.Fatalf("65536: %d %v", n, err)
	}
	if err := w.Set("lots"); err == nil {
		t.Fatal("-work lots accepted")
	}
}
