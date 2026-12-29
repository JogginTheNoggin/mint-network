package p2p_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wallet"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S8-21, the whole-step test of Credit-series step 8 (Black R63 D
// amendment 4, step 7's lesson; D411, D412). Every step 8 setting at its
// floor and at its ceiling, on two nodes that build, take and read the
// credit path, and a third that holds a heavier batch version and a
// heavier history: a lack of information or a local choice at either
// end, never a verdict on a history and never a depth limit (G17.4).
//
// The step 8 settings are:
//   - the bounded ones, step8Bounds: every credit.* bound of
//     nodepolicy.Bounds() (credit.pending_tx_per_credit and
//     credit.proof_window, which step 8 added, and credit.max_pending,
//     credit.pending_per_credit, credit.pending_age_seconds and
//     credit.keep_versions, which step 7 added and step 8 builds on);
//     TestStep8BoundsListEveryCreditBound fails when a credit.* bound is
//     added without joining it here;
//   - the building choices (S8-03, D367): build.rivals at each rule, and
//     build.for at its narrowest (the two pools the test builds in) and
//     its widest (MaxBuildScopes series, MaxBuildList pools and credits);
//     build.off, build.no_credit_entries and build.no_pool_entries in
//     TestStep8WholeStepBuildSwitches;
//   - the wallet's thresholds (S8-06): a receiver's local threshold at
//     every settlement level, at zero and above any weight held;
//   - (the test-only noPoolWide setting of S8-19 ran off and on until
//     CO-06 folded it into the credit path alone, D605).
//
// Later items join through step8Joins (below): the catch-up lane's C43
// tests (R73 A) go there, and run at both ends.

// step8Bounds lists the bounded step 8 settings.
func step8Bounds() []nodepolicy.Bound {
	return []nodepolicy.Bound{
		nodepolicy.BoundCreditKeepVersions, nodepolicy.BoundCreditMaxPending, nodepolicy.BoundCreditPendingPerCredit,
		nodepolicy.BoundCreditPendingAge, nodepolicy.BoundCreditPendingTxPerCredit, nodepolicy.BoundCreditProofWindow,
	}
}

// step8End names an end of the bounds.
func step8End(floor bool) string {
	if floor {
		return "floor"
	}
	return "ceiling"
}

// step8At returns a node policy following series id whole, with every
// bounded step 8 setting at its floor (floor) or its ceiling, the rule
// rule among rival credit entries, and build.for at its narrowest at the
// floor (series id, pools only) and its widest at the ceiling.
func step8At(t *testing.T, floor bool, info nodepolicy.SeriesInfo, id hash.Hash, rule creditpool.Rule, pools []uint64) nodepolicy.Policy {
	t.Helper()
	pol := nodepolicy.Default()
	pol.Series = []nodepolicy.SeriesInfo{info}
	pol.Follow = []nodepolicy.Follow{{Series: &id}}
	set := map[string]int{}
	for _, b := range step8Bounds() {
		set[b.Name] = b.Max
		if floor {
			set[b.Name] = b.Min
		}
	}
	if _, err := pol.SetLimits(set); err != nil {
		t.Fatal(err)
	}
	pol.Build = nodepolicy.Build{Rivals: string(rule)}
	if floor {
		pol.Build.For = []nodepolicy.BuildFor{{Series: id, Pools: pools}}
	} else {
		var all []uint64
		for i := range uint64(nodepolicy.MaxBuildList) {
			all = append(all, i)
		}
		pol.Build.For = []nodepolicy.BuildFor{{Series: id, Pools: all, Credits: all}}
		for i := 1; len(pol.Build.For) < nodepolicy.MaxBuildScopes; i++ {
			pol.Build.For = append(pol.Build.For, nodepolicy.BuildFor{Series: hash.Hash{0xA5, byte(i), byte(i >> 8)}})
		}
	}
	if err := pol.Validate(); err != nil {
		t.Fatalf("step 8 settings at the %s: %v", step8End(floor), err)
	}
	for _, l := range pol.Limits() {
		for _, b := range step8Bounds() {
			if l.Name == b.Name && l.Used != set[b.Name] {
				t.Fatalf("%s: used %d, want %d", l.Name, l.Used, set[b.Name])
			}
		}
	}
	return pol
}

