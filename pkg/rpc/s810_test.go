package rpc_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// S8-10 (D373): the settlement read follows a claim up the levels on the
// credit path, transaction, credit entry, pool entry, naming the item
// each rests on, with own(m), from(p) and bar_X(p) once a selected pool
// entry includes it; settled is read against the asker's threshold and
// only in the selected history (RK5.6, BC3.26, B3.28). The credit
// holdings and pending reads answer by credit_id from the same state, and
// the view-only token reads all three.
func TestS810SettlementReadFollowsTheLevels(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	claim := f.k.Claim(4, P("alice", 100))
	tid := claim.TID(f.s.Hash())

	st, err := f.c.Settlement(id, 4, tid, engine.LevelTransaction, weight.Zero)
	if err != nil || st.Level != engine.LevelNone || st.Selected || st.Settled == nil || *st.Settled {
		t.Fatalf("nothing held: %+v %v", st, err)
	}
	if _, err := f.c.SubmitTx(claim); err != nil {
		t.Fatal(err)
	}
	st, err = f.c.Settlement(id, 4, tid, engine.LevelTransaction, weight.Zero)
	if err != nil || st.Level != engine.LevelTransaction || !st.TxPending || *st.Settled {
		t.Fatalf("pending: %+v %v", st, err)
	}
	if !strings.HasPrefix(st.CreditID, f.s.PoolID(1).String()+"/") || !strings.HasSuffix(st.CreditID, "/4") {
		t.Fatalf("credit_id %q", st.CreditID)
	}
	pend, err := f.c.CreditPending(id, 4)
	if err != nil || len(pend) != 1 || pend[0].TID != tid {
		t.Fatalf("credit pending: %+v %v", pend, err)
	}

	ce, err := f.c.BuildCredit(id, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	st, err = f.c.Settlement(id, 4, tid, engine.LevelCreditEntry, weight.Zero)
	if err != nil || st.Level != engine.LevelCreditEntry || st.PendingEntry == nil || *st.PendingEntry != ce.Hash ||
		st.PendingOwn == nil || st.PendingOwn.IsZero() || *st.Settled {
		t.Fatalf("pending credit entry: %+v %v", st, err)
	}
	if hs, err := f.c.CreditHoldings(id, 4); err != nil || len(hs) != 0 {
		t.Fatalf("holdings before a pool entry: %+v %v", hs, err)
	}

	pe, err := f.c.BuildPool(id, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	st, err = f.c.Settlement(id, 4, tid, engine.LevelPoolEntry, weight.Zero)
	if err != nil || st.Level != engine.LevelPoolEntry || !st.Selected || !st.BatchSelected ||
		st.PoolEntry == nil || *st.PoolEntry != pe.Hash || st.CreditEntry == nil || *st.CreditEntry != ce.Hash ||
		st.Own == nil || st.From == nil || st.Bar == nil || st.Bar.IsZero() || st.Bar.Greater(*st.From) || !*st.Settled {
		t.Fatalf("selected: %+v %v", st, err)
	}
	// A threshold above bar_X(p) is not met; a read changes nothing.
	high := st.Bar.Add(weight.OfStrength(40))
	if again, err := f.c.Settlement(id, 4, tid, engine.LevelPoolEntry, high); err != nil || *again.Settled || again.Bar.Cmp(*st.Bar) != 0 {
		t.Fatalf("high threshold: %+v %v", again, err)
	}
	hs, err := f.c.CreditHoldings(id, 4)
	if err != nil || len(hs) != 1 || hs[0].TID != tid || hs[0].Amount != 100 {
		t.Fatalf("holdings: %+v %v", hs, err)
	}

	// The view-only token reads them.
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	h := rpc.NewHandler(f.n, tok)
	h.SetViewToken(strings.Repeat("7", 64))
	srv := httptest.NewServer(h)
	defer srv.Close()
	v := rpc.NewClient(strings.TrimPrefix(srv.URL, "http://"), strings.Repeat("7", 64))
	if _, err := v.Settlement(id, 4, tid, "", weight.Zero); err != nil {
		t.Fatalf("view settlement: %v", err)
	}
	if _, err := v.CreditHoldings(id, 4); err != nil {
		t.Fatalf("view holdings: %v", err)
	}
	if _, err := v.CreditPending(id, 4); err != nil {
		t.Fatalf("view pending: %v", err)
	}
}

// S8-10, RK13.2: every input of the credit reads is bounded and bad input
// is refused with a reply, never a panic.
func TestS810CreditReadsAreBounded(t *testing.T) {
	f := newFixture(t)
	id := f.s.ID()
	tok, _ := rpc.LoadOrCreateToken(f.dir)
	q := "series=" + id.String()
	for _, path := range []string{
		"/v1/settlement?" + q + "&serial=4",                                            // no tid
		"/v1/settlement?" + q + "&serial=4&tid=zz",                                     // bad tid
		"/v1/settlement?" + q + "&serial=4&tid=" + hash.Hash{1}.String() + "&at=batch", // at alone
		"/v1/settlement?" + q + "&serial=4&tid=" + hash.Hash{1}.String() + "&at=heaviest&threshold=1",
		"/v1/settlement?" + q + "&serial=4&tid=" + hash.Hash{1}.String() + "&at=batch&threshold=-1",
		"/v1/settlement?" + q + "&serial=1099511627776&tid=" + hash.Hash{1}.String(),
		"/v1/credit/holdings?" + q,
		"/v1/credit/holdings?" + q + "&serial=x",
		"/v1/credit/holdings?" + q + "&serial=1099511627776",
		"/v1/credit/pending?series=zz&serial=4",
		"/v1/credit/pending?" + q + "&serial=99999999999999999999",
	} {
		if st := raw(t, f, "GET", path, tok, ""); st != 400 {
			t.Errorf("%s: %d", path, st)
		}
	}
	if _, err := f.c.Settlement(hash.Hash{3}, 4, hash.Hash{1}, "", weight.Zero); code(err) != rpc.CodeNotFound {
		t.Fatalf("unknown series: %v", err)
	}
	if _, err := f.c.CreditHoldings(id, 0); code(err) != rpc.CodeNotFound {
		t.Fatalf("credit of a pool not followed: %v", err)
	}
}
