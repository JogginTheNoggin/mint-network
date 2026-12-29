package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	mrand "math/rand"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/daemon"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/weight"
)

// poon sim cluster (D223): the stress test of the whole node. It sets up
// real node policies in one folder, runs real nodes in this process over
// real loopback sockets with their real stores, and drives them through
// their local RPC as wallets and grinders would: claims, payments,
// building and layers, while nodes are stopped and started again from
// their data and strangers send them junk. At the end every node must
// select the same history in every pool used, and every claimed credit must
// still hold exactly its supply at every node. Unlike the other
// scenarios it runs in real time and is not repeatable to the hash.

const clusterUsage = `poon sim cluster: real nodes on this machine, over real sockets

Usage: poon sim cluster [flags]

Sets up -nodes node policies in a folder (a new temporary one unless -dir
is given), starts the nodes in this process on 127.0.0.1, links them in a
ring plus random peers, and for -for drives them through their local RPC:
claims of every credit in the pools used, payments every -pay-every,
building and layers on -builders nodes (credit entries, pool entries and
pool-entry layers in every pool used), a node stopped every -kill-every
and started again from its data after -down, and junk connections from
-junk strangers. Then it waits up to -settle for every node to select the
same history in every pool used, and checks that every credit whose claim
was taken holds its supply at every node, on each path built. The result
is JSON; it exits 1 if the nodes did not agree, a credit did not hold its
supply, nothing was built ("vacuous": true, so nothing was tested), or a
node did not stop within -stop-limit ("not_stopped").

-series, -pools, -min-entry-strength and -min-layer-strength are as for
poon sim, but the cluster always runs on a copy of the series marked as a
test series, with the same rules and its own id, so nothing it makes is
valid on a real series; "base_id" under "series" names the series it
copies. At the default series' floors layers take seconds of real hashing
each, so give a run minutes, or lower the floors.

-dir must be a new or empty folder: one that holds node policies (a data
directory such as ~/.poon) is refused, and no cluster node is left as the
folder's current node policy. An interrupt (Ctrl-C) stops the run: the
nodes stop, the partial result is written with "interrupted": true, and a
temporary folder is removed.

Flags:
`

// clusterNode is one real node of the cluster.
type clusterNode struct {
	id     int
	dir    string
	p2p    string
	mu     sync.Mutex
	cl     *rpc.Client
	cancel context.CancelFunc
	done   chan error
	up     bool
	log    *os.File
	// hung is set when the node did not stop within the stop limit; it
	// is never started again (ORANGE-061 P5, D440).
	hung bool
}

func (n *clusterNode) client() *rpc.Client {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.up {
		return nil
	}
	return n.cl
}

// ClusterReport is what poon sim cluster measured.
type ClusterReport struct {
	Series   simSeries `json:"series"`
	Dir      string    `json:"dir,omitempty"`
	Nodes    int       `json:"nodes"`
	Seconds  float64   `json:"seconds"`
	Agree    bool      `json:"agree"`
	AgreeIn  float64   `json:"agree_after_s"`
	Conserve bool      `json:"conserve"`
	// Vacuous is set when a pool used never moved past its root (no entry
	// was selected there), so agree and conserve tested nothing there
	// (RED-143).
	Vacuous bool `json:"vacuous,omitempty"`
	// Interrupted is set when the run was stopped early (RED-142).
	Interrupted bool `json:"interrupted,omitempty"`
	Claims      int  `json:"claims"`
	Sent        int  `json:"sent"`
	Refused     int  `json:"refused"`
	Kills       int  `json:"kills"`
	Restarts    int  `json:"restarts"`
	Junk        int  `json:"junk_connections"`
	// CreditEntries, PoolEntries and LeveledLayers count the credit
	// entries, pool entries and pool-entry layers the builders made;
	// CreditTips counts, for each pool used, the nodes on each selected
	// pool-history tip at the end (one per pool when they agree).
	CreditEntries int                       `json:"credit_entries"`
	PoolEntries   int                       `json:"pool_entries"`
	LeveledLayers int                       `json:"leveled_layers"`
	CreditTips    map[string]map[string]int `json:"credit_tips"`
	// CreditAgree and CreditConserve are agree and conserve on the credit
	// path, which the verdict includes (D449; -pool-wide removed in
	// CO-11).
	CreditAgree    bool `json:"credit_agree"`
	CreditConserve bool `json:"credit_conserve"`
	// CreditSettled counts the payments a selected pool entry of node 0
	// includes.
	CreditSettled int `json:"credit_settled"`
	// StopLimit is how long a stop waits for a node, in seconds;
	// NotStopped lists the nodes that did not stop within it (ORANGE-061
	// P5, D440). A run with one fails.
	StopLimit  float64 `json:"stop_limit_s"`
	NotStopped []int   `json:"not_stopped,omitempty"`
	// Errors are unexpected failures (a node that would not start, an
	// RPC that failed on an up node), the first few of each kind.
	Errors []string `json:"errors,omitempty"`
}