// TestStep8BoundsListEveryCreditBound: every credit.* bound of
// nodepolicy.Bounds() is in step8Bounds, so a bound a later item adds is
// run at its floor and ceiling by the whole-step test, or this fails.
func TestStep8BoundsListEveryCreditBound(t *testing.T) {
	var names []string
	for _, b := range step8Bounds() {
		names = append(names, b.Name)
	}
	for _, b := range nodepolicy.Bounds() {
		if strings.HasPrefix(b.Name, "credit.") && !slices.Contains(names, b.Name) {
			t.Errorf("%s is not in step8Bounds: run it at its floor and ceiling in the whole-step test", b.Name)
		}
	}
}

// step8Clients serves tn's RPC with a full and a view token, and returns
// a wallet node reading the credit path with the full token, and both
// clients.
func step8Clients(t *testing.T, tn *tnode, s *series.Series) (*rpc.WalletNode, *rpc.Client, *rpc.Client) {
	t.Helper()
	full, view := strings.Repeat("5", 64), strings.Repeat("7", 64)
	h := rpc.NewHandler(tn.n, full)
	h.SetViewToken(view)
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	addr := strings.TrimPrefix(srv.URL, "http://")
	c := rpc.NewClient(addr, full)
	sh := s.Hash()
	return rpc.NewCreditWalletNode(c, s.ID(), func(t *tx.Tx) hash.Hash { return t.TID(sh) }), c, rpc.NewClient(addr, view)
}

func rpcCode(err error) string {
	var e *rpc.Error
	if errors.As(err, &e) {
		return e.Code
	}
	return fmt.Sprintf("not an rpc error: %v", err)
}

// step8Fixture is the series of the whole-step test: batch 0 (pool 0)
// and A, batch 1 (pool 1), as the nodes start; B, a rival version of
// batch 1 with pools 1 and 2; and three histories built from the pool
// root: a1 and a2, rivals in A's pool (a2 heavier), and b1 in B's pool 2.
type step8Fixture struct {
	p        series.Params
	x        []series.Release
	a, b     series.Release
	h        hash.Func
	id       hash.Hash
	s        *series.Series
	a1, a2   []chainLink
	b1       []chainLink
	b0, aBid hash.Hash // batch 0's id and A's
	bid      hash.Hash // B's id
}

func newStep8Fixture(t *testing.T) *step8Fixture {
	t.Helper()
	f := &step8Fixture{p: testutil.OpenChainParams()}
	f.x = testutil.ChainReleases(f.p, 2, func(uint64) uint64 { return 1 })
	vs := versionsOfOne(t, f.p, f.x, 2)
	f.a, f.b = f.x[1], vs[1]
	sa, err := series.New(f.p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range f.x {
		if _, err := sa.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	sb, err := series.New(f.p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []series.Release{f.x[0], f.b} {
		if _, err := sb.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	f.s, f.h, f.id = sa, sa.Hash(), sa.ID()
	_, f.a1 = poolBranch(t, sa, f.a.Batch.StartPool, 0, "alice", 3)
	_, f.a2 = poolBranch(t, sa, f.a.Batch.StartPool, 0, "bob", 5)
	_, f.b1 = poolBranch(t, sb, f.b.Batch.StartPool+1, 0, "carol", 8)
	f.b0, f.aBid, f.bid = f.x[0].Batch.ID(f.h), f.a.Batch.ID(f.h), f.b.Batch.ID(f.h)
	return f
}

// peer starts the node that holds B and the three histories, given to
// it by a raw peer, and waits until it selects B. It runs the regular
// check, as a running node does, so it weighs what its peers state too.
func (f *step8Fixture) peer(t *testing.T, edit func(*p2p.Config)) *tnode {
	t.Helper()
	pn, _ := chainNode(t, "peer", f.p, f.x, func(c *p2p.Config) {
		if edit != nil {
			edit(c)
		}
		c.CheckEvery = 300 * time.Millisecond
	})
	sec := wire.SeriesSection(f.p.Issuer, f.id)
	r := dialRawWith(t, pn, []wire.Section{sec}, feats11)
	verified(t, pn, r)
	hists := [][]chainLink{f.a1, f.a2, f.b1}
	push := func() {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeRelease, Section: sec}, Body: f.b.Encode()})
		for _, hist := range hists {
			for _, l := range hist {
				for _, ce := range l.ces {
					r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: sec}, Body: ce})
				}
				r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: sec}, Body: l.pe})
			}
		}
	}
	holdsAll := func() bool {
		hd, ok := pn.n.Engine().Versions(f.id)
		if !ok || len(hd.VersionsOf(1)) != 2 {
			return false
		}
		for _, hist := range hists {
			for _, l := range hist {
				if _, ok := hd.PoolEntry(l.h); !ok {
					return false
				}
			}
		}
		return true
	}
	eventuallyFor(t, 60*time.Second, "the peer to hold every item", func() bool {
		if holdsAll() {
			return true
		}
		push()
		for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end) && !holdsAll(); {
			r.readUntil(time.Now().Add(20 * time.Millisecond))
		}
		return holdsAll()
	})
	eventuallyFor(t, 30*time.Second, "the peer to select B", func() bool {
		_, sel, _ := selectedAt(pn, f.id, 1)
		return sel == f.bid
	})
	return pn
}

