package node_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/store"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// countRecords returns how many records the log at path holds.
func countRecords(t *testing.T, path string) int {
	t.Helper()
	n := 0
	l, _, err := store.OpenFunc(path, store.Options{}, func(*store.Log, store.Record, store.Loc) error { n++; return nil })
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
	return n
}

// S8-19 (D405): a payment taken on the credit path alone is written to
// creditpending.log and held again per credit after a restart; a record
// that does not decode is dropped and the log written again with what is
// held; once a pool entry selects the payment, a clean close writes the
// log again empty, and the next start holds nothing.
func TestD405CreditOnlyPendingIsKeptAcrossARestart(t *testing.T) {
	p := testutil.ExplicitParams(1, 2, 4)
	s0 := testutil.MustSeries(p)
	nb, err := s0.NextBatch(1, p.Issuer, hash.Zero)
	if err != nil {
		t.Fatal(err)
	}
	r := testutil.SignBatch(s0, nb, "issuer")
	if _, err := s0.AddRelease(r); err != nil {
		t.Fatal(err)
	}
	id := s0.ID()
	f := newFixture(t, func(pol *nodepolicy.Policy) {
		pol.Series = []nodepolicy.SeriesInfo{{Params: p, Releases: []series.Release{r}}}
		pol.Follow = []nodepolicy.Follow{{Series: &id}}
		pol.NoSync = true
	})
	path := filepath.Join(f.dir, node.CreditPendingFileName)
	ctx := context.Background()
	n := f.open()
	s, _ := n.Engine().SelectedSeries(id)
	h, k := s.Hash(), testutil.NewKeys(s)
	const serial = 0
	pool, m := s.PoolOf(serial), s.Credit(serial)
	build := func(n *node.Node) {
		t.Helper()
		if _, _, err := n.BuildCredit(ctx, id, serial, 1<<20); err != nil {
			t.Fatal(err)
		}
		if _, _, err := n.BuildPool(ctx, id, pool, 1<<20); err != nil {
			t.Fatal(err)
		}
	}
	claim := k.Claim(serial, testutil.P("alice", 100))
	if _, err := n.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	build(n)
	pay := k.Spend(serial, []testutil.In{k.Out(claim, 0, "alice")}, testutil.P("bob", 30), testutil.P("alice", 70))
	if res, err := n.SubmitTx(pay); err != nil {
		t.Fatalf("submit: %+v, %v", res, err)
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	if got := countRecords(t, path); got != 1 {
		t.Fatalf("%s holds %d records after a close, want the payment", node.CreditPendingFileName, got)
	}

	// A record that does not decode costs only itself.
	l, _, err := store.OpenFunc(path, store.Options{}, func(*store.Log, store.Record, store.Loc) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Append(store.Record{Kind: store.KindTx, Data: []byte{1, 2, 3}}); err != nil {
		t.Fatal(err)
	}
	l.Close()

	n = f.open()
	got := n.Engine().CreditPending(id, m)
	if len(got) != 1 || got[0].TID != pay.TID(h) {
		t.Fatalf("held per credit after a restart: %v", got)
	}
	if n.Engine().CreditPendingLen(id) != 1 {
		t.Fatalf("%d held per credit, want the payment alone", n.Engine().CreditPendingLen(id))
	}
	build(n)
	if c := n.Engine().CreditPendingLen(id); c != 0 {
		t.Fatalf("%d still pending per credit after a pool entry selected it", c)
	}
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	if got := countRecords(t, path); got != 0 {
		t.Fatalf("%s holds %d records once the payment was selected", node.CreditPendingFileName, got)
	}
	n = f.open()
	defer n.Close()
	if c := n.Engine().CreditPendingLen(id); c != 0 {
		t.Fatalf("%d held per credit after the last restart", c)
	}
	bob := k.Addr("bob")
	if got := n.Engine().CreditBalance(id, []series.CreditID{m}, func(a hash.Hash) bool { return a == bob }); got[m] != 30 {
		t.Fatalf("bob holds %v", got)
	}
}
