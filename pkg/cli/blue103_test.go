package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// BLUE-103 (RED-225, D601): poon doctor warns about the p2p keys only the
// pool-wide path read, as it does for any setting this release does not
// know: one warning naming each key, saying it is not used, with the fix
// to remove it. No list of removed keys (D596); the wording names no cause.
// poon policy build still loads such a node.json and keeps the key on
// save (W-1, D184).
func TestBlue103DoctorWarnsOnRemovedP2PKeys(t *testing.T) {
	removed := []string{"no_confirm", "no_notices", "gap_order", "arrival_max", "entry_limit", "hash_limit", "layer_limit"}
	dir := t.TempDir()
	cli(t, nil, "init", "-no-series", "-root", dir, "-p2p", "off")
	path := filepath.Join(dir, "policies", "default", nodepolicy.FileName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	p2p, _ := m["p2p"].(map[string]any)
	if p2p == nil {
		p2p = map[string]any{}
		m["p2p"] = p2p
	}
	for _, k := range removed {
		p2p[k] = 1
	}
	p2p["gap_order"] = "gap"
	b, _ = json.Marshal(m)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	cs := unknownSettingsChecks(p)
	if len(cs) != 1 || cs[0].Result != checkWarn || !strings.Contains(cs[0].Detail, "not used") ||
		!strings.Contains(cs[0].Fix, "remove them from "+nodepolicy.FileName) || strings.Contains(cs[0].Detail, "newer") {
		t.Fatalf("checks %+v", cs)
	}
	for _, k := range removed {
		if !strings.Contains(cs[0].Detail, "p2p."+k) {
			t.Errorf("p2p.%s not named: %s", k, cs[0].Detail)
		}
	}
	// poon policy build loads it and keeps the keys on save.
	cli(t, nil, "policy", "build", "-root", dir, "-credit-entries", "off")
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range removed {
		if !strings.Contains(string(after), `"`+k+`"`) {
			t.Errorf("p2p.%s dropped on save", k)
		}
	}
}
