package cli

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-076: a signed series file whose series_id is not its params' id is
// refused without writing its text to the terminal raw.
func TestSeriesIDTextIsQuoted(t *testing.T) {
	b, err := json.Marshal(map[string]any{
		"series_id":      "\x1b[2J\x1b[31mFAKE\x07",
		"params":         testutil.ExampleParams(),
		"issuer_witness": "",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = readSeriesInfo(b)
	if err == nil || !strings.Contains(err.Error(), "is not the id of its params") {
		t.Fatalf("got %v", err)
	}
	for _, c := range err.Error() {
		if c < 0x20 || c == 0x7f {
			t.Fatalf("control byte %#x in %q", c, err.Error())
		}
	}
}

// RED-074: a release file with a key poon does not write is refused; the
// keys poon series release adds for people are read.
func TestReleaseFileKeys(t *testing.T) {
	s := testutil.MustSeries(testutil.IssuedParams(1, 4, 10))
	b, err := json.Marshal(testutil.Release(s, 2))
	if err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSuffix(string(b), "}")
	var r series.Release
	if err := json.Unmarshal([]byte(base+`,"extra":1}`), &r); !errors.Is(err, series.ErrUnknownKey) {
		t.Fatalf("unknown key: %v", err)
	}
	if err := json.Unmarshal([]byte(base+`,"batch_id":"x","units":"400"}`), &r); err != nil {
		t.Fatalf("poon's own keys: %v", err)
	}
	if err := json.Unmarshal([]byte(strings.Replace(base, `"batch_serial_id"`, `"part"`, 1)+`}`), &r); !errors.Is(err, series.ErrUnknownKey) {
		t.Fatalf("an old key inside the batch: %v", err)
	}
}
