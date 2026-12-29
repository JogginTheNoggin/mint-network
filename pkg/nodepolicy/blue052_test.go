package nodepolicy_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// RED-150 (D234): a follow entry with a key this release does not know,
// such as "mints" from before the renames, is refused at Load rather than
// read as following the whole series, and the file is left as it was.
func TestBlue052FollowWithUnknownKeyRefused(t *testing.T) {
	for _, c := range []struct {
		entry, want string
	}{
		{`{"series": "` + series.ReserveID + `", "mints": [3, 4]}`, `"mints" is an old name from before the Credit-series changes (D233, D235); it is now "credits"`},
		{`{"series": "` + series.ReserveID + `", "groups": [1]}`, `a key this release does not know, "groups"`},
		{`{"series": "` + series.ReserveID + `", "credits": [3], "Mints": [4]}`, `"Mints"`},
	} {
		path := writeWith(t, map[string]json.RawMessage{"follow": json.RawMessage(`[{"series": "` + series.ReserveID + `", "credits": [1]}, ` + c.entry + `]`)})
		before, _ := os.ReadFile(path)
		p, err := nodepolicy.Load(path)
		if err == nil {
			t.Fatalf("%s loaded as follow %+v", c.entry, p.Follow)
		}
		if !errors.Is(err, nodepolicy.ErrInvalid) || !strings.Contains(err.Error(), "follow[1]") || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s: %v", c.entry, err)
		}
		if after, _ := os.ReadFile(path); string(after) != string(before) {
			t.Fatal("node.json changed")
		}
	}
	// Known keys, in any letter case the decoder reads, still load.
	path := writeWith(t, map[string]json.RawMessage{"follow": json.RawMessage(`[{"Series": "` + series.ReserveID + `", "credits": [3, 4]}]`)})
	p, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Follow) != 1 || !slices.Equal(p.Follow[0].Credits, []uint64{3, 4}) {
		t.Fatalf("follow %+v", p.Follow)
	}
	// An unknown setting in a section is still kept (W-1).
	path = writeWith(t, map[string]json.RawMessage{"rpc.future_rpc": json.RawMessage(`true`)})
	if p, err = nodepolicy.Load(path); err != nil || !slices.Equal(p.UnknownSettings(), []string{"rpc.future_rpc"}) {
		t.Fatalf("kept %v: %v", p.UnknownSettings(), err)
	}
}

// RED-151 (D234): a key a rename retired is named as an old name with its
// new one, in node.json warnings and in a bundle import, not as one a
// later release wrote.
func TestBlue052RetiredNamesNamed(t *testing.T) {
	old, other := nodepolicy.Retired([]string{"rpc.mints", "series[0].entry_hash_credit", "rpc.future", "series[1].mint (over 64 KiB)"})
	if !slices.Equal(old, []string{"rpc.mints (now credits)", "series[0].entry_hash_credit (now nothing: every entry hash weighs)", "series[1].mint (over 64 KiB) (now credit)"}) || !slices.Equal(other, []string{"rpc.future"}) {
		t.Fatalf("old %q other %q", old, other)
	}
	// A node.json holding an old name, read as a bundle.
	b := []byte(`{"format": 1, "issuers": {"any": true}, "follow": [{"series": "` + series.ReserveID + `", "mints": [1]}]}`)
	_, err := nodepolicy.ReadBundle(bytes.NewReader(b))
	if err == nil || !strings.Contains(err.Error(), `it is now "credits"`) {
		t.Fatalf("bundle: %v", err)
	}
}
