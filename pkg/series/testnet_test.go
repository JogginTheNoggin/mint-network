package series_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// The testnet series is pinned: its id never changes by accident, it has
// exactly the default series' rules as a test series, and its id is not
// the default series' id (D219, D221).
func TestTestnetSeriesPinned(t *testing.T) {
	s, err := series.New(series.Testnet())
	if err != nil {
		t.Fatal(err)
	}
	if s.ID().String() != series.TestnetID || !series.IsTestnet(s.ID()) || series.IsReserve(s.ID()) || series.TestnetID == series.ReserveID {
		t.Fatalf("testnet id %s", s.ID())
	}
	p := s.Params()
	if !p.Test {
		t.Fatal("testnet is not a test series")
	}
	r := series.Reserve()
	p.Test = false
	if !reflect.DeepEqual(p, r) {
		t.Fatalf("testnet rules differ from the default series:\n%+v\n%+v", p, r)
	}
}

// The quick testnet series is pinned too: low floors, 11 key algorithms,
// no hashlock (Q6).
func TestQuickTestnetSeriesPinned(t *testing.T) {
	s, err := series.New(series.QuickTestnet())
	if err != nil {
		t.Fatal(err)
	}
	if s.ID().String() != series.QuickTestnetID || !series.IsQuickTestnet(s.ID()) || series.IsTestnet(s.ID()) || series.IsReserve(s.ID()) {
		t.Fatalf("quick testnet id %s", s.ID())
	}
	p := s.Params()
	if !p.Test || len(p.KeyAlgs) != 11 || len(p.PolicyTypes) != 2 || p.MinEntryStrength != 12 || p.MinLayerStrength != 16 || p.AllowIssuer || p.MaxWitness != series.ReserveMaxWitness {
		t.Fatalf("quick testnet params %+v", p)
	}
	for _, ty := range p.PolicyTypes {
		if ty == policy.TypeHashlock {
			t.Fatal("the quick testnet allows hashlocks")
		}
	}
}

// The test marker sits outside the definition (SB 2): a test series has
// the same byte form as the real one, its id is H(series_id ∥ "test"),
// and the byte form reads back as the real series.
func TestTestMarkerOutsideDefinition(t *testing.T) {
	real, test := series.Reserve(), series.Testnet()
	if !bytes.Equal(real.Encode(), test.Encode()) {
		t.Fatal("the test marker is inside the byte form")
	}
	back, err := series.DecodeParams(test.Encode())
	if err != nil || back.Test || !reflect.DeepEqual(back, real) {
		t.Fatalf("round trip %+v %v", back, err)
	}
	rs, _ := series.New(real)
	ts, _ := series.New(test)
	id := rs.ID()
	if ts.ID() != rs.Hash()(id[:], []byte(series.TestSuffix)) {
		t.Fatal("test id is not H(series_id ∥ \"test\")")
	}
	// The JSON keeps the marker, so a test series file reads back as one.
	b, _ := json.Marshal(test)
	var j series.Params
	if err := json.Unmarshal(b, &j); err != nil || !j.Test {
		t.Fatalf("json %s: %v", b, err)
	}
}
