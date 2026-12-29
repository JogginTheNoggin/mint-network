package nodepolicy_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// CO-12d (D621): the keys only the pool logs, their snapshots and the
// pool-wide runner read load as plain unknown settings (W-1, D184), kept
// and named like any other, with no list of removed keys.
func TestCO12dRemovedKeysAreUnknown(t *testing.T) {
	set := map[string]json.RawMessage{
		"k": json.RawMessage(`8`), "ties": json.RawMessage(`2`), "entry_cache_mib": json.RawMessage(`64`),
		"recent_window": json.RawMessage(`4`), "snapshot_every": json.RawMessage(`100`), "no_snapshots": json.RawMessage(`true`),
		"grind.layer_floor": json.RawMessage(`3`), "grind.layer_rate": json.RawMessage(`10`),
		"p2p.fast_catch_up": json.RawMessage(`true`), "p2p.depth_limit": json.RawMessage(`5`),
	}
	p := load(t, writeWith(t, set))
	want := make([]string, 0, len(set))
	for k := range set {
		want = append(want, k)
	}
	slices.Sort(want)
	got := slices.Clone(p.UnknownSettings())
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("unknown %v, want %v", got, want)
	}
}

// RED-025: a node.json written while a bound was higher still opens; the
// value is brought down to the bound and noted. Moved from
// grind.layer_rate (gone in CO-12d, D621) to p2p.check_seconds, the one
// value Load still lowers; check_seconds is read as the most rather than
// refused on write (D153), so the old test's write refusal has no value
// left to check.
func TestLoadLowersAValueOverALoweredBound(t *testing.T) {
	path := writeWith(t, map[string]json.RawMessage{"p2p.check_seconds": json.RawMessage(`7200`)})
	q, err := nodepolicy.Load(path)
	if err != nil {
		t.Fatalf("an older valid node.json is refused: %v", err)
	}
	if q.P2P.CheckSeconds != nodepolicy.MaxCheckSeconds || len(q.Lowered) != 1 || q.Lowered[0].Was != 7200 {
		t.Fatalf("check_seconds %d, notes %+v", q.P2P.CheckSeconds, q.Lowered)
	}
}
