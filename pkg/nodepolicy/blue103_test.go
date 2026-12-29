package nodepolicy_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// BLUE-103 (RED-225, D601): the p2p keys only the pool-wide path read
// (no_confirm, no_notices, gap_order, arrival_max, entry_limit,
// hash_limit, layer_limit) are gone. A node.json that still holds them
// loads as any node.json with settings this release does not know (W-1,
// D184; no list of old names, D596): every other setting is read, the
// keys are kept on save and named by UnknownSettings, which poon doctor
// shows. chunk_size stays: peer discovery requests still carry it.
func TestBlue103RemovedP2PKeysLoadAsUnknown(t *testing.T) {
	removed := []string{"no_confirm", "no_notices", "gap_order", "arrival_max", "entry_limit", "hash_limit", "layer_limit"}
	p2p := map[string]any{"max_peers": 7, "chunk_size": 4096,
		"no_confirm": true, "no_notices": true, "gap_order": "points", "arrival_max": 1,
		"entry_limit": 1, "hash_limit": 1, "layer_limit": 1}
	raw, err := json.Marshal(map[string]any{"format": 1, "p2p": p2p})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), nodepolicy.FileName)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatalf("a node.json with removed keys did not load: %v", err)
	}
	if p.P2P.MaxPeers != 7 || p.P2P.ChunkSize != 4096 {
		t.Fatalf("the other settings were not read: %+v", p.P2P)
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("refused (gap_order \"points\" is no longer checked): %v", err)
	}
	unknown := p.UnknownSettings()
	for _, k := range removed {
		if !slices.Contains(unknown, "p2p."+k) {
			t.Errorf("p2p.%s not named as unknown: %v", k, unknown)
		}
	}
	for _, l := range p.Limits() {
		if l.Name == "p2p.arrival_max" {
			t.Fatal("p2p.arrival_max still listed as a bounded setting")
		}
	}
}

// BLUE-103: a settings bundle that sets a removed key is refused like any
// key this release does not know, naming the key, with the hint that
// names no cause (the lead's ruling, D596: no list of removed keys).
func TestBlue103RemovedP2PKeysRefusedInABundle(t *testing.T) {
	for _, kv := range []string{`"no_confirm":true`, `"no_notices":true`, `"gap_order":"gap"`, `"arrival_max":64`,
		`"entry_limit":1`, `"hash_limit":1`, `"layer_limit":1`} {
		in := `{"kind":"poon-node-policies","format":1,"scope":"policy","policies":[{"policy":{"format":1,"p2p":{` + kv + `}}}]}`
		_, err := nodepolicy.ReadBundle(strings.NewReader(in))
		key, _, _ := strings.Cut(strings.Trim(kv, `"`), `"`)
		if !errors.Is(err, nodepolicy.ErrBundle) || !strings.Contains(err.Error(), key) || !strings.Contains(err.Error(), nodepolicy.NewerKeyHint) {
			t.Errorf("%s: %v", key, err)
		}
		if strings.Contains(nodepolicy.NewerKeyHint, "newer poon") || strings.Contains(nodepolicy.NewerKeyHint, "upgrade") {
			t.Fatalf("the hint still tells the operator to upgrade: %s", nodepolicy.NewerKeyHint)
		}
	}
}