// selection is what a node selects: the series' tip and the selected tip
// of every pool of batch 0, A and B.
func (f *step8Fixture) selection(t *testing.T, tn *tnode) string {
	t.Helper()
	hd, ok := tn.n.Engine().Versions(f.id)
	if !ok {
		return "no versions"
	}
	return fmt.Sprintf("tip %s; batch 0 pool 0 %s; A pool 1 %s; B pools 1 %s and 2 %s", hd.Tip().Short(),
		selTipOf(t, tn, f.id, f.b0, 0).Short(), selTipOf(t, tn, f.id, f.aBid, 1).Short(),
		selTipOf(t, tn, f.id, f.bid, 1).Short(), selTipOf(t, tn, f.id, f.bid, 2).Short())
}

// step8Run is one run of the whole-step test.
type step8Run struct {
	floor bool
	rule  creditpool.Rule
}

func (r step8Run) name() string {
	return step8End(r.floor) + "/" + string(r.rule)
}

// The whole step (S8-21's done test). At each end, under each rule: node n builds credit and pool entries
// for claims and a payment by credit (alice's wallet on n), and node m,
// connected to n, takes them; bob's wallet on m reads the payment
// selected and his balance; m's settlement read is settled at every level
// with a threshold of zero and at none with a threshold above any weight
// held, and the read changes nothing; m's head and credit proofs check,
// and its view token reaches back credit.proof_window pool entries (one
// at the floor, past the pool's depth at the ceiling) while the full
// token reaches the pool root. Then n connects to a peer holding a
// heavier batch version B and a heavier history in A's pool, beside n's
// own item there: nothing is pushed to n, the chase fetches the rival
// version and the heavier histories, and n, m and the peer, which took
// every item in different orders, end selecting the same tips (order
// independence), the heavier ones, whatever n's rule (a rule never
// outweighs a heavier peer history, C9, Black R63 D amendment 3). The
// payment stays selected and settled on m. build.for at the floor leaves
// out B's second pool, and n refuses to build there; at the ceiling it
// lists everything. No end limits by depth.
func TestStep8WholeStepAtEveryFloorAndCeiling(t *testing.T) {
	t.Parallel()
	f := newStep8Fixture(t)
	var runs []step8Run
	for _, floor := range []bool{true, false} {
		for _, rule := range creditpool.Rules {
			runs = append(runs, step8Run{floor, rule})
		}
	}
	for _, run := range runs {
		t.Run(run.name(), func(t *testing.T) { f.wholeStep(t, run) })
	}
}

