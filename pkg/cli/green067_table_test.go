package cli

import (
	"bytes"
	"strings"
	"testing"
)

// A list of features is printed by name, with the version when it is not
// 1, not counted; other lists of objects are still counted (GREEN-067).
func TestTableFeatureNames(t *testing.T) {
	type f struct {
		Name string `json:"name"`
		Ver  int    `json:"ver"`
	}
	type row struct {
		ID       string `json:"id"`
		Features []f    `json:"claimed_features"`
		Other    []struct {
			A int `json:"a"`
		} `json:"other"`
	}
	v := struct {
		Features []f   `json:"features"`
		Peers    []row `json:"peers"`
	}{
		Features: []f{{"bounty", 2}, {"parts", 1}},
		Peers: []row{{ID: "p", Features: []f{{"entry-weights", 1}, {"release", 1}}, Other: []struct {
			A int `json:"a"`
		}{{1}, {2}}}},
	}
	var out bytes.Buffer
	format, wide := "table", false
	if err := (&outputFlags{format: &format, wide: &wide}).write(&out, v); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, want := range []string{"features  bounty@2,parts", "entry-weights,release", "[2]"} {
		if !strings.Contains(s, want) {
			t.Fatalf("no %q in:\n%s", want, s)
		}
	}
}
