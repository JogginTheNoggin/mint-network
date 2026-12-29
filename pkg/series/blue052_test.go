package series_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// RED-151 (D234): series JSON holding a key a rename retired is still
// refused, but the error names the old key and its new name instead of
// blaming a later version; any other unknown key does not guess the
// direction.
func TestBlue052RetiredSeriesKeysNamed(t *testing.T) {
	b, err := json.Marshal(series.Reserve())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ from, to, want string }{
		{`"supply_per_credit":`, `"supply":`, `"supply" is an old name from before the Credit-series changes (D233, D235); it is now "supply_per_credit"`},
		{`"max_batches":`, `"mints":`, `"mints" is an old name from before the Credit-series changes (D233, D235); it is now "credits"`},
		{`"key_algorithms":`, `"key_algs":`, `it is now "key_algorithms"`},
		{`"pool_size":`, `"entry_hash_credit":`, `it is now nothing: every entry hash weighs`},
		{`"max_batches":`, `"future_key":`, `(a series from another version?): json: unknown field "future_key"`},
	} {
		if !strings.Contains(string(b), c.from) {
			t.Fatalf("no %s in %s", c.from, b)
		}
		var p series.Params
		err := json.Unmarshal([]byte(strings.Replace(string(b), c.from, c.to, 1)), &p)
		if !errors.Is(err, series.ErrUnknownKey) || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "later version") {
			t.Fatalf("%s: %v", c.to, err)
		}
	}
	for _, k := range series.RetiredKeys() {
		if n, ok := series.RetiredKey(k); !ok || n == "" || n == k {
			t.Fatalf("retired %q -> %q", k, n)
		}
	}
}