func (f *step8Fixture) wholeStep(t *testing.T, run step8Run) {
	ctx := context.Background()
	id, s := f.id, f.s
	pool0, poolA, poolB2 := uint64(0), f.a.Batch.StartPool, f.b.Batch.StartPool+1
	first0, _ := s.PoolRange(pool0)
	firstA, _ := s.PoolRange(poolA)
	edit := func(c *p2p.Config) {
		c.CheckEvery = 300 * time.Millisecond
	}
	pol := step8At(t, run.floor, nodepolicy.SeriesInfo{Params: f.p, Releases: f.x}, id, run.rule, []uint64{pool0, poolA})
	key := engine.PoolKey{Series: id, Index: pool0}
	n := startNodePolicy(t, "n", pol, key, edit)
	m := startNodePolicy(t, "m", pol, key, edit)
	if got := n.n.Running().Build.Rule(); got != run.rule {
		t.Fatalf("n runs rule %s, want %s", got, run.rule)
	}
	alice, bob := testWallet(t, "alice"), testWallet(t, "bob")
	na, _, _ := step8Clients(t, n, s)
	nm, fullM, viewM := step8Clients(t, m, s)
	build := func(serial uint64) {
		t.Helper()
		if _, _, err := n.n.BuildCredit(ctx, id, serial, 1<<20); err != nil {
			t.Fatalf("build credit %d: %v", serial, err)
		}
		if _, _, err := n.n.BuildPool(ctx, id, s.PoolOf(serial), 1<<20); err != nil {
			t.Fatalf("build pool %d: %v", s.PoolOf(serial), err)
		}
	}

	// Claims and a payment by credit, built on n: pool 0's history is
	// alice's claim of credit 0, her payment to bob, her claim of credit 1.
	if _, err := alice.Claim(s, na, first0); err != nil {
		t.Fatal(err)
	}
	build(first0)
	to, err := bob.NewAddress(s, "from alice")
	if err != nil {
		t.Fatal(err)
	}
	pay, u, err := alice.Pay(s, na, to.Address, 30, wallet.PayOptions{Credits: []uint64{first0}})
	if err != nil || u != nil || len(pay.Legs) != 1 {
		t.Fatalf("pay: %+v %+v %v", pay, u, err)
	}
	tid := pay.Legs[0].TID
	if st, err := na.Payment(id, first0, tid); err != nil || !st.Pending || st.Selected {
		t.Fatalf("the pending payment on n: %+v %v", st, err)
	}
	build(first0)
	if _, err := alice.Claim(s, na, first0+1); err != nil {
		t.Fatal(err)
	}
	build(first0 + 1)
	// n's own item in A's pool, a rival of the peer's histories there.
	if _, err := alice.Claim(s, na, firstA+1); err != nil {
		t.Fatal(err)
	}
	build(firstA + 1)
	// build.for: B's second pool is left out at the floor only.
	if err := pol.Build.BuildsPool(id, poolB2); run.floor != errors.Is(err, nodepolicy.ErrNotBuilding) {
		t.Fatalf("build.for at the %s, pool %d: %v", step8End(run.floor), poolB2, err)
	}
	pool0Tip := selTipOf(t, n, id, f.b0, pool0)

	// m takes the items from n; bob reads the payment on m.
	if err := bob.WatchCredits(s, first0); err != nil {
		t.Fatal(err)
	}
	n.connect(m)
	eventuallyFor(t, 20*time.Second, "bob's wallet on m to read the payment selected", func() bool {
		st, err := nm.Payment(id, first0, tid)
		return err == nil && st.Selected && selTipOf(t, m, id, f.b0, pool0) == pool0Tip
	}, n, m)
	if bal, err := bob.Balance(s, nm); err != nil || bal[first0] != 30 {
		t.Fatalf("bob's balance on m: %v %v", bal, err)
	}
	f.settled(t, fullM, first0, tid)

	// Proofs on m. Pool 0 holds three pool entries; the oldest is two
	// below the tip.
	hd, _ := m.n.Engine().Versions(id)
	var pes []hash.Hash
	for x := pool0Tip; len(pes) < 3; {
		pes = append(pes, x)
		e, ok := hd.PoolEntry(x)
		if !ok {
			t.Fatalf("m holds no pool entry %s", x.Short())
		}
		x = e.Previous
	}
	window := pol.Credit.ProofWindow
	hp, err := fullM.HeadProof(id, first0, hash.Hash{})
	if err != nil {
		t.Fatal(err)
	}
	if pe, err := rpc.CheckHeadProof(s, hp); err != nil || pe.Hash(f.h) != pool0Tip {
		t.Fatalf("m's head proof at the tip: %v", err)
	}
	old, err := viewM.HeadProof(id, first0, pes[2])
	if window < 2 {
		if rpcCode(err) != rpc.CodeForbidden {
			t.Fatalf("view token, head proof two below the tip, proof_window %d: %v", window, err)
		}
		if old, err = fullM.HeadProof(id, first0, pes[2]); err != nil {
			t.Fatalf("full token, head proof two below the tip: %v", err)
		}
	} else if err != nil {
		t.Fatalf("view token, head proof two below the tip, proof_window %d: %v", window, err)
	}
	if _, err := rpc.CheckHeadProof(s, old); err != nil {
		t.Fatalf("head proof two below the tip: %v", err)
	}
	if w, err := viewM.CreditProof(id, first0, creditpool.BackWindow); err != nil || len(w.Below) != min(window, 2) {
		t.Fatalf("view token, the credit proof's window: %d below, want %d: %v", len(w.Below), min(window, 2), err)
	}
	if _, err := viewM.CreditProof(id, first0, creditpool.BackAll); rpcCode(err) != rpc.CodeForbidden {
		t.Fatalf("view token, a credit proof to the pool root: %v", err)
	}
	all, err := fullM.CreditProof(id, first0, creditpool.BackAll)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := rpc.CheckCreditProof(s, all, hash.Hash{}); err != nil || !c.ReachesPoolRoot || c.PoolEntry != pool0Tip {
		t.Fatalf("full token, the credit proof to the pool root: %+v %v", c, err)
	}

	// The peer's heavier version and history, fetched by the chase.
	pn := f.peer(t, nil)
	n.connect(pn)
	var lacks string
	defer func() {
		if t.Failed() {
			t.Logf("n lacks %s", lacks)
			t.Logf("n selects %s; m %s; the peer %s", f.selection(t, n), f.selection(t, m), f.selection(t, pn))
		}
	}()
	eventuallyFor(t, 60*time.Second, "n to fetch the rival version and B's history", func() bool {
		hd, ok := n.n.Engine().Versions(id)
		if !ok || len(hd.VersionsOf(1)) != 2 {
			lacks = "the rival version"
			return false
		}
		// A's heavier history (a2) is needed only when it outweighs n's
		// own item in A's pool, whose weight is the luck of its hash: the
		// selections compared below cover A's pool either way.
		for name, hist := range map[string][]chainLink{"B's history": f.b1} {
			for i, l := range hist {
				if _, ok := hd.PoolEntry(l.h); !ok {
					lacks = fmt.Sprintf("%s from pool entry %d of %d", name, i+1, len(hist))
					return false
				}
			}
		}
		return true
	}, n, m, pn)
	// The peer's own histories are fixed (deterministic keys): with a2
	// in A's pool, B (b1) is the heavier version. n's own item in A's
	// pool has the luck of its hash and can outweigh a2, and even make A
	// the heavier version; then n, m and the peer still agree on it.
	bTip, a2Tip := f.b1[len(f.b1)-1].h, f.a2[len(f.a2)-1].h
	var onB bool
	eventuallyFor(t, 60*time.Second, "n, m and the peer to select the same tips, the heavier ones", func() bool {
		lacks = ""
		_, sel, _ := selectedAt(n, id, 1)
		onB = sel == f.bid
		want := f.selection(t, pn)
		if f.selection(t, n) != want || f.selection(t, m) != want {
			return false
		}
		if selTipOf(t, n, id, f.aBid, poolA) == a2Tip {
			return onB && selTipOf(t, n, id, f.bid, poolB2) == bTip
		}
		return !onB || selTipOf(t, n, id, f.bid, poolB2) == bTip
	}, n, m, pn)
	if got := selTipOf(t, n, id, f.b0, pool0); got != pool0Tip {
		t.Fatalf("batch 0's pool moved to %s, want %s", got.Short(), pool0Tip.Short())
	}
	if run.floor && onB {
		if _, _, err := n.n.BuildPool(ctx, id, poolB2, 1<<20); !errors.Is(err, nodepolicy.ErrNotBuilding) {
			t.Fatalf("n builds in B's pool %d, which build.for leaves out at the floor: %v", poolB2, err)
		}
	}
	if st, err := nm.Payment(id, first0, tid); err != nil || !st.Selected {
		t.Fatalf("the payment on m after the peer's items: %+v %v", st, err)
	}
	f.settled(t, fullM, first0, tid)
}

