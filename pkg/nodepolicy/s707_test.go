package nodepolicy_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// step7Bounds are the bounded settings credit-series step 7 adds: the
// batch versions kept (S7-03), the credit pool (S7-04), K per pool
// (S7-05; its layers-by-arrival cap went with CO-02, RED-225) and the series ceiling (S7-08).
var step7Bounds = []nodepolicy.Bound{
	nodepolicy.BoundCreditKeepVersions, nodepolicy.BoundCreditMaxPending, nodepolicy.BoundCreditPendingPerCredit, nodepolicy.BoundCreditPendingAge,
	nodepolicy.BoundTopK, nodepolicy.BoundSeriesCeiling,
}

// roundTrip exports p in a settings bundle, reads it back and imports it
// into into with opt.
func roundTrip(t *testing.T, p, into nodepolicy.Policy, full bool, opt nodepolicy.MergeOptions) (nodepolicy.Policy, nodepolicy.Plan) {
	t.Helper()
	bd := nodepolicy.NewBundle(nodepolicy.ScopeSettings, full, time.Now())
	bd.Policies = []nodepolicy.BundlePolicy{{Policy: nodepolicy.ExportPolicy(p, full)}}
	raw, err := json.Marshal(bd)
	if err != nil {
		t.Fatal(err)
	}
	back, err := nodepolicy.ReadBundle(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("reading the bundle: %v", err)
	}
	got, plan, err := nodepolicy.Merge(into, back.Policies[0].Policy, opt)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	return got, plan
}

// S7-07 (Black R60 D): every bounded step 7 setting is listed by policy
// limits with its floor, ceiling and default; all of them at their floor
// together, then at their ceiling, are exported in a settings bundle,
// read back and imported with the node's settings unchanged; an import
// without the node's settings leaves them alone and names them (RED-043);
// and a value one past either end is refused by SetLimits and by an
// import alike, with the setting named.
func TestS707EveryStep7SettingInLimitsAndTheBundle(t *testing.T) {
	listed := map[string]nodepolicy.Limit{}
	for _, l := range nodepolicy.Default().Limits() {
		listed[l.Name] = l
	}
	for _, b := range step7Bounds {
		l, ok := listed[b.Name]
		if !ok || l.Min != b.Min || l.Max != b.Max || l.Default != b.Default {
			t.Fatalf("%s listed as %+v", b.Name, l)
		}
		if !slices.Contains(nodepolicy.Bounds(), b) {
			t.Fatalf("%s is not in Bounds", b.Name)
		}
	}
	for _, end := range []string{"floor", "ceiling"} {
		set := map[string]int{}
		for _, b := range step7Bounds {
			set[b.Name] = b.Min
			if end == "ceiling" {
				set[b.Name] = b.Max
			}
		}
		p := nodepolicy.Default()
		if _, err := p.SetLimits(set); err != nil {
			t.Fatalf("every step 7 setting at its %s: %v", end, err)
		}
		got, _ := roundTrip(t, p, nodepolicy.Default(), false, nodepolicy.MergeOptions{Settings: true, PreferFile: true})
		for _, l := range got.Limits() {
			if v, ok := set[l.Name]; ok && (l.Set != v || l.Used != v) {
				t.Fatalf("at the %s: %s imported as %d (used %d), want %d", end, l.Name, l.Set, l.Used, v)
			}
		}
		// Without the node's settings: nothing of it taken, every one named.
		got, plan := roundTrip(t, p, nodepolicy.Default(), false, nodepolicy.MergeOptions{})
		for _, l := range got.Limits() {
			if _, ok := set[l.Name]; ok && l.Set != 0 {
				t.Fatalf("at the %s, no settings asked: %s imported as %d", end, l.Name, l.Set)
			}
		}
		for name := range set {
			if !slices.ContainsFunc(plan.SkippedSettings, func(s string) bool { return strings.HasPrefix(s, name) }) {
				t.Fatalf("at the %s, no settings asked: %s not named in %v", end, name, plan.SkippedSettings)
			}
		}
	}
	for _, b := range step7Bounds {
		for _, v := range []int{b.Min - 1, b.Max + 1} {
			if v == 0 {
				continue // 0 is the default
			}
			p := nodepolicy.Default()
			if _, err := p.SetLimits(map[string]int{b.Name: v}); err == nil || !strings.Contains(err.Error(), b.Name) {
				t.Fatalf("%s = %d: %v", b.Name, v, err)
			}
			// A file that sets it so is refused on import too.
			doc := fmt.Sprintf(`{"format":%d,%s}`, nodepolicy.Format, nested(b.Name, v))
			var file nodepolicy.Policy
			err := json.Unmarshal([]byte(doc), &file)
			if err == nil {
				if _, _, err = nodepolicy.Merge(nodepolicy.Default(), file, nodepolicy.MergeOptions{Settings: true}); err == nil {
					t.Fatalf("%s = %d: imported", b.Name, v)
				}
			}
			if !strings.Contains(err.Error(), b.Name) {
				t.Fatalf("%s = %d: %v", b.Name, v, err)
			}
		}
	}
}

