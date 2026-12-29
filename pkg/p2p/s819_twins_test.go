package p2p_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/registry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// S8-19 step 3's credit-path twins and setup ports (D402), one for each
// row of docs/milestones/source/s8-19-test-inventory.md marked "twin to
// write in step 3" and each setup-only port. Each names the pool-wide
// test it stands beside; that test keeps running while a node takes the
// type it tests.

// creditSeries is an explicit open series of two batches of one pool of
// four credits, and the pool items built on batch 1's pool.
type creditSeries struct {
	p     series.Params
	x     []series.Release
	run   *series.Series
	id    hash.Hash
	h     hash.Func
	sec   wire.Section
	k     uint64
	pid   hash.Hash
	batch hash.Hash
	first uint64
	keys  *testutil.Keys
	// at, if set, makes each node's node policy (the whole-step test's
	// ends, step8Join); else nodes start as chainNode starts them.
	at func(info nodepolicy.SeriesInfo, id hash.Hash, pools []uint64) nodepolicy.Policy
}

func newCreditSeries(t *testing.T, edit func(*series.Params)) *creditSeries {
	t.Helper()
	p := testutil.OpenChainParams()
	if edit != nil {
		edit(&p)
	}
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	run, err := series.New(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range x {
		if _, err := run.AddRelease(r); err != nil {
			t.Fatal(err)
		}
	}
	cs := &creditSeries{p: p, x: x, run: run, id: run.ID(), h: run.Hash(), sec: wire.SeriesSection(p.Issuer, run.ID())}
	cs.k = x[1].Batch.StartPool
	cs.pid = run.PoolID(cs.k)
	cs.batch = x[1].Batch.ID(cs.h)
	cs.first, _ = run.PoolRange(cs.k)
	cs.keys = testutil.NewKeys(run)
	return cs
}

// node starts a node that follows the series whole, with both releases.
func (cs *creditSeries) node(t *testing.T, name string, edit func(*p2p.Config)) *tnode {
	t.Helper()
	if cs.at != nil {
		pol := cs.at(nodepolicy.SeriesInfo{Params: cs.p, Releases: cs.x}, cs.id, []uint64{cs.k})
		return startNodePolicy(t, name, pol, engine.PoolKey{Series: cs.id, Index: cs.k}, edit)
	}
	tn, _ := chainNode(t, name, cs.p, cs.x, edit)
	return tn
}

// item is one credit-path item to push: its type and body.
type item struct {
	ty   wire.Type
	body []byte
}

// chain builds n pool entries from the pool root. With claim set, the
// first carries a credit entry claiming serial for who (paid in outs
// outputs), and each after it an empty credit entry on serial; without
// it, the pool entries carry no credit entry at all (a bare run). It
// returns the items in order and the last pool entry's hash.
func (cs *creditSeries) chain(t *testing.T, serial uint64, who string, n int, claim bool, outs int) ([]item, hash.Hash) {
	t.Helper()
	heads, err := poolentry.HeadsOf(cs.run, cs.k)
	if err != nil {
		t.Fatal(err)
	}
	before, prev := credit.Root(cs.h, cs.pid, serial), poolentry.Root(cs.h, cs.pid)
	var out []item
	for i := range n {
		var ces []*credit.Entry
		if claim {
			var txs []*tx.Tx
			if i == 0 {
				pays := []testutil.Pay{testutil.P(who, cs.p.Supply-uint64(outs-1))}
				for j := 1; j < outs; j++ {
					pays = append(pays, testutil.P(fmt.Sprintf("%s%d", who, j), 1))
				}
				txs = []*tx.Tx{cs.keys.Claim(serial, pays...)}
			}
			ce, ch, err := credit.Build(context.Background(), cs.run, serial, before, txs, 0, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			heads.Set(serial, ch)
			before = ch
			ces = []*credit.Entry{ce}
			out = append(out, item{wire.TypeCreditEntry, ce.Encode()})
		}
		pe, ph, err := poolentry.Build(context.Background(), cs.run, heads, prev, ces, 0, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		prev = ph
		out = append(out, item{wire.TypePoolEntry, pe.Encode()})
	}
	return out, prev
}

// selected returns the pool tip tn selects, or the zero hash.
func (cs *creditSeries) selected(tn *tnode) hash.Hash {
	return selectedTip(tn, cs.id, catchupPool{batch: cs.batch, pid: cs.pid})
}

// feed pushes items to tn from a raw peer of its own and waits until tn
// selects tip. An item over 8 MiB goes as parts of 4 MiB. Items go in
// pages of 512, each page waited for (its last pool entry selected), so
// a long run never overflows tn's inbox.
func (cs *creditSeries) feed(t *testing.T, tn *tnode, items []item, tip hash.Hash) {
	t.Helper()
	r := dialRawWith(t, tn, []wire.Section{cs.sec}, feats9)
	verified(t, tn, r)
	const page = 512
	for i := 0; i < len(items); i += page {
		var last hash.Hash
		for _, it := range items[i:min(i+page, len(items))] {
			if len(it.body) > 8<<20 {
				sendParts(r, cs.sec, it.ty, it.body, 4<<20)
			} else {
				r.write(wire.Message{Header: wire.Header{Type: it.ty, Section: cs.sec}, Body: it.body})
			}
			if it.ty == wire.TypePoolEntry {
				pe, err := poolentry.Decode(it.body)
				if err != nil {
					t.Fatal(err)
				}
				last = pe.Hash(cs.h)
			}
		}
		if last == tip || last == (hash.Hash{}) {
			continue
		}
		eventuallyFor(t, 60*time.Second, tn.name+" to select a page fed to it", func() bool {
			r.readUntil(time.Now().Add(time.Millisecond))
			return cs.selected(tn) == last
		})
	}
	eventuallyFor(t, 5*time.Minute, tn.name+" to select the history fed to it", func() bool {
		r.readUntil(time.Now().Add(time.Millisecond))
		return cs.selected(tn) == tip
	})
}

// Twin of TestHeavierOnlyByLargeClaimsIsReached: a heavier pool history
// whose credit and pool entries are all sent in parts (a sends every
// credit item over 64 bytes as parts) is reached: b, holding a lighter
// rival, selects it, joining the items from their parts.
func TestS819HeavierPoolHistoryInPartsIsReached(t *testing.T) {
	t.Parallel()
	cs := newCreditSeries(t, nil)
	a := cs.node(t, "a", func(c *p2p.Config) { c.PartsOver = 64 })
	b := cs.node(t, "b", nil)
	heavy, heavier := cs.chain(t, cs.first+1, "carol", 6, true, 1)
	light, lighter := cs.chain(t, cs.first, "alice", 3, true, 1)
	cs.feed(t, a, heavy, heavier)
	cs.feed(t, b, light, lighter)
	joined := b.h.PartsJoined()
	b.connect(a)
	eventuallyFor(t, 30*time.Second, "b to select a's heavier history", func() bool { return cs.selected(b) == heavier })
	if b.h.PartsJoined() == joined {
		t.Fatal("b joined nothing from parts: the test no longer sends the history in parts")
	}
}

// Twin of TestHeavierHistoryHuge: a credit entry over the 16 MiB frame,
// holding one claim of more than 65,536 outputs, in a heavier pool
// history, is reached in parts. It signs and checks 150,000 outputs, so
// it is skipped with -short and under the race detector, as that test is.
func TestS819ACreditEntryOverTheFrameIsReachedInParts(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceOn {
		t.Skip("large: run without -short and -race")
	}
	const outs = 150000
	// Entry strength 0, so building does not grind a 16 MiB body.
	cs := newCreditSeries(t, func(p *series.Params) { p.Supply, p.MinEntryStrength = outs, 0 })
	a := cs.node(t, "a", nil)
	b := cs.node(t, "b", nil)
	heavy, heavier := cs.chain(t, cs.first+1, "carol", 2, true, outs)
	if len(heavy[0].body) <= 16<<20 {
		t.Fatalf("the credit entry is only %d bytes", len(heavy[0].body))
	}
	light, lighter := cs.chain(t, cs.first, "alice", 1, true, 1)
	cs.feed(t, a, heavy, heavier)
	cs.feed(t, b, light, lighter)
	b.connect(a)
	eventuallyFor(t, 5*time.Minute, "b to take the large credit entry", func() bool { return cs.selected(b) == heavier })
	if b.h.PartsJoined() == 0 {
		t.Fatal("b joined nothing from parts")
	}
}

// bareRunTaken has d, holding nothing in the pool, take a's history of
// n pool entries that carry no credit entry and no layer. edit, if set,
// edits both nodes' configs.
func bareRunTaken(t *testing.T, n int, d time.Duration, edit func(*p2p.Config)) {
	t.Helper()
	bareRunTakenIn(t, newCreditSeries(t, nil), n, d, edit)
}

// bareRunTakenIn is bareRunTaken in series cs (whose at, if set, makes
// the nodes' policies).
func bareRunTakenIn(t *testing.T, cs *creditSeries, n int, d time.Duration, edit func(*p2p.Config)) {
	t.Helper()
	both := func(c *p2p.Config) {
		if edit != nil {
			edit(c)
		}
	}
	// a takes the run from a raw peer as fast as it is fed; d takes it
	// from a with the default budgets and pace.
	a := cs.node(t, "a", func(c *p2p.Config) { c.QueueLimit = 1 << 15; generous(c); both(c) })
	run, tip := cs.chain(t, cs.first, "", n, false, 0)
	cs.feed(t, a, run, tip)
	// The regular check on, as on a real node: a walk of a long chain
	// past what one catch-up asks goes on from it (C29, C43).
	dn := cs.node(t, "d", func(c *p2p.Config) { c.CheckEvery = time.Second; both(c) })
	dn.connect(a)
	eventuallyFor(t, d, "d to take a's whole run", func() bool { return cs.selected(dn) == tip })
}

// creditRun runs f once with no config edit. It ran f twice, with the
// pool-wide path on and off (C43), until CO-06 folded the runs into the
// credit path alone (D605).
func creditRun(t *testing.T, f func(t *testing.T, edit func(*p2p.Config))) {
	f(t, nil)
}

// Twin of TestLongBareRunIsTaken: a node that holds nothing in a pool
// takes a whole pool history from the pool root however long its run of
// pool entries with no credit entries and no layers: they weigh only
// their hashes, but the history is heavier, and no limit may stop a node
// reaching it (audit item G2).
func TestS819ALongBareRunIsTakenFromThePoolRoot(t *testing.T) {
	t.Parallel()
	bareRunTaken(t, 200, 30*time.Second, nil)
}

// Twin of TestHeavierHistoryLongBareRun: a long run of bare pool entries
// is taken by an empty node with the default budgets and pace. That test runs 100,000 (ORANGE-018), as
// TestC43EmptyNodeTakesAHundredThousandBareRun does; this one runs
// S819_BARE (default 4,200), past the walk back's ask bound (maxAsked,
// 4,096), where an empty node pushed one tip stopped catching up for good
// until C43 (D408): the walk that stops there goes on from the pool root
// through the regular check. It is skipped with -short and under the race
// detector, as that test is.
func TestS819ALongRunOfBarePoolEntriesIsTaken(t *testing.T) {
	t.Parallel()
	if testing.Short() || raceOn {
		t.Skip("long: run without -short and -race")
	}
	creditRun(t, func(t *testing.T, edit func(*p2p.Config)) {
		bareRunTaken(t, envInt("S819_BARE", 4200), time.Duration(envInt("S819_WAIT_S", 900))*time.Second, edit)
	})
}

// Twin of TestBlackNoCheckCaughtByNextEntry: with the regular check off
// (no weight ask is ever sent), b, connected to a, still reaches the
// heavier history a takes from c, and one new pool entry pushed to a is
// enough for b to follow it. Unlike the pool-wide path, b is never left
// behind here: the pool tip c pushes to a on connect (S6-20) is a pushed
// item, which a passes on, and one pool entry is enough for b to chase
// the chain before it.
func TestS819WithTheCheckOffOneNewPoolEntryIsEnough(t *testing.T) {
	t.Parallel()
	cs := newCreditSeries(t, nil)
	c := cs.node(t, "c", nil)
	a := cs.node(t, "a", nil)
	b := cs.node(t, "b", nil)
	all, _ := cs.chain(t, cs.first, "alice", 8, true, 1)
	tipAt := func(n int) hash.Hash {
		pe, err := poolentry.Decode(all[2*n-1].body)
		if err != nil {
			t.Fatal(err)
		}
		return pe.Hash(cs.h)
	}
	base, ext, last := all[:6], all[:14], all[14:]
	cs.feed(t, c, ext, tipAt(7))
	cs.feed(t, a, base, tipAt(3))
	cs.feed(t, b, base, tipAt(3))
	b.connect(a)
	linked(t, cs, [2]*tnode{a, b})
	a.connect(c)
	eventuallyFor(t, 30*time.Second, "a to reach c's history", func() bool { return cs.selected(a) == tipAt(7) })
	eventuallyFor(t, 30*time.Second, "b to reach it through what a passed on", func() bool { return cs.selected(b) == tipAt(7) })
	r := dialRawWith(t, a, []wire.Section{cs.sec}, feats9)
	verified(t, a, r)
	for _, it := range last {
		r.write(wire.Message{Header: wire.Header{Type: it.ty, Section: cs.sec}, Body: it.body})
	}
	eventuallyFor(t, 30*time.Second, "b to reach a's history", func() bool {
		r.readUntil(time.Now().Add(time.Millisecond))
		return cs.selected(b) == tipAt(8)
	})
}

// Twin of TestServedCostAndRepeats, the answerer's side: the credit path
// has no repeat status in its replies (adding one would change the
// wire), so an extension ask asked again is charged again, against the
// asker's request budget. Past the budget a repeated ask is dropped
// unanswered and the asker is flagged over budget.
func TestS819ARepeatedExtensionAskIsChargedAndCut(t *testing.T) {
	t.Parallel()
	cs := newCreditSeries(t, nil)
	const budget = 3
	a := cs.node(t, "a", func(c *p2p.Config) {
		tr, err := tracking.New(tracking.Config{LoopbackAsOne: true, Budgets: map[string]int{tracking.KindRequest: budget}}, "")
		must(t, err)
		c.Tracker = tr
	})
	items, tip := cs.chain(t, cs.first, "alice", 3, true, 1)
	cs.feed(t, a, items, tip)
	r := dialRawWith(t, a, []wire.Section{cs.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.ExtensionVersion}})
	verified(t, a, r)
	ask := wire.ExtensionAsk{Variant: wire.ExtWithCredits, Pool: cs.pid, Anchor: poolentry.Root(cs.h, cs.pid)}
	body := ask.Encode()
	rid := wire.RequestID(wire.TypeExtensionAsk, cs.sec, body)
	replies := 0
	for range 3 * budget {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: cs.sec, RequestID: rid}, Body: body})
	}
	for until := time.Now().Add(2 * time.Second); time.Now().Before(until); {
		m, _, err := r.readUntil(until)
		if err == nil && m.Type == wire.TypeExtensionReply && m.RequestID == rid {
			replies++
		}
	}
	if replies == 0 || replies > budget+1 {
		t.Fatalf("%d replies to %d asks with a budget of %d", replies, 3*budget, budget)
	}
	eventually(t, "the asker flagged over budget", func() bool {
		for _, k := range a.h.Tracker().Keys() {
			if rep, ok := a.h.TrackerReport(k); ok {
				for _, f := range rep.Flags {
					if f.Offence == tracking.OverBudget {
						return true
					}
				}
			}
		}
		return false
	})
}

