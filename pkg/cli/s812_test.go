package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// S8-12 (G22.1): poon series new refuses the flags of the series before
// the credit series with a pointer to what replaced each, and poon series
// info shows the supply ceiling in units and which batches are implied.
func TestS812SeriesNewRefusesOldFlagsAndInfoShowsCeiling(t *testing.T) {
	for flag, want := range map[string]string{
		"-mints": "-max-batches", "-credits": "-pool-size", "-supply": "-supply-per-credit",
		"-variable": "poon batch new", "-part-size": "-max-pools", "--max-parts=3": "-max-batches",
	} {
		args := []string{"series", "new", flag}
		if !strings.Contains(flag, "=") && flag != "-variable" {
			args = append(args, "3")
		}
		_, err := runErr(args...)
		if err == nil || !strings.Contains(err.Error(), "no longer takes") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want a pointer to %s", flag, err, want)
		}
	}

	dir := t.TempDir()
	_, addr := issuerKey(t, dir, "5f")
	for _, c := range []struct {
		name            string
		args            []string
		supply, ceiling string
		implied         string
	}{
		{"implied", []string{"-pool-size", "4", "-min-pools", "2", "-max-pools", "2", "-max-batches", "3", "-supply-per-credit", "10"}, "fixed", "240", "all"},
		{"issuer", []string{"-pool-size", "4", "-min-pools", "1", "-max-pools", "1", "-max-batches", "4", "-supply-per-credit", "10", "-issuer", addr}, "grows", "160", "batch 0"},
		{"closed", []string{"-pool-size", "4", "-closed", "-max-batches", "none", "-issuer", addr}, "grows", "none", "none"},
	} {
		file := filepath.Join(dir, c.name+".json")
		must(t, os.WriteFile(file, []byte(runOut(t, append([]string{"series", "new"}, c.args...)...)), 0o600))
		var info struct {
			Supply         string `json:"supply"`
			SupplyCeiling  string `json:"supply_ceiling"`
			ImpliedBatches string `json:"implied_batches"`
		}
		cli(t, &info, "series", "info", file)
		if info.Supply != c.supply || info.SupplyCeiling != c.ceiling || info.ImpliedBatches != c.implied {
			t.Errorf("%s: %+v, want supply %s, ceiling %s, implied %s", c.name, info, c.supply, c.ceiling, c.implied)
		}
	}
}
