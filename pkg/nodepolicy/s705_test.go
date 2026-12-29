package nodepolicy_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// S7-05 (G17.2d, D354): K per pool (p2p.top_k) is a bounded setting. The
// layers-by-arrival cap (p2p.arrival_max) went with the pool-wide path
// (CO-02, RED-225, D601). It is listed by policy
// limits with its floor, ceiling and default, set at its floor and its
// ceiling and refused one past either with the bound named, and carried
// by a settings bundle: exported, read back and imported with the node's
// settings. Black's part, that at top_k's floor a heavier rival history
// is still kept and selected, is p2p.TestS609KOrdersWhatIsFetchedNeverWhatIsSelected
// (top_k 1, the floor).
func TestS705KPerPoolAndTheArrivalCap(t *testing.T) {
	for _, b := range []nodepolicy.Bound{nodepolicy.BoundTopK} {
		var listed *nodepolicy.Limit
		for _, l := range nodepolicy.Default().Limits() {
			if l.Name == b.Name {
				l := l
				listed = &l
			}
		}
		if listed == nil || listed.Min != b.Min || listed.Max != b.Max || listed.Default != b.Default {
			t.Fatalf("%s listed as %+v", b.Name, listed)
		}
		for _, v := range []int{b.Min, b.Max} {
			p := nodepolicy.Default()
			if _, err := p.SetLimits(map[string]int{b.Name: v}); err != nil {
				t.Fatalf("%s = %d: %v", b.Name, v, err)
			}
			// Exported in a settings bundle, read back and imported with
			// the node's settings into a node that had the default.
			bd := nodepolicy.NewBundle(nodepolicy.ScopeSettings, false, time.Now())
			bd.Policies = []nodepolicy.BundlePolicy{{Policy: nodepolicy.ExportPolicy(p, false)}}
			raw, err := json.Marshal(bd)
			if err != nil {
				t.Fatal(err)
			}
			back, err := nodepolicy.ReadBundle(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("%s = %d: reading the bundle: %v", b.Name, v, err)
			}
			got, _, err := nodepolicy.Merge(nodepolicy.Default(), back.Policies[0].Policy, nodepolicy.MergeOptions{Settings: true, PreferFile: true})
			if err != nil {
				t.Fatalf("%s = %d: import: %v", b.Name, v, err)
			}
			for _, l := range got.Limits() {
				if l.Name == b.Name && l.Set != v {
					t.Fatalf("%s = %d: imported as %d", b.Name, v, l.Set)
				}
			}
		}
		for _, v := range []int{b.Min - 1, b.Max + 1} {
			if v == 0 {
				continue // 0 is the default
			}
			p := nodepolicy.Default()
			if _, err := p.SetLimits(map[string]int{b.Name: v}); err == nil || !strings.Contains(err.Error(), b.Name) {
				t.Fatalf("%s = %d: %v", b.Name, v, err)
			}
		}
	}
}