// settled checks the wallet's thresholds on c's node (S8-06, B3.28): the
// payment, selected, is settled at every level with a threshold of zero,
// at none with a threshold above any weight held, and neither read moves
// it.
func (f *step8Fixture) settled(t *testing.T, c *rpc.Client, serial uint64, tid hash.Hash) {
	t.Helper()
	high := weight.OfStrength(256).MulUint64(1 << 40)
	for _, level := range engine.SettleLevels {
		for _, th := range []weight.Weight{weight.Zero, high} {
			st, err := c.Settlement(f.id, serial, tid, level, th)
			if err != nil || !st.Selected || st.Settled == nil {
				t.Fatalf("settlement at %s, threshold %s: %+v %v", level, th, st, err)
			}
			if want := th.IsZero(); *st.Settled != want {
				t.Fatalf("settlement at %s, threshold %s: settled %v, want %v", level, th, *st.Settled, want)
			}
		}
	}
}

// The building switches (S8-03, NP 10), each at the floor of every
// bounded step 8 setting: a node set build.off refuses both builds, one
// set no_credit_entries or no_pool_entries refuses that kind, and each
// still takes a peer's credit and pool entries and selects what its peer
// selects. They choose only what the node builds (G17.4).
func TestStep8WholeStepBuildSwitches(t *testing.T) {
	t.Parallel()
	f := newStep8Fixture(t)
	ctx := context.Background()
	id, s := f.id, f.s
	first0, _ := s.PoolRange(0)
	key := engine.PoolKey{Series: id, Index: 0}
	info := nodepolicy.SeriesInfo{Params: f.p, Releases: f.x}
	edit := func(c *p2p.Config) { c.CheckEvery = 300 * time.Millisecond }
	builder := startNodePolicy(t, "builder", step8At(t, true, info, id, creditpool.RuleTransactions, []uint64{0, 1}), key, edit)
	alice := testWallet(t, "alice")
	na, _, _ := step8Clients(t, builder, s)
	if _, err := alice.Claim(s, na, first0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := builder.n.BuildCredit(ctx, id, first0, 1<<20); err != nil {
		t.Fatal(err)
	}
	if _, _, err := builder.n.BuildPool(ctx, id, 0, 1<<20); err != nil {
		t.Fatal(err)
	}
	tip := selTipOf(t, builder, id, f.b0, 0)
	for _, sw := range []struct {
		name         string
		set          func(*nodepolicy.Build)
		credit, pool bool // refused
	}{
		{"off", func(b *nodepolicy.Build) { b.Off = true }, true, true},
		{"no_credit_entries", func(b *nodepolicy.Build) { b.NoCreditEntries = true }, true, false},
		{"no_pool_entries", func(b *nodepolicy.Build) { b.NoPoolEntries = true }, false, true},
	} {
		t.Run(sw.name, func(t *testing.T) {
			pol := step8At(t, true, info, id, creditpool.RuleTransactions, []uint64{0, 1})
			sw.set(&pol.Build)
			if err := pol.Validate(); err != nil {
				t.Fatal(err)
			}
			tn := startNodePolicy(t, "n-"+sw.name, pol, key, edit)
			_, _, errC := tn.n.BuildCredit(ctx, id, first0+1, 1<<20)
			_, _, errP := tn.n.BuildPool(ctx, id, 0, 1<<20)
			if errors.Is(errC, nodepolicy.ErrNotBuilding) != sw.credit || errors.Is(errP, nodepolicy.ErrNotBuilding) != sw.pool {
				t.Fatalf("credit build: %v; pool build: %v", errC, errP)
			}
			tn.connect(builder)
			eventuallyFor(t, 20*time.Second, "the node to take and select the builder's pool entries", func() bool {
				return selTipOf(t, tn, id, f.b0, 0) == tip
			}, tn, builder)
		})
	}
}

// step8Join is a check a later item joins to the whole-step test. run
// gets the node policy at one end (every bounded step 8 setting at its
// floor or ceiling, build.for as TestStep8WholeStepAtEveryFloorAndCeiling
// sets it, the given pools) and which end it is.
type step8Join struct {
	name string
	run  func(t *testing.T, at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy, floor bool)
	// setsVars marks a check that lowers a package-level setting for its
	// run (p2p.SetDiskSpace, p2p.SetRetakeWait and the like). Those run
	// one at a time; the others run side by side (D426).
	setsVars bool
}

// step8Joins lists the checks joined to the whole-step test. The catch-up
// lane's C43 tests (an empty node takes a long bare run past the ask
// bound; a holding node selects a heavier rival forking far below its
// tip; the connect catch-up tips for an unheld pool) join here, by the
// lead or in the next round.
var step8Joins []step8Join

// The joined checks, at both ends.
// A check that sets no package-level setting runs side by side with the
// other such checks, after the ones that do (D426).
func TestStep8WholeStepJoins(t *testing.T) {
	if len(step8Joins) == 0 {
		t.Log("no checks joined yet")
	}
	for _, j := range step8Joins {
		for _, floor := range []bool{true, false} {
			t.Run(j.name+"/"+step8End(floor), func(t *testing.T) {
				if !j.setsVars {
					t.Parallel()
				}
				j.run(t, func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy {
					return step8At(t, floor, info, id, creditpool.RuleTransactions, pools)
				}, floor)
			})
		}
	}
}
