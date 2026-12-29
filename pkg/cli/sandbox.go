package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	mrand "math/rand"
	"os"
	"sync"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// poon sim sandbox (D232): the cluster's real nodes, kept running until
// interrupted, so a person can run a node of their own beside them, join
// them as a peer and use it (claim, pay, grind, watch) while the sandbox
// nodes pay, build and, if asked, fail and restart. Nothing is checked or
// scored: it is a place to experiment.

const sandboxUsage = `poon sim sandbox: a running test network on this machine to join

Usage: poon sim sandbox [flags]

Starts -nodes real poon nodes in this process on 127.0.0.1, on a copy of
the series marked as a test series (its own id, so nothing made here is
valid on a real series), and keeps them running until Ctrl-C:
payments between their own keys every -pay-every, building and layers on
-builders nodes at most -rate hashes a second each, and, when asked, a
node stopped every -kill-every and started again after -down, and junk
from -junk strangers. The builders build credit entries, pool entries and
pool-entry layers. The
credits of the pools used are claimed by the sandbox's keys, but the last
-leave credits are left for you to claim. On Ctrl-C each node gets
-stop-limit to stop.

When the nodes are up it prints what you need to join, as JSON: the
series file, each node's peer address, and the command that sets up your
own test node to follow the series with three sandbox nodes as peers. Run
your node in another terminal (or the GUI), with its own data folder.
-pay-to sends one payment in every -pay-to-every to an address of yours,
so coins arrive on their own.

The sandbox shares this computer with your node. Building is capped by
-rate (100000 hashes a second per builder by default), and the process lowers its own scheduling priority by -nice (on
systems that have one), so your node and the GUI come first when the CPU
is busy. On the network itself the sandbox nodes are ordinary peers: no
node is preferred, and the heavier history wins as anywhere else.

The floors default to 12 and 16 bits so building is quick; give
-min-entry-strength "" and -min-layer-strength "" for the series' own.
A status line goes to standard error every -status-every. -dir keeps the
nodes' folders afterwards (a new or empty folder); by default a temporary
folder is used and removed when the sandbox stops.

Flags:
`

// SandboxInfo is what poon sim sandbox prints once its nodes are up.
type SandboxInfo struct {
	Series     simSeries     `json:"series"`
	SeriesFile string        `json:"series_file"`
	Dir        string        `json:"dir"`
	Nodes      []SandboxNode `json:"nodes"`
	// Unclaimed are the credits left for the person to claim (-leave).
	Unclaimed []uint64 `json:"unclaimed,omitempty"`
	PayTo     string   `json:"pay_to,omitempty"`
	// Join is a command that sets up a test node following the series
	// with the first sandbox node as its peer; Run starts it.
	Join string `json:"join"`
	Run  string `json:"run"`
}

// SandboxNode is one sandbox node's peer address.
type SandboxNode struct {
	Node    int    `json:"node"`
	P2P     string `json:"p2p"`
	Builder bool   `json:"builder,omitempty"`
}