type clusterRun struct {
	ctx     context.Context // the command's: cancelled by an interrupt
	s       *series.Series
	keys    *testutil.Keys
	labels  []string
	owner   map[hash.Hash]string
	nodes   []*clusterNode
	pools   uint64
	credits uint64
	tries   uint64
	rnd     *mrand.Rand
	rndMu   sync.Mutex
	mu      sync.Mutex
	rep     *ClusterReport
	errSeen map[string]int
	tids    []clusterTx
	claimed []uint64 // the serials whose claims a node took
	// stopLimit bounds each stop (-stop-limit).
	stopLimit time.Duration
}

type clusterTx struct {
	tid    hash.Hash
	serial uint64
}

func (r *clusterRun) intn(n int) int {
	r.rndMu.Lock()
	defer r.rndMu.Unlock()
	return r.rnd.Intn(n)
}

func (r *clusterRun) note(kind string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.errSeen[kind]++
	if r.errSeen[kind] <= 3 {
		r.rep.Errors = append(r.rep.Errors, kind+": "+err.Error())
	}
}

func (r *clusterRun) count(f func(*ClusterReport)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f(r.rep)
}

func clusterCmd(args []string, out io.Writer) error {
	fs := newFlagSet("sim cluster", out)
	setUsage(fs, out, clusterUsage)
	nodes := fs.Int("nodes", 6, "real nodes to run")
	builders := fs.Int("builders", 0, "nodes that build and add layers (0: half the nodes)")
	dur := fs.Duration("for", 60*time.Second, "how long payments, building, kills and junk run")
	settle := fs.Duration("settle", 2*time.Minute, "how long to wait at the end for the nodes to agree")
	payEvery := fs.Duration("pay-every", 300*time.Millisecond, "one payment every this long")
	killEvery := fs.Duration("kill-every", 10*time.Second, "stop a node every this long (0: never)")
	down := fs.Duration("down", 3*time.Second, "how long a stopped node stays down before it starts again from its data")
	junk := fs.Int("junk", 2, "strangers sending junk to random nodes' peer ports")
	seed := fs.Int64("seed", 1, "seed for the run's random choices (the nodes' timing is real, so a run is not repeatable)")
	dir := fs.String("dir", "", "folder for the node policies and their data, kept afterwards (default: a temporary folder, removed)")
	ser := fs.String("series", "default", "the series: default, testnet, testnet-quick, example, or a series file")
	minEntry := fs.String("min-entry-strength", "", "run with this entry floor instead of the series' own, on a test copy of the series")
	minLayer := fs.String("min-layer-strength", "", "run with this layer floor instead of the series' own, on a test copy of the series")
	pools := fs.Uint64("pools", 1, "use the series' first this many pools only (0: every pool)")
	stopLimit := fs.Duration("stop-limit", DefaultClusterStopLimit, "how long to wait for a node to stop before it is reported as not stopped (1s to 10m)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if err := checkStopLimit(*stopLimit); err != nil {
		return err
	}
	if *nodes < 2 || *nodes > 64 {
		return errors.New("-nodes must be from 2 to 64")
	}
	if *builders <= 0 {
		*builders = max(1, *nodes/2)
	}
	*builders = min(*builders, *nodes)
	if *payEvery <= 0 || *down <= 0 || *dur <= 0 {
		return errors.New("-for, -pay-every and -down must be above 0")
	}
	s, info, err := resolveSimSeries(*ser, *minEntry, *minLayer, *pools)
	if err != nil {
		return err
	}
	if s, info, err = testCopy(s, info); err != nil {
		return err
	}
	root := *dir
	if root == "" {
		if root, err = os.MkdirTemp("", "poon-cluster-"); err != nil {
			return err
		}
		defer os.RemoveAll(root)
		fmt.Fprintf(errOf(out), "poon sim cluster: working in %s (removed at the end)\n", root)
	} else if err := clusterDir(root); err != nil {
		return err
	}
	parent := contextOf(out)
	rep := newClusterReport(info, *nodes, *stopLimit)
	if *dir != "" {
		rep.Dir = root
	}
	r := &clusterRun{
		ctx: parent, s: s, keys: testutil.NewKeys(s), owner: map[hash.Hash]string{},
		pools: info.Pools, rnd: mrand.New(mrand.NewSource(*seed)), rep: rep, errSeen: map[string]int{},
		stopLimit: *stopLimit,
	}
	r.credits = min(r.pools*s.Params().PoolSize, s.Credits())
	// A layer at the floor needs about 2^floor tries; ask for four times
	// that, so most work requests add one.
	r.tries = uint64(1) << min(s.MinLayerStrength()+2, 40)
	info.Tries = r.tries
	rep.Series.Tries = r.tries
	for i := 0; i < 2**nodes; i++ {
		l := fmt.Sprintf("h%d", i)
		r.labels = append(r.labels, l)
		r.owner[r.keys.Addr(l)] = l
	}
	if err := r.setUp(root, *nodes); err != nil {
		return err
	}
	start := time.Now()
	for _, n := range r.nodes {
		if err := r.start(n); err != nil {
			r.stopAll()
			return err
		}
	}
	r.waitLinked(30 * time.Second)
	r.claimAll()
	ctx, stop := context.WithTimeout(parent, *dur)
	var wg sync.WaitGroup
	step := max(1, *nodes / *builders)
	for i, b := 0, 0; i < *nodes && b < *builders; i, b = i+step, b+1 {
		wg.Add(1)
		go func(n *clusterNode) { defer wg.Done(); r.build(ctx, n) }(r.nodes[i])
	}
	wg.Add(1)
	go func() { defer wg.Done(); r.payLoop(ctx, *payEvery) }()
	if *killEvery > 0 {
		wg.Add(1)
		go func() { defer wg.Done(); r.killLoop(ctx, *killEvery, *down) }()
	}
	for j := 0; j < *junk; j++ {
		wg.Add(1)
		go func() { defer wg.Done(); r.junkLoop(ctx) }()
	}
	wg.Wait()
	stop()
	end := time.Now()
	if parent.Err() == nil {
		// Every node up again, then one last round of building so what
		// is still pending lands, then wait for agreement.
		for _, n := range r.nodes {
			if n.client() == nil {
				if err := r.start(n); err != nil {
					r.note("start", err)
				} else {
					r.count(func(c *ClusterReport) { c.Restarts++ })
				}
			}
		}
		end = time.Now()
		deadline := end.Add(*settle)
		last, cancel := context.WithDeadline(parent, deadline)
		for last.Err() == nil {
			// Build again while a taken claim is not yet held at node 0
			// (a builder): it may still be on its way there.
			if !r.claimsHeld() {
				r.buildOnce(last, r.nodes[0])
			} else if r.agree() {
				rep.Agree = true
				break
			}
			select {
			case <-last.Done():
			case <-time.After(time.Second):
			}
		}
		cancel()
		if !rep.Agree && parent.Err() == nil {
			rep.Agree = r.agree()
		}
	}
	if parent.Err() != nil {
		rep.Interrupted = true
		rep.Agree = r.agree()
	}
	rep.AgreeIn = time.Since(end).Seconds()
	rep.Conserve = r.conserve()
	rep.Vacuous = r.vacuous()
	r.settled()
	rep.Seconds = time.Since(start).Seconds()
	r.stopAll()
	if err := writeJSON(out, rep); err != nil {
		return err
	}
	switch {
	case rep.Interrupted:
		return errors.New("interrupted: the nodes were stopped and the partial result is above")
	case len(rep.NotStopped) > 0:
		return fmt.Errorf("nodes %v did not stop within -stop-limit %s (see \"not_stopped\" in the result)", rep.NotStopped, *stopLimit)
	case !rep.Agree || !rep.Conserve:
		return errors.New("the nodes did not agree, or a credit did not hold its supply (see the result)")
	case rep.Vacuous:
		return errors.New(`a pool used never moved past its root, so nothing was tested there (see "vacuous" in the result); lower the floors with -min-entry-strength and -min-layer-strength, or run longer`)
	}
	return nil
}

