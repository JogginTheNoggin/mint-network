package cli

import (
	"context"
	"fmt"
	mrand "math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S9-24 (D476; Black R76 D amendments 1 and 4), the whole-step test of
// Credit-series step 9, written early (step 7's lesson). A cluster of
// real nodes, driven only through the CLI and the RPC the GUI uses
// (poon init, poon policy limits, the step 8 build, work, settlement and
// batch routes), at every bounded step 8 setting's floor and ceiling,
// with the pool-wide path on and off:
//
//   - on the built-in quick testnet series (an implied series, on a test
//     copy with lowered floors): holders claim, pay by credit, builders
//     build credit and pool entries with pool-entry layers, and every
//     node ends on the same selection of every pool used, each claimed
//     credit holding its supply, payments settled;
//   - on an explicit open chain: the same, then the issuer releases a
//     rival version of batch 1 at one node and that node makes it
//     heavier with batch layers, and every node ends selecting it.
//
// An implied series has one version of each batch, so the rival is on
// the explicit chain. "Pool-wide off" here is the cluster's
// -pool-wide=false: no pool-wide entry is built and the verdict reads the
// credit path alone. The test-only setting that keeps a node from sending
// pool-wide types (D401) reaches no node.json, so it cannot reach a
// cluster node; the step 8 joins in pkg/p2p (TestStep8WholeStepJoins)
// run C44's and S9-22's cases with it on and off. The "no node sends a
// pool-wide type" clause (S9-04 done, D512) is checked there too, on a
// wire counter no cluster node exposes: every node at the default in
// those joins ends having written no pool-wide push or request (11 to
// 13, 20 to 28; D513). Cluster nodes run the same default.
//
// The default run is one case (the explicit chain at the floor, credit
// path only); S924_ALL=1 runs the whole matrix, with kills (CI's long
// step).
func TestS924WholeStep(t *testing.T) {
	if testing.Short() {
		t.Skip("real time")
	}
	// The credit path only: the pool-wide runs went with CO-11 (C50 ask
	// 4 folds them into these).
	type tc struct {
		kind  string
		floor bool
	}
	cases := []tc{{"explicit", true}}
	all := os.Getenv("S924_ALL") != ""
	if all {
		cases = nil
		for _, kind := range []string{"implied", "explicit"} {
			for _, floor := range []bool{true, false} {
				cases = append(cases, tc{kind, floor})
			}
		}
	}
	for _, c := range cases {
		name := c.kind + "/" + map[bool]string{true: "floor", false: "ceiling"}[c.floor]
		t.Run(name, func(t *testing.T) { s924Run(t, c.kind, c.floor, all) })
	}
}

// s924Bounds are the bounded step 8 settings: every credit.* bound
// (pkg/p2p's TestStep8BoundsListEveryCreditBound keeps step8Bounds the
// same list).
func s924Bounds() []nodepolicy.Bound {
	var out []nodepolicy.Bound
	for _, b := range nodepolicy.Bounds() {
		if strings.HasPrefix(b.Name, "credit.") {
			out = append(out, b)
		}
	}
	return out
}

func s924Run(t *testing.T, kind string, floor, kills bool) {
	const nodes = 3
	var (
		s    *series.Series
		info simSeries
		x, y []series.Release
		err  error
	)
	switch kind {
	case "implied":
		if s, info, err = resolveSimSeries(rpc.BuiltinQuickTestnet, "2", "6", 1); err != nil {
			t.Fatal(err)
		}
		if s, info, err = testCopy(s, info); err != nil {
			t.Fatal(err)
		}
	default:
		p := testutil.OpenChainParams()
		p.Test = true
		x = testutil.ChainReleases(p, 2, func(uint64) uint64 { return 1 })
		y = testutil.ChainReleases(p, 2, func(k uint64) uint64 { return 1 + k })
		s = testutil.MustSeries(p)
		for _, r := range x {
			if _, err := s.AddRelease(r); err != nil {
				t.Fatal(err)
			}
		}
		if y[0].Batch.ID(s.Hash()) != x[0].Batch.ID(s.Hash()) {
			t.Fatal("the rival chain does not share batch 0")
		}
		info = simSeries{Name: "open-chain", ID: s.ID().String(), Test: true, MinEntryStrength: p.MinEntryStrength, MinLayerStrength: p.MinLayerStrength, Pools: s.PoolCount(), PoolsTotal: s.PoolCount()}
	}
	root := t.TempDir()
	r := &clusterRun{
		ctx: context.Background(), s: s, keys: testutil.NewKeys(s), owner: map[hash.Hash]string{},
		pools: info.Pools, rnd: mrand.New(mrand.NewSource(1)), rep: newClusterReport(info, nodes, DefaultClusterStopLimit),
		errSeen: map[string]int{}, stopLimit: DefaultClusterStopLimit,
	}
	r.credits = min(r.pools*s.Params().PoolSize, s.Credits())
	r.tries = uint64(1) << min(s.MinLayerStrength()+2, 40)
	for i := 0; i < 2*nodes; i++ {
		l := fmt.Sprintf("h%d", i)
		r.labels = append(r.labels, l)
		r.owner[r.keys.Addr(l)] = l
	}
	if err := r.setUp(root, nodes); err != nil {
		t.Fatal(err)
	}
	defer r.stopAll()
	for i, n := range r.nodes {
		if x != nil {
			// The explicit chain's two batches, as a node.json written
			// from a signed series file holds them.
			path := filepath.Join(n.dir, nodepolicy.FileName)
			pol, err := nodepolicy.Load(path)
			if err != nil {
				t.Fatal(err)
			}
			pol.Series[0].Releases = x
			if err := nodepolicy.Save(path, pol); err != nil {
				t.Fatal(err)
			}
		}
		// Every bounded step 8 setting at one end, through the CLI.
		args := []string{"policy", "limits", "-root", root, "-policy", fmt.Sprintf("n%02d", i)}
		want := map[string]int{}
		for _, b := range s924Bounds() {
			v := b.Max
			if floor {
				v = b.Min
			}
			want[b.Name] = v
			args = append(args, "-set", b.Name+"="+strconv.Itoa(v))
		}
		var rep rpc.LimitsReply
		cli(t, &rep, args...)
		for _, l := range rep.Limits {
			if v, ok := want[l.Name]; ok && l.Used != v {
				t.Fatalf("node %d: %s used %d, want %d", i, l.Name, l.Used, v)
			}
		}
	}
	for _, n := range r.nodes {
		if err := r.start(n); err != nil {
			t.Fatal(err)
		}
	}
	r.waitLinked(30 * time.Second)
	r.claimAll()
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); r.build(ctx, r.nodes[0]) }()
	go func() { defer wg.Done(); r.payLoop(ctx, 300*time.Millisecond) }()
	if kills {
		wg.Add(1)
		go func() { defer wg.Done(); r.killLoop(ctx, 3*time.Second, time.Second) }()
	}
	wg.Wait()
	stop()
	for _, n := range r.nodes {
		if n.client() == nil {
			if err := r.start(n); err != nil {
				t.Fatal(err)
			}
		}
	}
	r.settle(t, 120*time.Second)
	if !r.conserve() {
		t.Fatalf("a credit did not hold its supply: %v", r.rep.Errors)
	}
	if r.vacuous() {
		t.Fatal("a pool used never moved past its root")
	}
	r.settled()
	if r.rep.CreditSettled == 0 || r.rep.Claims == 0 || r.rep.CreditEntries == 0 || r.rep.PoolEntries == 0 {
		t.Fatalf("nothing settled or built: %+v", r.rep)
	}
	if y == nil {
		return
	}

	// The issuer's rival version of batch 1, released at node 2 and made
	// heavier there with batch layers: every node ends selecting it.
	id := s.ID()
	rival := y[1].Batch.ID(s.Hash())
	cl := r.nodes[2].client()
	if _, err := cl.AddRelease(rpc.ReleaseRequest{Release: y[1]}); err != nil {
		t.Fatalf("rival release: %v", err)
	}
	selects := func(n *clusterNode) bool {
		c := n.client()
		if c == nil {
			return false
		}
		vs, err := c.BatchVersions(id, 1, 1)
		if err != nil || len(vs.Batches) != 1 {
			return false
		}
		for _, v := range vs.Batches[0].Versions {
			if v.Selected {
				return v.ID == rival
			}
		}
		return false
	}
	deadline := time.Now().Add(2 * time.Minute)
	for !selects(r.nodes[2]) {
		if time.Now().After(deadline) {
			vs, err := r.nodes[2].client().BatchVersions(id, 1, 1)
			t.Fatalf("node 2 never selected the rival version it made heavier: versions %+v %v; errors %v", vs, err, r.rep.Errors)
		}
		// The batch layers are ground by node 2 through the CLI, poon
		// work -level batch (D527), which takes each in and passes it on
		// as POST /v1/batch/layer does. Each run starts at a random nonce.
		args := []string{"work", "-dir", r.nodes[2].dir, "-series", id.String(), "-level", "batch", "-target", rival.String(), "-tries", strconv.FormatUint(r.tries, 10)}
		if out, err := runErr(args...); err != nil {
			r.note("batch layer", fmt.Errorf("%v: %s", err, out))
		}
	}
	for time.Now().Before(deadline) {
		all := true
		for _, n := range r.nodes {
			all = all && selects(n)
		}
		if all {
			// And on the same pool histories of the selected chain. The
			// claims taken in the replaced version's pool 1 are void
			// there (SB 7), so only agreement is read, not claimsHeld.
			end := time.Now().Add(time.Minute)
			for !r.agree() {
				if time.Now().After(end) {
					t.Fatalf("every node selects the rival version but not the same pool histories: %v", r.rep.CreditTips)
				}
				time.Sleep(time.Second)
			}
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	var got []string
	for i, n := range r.nodes {
		var vs rpc.BatchVersionsReply
		var err error = fmt.Errorf("down")
		if c := n.client(); c != nil {
			vs, err = c.BatchVersions(id, 1, 1)
		}
		got = append(got, fmt.Sprintf("node %d %v (%+v %v)", i, selects(n), vs.Batches, err))
	}
	t.Fatalf("not every node selects the rival version (node 2 does): %s; errors %v", strings.Join(got, ", "), r.rep.Errors)
}

// settle waits up to d for every node to agree, building again at node 0
// while a taken claim is not yet held there, as the cluster's settle
// does.
func (r *clusterRun) settle(t *testing.T, d time.Duration) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if !r.claimsHeld() {
			r.buildOnce(context.Background(), r.nodes[0])
		} else if r.agree() {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("the nodes did not agree within %s: credit tips %v, errors %v", d, r.rep.CreditTips, r.rep.Errors)
}