func sandboxCmd(args []string, out io.Writer) error {
	fs := newFlagSet("sim sandbox", out)
	setUsage(fs, out, sandboxUsage)
	nodes := fs.Int("nodes", 6, "sandbox nodes to run (2 to 64)")
	builders := fs.Int("builders", 0, "sandbox nodes that build and add layers (0: half the nodes)")
	rate := fs.Uint64("rate", 100000, "hashes a second each builder may use at most (0: as fast as one thread goes)")
	payEvery := fs.Duration("pay-every", 2*time.Second, "one payment between sandbox keys every this long")
	payTo := fs.String("pay-to", "", "an address of yours (hex) on the series that some payments go to")
	payToEvery := fs.Int("pay-to-every", 5, "with -pay-to, one payment in this many goes to it")
	leave := fs.Uint64("leave", 4, "leave the last this many credits of the pools used unclaimed, for you to claim (at most half of them)")
	killEvery := fs.Duration("kill-every", 0, "stop a sandbox node every this long (0: never)")
	down := fs.Duration("down", 5*time.Second, "how long a stopped node stays down before it starts again from its data")
	junk := fs.Int("junk", 0, "strangers sending junk to random sandbox nodes' peer ports")
	nice := fs.Int("nice", 10, "run at this nice value (lower scheduling priority), so your own node comes first (0: leave it)")
	status := fs.Duration("status-every", 30*time.Second, "print a status line to standard error this often (0: never)")
	seed := fs.Int64("seed", 1, "seed for the sandbox's random choices")
	dir := fs.String("dir", "", "folder for the sandbox nodes' policies and data, kept afterwards (default: a temporary folder, removed)")
	ser := fs.String("series", "default", "the series: default, testnet, testnet-quick, example, or a series file")
	minEntry := fs.String("min-entry-strength", "12", `the entry floor, on a test copy of the series ("": the series' own)`)
	minLayer := fs.String("min-layer-strength", "16", `the layer floor, on a test copy of the series ("": the series' own)`)
	pools := fs.Uint64("pools", 1, "use the series' first this many pools only (0: every pool)")
	stopLimit := fs.Duration("stop-limit", DefaultClusterStopLimit, "how long to wait for a node to stop at the end (1s to 10m)")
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
	if *payEvery <= 0 || *down <= 0 {
		return errors.New("-pay-every and -down must be above 0")
	}
	if *payToEvery < 1 {
		return errors.New("-pay-to-every must be 1 or more")
	}
	if *nice < 0 || *nice > 19 {
		return errors.New("-nice must be from 0 to 19")
	}
	var payAddr *hash.Hash
	if *payTo != "" {
		a, err := hash.Parse(*payTo)
		if err != nil {
			return fmt.Errorf("-pay-to: %w", err)
		}
		payAddr = &a
	}
	s, info, err := resolveSimSeries(*ser, *minEntry, *minLayer, *pools)
	if err != nil {
		return err
	}
	if s, info, err = testCopy(s, info); err != nil {
		return err
	}
	if *nice > 0 {
		if err := lowerPriority(*nice); err != nil {
			fmt.Fprintf(errOf(out), "poon sim sandbox: could not lower the priority (%v); going on at normal priority\n", err)
		}
	}
	root := *dir
	if root == "" {
		if root, err = os.MkdirTemp("", "poon-sandbox-"); err != nil {
			return err
		}
		defer os.RemoveAll(root)
	} else if err := clusterDir(root); err != nil {
		return err
	}
	parent := contextOf(out)
	rep := newClusterReport(info, *nodes, *stopLimit)
	r := &clusterRun{
		ctx: parent, s: s, keys: testutil.NewKeys(s), owner: map[hash.Hash]string{},
		pools: info.Pools, rnd: mrand.New(mrand.NewSource(*seed)), rep: rep, errSeen: map[string]int{},
		stopLimit: *stopLimit,
	}
	r.credits = min(r.pools*s.Params().PoolSize, s.Credits())
	r.tries = uint64(1) << min(s.MinLayerStrength()+2, 40)
	info.Tries = r.tries
	for i := 0; i < 2**nodes; i++ {
		l := fmt.Sprintf("h%d", i)
		r.labels = append(r.labels, l)
		r.owner[r.keys.Addr(l)] = l
	}
	if err := r.setUp(root, *nodes); err != nil {
		return err
	}
	for _, n := range r.nodes {
		if err := r.start(n); err != nil {
			r.stopAll()
			return err
		}
	}
	defer r.stopAll()
	r.waitLinked(30 * time.Second)
	keep := min(*leave, r.credits/2) // the sandbox keeps at least half to pay with
	all := r.credits
	r.credits = all - keep // claimAll and payLoop use the claimed credits only
	r.claimAll()

	si := SandboxInfo{Series: info, SeriesFile: root + string(os.PathSeparator) + "series.json", Dir: root}
	step := max(1, *nodes / *builders)
	isBuilder := map[int]bool{}
	for i, b := 0, 0; i < *nodes && b < *builders; i, b = i+step, b+1 {
		isBuilder[i] = true
	}
	for _, n := range r.nodes {
		si.Nodes = append(si.Nodes, SandboxNode{Node: n.id, P2P: n.p2p, Builder: isBuilder[n.id]})
	}
	for m := all - keep; m < all; m++ {
		si.Unclaimed = append(si.Unclaimed, m)
	}
	if payAddr != nil {
		si.PayTo = payAddr.String()
	}
	// Three peers, so the joined node keeps one when a sandbox node is
	// down: it finds no others on its own (ORANGE-056).
	si.Join = "poon init -testnet -series " + si.SeriesFile
	for _, n := range r.nodes[:min(3, len(r.nodes))] {
		si.Join += " -peer " + n.p2p
	}
	si.Join += " -root YOUR_FOLDER"
	if s.Params().MaxWitness == series.NoLimit {
		si.Join += " -any-ceiling" // as the sandbox nodes were set up
	}
	si.Run = "poon node -root YOUR_FOLDER -policy testnet"
	if err := writeJSON(out, si); err != nil {
		return err
	}

	var wg sync.WaitGroup
	for i := range isBuilder {
		wg.Add(1)
		go func(n *clusterNode) { defer wg.Done(); r.buildPaced(parent, n, *rate) }(r.nodes[i])
	}
	wg.Add(1)
	go func() { defer wg.Done(); r.sandboxPay(parent, *payEvery, payAddr, *payToEvery) }()
	if *killEvery > 0 {
		wg.Add(1)
		go func() { defer wg.Done(); r.killLoop(parent, *killEvery, *down) }()
	}
	for j := 0; j < *junk; j++ {
		wg.Add(1)
		go func() { defer wg.Done(); r.junkLoop(parent) }()
	}
	if *status > 0 {
		wg.Add(1)
		go func() { defer wg.Done(); r.statusLoop(parent, *status, errOf(out)) }()
	}
	wg.Wait()
	fmt.Fprintln(errOf(out), "poon sim sandbox: stopping the nodes")
	return nil
}

