package filter

import (
	"strings"
	"testing"
)

// CO-12c (D619): the pool-wide kinds went with the pool-wide intake. Each
// is an unknown kind, refused like any other, and the list of kinds the
// refusal gives names none of them (D597).
func TestCO12cPoolWideKindsAreUnknown(t *testing.T) {
	for _, k := range []string{"entry", "layer", "switch", "selected", "reverted"} {
		var b Builder
		err := b.Add("kind", k)
		if err == nil || !strings.Contains(err.Error(), "unknown kind") {
			t.Fatalf("kind %s: %v", k, err)
		}
		_, list, _ := strings.Cut(err.Error(), "want one of")
		for _, w := range strings.Split(strings.Trim(list, " )"), ", ") {
			switch w {
			case "entry", "layer", "switch", "selected", "reverted":
				t.Fatalf("kind %s: the refusal lists %s: %v", k, w, err)
			}
		}
	}
	var b Builder
	if err := b.Add("kind", "tx,dropped,carried,void,credit-entry,pool-entry,history-switch"); err != nil {
		t.Fatal(err)
	}
}
