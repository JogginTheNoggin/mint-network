package peers_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// RED-192 (D324): adding scopes to a record looks each up in a set of the
// record's scopes, so 65,536 scopes over 4,096 distinct pools cost about
// as much as 4,096 do, not sixteen times as much (972 ms against 49 ms
// with the scan), and each is kept once.
func TestBlue082AddingScopesIsNotQuadratic(t *testing.T) {
	pool := func(i int) wire.Section {
		var pid hash.Hash
		binary.LittleEndian.PutUint32(pid[:], uint32(i))
		return wire.Section{Depth: 3, Issuer: hash.Hash{1}, Series: hash.Hash{2}, Pool: pid}
	}
	add := func(n, distinct int) (time.Duration, int) {
		b, err := peers.Open("", peers.Limits{MaxRecords: 16, PerRange: 16, MaxUnlisted: 16})
		if err != nil {
			t.Fatal(err)
		}
		ss := make([]wire.Section, n)
		for i := range ss {
			ss[i] = pool(i % distinct)
		}
		start := time.Now()
		if err := b.Add("10.0.0.1:7733", ss, peers.FromPeerList, time.Now()); err != nil {
			t.Fatal(err)
		}
		took := time.Since(start)
		r, _ := b.Record("10.0.0.1:7733")
		return took, len(r.Policies)
	}
	few, n1 := add(4096, 4096)
	many, n2 := add(65536, 4096)
	t.Logf("4,096 scopes: %v; 65,536 over 4,096: %v", few, many)
	if n1 != 4096 || n2 != 4096 {
		t.Fatalf("kept %d and %d scopes, want 4,096 each", n1, n2)
	}
	if many > 4*few+50*time.Millisecond {
		t.Fatalf("65,536 scopes over 4,096 took %v, 4,096 took %v: adding is quadratic", many, few)
	}
}