// Twin of TestDamagedLogDoesNotCrashServing: a node whose pool items log
// is damaged while it is down starts without crashing, takes in what it
// can read back, and serves a peer's extension asks from what it holds.
func TestS819ADamagedPoolItemsLogDoesNotCrashServing(t *testing.T) {
	cs := newCreditSeries(t, nil)
	a := cs.node(t, "a", nil)
	items, tip := cs.chain(t, cs.first, "alice", 6, true, 1)
	cs.feed(t, a, items, tip)
	a = a.restart(nil, func(dir string) {
		path := filepath.Join(dir, node.PoolItemsDirName, cs.id.String(), cs.batch.String()+".log")
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("no pool items log: %v", err)
		}
		damageLog(t, path)
	})
	held := cs.selected(a)
	if held == tip {
		t.Fatal("the damage left every item readable: the test no longer damages the log")
	}
	b := cs.node(t, "b", nil)
	b.connect(a)
	eventually(t, "a and b connected", func() bool { return len(a.h.Peers()) > 0 && len(b.h.Peers()) > 0 })
	if held != (hash.Hash{}) {
		eventuallyFor(t, 30*time.Second, "b to take what a still holds", func() bool { return cs.selected(b) == held })
	} else {
		linked(t, cs, [2]*tnode{a, b})
	}
	// a runs on and answers.
	if cs.selected(a) != held || len(a.h.Peers()) == 0 {
		t.Fatalf("a after serving: tip %s, %d peers", cs.selected(a), len(a.h.Peers()))
	}
}

