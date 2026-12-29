package cli

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// S7-07 (G17.5, Black R60 D): every bounded step 7 setting is set with
// poon policy limits at its floor, then at its ceiling, shown so in the
// text view, carried by poon settings export and taken by poon settings
// import on another node; batch_sources rides along and the import's plan
// shows it; one past either end is refused with the setting named.
func TestS707Step7SettingsThroughTheCommands(t *testing.T) {
	bounds := []nodepolicy.Bound{
		nodepolicy.BoundCreditKeepVersions, nodepolicy.BoundCreditMaxPending, nodepolicy.BoundCreditPendingPerCredit, nodepolicy.BoundCreditPendingAge,
		nodepolicy.BoundTopK, nodepolicy.BoundSeriesCeiling,
	}
	src, dst := t.TempDir(), t.TempDir()
	cli(t, nil, "init", "-no-series", "-root", src, "-p2p", "off")
	cli(t, nil, "init", "-no-series", "-root", dst, "-p2p", "off")
	srcPath := filepath.Join(src, "policies", "default", nodepolicy.FileName)
	p, err := nodepolicy.Load(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	p.BatchSources = nodepolicy.BatchSources{NoImport: true, Registry: true, IssuerSites: []string{"https://issuer.example/batches.json"}}
	must(t, nodepolicy.Save(srcPath, p))

	for i, end := range []string{"floor", "ceiling"} {
		args := []string{"policy", "limits", "-root", src}
		want := map[string]int{}
		for _, b := range bounds {
			v := b.Min
			if end == "ceiling" {
				v = b.Max
			}
			want[b.Name] = v
			args = append(args, "-set", fmt.Sprintf("%s=%d", b.Name, v))
		}
		runOut(t, args...)
		text := runOut(t, "policy", "limits", "-o", "table", "-root", src)
		for name, v := range want {
			if !regexp.MustCompile(`(?m)^.*` + regexp.QuoteMeta(name) + `\b.*\b` + fmt.Sprint(v) + `\b`).MatchString(text) {
				t.Fatalf("at the %s, the text view does not show %s = %d:\n%s", end, name, v, text)
			}
		}

		file := filepath.Join(t.TempDir(), "settings.json")
		runOut(t, "settings", "export", "-root", src, "-out", file)
		plan := runOut(t, "settings", "import", file, "-prefer-file", "-root", dst)
		if i == 0 && (!strings.Contains(plan, "batch_sources.registry") || !strings.Contains(plan, "batch_sources.no_import") || !strings.Contains(plan, "issuer.example")) {
			t.Fatalf("the plan does not show batch_sources:\n%s", plan)
		}
		dg := regexp.MustCompile(`import digest ([0-9a-f]{64})`).FindStringSubmatch(plan)
		if dg == nil {
			t.Fatalf("no digest:\n%s", plan)
		}
		runOut(t, "settings", "import", file, "-prefer-file", "-apply", "-if-digest", dg[1], "-root", dst)
		got, err := nodepolicy.Load(filepath.Join(dst, "policies", "default", nodepolicy.FileName))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range got.Limits() {
			if v, ok := want[l.Name]; ok && l.Set != v {
				t.Fatalf("at the %s, %s imported as %d, want %d", end, l.Name, l.Set, v)
			}
		}
		if !got.BatchSources.NoImport || !got.BatchSources.Registry || len(got.BatchSources.IssuerSites) != 1 {
			t.Fatalf("batch_sources imported as %+v", got.BatchSources)
		}
	}
	for _, b := range bounds {
		for _, v := range []int{b.Min - 1, b.Max + 1} {
			if v == 0 {
				continue
			}
			if _, err := runErr("policy", "limits", "-root", src, "-set", fmt.Sprintf("%s=%d", b.Name, v)); err == nil || !strings.Contains(err.Error(), b.Name) {
				t.Fatalf("%s = %d: %v", b.Name, v, err)
			}
		}
	}
}