// testCopy returns s marked as a test series when it is not one already:
// the same rules with its own id, so nothing the cluster makes (claims of
// every credit to keys anyone can derive, entries, layers) is valid on a
// real series (RED-141).
func testCopy(s *series.Series, info simSeries) (*series.Series, simSeries, error) {
	if s.Params().Test {
		return s, info, nil
	}
	p := s.Params()
	p.Test = true
	t, err := series.New(p)
	if err != nil {
		return nil, simSeries{}, err
	}
	if info.Base == "" {
		info.Base = info.ID
	}
	info.ID, info.Test = t.ID().String(), true
	return t, info, nil
}

// clusterDir makes -dir, refusing one that already holds node policies
// or a current node policy (a data directory such as ~/.poon): the
// cluster would add nodes there that a later poon node could start
// (RED-141).
func clusterDir(root string) error {
	for _, name := range []string{"current", "policies", "node.json"} {
		if _, err := os.Lstat(filepath.Join(root, name)); err == nil {
			return fmt.Errorf("-dir %s already holds %s: give a new or empty folder, not a data directory", root, name)
		}
	}
	return os.MkdirAll(root, 0o700)
}

// Peer ports are picked below every system's ephemeral range (Linux's
// starts at 32768, the others' at 49152). A port picked from that range
// by listening on port 0 and closing it could be handed again to an
// outgoing connection or to another node's local interface before its
// node started, and the node then failed with "address already in use"
// (ORANGE-056: 9 of 20 starts at 64 nodes).
const (
	clusterPortLow  = 20000
	clusterPortHigh = 32000
)

