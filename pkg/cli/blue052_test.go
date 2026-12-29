package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// RED-151 (D234): doctor names a key a rename retired as an old name with
// its new one, apart from keys another release wrote.
func TestBlue052DoctorNamesRetiredKeys(t *testing.T) {
	root := t.TempDir()
	cli(t, nil, "init", "-example", "-listen", "127.0.0.1:0", "-p2p", "off", "-root", root)
	path := filepath.Join(root, "policies", "default", nodepolicy.FileName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m["series"].([]any)[0].(map[string]any)["mints_released"] = 3
	m["series"].([]any)[0].(map[string]any)["future_series"] = "x"
	b, _ = json.Marshal(m)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cs := unknownSettingsChecks(p)
	if len(cs) != 2 || cs[0].Result != checkWarn || !strings.Contains(cs[0].Detail, "series[0].mints_released (now batches)") || !strings.Contains(cs[0].Detail, "before the renames") ||
		strings.Contains(cs[1].Detail, "mints") || !strings.Contains(cs[1].Detail, "series[0].future_series") {
		t.Fatalf("checks %+v", cs)
	}
}