// buildPaced is build with each builder held to rate hashes a second (0:
// unbounded): after each piece of work it waits out what the work would
// have taken at that rate.
func (r *clusterRun) buildPaced(ctx context.Context, n *clusterNode, rate uint64) {
	for ctx.Err() == nil {
		began := time.Now()
		if n.client() != nil {
			r.buildOnce(ctx, n)
		}
		wait := 200 * time.Millisecond
		if rate > 0 {
			// One leveled layer per pool.
			budget := time.Duration(float64(r.tries*r.pools) / float64(rate) * float64(time.Second))
			wait = max(wait, budget-time.Since(began))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// sandboxPay is payLoop with one payment in every toEvery, when to is
// set, paying part of a holding to that address and the rest back.
func (r *clusterRun) sandboxPay(ctx context.Context, every time.Duration, to *hash.Hash, toEvery int) {
	if to == nil {
		r.payLoop(ctx, every)
		return
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	count := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		count++
		if count%toEvery != 0 {
			r.payOnce()
			continue
		}
		r.payToOnce(*to)
	}
}

// payToOnce pays part of a random sandbox holding to addr, with the
// rest back to its holder.
func (r *clusterRun) payToOnce(addr hash.Hash) {
	n := r.upNode()
	if n == nil || r.credits == 0 {
		return
	}
	cl := n.client()
	if cl == nil {
		return
	}
	serial := uint64(r.intn(int(r.credits)))
	// From the credit path the sandbox builds, as payOnce (D510).
	hs, err := r.holdings(cl, serial)
	if err != nil || len(hs) == 0 {
		return
	}
	h := hs[r.intn(len(hs))]
	from, ok := r.owner[h.Address]
	if !ok || h.Amount < 2 {
		return
	}
	part := 1 + uint64(r.intn(int(min(h.Amount/10+1, 1<<30))))
	t := &tx.Tx{Credit: r.s.Credit(serial),
		Inputs:  []tx.Input{{TID: h.TID, Index: h.Index}},
		Outputs: []tx.Output{{Address: addr, Amount: part}, {Address: h.Address, Amount: h.Amount - part}}}
	tid := t.TID(r.s.Hash())
	t.Witnesses = []policy.Witness{policy.SingleKeyWitness(r.keys.Get(from).Signer, tid)}
	if _, err := cl.SubmitTx(t); err != nil {
		r.count(func(c *ClusterReport) { c.Refused++ })
		return
	}
	r.count(func(c *ClusterReport) { c.Sent++ })
}

// statusLoop prints one line about the sandbox every period.
func (r *clusterRun) statusLoop(ctx context.Context, every time.Duration, w io.Writer) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	start := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		up := 0
		for _, n := range r.nodes {
			if n.client() != nil {
				up++
			}
		}
		height := -1
		if n := r.upNode(); n != nil {
			if ph, err := n.client().PoolHistory(r.s.ID(), 0, rpc.PoolHistoryQuery{Limit: 1}); err == nil {
				height = int(ph.Height)
			}
		}
		r.mu.Lock()
		c := *r.rep
		r.mu.Unlock()
		fmt.Fprintf(w, "poon sim sandbox: %s up, %d/%d nodes, pool 0 height %d, %d payments sent (%d refused), %d credit entries, %d pool entries, %d leveled layers, %d kills\n",
			time.Since(start).Round(time.Second), up, len(r.nodes), height, c.Sent, c.Refused, c.CreditEntries, c.PoolEntries, c.LeveledLayers, c.Kills)
	}
}
