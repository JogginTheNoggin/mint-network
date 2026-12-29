package vectors

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// G26.1 (S9-11, D434): the golden files name a vector for every hash in
// the list: series id, test id, batch id, pool id and roots; credit entry,
// pool entry and head tree (leaf, node, empty); layer hashes at all four
// levels; tid, address and witness message. Each row names the golden
// file and the path to its value, so a vector dropped from a file fails
// here, not just in a diff of the JSON.
func TestG26HashesNamed(t *testing.T) {
	files := map[string]any{}
	for _, f := range []string{"vectors.json", "batches.json", "entries.json"} {
		b, err := os.ReadFile(filepath.Join("testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		files[f] = v
	}
	// get follows a path of object keys and list indexes.
	get := func(file, path string) string {
		v := files[file]
		for _, k := range strings.Split(path, "/") {
			switch x := v.(type) {
			case map[string]any:
				v = x[k]
			case []any:
				i, err := strconv.Atoi(k)
				if err != nil || i >= len(x) {
					return ""
				}
				v = x[i]
			default:
				return ""
			}
		}
		s, _ := v.(string)
		return s
	}
	rows := []struct{ hash, file, path string }{
		{"series id", "vectors.json", "series_id"},
		{"series id (multi-batch example)", "batches.json", "series_id"},
		{"series id (default series)", "batches.json", "default_id"},
		{"test id", "batches.json", "test_series_id"},
		{"batch id", "batches.json", "batches/0/id"},
		{"batch id (after a rotation)", "batches.json", "batches/2/id"},
		{"batch id (implied)", "batches.json", "default_batch_1_id"},
		{"pool id", "vectors.json", "pool_1_id"},
		{"pool id (in batch 1)", "batches.json", "pool_4_id"},
		{"pool root", "entries.json", "pool_root"},
		{"credit root", "entries.json", "credit_1_root"},
		{"head root", "entries.json", "initial_head_root"},
		{"credit entry", "entries.json", "credit_entries/0/hash"},
		{"pool entry", "entries.json", "pool_entries/0/hash"},
		{"pool entry (empty)", "entries.json", "pool_entries/2/hash"},
		{"head tree leaf", "entries.json", "head_tree/pool 0 leaf 1 after P2"},
		{"head tree node", "entries.json", "head_tree/pool 0 node 0-1 after P2"},
		{"head tree empty", "entries.json", "head_tree/multi-batch pool 4 empty"},
		{"head root over empty leaves", "entries.json", "head_tree/multi-batch pool 4 initial head root"},
		{"layer at the batch level", "entries.json", "layers/0/hash"},
		{"layer at the pool entry level", "entries.json", "layers/1/hash"},
		{"layer at the credit entry level", "entries.json", "layers/2/hash"},
		{"layer at the transaction level", "entries.json", "layers/3/hash"},
		{"tid", "vectors.json", "claim_tid"},
		{"address", "vectors.json", "alice_address"},
	}
	for _, r := range rows {
		v := get(r.file, r.path)
		if _, err := hash.Parse(v); err != nil {
			t.Errorf("%s: %s %s is %q, not a hash: %v", r.hash, r.file, r.path, v, err)
		}
	}
	// The four layers are one at each level, in level order.
	for i, want := range []string{"batch", "pool entry", "credit entry", "transaction"} {
		if got := get("entries.json", "layers/"+strconv.Itoa(i)+"/level"); got != want {
			t.Errorf("layer %d is at level %q, want %q", i, got, want)
		}
	}
	// The witness message is "PO-witness-v1" ∥ tid, and the release
	// message is the batch release's.
	tid, err := hash.Parse(get("entries.json", "witness_message/tid C1 claim"))
	if err != nil {
		t.Fatal(err)
	}
	if got := get("entries.json", "witness_message/message"); got != hex.EncodeToString(policy.Message(tid)) {
		t.Errorf("witness message %s", got)
	}
	if get("batches.json", "batches/0/release_message") == "" {
		t.Error("no release message")
	}
}
