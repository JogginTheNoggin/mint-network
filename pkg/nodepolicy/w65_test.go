package nodepolicy

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// poolsForSize returns pools such that Build{For: [{s, pools}]} is exactly
// n bytes compacted (n well above a few hundred).
func poolsForSize(t *testing.T, s hash.Hash, n int) []uint64 {
	t.Helper()
	size := func(p []uint64) int { return Build{For: []BuildFor{{Series: s, Pools: p}}}.Size() }
	const big = uint64(1000000000000000000) // 19 digits, 20 bytes with its comma
	pools := []uint64{1}
	cur := size(pools)
	for cur+20 <= n {
		pools = append(pools, big)
		cur += 20
	}
	switch r := n - cur; {
	case r == 1:
		pools[len(pools)-1] = 10 * big // 20 digits
	case r >= 2:
		v := uint64(1)
		for range r - 2 {
			v *= 10
		}
		pools = append(pools, v) // r-1 digits
	}
	if got := size(pools); got != n {
		t.Fatalf("built %d bytes, want %d", got, n)
	}
	return pools
}

// W-65 (D585): a build section over MaxKeptBytes compacted is refused by
// a write, and taken, kept and noted on a load.
func TestW65BuildSectionSize(t *testing.T) {
	s := hash.MustParse(strings.Repeat("6e", 32))
	for _, tc := range []struct {
		n  int
		ok bool
	}{{MaxKeptBytes - 1, true}, {MaxKeptBytes, true}, {MaxKeptBytes + 1, false}} {
		list := []BuildFor{{Series: s, Pools: poolsForSize(t, s, tc.n)}}
		var p Policy
		_, err := p.ChangeBuild(BuildChange{For: &list})
		if tc.ok != (err == nil) {
			t.Fatalf("%d bytes: %v", tc.n, err)
		}
		if err != nil && (!errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "older release would drop it")) {
			t.Fatalf("%d bytes: %v", tc.n, err)
		}
		if tc.ok && len(p.BuildNotes()) != 0 {
			t.Fatalf("%d bytes noted: %q", tc.n, p.BuildNotes())
		}

		// A hand-written file loads, keeps the section and notes it.
		path := filepath.Join(t.TempDir(), FileName)
		raw, _ := json.Marshal(map[string]any{"format": 1, "build": Build{For: list}})
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		q, err := Load(path)
		if err != nil {
			t.Fatalf("%d bytes: load: %v", tc.n, err)
		}
		notes := q.BuildNotes()
		if tc.ok != (len(notes) == 0) || len(q.Build.For[0].Pools) != len(list[0].Pools) {
			t.Fatalf("%d bytes: notes %q", tc.n, notes)
		}
		if !tc.ok && !strings.Contains(notes[0], "over 65536") {
			t.Fatalf("note %q", notes[0])
		}
		// Another save keeps it (only build writes are refused).
		q.Grind = &Grind{Threads: 1}
		if err := Save(path, q); err != nil {
			t.Fatalf("%d bytes: save: %v", tc.n, err)
		}
		if back, err := Load(path); err != nil || back.Build.Size() != tc.n {
			t.Fatalf("%d bytes: reload: %v %d", tc.n, err, back.Build.Size())
		}
	}
}

// W-66 (D586): a well-formed rivals name this release does not know loads
// and builds by the default, noted; a malformed one does not load; a
// write takes only a rule this release knows.
func TestW66UnknownRivalsName(t *testing.T) {
	load := func(rivals string) (Policy, error) {
		path := filepath.Join(t.TempDir(), FileName)
		raw, _ := json.Marshal(map[string]any{"format": 1, "build": map[string]any{"rivals": rivals}})
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		return Load(path)
	}
	for _, name := range []string{"later-rule", "rule-2", strings.Repeat("a", 32)} {
		p, err := load(name)
		if err != nil {
			t.Fatalf("%q: %v", name, err)
		}
		notes := p.BuildNotes()
		if p.Build.Rivals != name || p.Build.Rule() != creditpool.RuleTransactions || !p.Build.UnknownRivals() ||
			len(notes) != 1 || !strings.Contains(notes[0], `"`+name+`"`) || !strings.Contains(notes[0], "default, transactions") {
			t.Fatalf("%q: %+v %q", name, p.Build, notes)
		}
		if p.BuildView().Rivals != string(creditpool.RuleTransactions) {
			t.Fatalf("%q: view %+v", name, p.BuildView())
		}
		// A write of another choice keeps it; a write of it is refused.
		off := true
		if _, err := p.ChangeBuild(BuildChange{Off: &off}); err != nil || p.Build.Rivals != name {
			t.Fatalf("%q: change off: %v %+v", name, err, p.Build)
		}
		if _, err := p.ChangeBuild(BuildChange{Rivals: &name}); err == nil || !errors.Is(err, ErrInvalid) {
			t.Fatalf("%q: written: %v", name, err)
		}
	}
	for _, name := range []string{"Weight", "first seen", "rule_2", strings.Repeat("a", 33), "règle"} {
		if _, err := load(name); err == nil {
			t.Fatalf("%q loaded", name)
		}
	}
	for _, r := range creditpool.Rules {
		p, err := load(string(r))
		if err != nil || len(p.BuildNotes()) != 0 || p.Build.Rule() != r {
			t.Fatalf("%s: %v %q", r, err, p.BuildNotes())
		}
	}
}