// Twin of TestUnlistedConnections with credit items: a node with no
// series in common is not a peer. It may stay connected as an unlisted
// node, as a wallet would, and is answered but sent no credit item; with
// no room for unlisted nodes it is disconnected.
func TestS819UnlistedConnectionsWithCreditItems(t *testing.T) {
	t.Parallel()
	cs := newCreditSeries(t, nil)
	other := testutil.MustSeries(testutil.WithCredits(testutil.ExampleParams(), 16))
	cov := []wire.Section{wire.SeriesSection(hash.Zero, other.ID())}
	a := cs.node(t, "a", nil)
	r := dialRawWith(t, a, cov, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.ExtensionVersion}})
	eventually(t, "the follow request to time out", func() bool {
		ps := a.h.Peers()
		return len(ps) == 1 && len(ps[0].Categories) == 0
	})
	items, tip := cs.chain(t, cs.first, "alice", 2, true, 1)
	cs.feed(t, a, items, tip)
	for until := time.Now().Add(300 * time.Millisecond); time.Now().Before(until); {
		m, _, err := r.readUntil(until)
		if err == nil && m.Type.IsCreditItem() {
			t.Fatalf("an unlisted node was passed a %s", m.Type)
		}
	}
	ask := wire.ExtensionAsk{Variant: wire.ExtWithCredits, Pool: cs.pid, Anchor: poolentry.Root(cs.h, cs.pid)}
	body := ask.Encode()
	rid := wire.RequestID(wire.TypeExtensionAsk, cs.sec, body)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: cs.sec, RequestID: rid}, Body: body})
	answered := false
	for until := time.Now().Add(5 * time.Second); !answered && time.Now().Before(until); {
		m, _, err := r.readUntil(until)
		answered = err == nil && m.Type == wire.TypeExtensionReply && m.RequestID == rid
	}
	if !answered {
		t.Fatal("unlisted node not answered")
	}
	b := cs.node(t, "b", func(c *p2p.Config) { c.UnlistedConns = -1 })
	dialRawWith(t, b, cov, feats9).expectClosed()
}

