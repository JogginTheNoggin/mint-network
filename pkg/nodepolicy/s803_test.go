package nodepolicy

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// S8-03 (D367): the build section validates, round-trips through
// node.json, and answers which builds it leaves out.
func TestS803BuildSettings(t *testing.T) {
	id := hash.Hash{7}
	p := Default()
	p.Build = Build{Rivals: "weight", NoPoolEntries: true, For: []BuildFor{{Series: id, Pools: []uint64{2}, Credits: []uint64{9}}}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), FileName)
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	q, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(p.Build)
	b, _ := json.Marshal(q.Build)
	if string(a) != string(b) {
		t.Fatalf("round trip: %s, want %s", b, a)
	}
	if q.Build.Rule() != creditpool.RuleWeight {
		t.Fatal("rule")
	}
	if Default().Build.Rule() != creditpool.RuleTransactions {
		t.Fatal("default rule")
	}

	bs := q.Build
	for _, c := range []struct {
		what string
		err  error
		ok   bool
	}{
		{"credit in a listed pool", bs.BuildsCredit(id, 2, 64), true},
		{"listed credit", bs.BuildsCredit(id, 0, 9), true},
		{"credit in no listed pool", bs.BuildsCredit(id, 0, 3), false},
		{"pool entries off", bs.BuildsPool(id, 2), false},
		{"series not listed", bs.BuildsCredit(hash.Hash{8}, 2, 64), false},
		{"everything by default", Build{}.BuildsPool(hash.Hash{8}, 5), true},
		{"off", Build{Off: true}.BuildsCredit(id, 2, 64), false},
	} {
		if (c.err == nil) != c.ok || (c.err != nil && !errors.Is(c.err, ErrNotBuilding)) {
			t.Errorf("%s: %v", c.what, c.err)
		}
	}

	many := make([]BuildFor, MaxBuildScopes+1)
	for i := range many {
		many[i].Series = hash.Hash{byte(i), byte(i >> 8), 1}
	}
	for name, bad := range map[string]Build{
		// A well-formed unknown rule loads since W-66 (D586,
		// TestW66UnknownRivalsName); a malformed one never does.
		"malformed rule": {Rivals: "Heaviest rule"},
		"no series":      {For: []BuildFor{{}}},
		"series twice":   {For: []BuildFor{{Series: id}, {Series: id}}},
		"too many":       {For: many},
		"too many pools": {For: []BuildFor{{Series: id, Pools: make([]uint64, MaxBuildList+1)}}},
	} {
		p := Default()
		p.Build = bad
		if err := p.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
