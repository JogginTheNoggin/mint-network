package creditchain_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditchain"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// RED-215 (D391, D392): After gives the entries on the path to a head
// after a since entry, refusing a since off that path (a rival branch's
// entry, or one not held); PathPage gives a page of the path and its
// length. Both are reads: they move no state.
func TestRED215AfterAndPathPage(t *testing.T) {
	s := testutil.ExampleSeries()
	k := testutil.NewKeys(s)
	mk := func(prev hash.Hash, txs ...*tx.Tx) *credit.Entry {
		e, _, err := credit.Build(context.Background(), s, 1, prev, txs, 0, 1<<16)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	c := creditchain.New(s, 1)
	claim := k.Claim(1, testutil.P("alice", 100))
	var hs []hash.Hash
	var txs []*tx.Tx
	prev, last := c.Root(), claim
	e := mk(prev, claim)
	for i := 0; i < 5; i++ {
		if i > 0 {
			pay := k.Spend(1, []testutil.In{k.Out(last, 0, "alice")}, testutil.P("alice", 100))
			e = mk(prev, pay)
			last = pay
		}
		m, _, err := c.Add(e)
		if err != nil {
			t.Fatal(err)
		}
		hs, txs, prev = append(hs, m), append(txs, last), m
	}
	// A rival of the third entry, on the second.
	rival := mk(hs[1], k.Spend(1, []testutil.In{k.Out(txs[1], 0, "alice")}, testutil.P("bob", 100)))
	rm, _, err := c.Add(rival)
	if err != nil {
		t.Fatal(err)
	}
	head := hs[4]
	full, _ := c.Path(head)
	for i, since := range append([]hash.Hash{c.Root()}, hs...) {
		es, err := c.After(head, since)
		if err != nil || len(es) != 5-i {
			t.Fatalf("after %d: %d %v", i, len(es), err)
		}
		for j := range es {
			if es[j] != full[i+j] {
				t.Fatalf("after %d: entry %d", i, j)
			}
		}
	}
	for _, since := range []hash.Hash{{7}, rm} {
		if _, err := c.After(head, since); !errors.Is(err, creditchain.ErrNotOnPath) {
			t.Fatalf("since %s: %v", since.Short(), err)
		}
	}
	if _, err := c.After(hs[1], hs[3]); !errors.Is(err, creditchain.ErrNotOnPath) {
		t.Fatalf("a since after the head: %v", err)
	}
	if _, err := c.After(hash.Hash{8}, hs[0]); !errors.Is(err, creditchain.ErrOrphan) {
		t.Fatalf("a head not held: %v", err)
	}

	var got []*credit.Entry
	for from := uint64(0); ; {
		page, total, err := c.PathPage(head, from, 2)
		if err != nil || total != 5 || len(page) > 2 {
			t.Fatalf("page from %d: %d %d %v", from, len(page), total, err)
		}
		if len(page) == 0 {
			break
		}
		got = append(got, page...)
		from += uint64(len(page))
	}
	if len(got) != 5 {
		t.Fatalf("pages: %d", len(got))
	}
	for i := range got {
		if got[i] != full[i] {
			t.Fatalf("page entry %d", i)
		}
	}
	if page, total, err := c.PathPage(c.Root(), 0, 2); err != nil || total != 0 || len(page) != 0 {
		t.Fatalf("the root: %v", err)
	}
	if d, err := c.Depth(head); err != nil || d != 5 {
		t.Fatalf("depth %d %v", d, err)
	}
}