// badCreditEntry is a credit entry claiming serial whose claim breaks the
// supply: invalid, so an offence to send.
func (cs *creditSeries) badCreditEntry(t *testing.T, serial uint64) []byte {
	t.Helper()
	claim := cs.keys.Claim(serial, testutil.P("alice", cs.p.Supply))
	claim.Outputs[0].Amount = cs.p.Supply - 1
	ce, _, err := credit.Build(context.Background(), cs.run, serial, credit.Root(cs.h, cs.pid, serial), []*tx.Tx{claim}, 0, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	return ce.Encode()
}

// Twin of TestInvalidEntriesTimeOut with credit entries: an invalid
// credit entry is an offence, a flag that bars priority; a second passes
// the timeout limit, and the address is timed out: disconnected and
// refused until the timeout ends.
func TestS819InvalidCreditEntriesTimeOut(t *testing.T) {
	cs := newCreditSeries(t, nil)
	tr, err := tracking.New(tracking.Config{LoopbackAsOne: true}, "")
	must(t, err)
	a := cs.node(t, "a", func(c *p2p.Config) { c.Tracker = tr })
	r := dialRawWith(t, a, []wire.Section{cs.sec}, feats9)
	verified(t, a, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: cs.sec}, Body: cs.badCreditEntry(t, cs.first)})
	eventually(t, "a flag", func() bool { return tr.Status("127.0.0.1:1", time.Now()).FlagTotal == 5 })
	if st := tr.Status("127.0.0.1:1", time.Now()); st.Priority || !st.Allowed() {
		t.Fatalf("after one invalid credit entry: %+v", st)
	}
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: cs.sec}, Body: cs.badCreditEntry(t, cs.first+1)})
	r.expectClosed()
	if st := tr.Status("127.0.0.1:1", time.Now()); !st.TimedOut {
		t.Fatalf("not timed out: %+v", st)
	}
	c, err := net.Dial("tcp", a.h.Addr())
	must(t, err)
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Read(make([]byte, 1)); err == nil {
		t.Fatal("a timed out address was answered")
	}
}