// pickPorts returns count free loopback addresses below the ephemeral
// range, from a random place in it so that runs side by side rarely
// meet.
func (r *clusterRun) pickPorts(count int) ([]string, error) {
	span := clusterPortHigh - clusterPortLow
	start := mrand.Intn(span) // not from -seed: two runs at once must not meet
	var addrs []string
	for i := 0; i < span && len(addrs) < count; i++ {
		a := fmt.Sprintf("127.0.0.1:%d", clusterPortLow+(start+i)%span)
		l, err := net.Listen("tcp", a)
		if err != nil {
			continue // in use
		}
		l.Close()
		addrs = append(addrs, a)
	}
	if len(addrs) < count {
		return nil, fmt.Errorf("only %d free ports between %d and %d, need %d", len(addrs), clusterPortLow, clusterPortHigh, count)
	}
	return addrs, nil
}

// setUp writes a node policy for each node: the series, its own ports,
// and peers on a ring plus one random node.
func (r *clusterRun) setUp(root string, count int) error {
	// Always a test series (testCopy), so always from a file.
	b, err := json.Marshal(r.s.Params())
	if err != nil {
		return err
	}
	f := filepath.Join(root, "series.json")
	if err := os.WriteFile(f, b, 0o600); err != nil {
		return err
	}
	seriesArgs := []string{"-series", f, "-any-ceiling"}
	// Fixed RPC ports too: a node that reloads (a release, a batch
	// switch) listens again where its client dialled (S9-24, D476).
	ports, err := r.pickPorts(2 * count)
	if err != nil {
		return err
	}
	addrs, rpcs := ports[:count], ports[count:]
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("n%02d", i)
		args := []string{"init", "-root", root, "-policy", name, "-listen", rpcs[i], "-p2p", addrs[i], "-advertise", addrs[i]}
		args = append(args, seriesArgs...)
		args = append(args, "-peer", addrs[(i+count-1)%count])
		if j := r.intn(count); j != i {
			args = append(args, "-peer", addrs[j])
		}
		if err := run(args, io.Discard); err != nil {
			return fmt.Errorf("setting up node %d: %w", i, err)
		}
		r.nodes = append(r.nodes, &clusterNode{id: i, dir: filepath.Join(root, "policies", name), p2p: addrs[i]})
	}
	// init made each node current in turn; leave none current, so a
	// plain poon node -root on the folder starts no cluster node
	// (RED-141).
	if err := os.Remove(filepath.Join(root, "current")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// start runs node n until it is stopped and dials its RPC.
func (r *clusterRun) start(n *clusterNode) error {
	n.mu.Lock()
	hung := n.hung
	n.mu.Unlock()
	if hung {
		return fmt.Errorf("node %d did not stop, so it is not started again", n.id)
	}
	logf, err := os.OpenFile(filepath.Join(n.dir, "cluster.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{})
	done := make(chan error, 1)
	var once sync.Once
	go func() {
		done <- runNode(ctx, n.dir, logf, func(string) { once.Do(func() { close(ready) }) }, daemon.Options{})
	}()
	select {
	case <-ready:
	case err := <-done:
		cancel()
		logf.Close()
		return fmt.Errorf("node %d did not start: %v", n.id, err)
	case <-time.After(30 * time.Second):
		cancel()
		<-done
		logf.Close()
		return fmt.Errorf("node %d did not start in 30s", n.id)
	case <-r.ctx.Done():
		cancel()
		<-done
		logf.Close()
		return fmt.Errorf("node %d: %w", n.id, r.ctx.Err())
	}
	cl, err := rpc.Dial(n.dir)
	if err != nil {
		cancel()
		<-done
		logf.Close()
		return err
	}
	n.mu.Lock()
	n.cl, n.cancel, n.done, n.up, n.log = cl, cancel, done, true, logf
	n.mu.Unlock()
	return nil
}

// stop stops node n and waits for it.
func (r *clusterRun) stop(n *clusterNode) {
	n.mu.Lock()
	if !n.up {
		n.mu.Unlock()
		return
	}
	n.up = false
	cancel, done, logf := n.cancel, n.done, n.log
	n.mu.Unlock()
	cancel()
	limit := r.stopLimit
	if limit <= 0 {
		limit = DefaultClusterStopLimit
	}
	t := time.NewTimer(limit)
	defer t.Stop()
	select {
	case err := <-done:
		if err != nil {
			r.note("node stopped with an error", err)
		}
		logf.Close()
	case <-t.C:
		// Left running: its log stays open for it, and it is reported,
		// so a hang is a finding instead of a stuck run (ORANGE-061 P5).
		n.mu.Lock()
		n.hung = true
		n.mu.Unlock()
		r.note("stop", fmt.Errorf("node %d did not stop within %s", n.id, limit))
		r.count(func(c *ClusterReport) { c.NotStopped = append(c.NotStopped, n.id) })
	}
}

// The cluster's stop limit (ORANGE-061 P5, D440): how long a stop waits
// for a node, with a floor and a ceiling.
const (
	DefaultClusterStopLimit = 30 * time.Second
	MinClusterStopLimit     = time.Second
	MaxClusterStopLimit     = 10 * time.Minute
)

// checkStopLimit refuses a -stop-limit outside its floor and ceiling.
func checkStopLimit(d time.Duration) error {
	if d < MinClusterStopLimit || d > MaxClusterStopLimit {
		return fmt.Errorf("-stop-limit must be from %s to %s", MinClusterStopLimit, MaxClusterStopLimit)
	}
	return nil
}

// newClusterReport starts a cluster or sandbox report.
func newClusterReport(info simSeries, nodes int, stopLimit time.Duration) *ClusterReport {
	return &ClusterReport{Series: info, Nodes: nodes, CreditTips: map[string]map[string]int{},
		StopLimit: stopLimit.Seconds()}
}

// stopAll stops every node at once, so the whole stop ends within one
// stop limit.
func (r *clusterRun) stopAll() {
	var wg sync.WaitGroup
	for _, n := range r.nodes {
		wg.Add(1)
		go func() { defer wg.Done(); r.stop(n) }()
	}
	wg.Wait()
}

// waitLinked waits, up to limit, until every node has both its ring
// neighbours as peers verified to follow the series, so the ring is whole
// and the claims sent next reach the builders: a claim a node takes while
// the ring is broken is not sent again once it heals, and conserve counts
// it (RED-143).
func (r *clusterRun) waitLinked(limit time.Duration) {
	want := min(2, len(r.nodes)-1)
	deadline := time.Now().Add(limit)
	for r.ctx.Err() == nil && time.Now().Before(deadline) {
		linked := true
		for _, n := range r.nodes {
			cl := n.client()
			if cl == nil {
				continue
			}
			p, err := cl.PeerCounts()
			verified := 0
			for _, pi := range p.Peers {
				if len(pi.Coverage) > 0 {
					verified++
				}
			}
			if err != nil || verified < want {
				linked = false
				break
			}
		}
		if linked {
			return
		}
		select {
		case <-r.ctx.Done():
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// upNode returns a random node that is up, or nil.
func (r *clusterRun) upNode() *clusterNode {
	for tries := 0; tries < 2*len(r.nodes); tries++ {
		n := r.nodes[r.intn(len(r.nodes))]
		if n.client() != nil {
			return n
		}
	}
	return nil
}

// claimAll claims every credit used, each for a random holder, through a
// random node.
func (r *clusterRun) claimAll() {
	for serial := uint64(0); serial < r.credits && r.ctx.Err() == nil; serial++ {
		n := r.upNode()
		if n == nil {
			return
		}
		t := r.keys.Claim(serial, testutil.P(r.labels[r.intn(len(r.labels))], r.s.Supply()))
		if _, err := n.client().SubmitTx(t); err != nil {
			r.note("claim", err)
			continue
		}
		r.count(func(c *ClusterReport) { c.Claims++ })
		r.mu.Lock()
		r.claimed = append(r.claimed, serial)
		r.mu.Unlock()
	}
}

// payLoop makes a payment every period through a random node that is
// up: a holding the node shows a holder owning, split between a random
// holder and change, or paid whole.
func (r *clusterRun) payLoop(ctx context.Context, every time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		r.payOnce()
	}
}

// payOnce makes one payment through a random node that is up, as payLoop
// does each period.
func (r *clusterRun) payOnce() {
	n := r.upNode()
	if n == nil || r.credits == 0 {
		return
	}
	cl := n.client()
	if cl == nil {
		return
	}
	serial := uint64(r.intn(int(r.credits)))
	hs, err := r.holdings(cl, serial)
	if err != nil || len(hs) == 0 {
		return
	}
	h := hs[r.intn(len(hs))]
	from, ok := r.owner[h.Address]
	if !ok {
		return
	}
	to := r.labels[r.intn(len(r.labels))]
	in := []testutil.In{{Input: tx.Input{TID: h.TID, Index: h.Index}, Owner: from}}
	outs := []testutil.Pay{testutil.P(to, h.Amount)}
	if h.Amount > 1 && to != from && r.intn(2) == 0 {
		part := 1 + uint64(r.intn(int(min(h.Amount-1, 1<<30))))
		outs = []testutil.Pay{testutil.P(to, part), testutil.P(from, h.Amount-part)}
	}
	t := r.keys.Spend(serial, in, outs...)
	if _, err := cl.SubmitTx(t); err != nil {
		r.count(func(c *ClusterReport) { c.Refused++ })
		return
	}
	r.count(func(c *ClusterReport) { c.Sent++ })
	r.mu.Lock()
	r.tids = append(r.tids, clusterTx{t.TID(r.s.Hash()), serial})
	r.mu.Unlock()
}

// build makes node n build an entry in every pool used, then add a layer
// to it (or to its tip when nothing was pending), over and over.
func (r *clusterRun) build(ctx context.Context, n *clusterNode) {
	for ctx.Err() == nil {
		if n.client() == nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(500 * time.Millisecond):
			}
			continue
		}
		r.buildOnce(ctx, n)
		select {
		case <-ctx.Done():
			return
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// buildOnce makes node n, when it is up, build an entry in every pool
// used and add a layer to it (or to its tip when nothing was pending).
func (r *clusterRun) buildOnce(ctx context.Context, n *clusterNode) {
	cl := n.client()
	if cl == nil {
		return
	}
	opt := rpc.GrindOptions{Threads: 1}
	for k := uint64(0); k < r.pools && ctx.Err() == nil; k++ {
		r.buildCredit(ctx, cl, k, opt)
	}
}

// killLoop stops a random node every period, never more than half of
// them at once, and starts it again from its data after down.
func (r *clusterRun) killLoop(ctx context.Context, every, down time.Duration) {
	var wg sync.WaitGroup
	defer wg.Wait()
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		upCount := 0
		for _, n := range r.nodes {
			if n.client() != nil {
				upCount++
			}
		}
		if upCount <= (len(r.nodes)+1)/2 {
			continue
		}
		n := r.upNode()
		if n == nil {
			continue
		}
		r.stop(n)
		r.count(func(c *ClusterReport) { c.Kills++ })
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return // started again at the end
			case <-time.After(down):
			}
			if err := r.start(n); err != nil {
				r.note("start", err)
				return
			}
			r.count(func(c *ClusterReport) { c.Restarts++ })
		}()
	}
}

// junkLoop connects to a random node's peer port, sends random bytes and
// hangs up, over and over: a stranger the nodes must shrug off.
func (r *clusterRun) junkLoop(ctx context.Context) {
	for ctx.Err() == nil {
		n := r.nodes[r.intn(len(r.nodes))]
		if c, err := net.DialTimeout("tcp", n.p2p, time.Second); err == nil {
			b := make([]byte, 64+r.intn(4096))
			rand.Read(b)
			c.SetDeadline(time.Now().Add(time.Second))
			c.Write(b)
			c.Close()
			r.count(func(c *ClusterReport) { c.Junk++ })
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Duration(100+r.intn(400)) * time.Millisecond):
		}
	}
}

// agree reports whether every node selects the same tip with the same
// weight in every pool used, on the credit path (D449), recorded as
// credit_agree.
func (r *clusterRun) agree() bool {
	ok := r.creditAgree()
	r.count(func(c *ClusterReport) { c.CreditAgree = ok })
	return ok
}

// creditAgree is agree for the credit path's pool histories, read through
// the RPC the GUI uses (GET /v1/pool/history).
func (r *clusterRun) creditAgree() bool {
	tips := map[string]map[string]int{}
	ok := true
	for k := uint64(0); k < r.pools; k++ {
		kk := strconv.FormatUint(k, 10)
		tips[kk] = map[string]int{}
		var first string
		for _, n := range r.nodes {
			cl := n.client()
			if cl == nil {
				ok = false
				continue
			}
			ph, err := cl.PoolHistory(r.s.ID(), k, rpc.PoolHistoryQuery{Limit: 1})
			if err != nil {
				ok = false
				continue
			}
			key := ph.Tip.Short() + " " + ph.Weight.String()
			tips[kk][key]++
			if first == "" {
				first = key
			} else if key != first {
				ok = false
			}
		}
	}
	r.mu.Lock()
	r.rep.CreditTips = tips
	r.mu.Unlock()
	return ok
}

// conserve checks, at every node, that every credit used holds exactly its
// supply or nothing, and that every credit whose claim a node took holds
// it: a claim that never landed is a failure, not a credit to skip
// (RED-143).
func (r *clusterRun) conserve() bool {
	ok, creditOK := true, true
	defer func() {
		r.count(func(c *ClusterReport) { c.CreditConserve = creditOK })
	}()
	r.mu.Lock()
	claimed := map[uint64]bool{}
	for _, c := range r.claimed {
		claimed[c] = true
	}
	r.mu.Unlock()
	for _, n := range r.nodes {
		cl := n.client()
		if cl == nil {
			creditOK = false
			return false
		}
		for serial := uint64(0); serial < r.credits; serial++ {
			if !r.conserveAt(n, cl, serial, claimed[serial], creditHoldings) {
				creditOK = false
			}
		}
	}
	return ok && creditOK
}

// creditHoldings reads a credit's holdings on the credit path, through
// the RPC the GUI uses.
func creditHoldings(cl *rpc.Client, id hash.Hash, serial uint64) ([]rpc.Holding, error) {
	return cl.CreditHoldings(id, serial)
}

// holdings reads the holdings payments spend, from the credit chain.
func (r *clusterRun) holdings(cl *rpc.Client, serial uint64) ([]rpc.Holding, error) {
	return creditHoldings(cl, r.s.ID(), serial)
}

// conserveAt checks one credit's holdings at node n read by read: exactly
// its supply, or nothing when its claim was not taken.
func (r *clusterRun) conserveAt(n *clusterNode, cl *rpc.Client, serial uint64, claimed bool, read func(*rpc.Client, hash.Hash, uint64) ([]rpc.Holding, error)) bool {
	hs, err := read(cl, r.s.ID(), serial)
	if err != nil {
		r.note("credit holdings", err)
		return false
	}
	if len(hs) == 0 {
		if claimed {
			r.note("credit conservation", fmt.Errorf("node %d credit %d holds nothing on the credit path, though its claim was taken", n.id, serial))
			return false
		}
		return true
	}
	var sum uint64
	for _, h := range hs {
		sum += h.Amount
	}
	if sum != r.s.Supply() {
		r.note("credit conservation", fmt.Errorf("node %d credit %d holds %d on the credit path, supply %d", n.id, serial, sum, r.s.Supply()))
		return false
	}
	return true
}

// buildCredit makes the node behind cl build, in pool k, a credit entry
// for each credit used that has pending transactions, then a pool entry
// naming them, then a pool-entry layer on what it built (or on the
// pool's selected tip when nothing was pending): the step 8 commands
// (S8-15) poon build credit, poon build pool and poon work leveled use
// (S9-06, D439).
func (r *clusterRun) buildCredit(ctx context.Context, cl *rpc.Client, k uint64, opt rpc.GrindOptions) {
	id := r.s.ID()
	first, last := r.s.PoolRange(k)
	for serial := first; serial <= last && serial < r.credits && ctx.Err() == nil; serial++ {
		if p, err := cl.CreditPending(id, serial); err != nil || len(p) == 0 {
			continue
		}
		if _, err := cl.BuildCredit(id, serial, 0); err == nil {
			r.count(func(c *ClusterReport) { c.CreditEntries++ })
		}
	}
	target := hash.Hash{}
	if b, err := cl.BuildPool(id, k, 0); err == nil {
		target = b.Hash
		r.count(func(c *ClusterReport) { c.PoolEntries++ })
	} else if ph, err := cl.PoolHistory(id, k, rpc.PoolHistoryQuery{Limit: 1}); err == nil && ph.Tip != ph.Root {
		target = ph.Tip
	}
	if target.IsZero() || ctx.Err() != nil {
		return
	}
	start := uint64(r.intn(1<<30)) << 24
	req := rpc.LeveledWorkRequest{Series: id, Pool: k, Level: "pool-entry", Target: target, Start: start, Tries: r.tries, GrindOptions: opt}
	if _, err := cl.WorkLeveled(req); err == nil {
		r.count(func(c *ClusterReport) { c.LeveledLayers++ })
	}
}

// claimsHeld reports whether node 0 holds every credit whose claim a node
// took.
func (r *clusterRun) claimsHeld() bool {
	cl := r.nodes[0].client()
	if cl == nil {
		return false
	}
	r.mu.Lock()
	claimed := append([]uint64(nil), r.claimed...)
	r.mu.Unlock()
	for _, serial := range claimed {
		if hs, err := r.holdings(cl, serial); err != nil || len(hs) == 0 {
			return false
		}
	}
	return true
}

// vacuous reports whether some pool used is still at its root at node 0
// (or node 0 is down or cannot say): nothing was selected there, so its
// agreement and conservation tested nothing (RED-143).
func (r *clusterRun) vacuous() bool {
	cl := r.nodes[0].client()
	if cl == nil {
		return true
	}
	for k := uint64(0); k < r.pools; k++ {
		if ph, err := cl.PoolHistory(r.s.ID(), k, rpc.PoolHistoryQuery{Limit: 1}); err != nil || ph.Tip == ph.Root {
			return true
		}
	}
	return false
}

// settled counts the payments node 0 has selected.
func (r *clusterRun) settled() {
	cl := r.nodes[0].client()
	if cl == nil {
		return
	}
	r.mu.Lock()
	tids := append([]clusterTx(nil), r.tids...)
	r.mu.Unlock()
	sort.Slice(tids, func(i, j int) bool { return tids[i].serial < tids[j].serial })
	nc := 0
	for _, t := range tids {
		if p, err := cl.Settlement(r.s.ID(), t.serial, t.tid, "", weight.Zero); err == nil && p.Selected {
			nc++
		}
	}
	r.count(func(c *ClusterReport) { c.CreditSettled = nc })
}
