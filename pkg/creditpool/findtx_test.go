package creditpool_test

import (
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// S9-03 (D502): FindTx finds a transaction in a pending credit entry, in
// a selected pool entry, and in an inactive one, and nothing else.
func TestFindTx(t *testing.T) {
	f := newFixture(t, creditpool.Config{})
	c1 := f.c1.Txs[0].TID(f.h)
	if _, ok := f.cs.FindTx(c1); ok {
		t.Fatal("found before anything is held")
	}
	f.credit(t, local, f.c1, f.d1, f.e1)
	// Pending credit entries only.
	if tx, ok := f.cs.FindTx(c1); !ok || tx.Credit.Serial != 1 {
		t.Fatalf("pending credit entry: %v %v", tx, ok)
	}
	// Selected: P1 {C1, D1}. Inactive: P1' {E1}, the rival claim of credit 2.
	p := f.chain(t, []*credit.Entry{f.c1, f.d1})
	f.poolEntry(t, local, p[0])
	rival := f.chain(t, []*credit.Entry{f.e1})
	f.poolEntry(t, local, rival[0])
	for _, e := range []*credit.Entry{f.c1, f.d1, f.e1} {
		tid := e.Txs[0].TID(f.h)
		tx, ok := f.cs.FindTx(tid)
		if !ok || tx.TID(f.h) != tid || tx.Credit.Serial != e.Serial {
			t.Fatalf("held tid of credit %d: %v %v", e.Serial, tx, ok)
		}
	}
	if _, ok := f.cs.FindTx(hash.MustParse(strings.Repeat("ab", 32))); ok {
		t.Fatal("found a tid nothing holds")
	}
}
