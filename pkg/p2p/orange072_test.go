package p2p_test

import (
	"context"
	"math/big"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/credit"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/poolentry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// ORANGE-072: step 6a's pushed pool items (wire types 15 to 17) measured
// end to end on real hosts of an issuer-named series. These are
// measurements, not checks: they run only with ORANGE072=1 and log what
// they see.

func orange072(t *testing.T) {
	if os.Getenv("ORANGE072") == "" {
		t.Skip("ORANGE-072 measurement: set ORANGE072=1")
	}
}

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return def
}

// itemNet is a line of hosts on one explicit series, with a pool entry of
// batch 1 held by every host, and layers ground on it.
type itemNet struct {
	nodes []*tnode
	x     []series.Release
	id    hash.Hash
	h     hash.Func
	pid   hash.Hash
	pe    hash.Hash
	ce    hash.Hash
	batch hash.Hash
	sec   wire.Section
	min   int
	next  uint64
}

func newItemNet(t *testing.T, n int, edit func(*p2p.Config)) *itemNet {
	t.Helper()
	p := testutil.OpenChainParams()
	x := testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
	in := &itemNet{x: x}
	names := "abcdefghijklmnop"
	for i := 0; i < n; i++ {
		tn, s := chainNode(t, names[i:i+1], p, x, edit)
		in.nodes = append(in.nodes, tn)
		in.id = s.ID()
	}
	for i := 1; i < n; i++ {
		in.nodes[i].connect(in.nodes[i-1])
	}
	for i := 1; i < n; i++ {
		a, b := in.nodes[i-1], in.nodes[i]
		eventually(t, "line connected", func() bool { return len(a.h.Peers()) > 0 && len(b.h.Peers()) > 0 })
	}
	run, _ := in.nodes[0].n.Engine().Series(in.id)
	in.h = run.Hash()
	in.sec = wire.SeriesSection(p.Issuer, in.id)
	in.min = run.MinLayerStrength()
	k := x[1].Batch.StartPool
	in.pid = run.PoolID(k)
	in.batch = x[1].Batch.ID(in.h)
	serial, _ := run.PoolRange(k)
	claim := testutil.NewKeys(run).Claim(serial, testutil.P("alice", 100))
	ce, _, err := credit.Build(context.Background(), run, serial, credit.Root(in.h, in.pid, serial), []*tx.Tx{claim}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	heads, err := poolentry.HeadsOf(run, k)
	if err != nil {
		t.Fatal(err)
	}
	pe, _, err := poolentry.Build(context.Background(), run, heads, poolentry.Root(in.h, in.pid), []*credit.Entry{ce}, 0, 1<<16)
	if err != nil {
		t.Fatal(err)
	}
	in.pe = pe.Hash(in.h)
	in.ce = ce.Hash(run)
	r := in.raw(t, 0)
	r.write(wire.Message{Header: wire.Header{Type: wire.TypeCreditEntry, Section: in.sec}, Body: ce.Encode()})
	r.write(wire.Message{Header: wire.Header{Type: wire.TypePoolEntry, Section: in.sec}, Body: pe.Encode()})
	for _, tn := range in.nodes {
		tn := tn
		eventuallyFor(t, 20*time.Second, "every host to hold the pool entry", func() bool {
			return in.holdsAny(tn)
		})
	}
	return in
}

func (in *itemNet) raw(t *testing.T, i int) *rawPeer {
	r := dialRawWith(t, in.nodes[i], []wire.Section{in.sec}, []wire.Feature{{Name: wire.FeatureCreditItems, Ver: 1}})
	verified(t, in.nodes[i], r)
	return r
}

// holdsAny reports whether tn holds the pool entry in whatever pool index
// its pools give it.
func (in *itemNet) holdsAny(tn *tnode) bool {
	hd, ok := tn.n.Engine().Versions(in.id)
	if !ok {
		return false
	}
	cp, ok := hd.Pools(in.batch)
	if !ok {
		return false
	}
	k, ok := cp.PoolIndex(in.pid)
	return ok && cp.HoldsPool(k, in.pe)
}

// layered returns the weight of the layers tn counts on the pool entry.
func (in *itemNet) layered(tn *tnode) weight.Weight {
	hd, ok := tn.n.Engine().Versions(in.id)
	if !ok {
		return weight.Weight{}
	}
	cp, ok := hd.Pools(in.batch)
	if !ok {
		return weight.Weight{}
	}
	return cp.Tally().Layers(layer.LevelPoolEntry, in.pe)
}

// grind returns m new layers on the pool entry and their weight.
func (in *itemNet) grind(m int) ([]layer.Leveled, weight.Weight) {
	out := make([]layer.Leveled, 0, m)
	var w weight.Weight = weight.FromUint64(0)
	for len(out) < m {
		l, ok := layer.GrindLeveled(in.h, layer.LevelPoolEntry, in.pe, in.next, in.min, 1<<30)
		if !ok {
			panic("no layer")
		}
		in.next = l.Nonce + 1
		out = append(out, l)
		w = w.Add(l.Weight(in.h))
	}
	return out, w
}

func (in *itemNet) push(r *rawPeer, ls []layer.Leveled) {
	for _, l := range ls {
		r.write(wire.Message{Header: wire.Header{Type: wire.TypeLeveled, Section: in.sec}, Body: wire.EncodeLeveled(in.pid, l)})
	}
}

// waitWeight waits until every host counts want on the pool entry, or
// for d, and returns when each reached it (0: never) and what each has.
func (in *itemNet) waitWeight(start time.Time, want weight.Weight, d time.Duration) ([]time.Duration, []weight.Weight) {
	at := make([]time.Duration, len(in.nodes))
	deadline := start.Add(d)
	left := len(in.nodes)
	for left > 0 && time.Now().Before(deadline) {
		for i, tn := range in.nodes {
			if at[i] == 0 && in.layered(tn).Cmp(want) >= 0 {
				at[i] = time.Since(start)
				left--
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	got := make([]weight.Weight, len(in.nodes))
	for i, tn := range in.nodes {
		got[i] = in.layered(tn)
	}
	return at, got
}

func share(got, want weight.Weight) float64 {
	g, _ := new(big.Float).SetString(got.String())
	w, _ := new(big.Float).SetString(want.String())
	gf, _ := g.Float64()
	wf, _ := w.Float64()
	if wf == 0 {
		return 0
	}
	return gf / wf
}

// TestOrange072LayerRelay pushes M new layers into the first host of a
// line of N and times when each host counts them all; then pushes the
// same M again, and one new layer behind them, to time the repeats.
func TestOrange072LayerRelay(t *testing.T) {
	orange072(t)
	n, m := envInt("O72_NODES", 4), envInt("O72_ITEMS", 1000)
	in := newItemNet(t, n, nil)
	base := in.layered(in.nodes[0])
	ls, w := in.grind(m)
	want := base.Add(w)
	r := in.raw(t, 0)
	start := time.Now()
	in.push(r, ls)
	sent := time.Since(start)
	at, got := in.waitWeight(start, want, 60*time.Second)
	for i := range in.nodes {
		t.Logf("new: host %d of %d: %d layers counted all in %v (%.0f µs/layer), share %.3f; pushed in %v",
			i+1, n, m, at[i], float64(at[i].Microseconds())/float64(m), share(got[i], want), sent)
	}
	// The same layers again, and a new one behind them on the same
	// connection: when it is counted everywhere the repeats are behind.
	one, w1 := in.grind(1)
	want = got[0].Add(w1)
	start = time.Now()
	in.push(r, ls)
	in.push(r, one)
	at, got = in.waitWeight(start, want, 60*time.Second)
	for i := range in.nodes {
		t.Logf("repeat: host %d: %d known layers and one new in %v (%.1f µs/known layer), share %.3f",
			i+1, m, at[i], float64(at[i].Microseconds())/float64(m), share(got[i], want))
	}
}

// TestOrange072RelayBudget has two senders push M layers each into host
// a, which takes them all and passes all 2M on to b, its one peer: b's
// layer budget for a (6000 a minute by default) drops what is over it,
// and flags a, an honest relay.
func TestOrange072RelayBudget(t *testing.T) {
	orange072(t)
	m := envInt("O72_ITEMS", 4000)
	in := newItemNet(t, 2, nil)
	a, b := in.nodes[0], in.nodes[1]
	base := in.layered(a)
	ls1, w1 := in.grind(m)
	ls2, w2 := in.grind(m)
	want := base.Add(w1).Add(w2)
	r1, r2 := in.raw(t, 0), in.raw(t, 0)
	start := time.Now()
	// Paced, in chunks the inbox (1024 a category) takes whole, so what
	// is dropped is dropped by the budgets alone.
	const chunk = 200
	pace := 100 * time.Millisecond
	if v, err := strconv.Atoi(os.Getenv("O72_PACE_MS")); err == nil && v >= 0 {
		pace = time.Duration(v) * time.Millisecond
	}
	for i := 0; i < m; i += chunk {
		e := min(i+chunk, m)
		in.push(r1, ls1[i:e])
		in.push(r2, ls2[i:e])
		time.Sleep(pace)
	}
	t.Logf("pushed %d in %v", 2*m, time.Since(start))
	at, got := in.waitWeight(start, want, 30*time.Second)
	t.Logf("a: %d layers from 2 senders, all counted after %v, share %.3f", 2*m, at[0], share(got[0], want))
	t.Logf("b: share of a's %d passed on counted: %.3f (all after %v)", 2*m, share(got[1], want), at[1])
	now := time.Now()
	for _, k := range b.h.Tracker().Keys() {
		st := b.h.Tracker().Status(k, now)
		if st.FlagTotal > 0 {
			t.Logf("b flags %s: total %.1f, timed out %v", k, st.FlagTotal, st.TimedOut)
		}
	}
}

// ORANGE-072: a pushed pool item spends its sender's budget only when it
// was not news. A relay passing on more new layers than its layer budget
// is neither dropped nor flagged; one sending the same layers again is
// held to the budget and flagged, and once over it its new layers are
// dropped too.
func TestCreditItemsBudgetOnlyWhatIsNotNews(t *testing.T) {
	const budget = 40
	small := func(c *p2p.Config) {
		cfg := tracking.DefaultConfig()
		cfg.Budgets[tracking.KindLayer] = budget
		c.Tracker, _ = tracking.New(cfg, "")
	}
	in := newItemNet(t, 1, small)
	a := in.nodes[0]
	r := in.raw(t, 0)
	ls, w := in.grind(3 * budget)
	want := in.layered(a).Add(w)
	for i := 0; i < len(ls); i += budget / 2 {
		in.push(r, ls[i:i+budget/2])
		time.Sleep(20 * time.Millisecond)
	}
	eventuallyFor(t, 10*time.Second, "every new layer counted", func() bool { return in.layered(a).Cmp(want) >= 0 })
	flags := func() float64 {
		var sum float64
		for _, k := range a.h.Tracker().Keys() {
			sum += a.h.Tracker().Status(k, time.Now()).FlagTotal
		}
		return sum
	}
	if f := flags(); f != 0 {
		t.Fatalf("flag total %v after only new layers", f)
	}
	// Repeats spend the budget: past it the sender is flagged, and a new
	// layer behind them is dropped.
	// (The check is made as a message is read and the spend once it is
	// handled, so a sender may go over by what waits in the inbox: the new
	// layer is sent once the repeats are handled.)
	in.push(r, ls[:budget+5])
	eventuallyFor(t, 10*time.Second, "the repeats to be flagged", func() bool { return flags() > 0 })
	one, w1 := in.grind(1)
	in.push(r, one)
	time.Sleep(200 * time.Millisecond)
	if in.layered(a).Cmp(want.Add(w1)) >= 0 {
		t.Fatal("a new layer from a sender over its budget was counted")
	}
}