// nested writes name = v as node.json writes it: "credit.max_pending" is
// "credit": {"max_pending": v}.
func nested(name string, v int) string {
	parts := strings.Split(name, ".")
	out := fmt.Sprintf("%q:%d", parts[len(parts)-1], v)
	for i := len(parts) - 2; i >= 0; i-- {
		out = fmt.Sprintf("%q:{%s}", parts[i], out)
	}
	return out
}

// S7-07: batch_sources rides the bundle as the other node settings do.
// With the node's settings it is exported and imported whole; without,
// it is left alone and named (RED-043). An issuer site that is a local
// file is left out of an export (unless -full) and of an import (unless
// -full or a -map-path points it at this machine), as a registry file is
// (RED-055); and an import naming one this node will not read is refused.
func TestS707BatchSourcesInTheBundle(t *testing.T) {
	p := nodepolicy.Default()
	p.BatchSources = nodepolicy.BatchSources{NoImport: true, Registry: true, IssuerSites: []string{"https://issuer.example/batches.json", "/home/old/batches.json"}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if e := nodepolicy.ExportPolicy(p, false); !slices.Equal(e.BatchSources.IssuerSites, []string{"https://issuer.example/batches.json"}) {
		t.Fatalf("export kept %v", e.BatchSources.IssuerSites)
	}
	if notes := strings.Join(nodepolicy.ExportNotes(p, false), "\n"); !strings.Contains(notes, "1 issuer batch file (batch_sources.issuer_sites)") {
		t.Fatalf("export notes: %s", notes)
	}

	got, _ := roundTrip(t, p, nodepolicy.Default(), false, nodepolicy.MergeOptions{Settings: true})
	if want := (nodepolicy.BatchSources{NoImport: true, Registry: true, IssuerSites: []string{"https://issuer.example/batches.json"}}); !sameSources(got.BatchSources, want) {
		t.Fatalf("with settings: %+v", got.BatchSources)
	}
	got, plan := roundTrip(t, p, nodepolicy.Default(), false, nodepolicy.MergeOptions{})
	if !sameSources(got.BatchSources, nodepolicy.BatchSources{}) || !slices.ContainsFunc(plan.SkippedSettings, func(s string) bool { return strings.HasPrefix(s, "batch_sources") }) {
		t.Fatalf("no settings asked: %+v, skipped %v", got.BatchSources, plan.SkippedSettings)
	}

	// A full export keeps the local file; an import takes it only mapped
	// or with -full.
	got, plan = roundTrip(t, p, nodepolicy.Default(), true, nodepolicy.MergeOptions{Settings: true})
	if slices.Contains(got.BatchSources.IssuerSites, "/home/old/batches.json") || !slices.ContainsFunc(plan.SkippedSettings, func(s string) bool { return strings.Contains(s, "/home/old/batches.json") }) {
		t.Fatalf("local file, settings only: %v, skipped %v", got.BatchSources.IssuerSites, plan.SkippedSettings)
	}
	maps := []nodepolicy.PathMap{{From: "/home/old/", To: "/srv/new"}}
	got, _ = roundTrip(t, p, nodepolicy.Default(), true, nodepolicy.MergeOptions{Settings: true, MapPaths: maps})
	if !slices.Contains(got.BatchSources.IssuerSites, "/srv/new/batches.json") {
		t.Fatalf("mapped: %v", got.BatchSources.IssuerSites)
	}
	if !maps[0].Maps("/home/old/batches.json") || !maps[0].Maps("file:///home/old/batches.json") {
		t.Fatal("the map does not match the issuer file")
	}
	fileURL := p
	fileURL.BatchSources.IssuerSites = []string{"file:///home/old/b.json"}
	got, _ = roundTrip(t, fileURL, nodepolicy.Default(), true, nodepolicy.MergeOptions{Settings: true, MapPaths: maps})
	if !slices.Equal(got.BatchSources.IssuerSites, []string{"file:///srv/new/b.json"}) {
		t.Fatalf("file URL mapped: %v", got.BatchSources.IssuerSites)
	}
	got, _ = roundTrip(t, p, nodepolicy.Default(), true, nodepolicy.MergeOptions{Full: true})
	if !slices.Contains(got.BatchSources.IssuerSites, "/home/old/batches.json") {
		t.Fatalf("full: %v", got.BatchSources.IssuerSites)
	}
	exists := func(string) bool { return false }
	if fit := strings.Join(nodepolicy.Fit(nodepolicy.Default(), got, nodepolicy.Machine{Exists: exists}), "\n"); !strings.Contains(fit, "batch_sources.issuer_sites: /home/old/batches.json: no such file here") {
		t.Fatalf("fit: %s", fit)
	}

	// Refused on import: a scheme this node does not read, and too many.
	for _, sites := range [][]string{{"ftp://issuer.example/b.json"}, make([]string, nodepolicy.MaxIssuerSites+1)} {
		for i := range sites {
			if sites[i] == "" {
				sites[i] = fmt.Sprintf("https://issuer.example/%d.json", i)
			}
		}
		file := nodepolicy.Default()
		file.BatchSources.IssuerSites = sites
		if _, _, err := nodepolicy.Merge(nodepolicy.Default(), file, nodepolicy.MergeOptions{Settings: true}); err == nil || !strings.Contains(err.Error(), "issuer_sites") && !strings.Contains(err.Error(), "issuer site") {
			t.Fatalf("%d sites, %.30s: %v", len(sites), sites[0], err)
		}
	}
}

func sameSources(a, b nodepolicy.BatchSources) bool {
	return a.NoImport == b.NoImport && a.Registry == b.Registry && slices.Equal(a.IssuerSites, b.IssuerSites)
}

// S7-07 (Black R60 D): with batch_sources.no_import set, a bundle import
// brings no release either. The series comes, each keeps the releases the
// node already had, and the plan names what was held back; with import
// on, the same bundle's release is taken. A bundle that turns no_import
// on is held to it in the same import.
func TestS707NoImportHoldsBackABundlesReleases(t *testing.T) {
	g := newGrowing(t)
	r2, r3 := g.release(t, 2, g.a.signer), g.release(t, 3, g.a.signer)
	off := func(rel *nodepolicy.SeriesInfo) nodepolicy.Policy {
		p := g.policy(nil)
		if rel != nil {
			p.Series = []nodepolicy.SeriesInfo{*rel}
		}
		p.BatchSources.NoImport = true
		return p
	}
	held := func(plan nodepolicy.Plan) bool {
		return slices.ContainsFunc(plan.DroppedReleases, func(s string) bool { return strings.Contains(s, "no_import") })
	}
	for _, opt := range []nodepolicy.MergeOptions{{}, {Replace: true}, {SeriesOnly: true}, {Settings: true}} {
		// A node without the series.
		local := off(nil)
		local.Series = nil
		got, plan, err := nodepolicy.Merge(local, g.policy(&r3), opt)
		if err != nil {
			t.Fatalf("%+v: %v", opt, err)
		}
		if len(got.Series) != 1 || len(got.Series[0].Releases) != 0 || !held(plan) {
			t.Fatalf("%+v, new series: %d releases, plan %v", opt, len(got.Series[0].Releases), plan.DroppedReleases)
		}
		// A node holding batch 2's release keeps it, not the file's 3.
		mine := g.info
		mine.Releases = []series.Release{r2}
		got, plan, err = nodepolicy.Merge(off(&mine), g.policy(&r3), opt)
		if err != nil {
			t.Fatalf("%+v: %v", opt, err)
		}
		// (A merge keeps the node's own series as it is; a replace takes
		// the file's, so there the release is held back.)
		if len(got.Series[0].Releases) != 1 || got.Series[0].Releases[0].Batch.Serial != 2 || held(plan) != opt.Replace {
			t.Fatalf("%+v, held series: %+v, plan %v", opt, got.Series[0].Releases, plan.DroppedReleases)
		}
		// Import on: taken.
		on := g.policy(nil)
		on.Series = nil
		got, plan, err = nodepolicy.Merge(on, g.policy(&r3), opt)
		if err != nil {
			t.Fatalf("%+v: %v", opt, err)
		}
		if len(got.Series[0].Releases) != 1 || got.Series[0].Releases[0].Batch.Serial != 3 || held(plan) {
			t.Fatalf("%+v, import on: %+v, plan %v", opt, got.Series[0].Releases, plan.DroppedReleases)
		}
	}
	// The file turns it on and brings a release: held back.
	file := g.policy(&r3)
	file.BatchSources.NoImport = true
	on := g.policy(nil)
	on.Series = nil
	got, plan, err := nodepolicy.Merge(on, file, nodepolicy.MergeOptions{Settings: true})
	if err != nil || !got.BatchSources.NoImport || len(got.Series[0].Releases) != 0 || !held(plan) {
		t.Fatalf("a file turning import off: %+v %v %v", got.BatchSources, plan.DroppedReleases, err)
	}
}