// Setup port of TestRegistryBootstrap: a node that finds a peer through
// an address registry connects and takes its credit and pool entries.
func TestS819RegistryBootstrapWithCreditItems(t *testing.T) {
	t.Parallel()
	cs := newCreditSeries(t, nil)
	a := cs.node(t, "a", nil)
	items, tip := cs.chain(t, cs.first, "alice", 2, true, 1)
	cs.feed(t, a, items, tip)
	doc, err := registry.Encode([]registry.Entry{{Addr: a.addr(), Follows: []wire.Section{cs.sec}}})
	must(t, err)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(doc) }))
	defer srv.Close()
	d := cs.node(t, "d", func(c *p2p.Config) { c.Registries = []string{srv.URL} })
	if n := d.h.LoadRegistries(context.Background()); n != 1 {
		t.Fatalf("registry gave %d candidates", n)
	}
	d.h.Manage()
	eventuallyFor(t, 30*time.Second, "d to take a's pool history", func() bool { return cs.selected(d) == tip })
}

// Setup port of TestMalformedMessageDisconnects with credit-path
// messages: a credit entry that does not decode, and an extension ask
// whose request id is not its own, each disconnect the sender.
func TestS819MalformedCreditMessagesDisconnect(t *testing.T) {
	cs := newCreditSeries(t, nil)
	a := cs.node(t, "a", nil)
	feats := []wire.Feature{{Name: wire.FeatureCreditItems, Ver: wire.ExtensionVersion}}
	r := dialRawWith(t, a, []wire.Section{cs.sec}, feats)
	verified(t, a, r)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: cs.sec}, Body: []byte{1, 2, 3}})
	r.expectClosed()

	r = dialRawWith(t, a, []wire.Section{cs.sec}, feats)
	verified(t, a, r)
	body := wire.ExtensionAsk{Variant: wire.ExtWithCredits, Pool: cs.pid, Anchor: poolentry.Root(cs.h, cs.pid)}.Encode()
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeExtensionAsk, Section: cs.sec, RequestID: hash.Hash{9}}, Body: body})
	r.expectClosed()
}
