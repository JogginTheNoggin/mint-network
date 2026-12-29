package nodepolicy_test

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// W-63 (White R63 D, R85 D): every bounded setting in nodepolicy.Bounds(),
// not only step 7's, survives a settings bundle at its floor and at its
// ceiling: exported, read back and imported with the node's settings, it
// is set and used at that value. It uses S7-07's roundTrip. Each is set
// on its own, so a pair whose two ends would be invalid together (such as
// the bounty lease floor and ceiling) is still walked at both ends.
func TestW63EveryBoundRoundTripsThroughTheBundle(t *testing.T) {
	bounds := nodepolicy.Bounds()
	if len(bounds) < 40 {
		t.Fatalf("Bounds lists %d settings", len(bounds))
	}
	for _, b := range bounds {
		for _, end := range []string{"floor", "ceiling"} {
			v := b.Min
			if end == "ceiling" {
				v = b.Max
			}
			set := map[string]int{b.Name: v}
			p := nodepolicy.Default()
			if _, err := p.SetLimits(set); err != nil {
				t.Fatalf("%s at its %s (%d) alone: %v", b.Name, end, v, err)
			}
			got, _ := roundTrip(t, p, nodepolicy.Default(), false, nodepolicy.MergeOptions{Settings: true, PreferFile: true})
			found := false
			for _, l := range got.Limits() {
				if l.Name != b.Name {
					continue
				}
				found = true
				if l.Set != v || l.Used != v {
					t.Errorf("%s at its %s: imported as %d (used %d), want %d", b.Name, end, l.Set, l.Used, v)
				}
			}
			if !found {
				t.Errorf("%s is not listed by Limits", b.Name)
			}
		}
	}
}
