package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/brand"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/daemon"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/logging"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// DefaultPolicyName is the node policy used when none is named or current.
const DefaultPolicyName = "default"

// defaultRoot is where node policies live: $POON_HOME, or ~/.poon.
func defaultRoot() string {
	if r := os.Getenv(brand.EnvPrefix + "HOME"); r != "" {
		return r
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return brand.DataDir
	}
	return filepath.Join(home, brand.DataDir)
}

// where holds the flags that pick a data directory.
type where struct {
	root, name, dir *string
}

func addWhere(fs *flag.FlagSet) *where {
	return &where{
		root: fs.String("root", defaultRoot(), "directory holding the node policies ($POON_HOME)"),
		name: fs.String("policy", "", "node policy name (default: the current one, else \"default\")"),
		dir:  fs.String("dir", "", "use this data directory directly instead of -root and -policy"),
	}
}

func (w *where) manager() nodepolicy.Manager { return nodepolicy.Manager{Root: *w.root} }

func (w *where) policyName() string {
	if *w.name != "" {
		return *w.name
	}
	if cur, err := w.manager().Current(); err == nil {
		return cur
	}
	return DefaultPolicyName
}

func (w *where) resolve() string {
	if *w.dir != "" {
		return *w.dir
	}
	return w.manager().Dir(w.policyName())
}

type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

// testnetPolicy is the node policy poon init -testnet writes when no
// -policy or -dir is given, so a test node never replaces a real one.
const testnetPolicy = "testnet"

// initCmd writes a new node policy and makes it current.
func initCmd(args []string, out io.Writer) error {
	fs := newFlagSet("init", out)
	w := addWhere(fs)
	var files stringList
	fs.Var(&files, "series", "series parameters JSON file to know and follow (repeatable)")
	example := fs.Bool("example", false, "know and follow the worked example's series")
	reserve := fs.Bool("default-series", false, "know and follow the built-in default series (what init does when given no series, D170)")
	noSeries := fs.Bool("no-series", false, "follow no series, not even the built-in default series")
	testnet := fs.Bool("testnet", false, "a test node: follow the built-in testnet series (the default series' rules as a test series, whose coins are worth nothing) instead of the default series, with its own ports ("+nodepolicy.TestnetListen+", "+nodepolicy.TestnetP2PListen+") and, unless -policy or -dir is given, its own node policy named "+testnetPolicy+" (D219, D221)")
	quick := fs.Bool("quick", false, "with -testnet: also follow the quick testnet series, a test series with low floors and every key algorithm, for fast experiments (D221)")
	anyCeiling := fs.Bool("any-ceiling", false, "accept a -series file whose witness ceiling is not set or above 4 MiB (D170)")
	listen := fs.String("listen", "", "RPC listen address (default "+nodepolicy.DefaultListen+"; \"off\" to disable)")
	p2pListen := fs.String("p2p", "", "address for peers (default "+nodepolicy.DefaultP2PListen+"; \"off\" to accept none)")
	var peerList stringList
	fs.Var(&peerList, "peer", "host:port of a peer to stay connected to (repeatable)")
	var registries stringList
	fs.Var(&registries, "registry", "address registry URL or file to find first peers from (repeatable)")
	advertise := fs.String("advertise", "", "host:port peers should connect to (default: none, so the node is not offered as a contact)")
	portMap := fs.String("port-map", "", "ask the router to forward the peer port: auto, pcp, natpmp or upnp (default off). The router's address is offered to peers once a dial to it reaches this node; peers then learn this network's public address (docs/running-a-node.md)")
	force := fs.Bool("force", false, "replace the settings of an existing node policy (its data is kept)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	// keepCurrent: an implicit testnet policy next to another node's
	// current policy is written but not made current, so a plain poon
	// node still starts that node (RED-135).
	keepCurrent := ""
	if *testnet && *w.name == "" && *w.dir == "" {
		if cur, err := w.manager().Current(); err == nil && cur != testnetPolicy {
			if _, err := os.Stat(filepath.Join(w.manager().Dir(cur), nodepolicy.FileName)); err == nil {
				keepCurrent = cur
			}
		}
	}
	if *quick && !*testnet {
		return errors.New("-quick goes with -testnet: it adds the quick testnet series to a test node")
	}
	if *testnet {
		if *reserve || *noSeries {
			return errors.New("-testnet follows the testnet series instead of the default series; it goes with no -default-series or -no-series")
		}
		if *w.name == "" && *w.dir == "" {
			*w.name = testnetPolicy
		}
		if *listen == "" {
			*listen = nodepolicy.TestnetListen
		}
		if *p2pListen == "" {
			*p2pListen = nodepolicy.TestnetP2PListen
		}
	}
	redirected := false
	if !*testnet && *w.name == "" && *w.dir == "" && w.policyName() == testnetPolicy {
		if *force {
			// -force here would replace the real node's settings while the
			// user meant the test node's: replacing them must be typed
			// (RED-138).
			return fmt.Errorf("the current node policy is %q (a test node), so a plain init writes %q instead; -force would replace that node's settings: give -policy %s -force to replace them, or -testnet -force for the test node", testnetPolicy, DefaultPolicyName, DefaultPolicyName)
		}
		redirected = true
		// After poon init -testnet the current policy is the test node's.
		// A plain init sets up the real node, so it writes the default
		// policy rather than refuse, or with -force replace, the test
		// node's settings with the default series (GREEN-069).
		*w.name = DefaultPolicyName
	}
	p := nodepolicy.Default()
	// The ports go into node.json, so a later release that moves a default
	// never moves a node set up before it (W-7, D187).
	p.RPC.Listen, p.P2P.Listen = *listen, *p2pListen
	if p.RPC.Listen == "" {
		p.RPC.Listen = nodepolicy.DefaultListen
	}
	if p.P2P.Listen == "" {
		p.P2P.Listen = nodepolicy.DefaultP2PListen
	}
	p.P2P.Peers = peerList
	p.P2P.Registries = registries
	p.P2P.Advertise = *advertise
	p.P2P.PortMap = *portMap
	if *noSeries && (*example || *reserve || len(files) > 0) {
		return errors.New("-no-series goes with no -series, -example or -default-series")
	}
	var infos []nodepolicy.SeriesInfo
	switch {
	case *testnet:
		infos = append(infos, nodepolicy.SeriesInfo{Params: series.Testnet()})
		if *quick {
			infos = append(infos, nodepolicy.SeriesInfo{Params: series.QuickTestnet()})
		}
	case *reserve || (!*noSeries && !*example && len(files) == 0):
		infos = append(infos, nodepolicy.SeriesInfo{Params: series.Reserve()})
	}
	if *example {
		if *testnet {
			return errors.New("-example is not a test series, so a test node does not follow it (RED-140)")
		}
		infos = append(infos, nodepolicy.SeriesInfo{Params: testutil.ExampleParams()})
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		si, err := readSeriesInfo(b)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		if err := checkCeiling(si.Params.MaxWitness, *anyCeiling); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		if *testnet && !si.Params.Test {
			// A test node on the test ports does not follow, or offer to
			// test peers, a series meant for real use (RED-140).
			return fmt.Errorf("%s: not a test series, so -testnet does not follow it (make one with poon series new -testnet)", f)
		}
		infos = append(infos, si)
	}
	for _, si := range infos {
		s, err := series.New(si.Params)
		if err != nil {
			return err
		}
		id := s.ID()
		p.Series = append(p.Series, si)
		p.Follow = append(p.Follow, nodepolicy.Follow{Series: &id})
	}
	path := filepath.Join(w.resolve(), nodepolicy.FileName)
	if _, err := os.Stat(path); err == nil && !*force {
		return fmt.Errorf("%s exists; use -force to replace its settings", path)
	} else if err == nil && *testnet {
		// Every name, the testnet one too: it may hold a real series
		// (RED-140). A testnet reset still passes, as the old testnet
		// series is a test series.
		if err := testnetOnto(path); err != nil {
			return err
		}
	}
	replaced := ""
	backup := func() error {
		var err error
		replaced, err = keepOld(path)
		return err
	}
	if *w.dir != "" {
		// Not behind a running node, nor while another command writes
		// (RED-030, D136).
		unlock, err := lockPolicy(w.resolve(), "node policy", nil)
		if err != nil {
			return err
		}
		defer unlock()
		if err := backup(); err != nil {
			return err
		}
		if err := nodepolicy.Save(path, p); err != nil {
			return err
		}
	} else {
		m, name := w.manager(), w.policyName()
		if err := backup(); err != nil {
			return err
		}
		if err := m.Save(name, p); err != nil {
			return err
		}
		if keepCurrent == "" {
			if err := m.Use(name); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(out, "wrote %s (%d series)\n", path, len(p.Series))
	if replaced != "" {
		fmt.Fprintln(out, replaced)
	}
	if redirected {
		fmt.Fprintf(out, "the current node policy was %q (a test node), so this init wrote %q and made it current; the test node's policy is unchanged\n", testnetPolicy, DefaultPolicyName)
	}
	if keepCurrent != "" {
		fmt.Fprintf(out, "the current node policy is still %q, so poon node starts that node; run the test node with: poon node -policy %s\n", keepCurrent, w.policyName())
	}
	for _, si := range infos {
		if s, err := series.New(si.Params); err == nil && series.IsReserve(s.ID()) {
			fmt.Fprintf(out, "following series %s, the built-in default series\n", s.ID())
		} else if err == nil && series.IsTestnet(s.ID()) {
			fmt.Fprintf(out, "following series %s, the built-in testnet series (the default series' rules as a test series): its coins are worth nothing (RPC %s, peers %s)\n", s.ID(), p.RPC.Listen, p.P2P.Listen)
		} else if err == nil && series.IsQuickTestnet(s.ID()) {
			fmt.Fprintf(out, "following series %s, the built-in quick testnet series (low floors, every key algorithm): its coins are worth nothing\n", s.ID())
		} else if err == nil {
			// Any other series (a file, the example): print its id too,
			// which commands take as -series when the policy lists more
			// than one (GREEN-070).
			kind := "a series"
			if s.Params().Test {
				kind = "a test series"
			}
			hint := ""
			if len(infos) > 1 {
				hint = fmt.Sprintf(" (give -series %s on commands)", s.ID().String()[:8])
			}
			fmt.Fprintf(out, "following series %s, %s%s\n", s.ID(), kind, hint)
		}
		if s, err := series.New(si.Params); err == nil && s.Batches() == 0 {
			fmt.Fprintf(out, "note: series %s has no batch yet: %s\n", s.ID().Short(), batchNote)
		}
	}
	return nil
}

// testnetOnto refuses -testnet -force onto an existing node policy, other
// than the one named testnet, that is not a test node's: one that follows
// or knows a series that is not a test series (Params.Test, D221), or
// that does not load, so it cannot be told. Replacing it
// would drop its series, peers, registries and limits with no copy, and
// a real node restarted under that name would be a test node (RED-136).
func testnetOnto(path string) error {
	old, err := nodepolicy.Load(path)
	if err != nil {
		return fmt.Errorf("%s exists and does not load, so -testnet will not replace it (give another -policy, or remove it first): %w", path, err)
	}
	tests := map[hash.Hash]bool{}
	for _, si := range old.Series {
		s, err := series.New(si.Params)
		if err != nil || !si.Params.Test {
			return testnetRefusal(path)
		}
		tests[s.ID()] = true
	}
	for _, f := range old.Follow {
		if f.Issuer != nil || (f.Series != nil && !tests[*f.Series]) {
			return testnetRefusal(path)
		}
	}
	if len(old.Issuers.Accept) > 0 {
		// Accepted issuers are a real node's choice (RED-139).
		return fmt.Errorf("%s accepts %d issuers; -testnet does not replace it, even with -force (give another -policy, or remove it first)", path, len(old.Issuers.Accept))
	}
	return nil
}

// keepOld copies the node policy init -force is about to replace to
// node.json.bak beside it, or the next free node.json.bak.N, readable by
// the owner only, and returns a line naming what is replaced and where the
// copy is; "" when there is no file (RED-139, RED-144).
func keepOld(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	bak, err := writeBackup(path, b)
	if err != nil {
		return "", fmt.Errorf("keeping the old settings: %w", err)
	}
	what := "settings that do not load"
	if old, err := nodepolicy.Load(path); err == nil {
		what = fmt.Sprintf("%d series, %d peers, %d registries, %d accepted issuers", len(old.Series), len(old.P2P.Peers), len(old.P2P.Registries), len(old.Issuers.Accept))
	}
	return fmt.Sprintf("replaced the old settings (%s); they are kept in %s (give peers, registries and -series again to keep them)", what, bak), nil
}

// maxBackups is how many copies of a node policy init -force keeps:
// node.json.bak, then node.json.bak.1 and up.
const maxBackups = 100

// writeBackup writes b to the first of path.bak, path.bak.1, ... that does
// not exist, owner-only, and returns its name (RED-144). An existing file
// is never overwritten, and a symlink or anything else already at a name
// counts as taken: O_EXCL creates only a new file and does not follow a
// link.
func writeBackup(path string, b []byte) (string, error) {
	for i := 0; i < maxBackups; i++ {
		bak := path + ".bak"
		if i > 0 {
			bak += "." + strconv.Itoa(i)
		}
		f, err := os.OpenFile(bak, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		} else if err != nil {
			return "", err
		}
		_, err = f.Write(b)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(bak)
			return "", err
		}
		return bak, nil
	}
	return "", fmt.Errorf("%s.bak and %d more copies already exist; remove the ones you do not need", path, maxBackups-1)
}

func testnetRefusal(path string) error {
	return fmt.Errorf("%s is a node policy for a series that is not a test series; -testnet does not replace it, even with -force (give another -policy, or remove it first)", path)
}

// signedSeries is what poon series sign prints: a series with its issuer
// witness, which poon init -series also takes.
type signedSeries struct {
	ID            string        `json:"series_id,omitempty"`
	Params        series.Params `json:"params"`
	IssuerWitness string        `json:"issuer_witness"`
}

// readSeriesInfo reads a series file for poon init -series: a series' params
// as poon series new prints them, or a signed series as poon series sign
// prints it, whose witness is checked here.
func readSeriesInfo(b []byte) (nodepolicy.SeriesInfo, error) {
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		return nodepolicy.SeriesInfo{}, err
	}
	if _, signed := keys["params"]; !signed {
		var sp series.Params
		err := json.Unmarshal(b, &sp)
		return nodepolicy.SeriesInfo{Params: sp}, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var ss signedSeries
	if err := dec.Decode(&ss); err != nil {
		return nodepolicy.SeriesInfo{}, err
	}
	s, err := series.New(ss.Params)
	if err != nil {
		return nodepolicy.SeriesInfo{}, err
	}
	if ss.ID != "" && ss.ID != s.ID().String() {
		return nodepolicy.SeriesInfo{}, fmt.Errorf("series_id %q is not the id of its params (%s)", ss.ID, s.ID())
	}
	w, err := nodepolicy.DecodeWitness(ss.IssuerWitness)
	if err == nil {
		err = s.CheckIssuer(w)
	}
	if err != nil {
		return nodepolicy.SeriesInfo{}, fmt.Errorf("issuer witness: %w", err)
	}
	return nodepolicy.SeriesInfo{Params: ss.Params, IssuerWitness: ss.IssuerWitness}, nil
}

// waitingHint follows a credit that waits for its batch's release: what
// releases it at this node (GREEN-050).
const waitingHint = "; once the issuer publishes that batch's release, peers pass it on, or give it to the node with poon batch add FILE (poon series followed shows the batches held here)"

// batchNote says what a series with no batch yet needs before the node
// can follow its credits.
const batchNote = "its credits exist once the issuer releases batch 0; give the node releases with poon batch add"

// nodeCmd runs the node until interrupted.
func nodeCmd(args []string, out io.Writer) error {
	fs := newFlagSet("node", out)
	w := addWhere(fs)
	level := fs.String("log-level", "", "debug, info, warn or error (default: the node policy's log.level, else info)")
	format := fs.String("log-format", "", "plain, text or json (default: the node policy's log.format, else plain)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := logging.Check(*level, *format); err != nil {
		return err
	}
	return runNode(contextOf(out), w.resolve(), out, nil, daemon.Options{LogLevel: *level, LogFormat: *format})
}

// runNode runs the node in dir with pkg/daemon until ctx is done,
// reloading its node policy on SIGHUP. ready, if set, is called once the
// RPC first accepts connections.
func runNode(ctx context.Context, dir string, out io.Writer, ready func(string), opt daemon.Options) error {
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	defer signal.Stop(hup)
	reload := make(chan struct{})
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		for {
			select {
			case <-hup:
				select {
				case reload <- struct{}{}:
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	var once sync.Once
	opt.Log, opt.Reload = out, reload
	opt.Ready = func(addr string) {
		if ready != nil {
			once.Do(func() { ready(addr) })
		}
	}
	return daemon.Run(ctx, dir, opt)
}

// poolFlags pick a pool by its index or by a credit in it, so commands
// about pools take the -serial that claim and pay take (GREEN-009).
type poolFlags struct {
	pool, serial *uint64
}

func addPool(fs *flag.FlagSet) *poolFlags {
	return &poolFlags{
		pool:   fs.Uint64("pool", 0, "pool index"),
		serial: fs.Uint64("serial", 0, "a credit's serial, for the pool holding it (instead of -pool)"),
	}
}

// resolve returns the pool the flags name in s.
func (p *poolFlags) resolve(fs *flag.FlagSet, s *series.Series) (uint64, error) {
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if !set["serial"] {
		return *p.pool, nil
	}
	if err := tx.CheckCredit(s, s.Credit(*p.serial)); errors.Is(err, tx.ErrWaiting) {
		return 0, fmt.Errorf("-serial %d: %w%s", *p.serial, err, waitingHint)
	} else if err != nil {
		return 0, fmt.Errorf("-serial %d: the series has %d credits", *p.serial, s.Credits())
	}
	k := s.PoolOf(*p.serial)
	if set["pool"] && *p.pool != k {
		return 0, fmt.Errorf("-serial %d is in pool %d, not -pool %d", *p.serial, k, *p.pool)
	}
	return k, nil
}

// clientFlags are the flags shared by commands that talk to a running node.
type clientFlags struct {
	w      *where
	series *string
}

func addClient(fs *flag.FlagSet) *clientFlags {
	return addClientSeries(fs, "series id (default: the only followed series)")
}

// addClientSeries is addClient with -series described by usage, for a
// command whose default is not the only followed series (GREEN-042).
func addClientSeries(fs *flag.FlagSet, usage string) *clientFlags {
	return &clientFlags{w: addWhere(fs), series: fs.String("series", "", usage)}
}

func (c *clientFlags) dial(out io.Writer) (*rpc.Client, error) { return dialNode(out, c.w.resolve()) }

// seriesOf returns the chosen series, as the node knows it.
func (c *clientFlags) seriesOf(cl *rpc.Client) (*series.Series, error) {
	known, err := cl.Series()
	if err != nil {
		return nil, err
	}
	var pick *rpc.SeriesInfo
	switch {
	case *c.series != "":
		id, err := hash.Parse(*c.series)
		if err != nil {
			return nil, fmt.Errorf("-series: %w", err)
		}
		for i := range known {
			if known[i].ID == id {
				pick = &known[i]
			}
		}
		if pick == nil {
			return nil, fmt.Errorf("the node does not follow series %s", id.Short())
		}
	case len(known) == 1:
		pick = &known[0]
	default:
		ids := make([]hash.Hash, len(known))
		for i := range known {
			ids[i] = known[i].ID
		}
		return nil, fmt.Errorf("the node follows %d series; name one with %s", len(known), seriesChoices(ids))
	}
	s, err := series.New(pick.Params)
	if err == nil && pick.Batches != nil {
		// The node's releases, checked here too, so this copy of the
		// series knows the batches the node does.
		for _, r := range pick.Batches.Releases {
			if _, rerr := s.AddRelease(r); rerr != nil {
				return nil, fmt.Errorf("the node's release of batch %d of series %s: %w", r.Batch.Serial, s.ID().Short(), rerr)
			}
		}
	}
	return s, err
}

func statusCmd(args []string, out io.Writer) error {
	fs := newFlagSet("status", out)
	c := addClient(fs)
	o := addOutput(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := o.check(); err != nil {
		return err
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	st, err := cl.Status()
	if err != nil {
		return err
	}
	return o.write(out, st)
}

// errSeedFlag refuses a seed on the command line, where other users of
// the machine can read it in the process list and it stays in the shell's
// history (RED-005, decision D98).
var errSeedFlag = errors.New("-seed is not accepted: other users can read the command line; set POON_SEED or use -seed-file")

// seedFlags say where a command reads a key's seed: $POON_SEED, or a file
// (-seed-file, "-" for standard input), never the command line.
type seedFlags struct {
	file, flag *string
	// alg is the key's algorithm, as poon keygen -alg makes it; nil (keygen,
	// which has its own -alg) is Ed25519. The same seed makes a different
	// key, and so a different address, under each algorithm (GREEN-051).
	alg *string
	// within is the series the key is for, whose key options -alg picks
	// from (D217); set says it was set (nil is a series not known here).
	within *series.Series
	set    bool
	// seed is what signer last read, so a hint can try it under other
	// algorithms without asking for it again.
	seed []byte
	// what names the value in a prompt and an error: "seed" when empty,
	// "key" for a private key read with -raw (GUI-032).
	what string
}

// name is what f reads, for prompts and errors.
func (f *seedFlags) name() string {
	if f.what == "" {
		return "seed"
	}
	return f.what
}

func addSeed(fs *flag.FlagSet, use string) *seedFlags {
	return &seedFlags{
		file: fs.String("seed-file", "", "file holding "+use+" in hex, - for standard input (or set POON_SEED)"),
		flag: fs.String("seed", "", "not accepted: use POON_SEED or -seed-file"),
		alg:  fs.String("alg", "", algHelp+" (as given to poon keygen -alg)"),
	}
}

// read returns the seed in hex, or "" when none is given.
func (f *seedFlags) read(out io.Writer, env bool) (string, error) {
	if *f.flag != "" {
		return "", errSeedFlag
	}
	switch {
	case *f.file == "-":
		if s, ok := out.(*stdio); ok && s.secret != nil {
			v, err := s.secret(f.name() + ": ")
			return strings.TrimSpace(v), err
		}
		line, err := inputOf(out).ReadString('\n')
		if err != nil && (err != io.EOF || line == "") {
			return "", fmt.Errorf("no %s on standard input", f.name())
		}
		return strings.TrimSpace(line), nil
	case *f.file != "":
		b, err := os.ReadFile(*f.file)
		if err != nil {
			// Never the path or the error's text: in a form, a key pasted
			// where its file's path goes would be printed back (GUI-032).
			return "", f.readErr(err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	if v, ok := os.LookupEnv(brand.EnvPrefix + "SEED"); ok && env {
		return strings.TrimSpace(v), nil
	}
	return "", nil
}

// readErr says why f's file could not be read, without its path.
func (f *seedFlags) readErr(err error) error {
	why := "could not be read"
	switch {
	case errors.Is(err, fs.ErrNotExist):
		why = "does not exist"
	case errors.Is(err, fs.ErrPermission):
		why = "cannot be read (permission denied)"
	}
	return fmt.Errorf("the %s file %s; give the path of a file holding the %s in hex, never the %s itself", f.name(), why, f.name(), f.name())
}

// forSeries sets the series the key is for and answers -alg list and
// -alg info (algQuery): done says one of them was asked and answered.
func (f *seedFlags) forSeries(out io.Writer, s *series.Series, args []string) (done bool, err error) {
	f.within, f.set = s, true
	if f.alg == nil {
		return false, nil
	}
	return algQuery(out, *f.alg, args, s)
}

// signer reads the seed and returns its key, of the algorithm -alg picks
// from the series' key options (D217), before the seed is read.
func (f *seedFlags) signer(out io.Writer) (policy.Signer, error) {
	alg := policy.AlgEd25519
	if f.alg != nil {
		s := f.within
		if !f.set {
			var err error
			if s, err = keySeries(nil, ""); err != nil {
				return nil, fmt.Errorf("-alg: %w", err)
			}
		}
		a, err := pickSeedAlg(*f.alg, s) // a seed given: RED-132
		if err != nil {
			return nil, fmt.Errorf("-alg: %w", err)
		}
		alg = a
	}
	seedHex, err := f.read(out, true)
	if err != nil {
		return nil, err
	}
	if seedHex == "" {
		return nil, errors.New("no seed: set POON_SEED or use -seed-file (see poon keygen)")
	}
	seed, err := hex.DecodeString(seedHex)
	if err != nil || len(seed) != 32 {
		return nil, fmt.Errorf("the seed must be 64 hex digits (see poon keygen)")
	}
	f.seed = seed
	return policy.NewSigner(alg, seed)
}

// algName is a key algorithm's name, or its number when unknown here.
func algName(a policy.AlgID) string {
	if k, ok := policy.Default().Alg(a); ok {
		return k.Name()
	}
	return fmt.Sprint(uint32(a))
}

// checkKeyAlg refuses, before anything is signed or sent, a key whose
// algorithm the series does not allow: the node would refuse the
// transaction anyway, as "key algorithm not allowed by the series", with
// no word of which ones it allows (GREEN-051).
func checkKeyAlg(s *series.Series, signer policy.Signer) error {
	if s.AllowsKeyAlg(signer.Alg()) {
		return nil
	}
	var names []string
	for _, a := range s.Params().KeyAlgs {
		names = append(names, algName(a))
	}
	return fmt.Errorf("series %s allows the key algorithms %s, not this key's %s (-alg)", s.ID().Short(), strings.Join(names, ", "), algName(signer.Alg()))
}

// claimCmd claims a whole credit for a key's 1-of-1 address and submits it.
func claimCmd(args []string, out io.Writer) error {
	fs := newFlagSet("claim", out)
	c := addClient(fs)
	seed := addSeed(fs, "the claiming key's seed")
	serial := fs.Uint64("serial", 0, "the credit's serial")
	parent := fs.String("parent", "", "build a rival claim instead of submitting it (D522): a credit entry holding the claim on the credit's root, and a pool entry naming it on this parent: a pool entry hash, root (the pool root), or before-claim (the parent of the selected pool entry that names the credit's claim now); it is pushed to peers and passed on, and is selected once heavier (add weight with -work, then poon work -pool K -level pool-entry -target HASH)")
	tries := fs.Uint64("max-tries", 0, "with -parent: nonces to try when the series sets a minimum entry strength (0: the node's limit)")
	work := addWork(fs, "with -parent: then add the strongest layer found in this many nonces, or auto (on the pool entry built)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := refuseEmptyFlag(fs, "parent"); err != nil {
		return err
	}
	if *parent == "" && (*tries != 0 || work.set) {
		return errors.New("-max-tries and -work go with -parent; a claim submitted to the pending pool is built with poon build")
	}
	ks, err := keySeriesFor(c.w, *c.series, *seed.alg)
	if err != nil {
		return err
	}
	if done, err := seed.forSeries(out, ks, fs.Args()); done {
		return err
	}
	signer, err := seed.signer(out)
	if err != nil {
		return err
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	if err := tx.CheckCredit(s, s.Credit(*serial)); errors.Is(err, tx.ErrWaiting) {
		return fmt.Errorf("serial %d: %w%s", *serial, err, waitingHint)
	} else if err != nil {
		return fmt.Errorf("serial %d: %w", *serial, err)
	}
	if err := checkKeyAlg(s, signer); err != nil {
		return err
	}
	nWork, err := work.tries(s)
	if err != nil {
		return err
	}
	addr := s.Address(policy.SingleKey(signer.Alg(), signer.Public()))
	if err := closedClaim(s, *serial, addr); err != nil {
		return err
	}
	t := &tx.Tx{Credit: s.Credit(*serial), Outputs: []tx.Output{{Address: addr, Amount: s.Params().Supply}}}
	t.Witnesses = []policy.Witness{policy.SingleKeyWitness(signer, t.TID(s.Hash()))}
	if *parent != "" {
		ref := rpc.PoolRef{Series: s.ID(), Pool: s.PoolOf(*serial)}
		return claimOnParent(out, cl, ref, *serial, *parent, t, *tries, nWork)
	}
	r, err := cl.SubmitTx(t)
	if err != nil {
		return err
	}
	return writeJSON(out, r)
}

// claimOnParent is poon claim -parent on the credit path (S9-28, D522): a
// rival claim, the credit entry holding claim t on the credit's root and
// the pool entry naming it on parent, built by /v1/build with previous
// and txs; with work, a layer at the pool-entry level on that pool entry.
func claimOnParent(out io.Writer, cl *rpc.Client, ref rpc.PoolRef, serial uint64, spec string, t *tx.Tx, tries, work uint64) error {
	par, err := parentSpec(spec, serial, true)
	if err != nil {
		return err
	}
	r, err := cl.BuildCreditOn(ref, tries, par, []*tx.Tx{t})
	if err != nil {
		if strings.HasPrefix(par, "before-claim:") && strings.Contains(err.Error(), "holds no claim") {
			return fmt.Errorf("%w: a claim still pending, or in a credit entry no pool entry names yet, is not in it (poon pending -credit-path -serial %d shows the pending ones); -parent root builds on the pool root", err, serial)
		}
		return err
	}
	rep := struct {
		rpc.PendingBuildReply
		Layer *rpc.LeveledReply `json:"layer,omitempty"`
		Next  string            `json:"next,omitempty"`
	}{PendingBuildReply: r}
	if work > 0 && r.Pool != nil {
		start, err := randomStart()
		if err != nil {
			return err
		}
		l, err := cl.WorkLeveled(rpc.LeveledWorkRequest{Series: ref.Series, Pool: ref.Pool, Level: "pool-entry", Target: r.Pool.Hash, Start: start, Tries: work})
		if err != nil {
			return fmt.Errorf("built pool entry %s, but adding a layer failed: %w (poon work -pool %d -level pool-entry -target %s tries again)", r.Pool.Hash, err, ref.Pool, r.Pool.Hash)
		}
		rep.Layer = &l
	}
	if r.Pool != nil && !r.Pool.Selected && (rep.Layer == nil || !rep.Layer.Switched) {
		rep.Next = fmt.Sprintf("the rival claim is kept as a branch; add weight with poon work -pool %d -level pool-entry -target %s (or -level credit-entry -target %s) until it outweighs the selected history", ref.Pool, r.Pool.Hash, r.Credits[0].Hash)
	}
	return writeJSON(out, rep)
}

// closedClaim refuses a claim of credit serial to addr when the credit's
// batch is closed and addr is not its claim address: a closed batch's
// claims pay its claim address only (G19.3, D370), so poon claim refuses
// before anything is sent (S8-14, D373).
func closedClaim(s *series.Series, serial uint64, addr hash.Hash) error {
	b, ok := s.BatchOfPool(s.PoolOf(serial))
	if !ok || b.Open() || b.ClaimAddress == addr {
		return nil
	}
	return fmt.Errorf("credit %d is in a closed batch, whose claims pay only its claim address %s, and this key's address is %s; claim with that address's key (or poon wallet claim from the wallet holding it)", serial, b.ClaimAddress, addr)
}

// workFlag is build's and claim's -work: a number of nonces, or auto for
// rpc.DefaultWorkTries, sized to the series' layer floor.
type workFlag struct {
	auto bool
	n    uint64
	set  bool
}

func addWork(fs *flag.FlagSet, usage string) *workFlag {
	w := &workFlag{}
	fs.Var(w, "work", usage)
	return w
}

func (w *workFlag) String() string {
	switch {
	case w == nil:
		return ""
	case w.auto:
		return "auto"
	case w.n == 0:
		return ""
	}
	return strconv.FormatUint(w.n, 10)
}

func (w *workFlag) Set(v string) error {
	w.set = true
	if v == "auto" {
		w.auto, w.n = true, 0
		return nil
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return errors.New("a number of nonces, or auto")
	}
	w.auto, w.n = false, n
	return nil
}

// tries resolves -work for s before anything is built. A count too small
// to find a layer at the series' floor even once on average (below
// 2^floor) is refused: layers below the floor are ignored, so the work
// and the entry would carry no weight (GREEN-069, D221).
func (w *workFlag) tries(s *series.Series) (uint64, error) {
	if w.auto {
		return rpc.DefaultWorkTries(s), nil
	}
	most := rpc.WorkTriesFor(s)
	if w.n > most {
		return 0, fmt.Errorf("-work must be at most %d for this series; for more, build, then poon work -entry HASH -for DURATION", most)
	}
	if f := s.MinLayerStrength(); w.n > 0 && f > 0 && f < 64 && uint64(1)<<f <= most && w.n < uint64(1)<<f {
		return 0, fmt.Errorf("-work %d is too few for this series: layers below strength %d are ignored, and finding one takes about %d nonces; give -work auto (%d nonces, about a 98%% chance) or more", w.n, f, uint64(1)<<f, rpc.DefaultWorkTries(s))
	}
	return w.n, nil
}

// parentSpec turns a -parent value into the RPC's form: before-claim
// takes the credit serial the command names.
func parentSpec(spec string, serial uint64, haveSerial bool) (string, error) {
	switch {
	case spec == "before-claim" && !haveSerial:
		return "", errors.New("-parent before-claim needs -serial N, the credit whose claim to build before")
	case spec == "before-claim":
		return fmt.Sprintf("before-claim:%d", serial), nil
	}
	return spec, nil
}

// payCmd pays an amount of one credit from a key's 1-of-1 address, with
// change back to the same address, and submits it.
func payCmd(args []string, out io.Writer) error {
	fs := newFlagSet("pay", out)
	c := addClient(fs)
	seed := addSeed(fs, "the paying key's seed")
	serial := fs.Uint64("serial", 0, "the credit's serial")
	to := fs.String("to", "", "the receiving address")
	amount := fs.Uint64("amount", 0, "units to pay")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ks, err := keySeriesFor(c.w, *c.series, *seed.alg)
	if err != nil {
		return err
	}
	if done, err := seed.forSeries(out, ks, fs.Args()); done {
		return err
	}
	signer, err := seed.signer(out)
	if err != nil {
		return err
	}
	dest, err := hash.Parse(*to)
	if err != nil {
		return fmt.Errorf("-to: %w", err)
	}
	if *amount == 0 {
		return fmt.Errorf("-amount must be at least 1")
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	if err := checkKeyAlg(s, signer); err != nil {
		return err
	}
	self := s.Address(policy.SingleKey(signer.Alg(), signer.Public()))
	hs, err := cl.CreditHoldings(s.ID(), *serial)
	if err != nil {
		return err
	}
	t := &tx.Tx{Credit: s.Credit(*serial)}
	var sum uint64
	for _, h := range hs {
		if h.Address != self || sum >= *amount {
			continue
		}
		t.Inputs = append(t.Inputs, tx.Input{TID: h.TID, Index: h.Index})
		sum += h.Amount
	}
	if sum < *amount {
		serialSet := false
		fs.Visit(func(f *flag.Flag) { serialSet = serialSet || f.Name == "serial" })
		return fmt.Errorf("the key holds %d units of credit %d at the selected tip, fewer than %d%s", sum, *serial, *amount, heldElsewhere(cl, s, self, *serial, serialSet))
	}
	t.Outputs = []tx.Output{{Address: dest, Amount: *amount}}
	if change := sum - *amount; change > 0 {
		if dest == self {
			t.Outputs[0].Amount = sum
		} else {
			t.Outputs = append(t.Outputs, tx.Output{Address: self, Amount: change})
		}
	}
	tid := t.TID(s.Hash())
	for range t.Inputs {
		t.Witnesses = append(t.Witnesses, policy.SingleKeyWitness(signer, tid))
	}
	r, err := cl.SubmitTx(t)
	if err != nil {
		return err
	}
	return writeJSON(out, r)
}

func buildCmd(args []string, out io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "credit":
			return buildCreditCmd(args[1:], out)
		case "pool":
			return buildPoolCmd(args[1:], out)
		}
	}
	fs := newFlagSet("build", out)
	c := addClient(fs)
	pf := addPool(fs)
	tries := fs.Uint64("max-tries", 0, "nonces to try when the series sets a minimum entry strength (0: the node's limit, 16777216)")
	work := addWork(fs, "then add the strongest layer found in this many nonces, or auto: enough for about a 98% chance of a layer at the series' floor")
	// -device and -threads grind -work's layer only: the build grinds each
	// entry for -max-tries nonces on the node (RED-231, D614).
	device := fs.String("device", "", "with -work: the device for the layer (auto, cpu, gpu:0, ...; default: node.json's grind section, else auto)")
	threads := fs.Int("threads", 0, "with -work: threads for the layer (default: every core but one)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !work.set && (flagSet(fs, "device") || flagSet(fs, "threads")) {
		return errors.New("-device and -threads go with -work: they grind its layer, not the build")
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	pool, err := pf.resolve(fs, s)
	if err != nil {
		return err
	}
	ref := rpc.PoolRef{Series: s.ID(), Pool: pool}
	// -work is checked before the entry is built: a refusal after it left
	// the entry built with its hash shown nowhere (the owner's finding 18).
	nWork, err := work.tries(s)
	if err != nil {
		return err
	}
	// The build is on the credit path (D503); -pool-wide and -parent were
	// removed in CO-04 (D613).
	return buildPending(out, cl, s, ref, *tries, nWork, rpc.GrindOptions{Device: *device, Threads: *threads})
}

// buildPending is poon build's default on the credit path (S9-27,
// D503): the credit entries and pool entry /v1/build built, and with
// -work a layer at the pool-entry level on the pool entry.
func buildPending(out io.Writer, cl *rpc.Client, s *series.Series, ref rpc.PoolRef, tries, nWork uint64, o rpc.GrindOptions) error {
	r, err := cl.BuildPending(ref, tries)
	if err != nil {
		return err
	}
	rep := struct {
		rpc.PendingBuildReply
		Layer *rpc.LeveledReply `json:"layer,omitempty"`
		Next  string            `json:"next,omitempty"`
	}{PendingBuildReply: r}
	switch {
	case nWork > 0 && r.Pool != nil:
		start, err := randomStart()
		if err != nil {
			return err
		}
		l, err := cl.WorkLeveled(rpc.LeveledWorkRequest{Series: s.ID(), Pool: ref.Pool, Level: "pool-entry", Target: r.Pool.Hash, Start: start, Tries: nWork, GrindOptions: rpc.GrindOptions{Device: o.Device, Threads: o.Threads}})
		if err != nil {
			return fmt.Errorf("built pool entry %s, but adding a layer failed: %w (poon work -pool %d -level pool-entry -target %s tries again)", r.Pool.Hash, err, ref.Pool, r.Pool.Hash)
		}
		rep.Layer = &l
	case r.Pool == nil:
		rep.Next = fmt.Sprintf("no pool entry yet: the credit entries wait for one; poon build pool -pool %d builds it", ref.Pool)
	case !r.Pool.Selected:
		rep.Next = fmt.Sprintf("the pool entry is not selected yet; add a layer: poon work -pool %d -level pool-entry -target %s, or add -work N to the build", ref.Pool, r.Pool.Hash)
	}
	return writeJSON(out, rep)
}

func workCmd(args []string, out io.Writer) error {
	fs := newFlagSet("work", out)
	c := addClient(fs)
	pf := addPool(fs)
	start := fs.Uint64("start", 0, "first nonce (default: a random one, so a second run on the same entry finds a new layer, not the one it found before)")
	tries := fs.Uint64("tries", 1<<16, "nonces to try (default: 65,536, or 2^(floor+2) for a series whose minimum layer strength needs more; with -for: 0, as many as fit). More than 16,777,216 tries with no -for stop after 4 minutes, about 2^31 tries on 3 threads of SHA-512/256; use a grind job for longer")
	g := addGrindOptions(fs)
	lv := addLeveled(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := lv.check(); err != nil {
		return err
	}
	switch {
	case *lv.level == "":
		*lv.level = "pool-entry" // on the pool's selected tip (D504)
	case *lv.level == engine.LevelBatch && (flagSet(fs, "pool") || flagSet(fs, "serial")):
		return errors.New("a batch layer names no pool: -pool and -serial do not go with -level batch")
	}
	triesSet, startSet := false, false
	fs.Visit(func(f *flag.Flag) {
		triesSet = triesSet || f.Name == "tries"
		startSet = startSet || f.Name == "start"
	})
	if !startSet {
		// From nonce 0 every run on an entry found the same first layer,
		// and the second was refused as already seen (GREEN-067). Half
		// the range, as bounty work starts, so start+tries cannot wrap.
		var b [8]byte
		if _, err := rand.Read(b[:]); err != nil {
			return err
		}
		*start = binary.BigEndian.Uint64(b[:]) >> 1
	}
	if *g.dur != "" && !triesSet {
		*tries = 0
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	if !triesSet && *g.dur == "" {
		// Sized from the series' floor, so the default finds a layer
		// that counts (D168).
		*tries = rpc.DefaultWorkTries(s)
	}
	if *lv.level == engine.LevelBatch {
		// On a batch version, through /v1/work/leveled (D527).
		return workLeveled(out, cl, s, 0, lv, nil, *start, *tries, g.options())
	}
	pool, err := pf.resolve(fs, s)
	if err != nil {
		return err
	}
	var serial *uint64
	if flagSet(fs, "serial") {
		serial = pf.serial
	}
	return workLeveled(out, cl, s, pool, lv, serial, *start, *tries, g.options())
}

// peerCmd acts on one peer of the running node: a timeout, a block, lifting
// them, clearing its records, choosing its tracking template, deleting it.
func peerCmd(args []string, out io.Writer) error {
	const use = "usage: poon peer timeout|block|unblock|clear|template|delete|add|remove|label|connect ADDR [-seconds N] [-range] [-what flags|measures|all] [-template NAME] [-label TEXT] [-keep], or poon peer connect|remove -imported"
	if len(args) == 0 {
		return errors.New(use)
	}
	fs := newFlagSet("peer", out)
	w := addWhere(fs)
	secs := fs.Int("seconds", 0, "timeout or block: how long (0: the policy's length; block -1: until unblocked)")
	rng := fs.Bool("range", false, "block: the address's whole network range")
	what := fs.String("what", "all", "clear: flags, measures or all")
	tpl := fs.String("template", "", "template: the tracking template (empty: its groups and the default)")
	label := fs.String("label", "", "add and label: the owner's own note on the address (label with none clears it)")
	keep := fs.Bool("keep", false, "add: also list it in node.json (p2p.peers), so it is always dialled, even with the node stopped")
	imported := fs.Bool("imported", false, "with no address: connect tries every unlisted address an imported peer file gave; remove forgets them all (RED-058)")
	action := args[0]
	rest, addr := args[1:], ""
	// The address may come before the flags: poon peer add ADDR -label X.
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		addr, rest = rest[0], rest[1:]
	}
	if err := fs.Parse(rest); err != nil {
		return err
	}
	if err := flagsFor(fs, action, map[string][]string{
		"seconds": {"timeout", "block"}, "range": {"block"}, "what": {"clear"}, "template": {"template"},
		"label": {"add", "label"}, "keep": {"add"}, "imported": {"connect", "remove"},
	}); err != nil {
		return err
	}
	if addr == "" && fs.NArg() == 1 {
		addr = fs.Arg(0)
	} else if fs.NArg() != 0 {
		return errors.New(use)
	}
	if (addr == "") != ((action == "connect" || action == "remove") && *imported) {
		return errors.New(use)
	}
	if action == "remove" && *imported {
		return forgetImported(out, w.resolve())
	}
	req := rpc.PeerRequest{Addr: addr, Action: action, Seconds: *secs, Range: *rng, What: *what, Template: *tpl, Label: *label, Keep: *keep, Imported: *imported}
	cl, err := dialNode(out, w.resolve())
	if err == nil {
		var r rpc.PeerReply
		if r, err = cl.Peer(req); err == nil {
			return writeJSON(out, r)
		}
		var re *rpc.Error
		if errors.As(err, &re) {
			return err
		}
	}
	// No node answered: what can be done on the files is (D157).
	r, ok, oerr := peerOffline(w.resolve(), req, err)
	if !ok {
		if action == "add" {
			// Only -keep works with the node stopped; say so (GREEN-046).
			return fmt.Errorf("%w (with the node stopped, add -keep lists the address in node.json)", err)
		}
		return err
	}
	if oerr != nil {
		return oerr
	}
	return writeJSON(out, r)
}

// peerOffline makes a peer action on the data directory's files when no
// node answered: add with -keep lists the address in node.json, remove
// takes it out of node.json and the book, and label labels it in the
// book. It reports whether the action can be made so.
func peerOffline(dir string, req rpc.PeerRequest, nodeErr error) (rpc.PeerReply, bool, error) {
	var out rpc.PeerReply
	switch {
	case req.Action == "add" && req.Keep, req.Action == "remove", req.Action == "label":
	default:
		return out, false, nil
	}
	// Everything is checked before any file changes (GREEN-046): an add
	// used to save node.json and then refuse its label, and to drop a
	// good one without a word.
	if err := peers.CheckLabel(req.Label); err != nil {
		return out, true, err
	}
	unlock, err := lockPolicy(dir, "node policy", nodeErr)
	if err != nil {
		return out, true, err
	}
	defer unlock()
	var book *peers.Book
	if req.Action != "add" || req.Label != "" {
		if book, err = peers.Open(filepath.Join(dir, peers.FileName), peers.Limits{}); err != nil {
			return out, true, err
		}
		if _, held := book.Record(req.Addr); req.Action == "add" && !held {
			return out, true, errors.New("the node is stopped and its peer book does not hold this address, so it cannot take a label yet: add it with -keep alone, then poon peer label ADDR -label TEXT once the node has it; nothing was changed")
		}
	}
	if req.Action != "label" {
		path := filepath.Join(dir, nodepolicy.FileName)
		p, err := nodepolicy.Load(path)
		if err != nil {
			return out, true, err
		}
		if nodepolicy.KeepPeer(&p, req.Addr, req.Action == "add") {
			if err := nodepolicy.Save(path, p); err != nil {
				return out, true, err
			}
			out.Kept = true
		}
	}
	if book == nil {
		return out, true, nil
	}
	if req.Action == "remove" {
		out.Held = book.Delete(req.Addr)
	} else if out.Held, err = book.SetLabel(req.Addr, req.Label); err != nil {
		return out, true, err
	}
	return out, true, book.Save()
}

// trackingCmd shows what the running node's tracker keeps: every tracked
// address's status, or one address's whole record.
func trackingCmd(args []string, out io.Writer) error {
	fs := newFlagSet("tracking", out)
	w := addWhere(fs)
	o := addOutput(fs)
	blocked := fs.Bool("blocked", false, "only the blocked addresses and network ranges")
	timedOut := fs.Bool("timed-out", false, "only the timed-out addresses")
	pos, err := parseMixed(fs, args) // poon tracking ADDR -o table (GREEN-054)
	if err != nil {
		return err
	}
	if err := o.check(); err != nil {
		return err
	}
	if len(pos) > 1 {
		return errors.New("usage: poon tracking [ADDR]")
	}
	cl, err := dialNode(out, w.resolve())
	if err != nil {
		return err
	}
	if len(pos) == 1 {
		r, err := cl.TrackingOf(pos[0])
		if err != nil {
			return err
		}
		return o.write(out, r)
	}
	r, err := cl.Tracking()
	if err != nil {
		return err
	}
	return o.write(out, filterTracking(r, *blocked, *timedOut))
}

// chasesCmd shows whether the running node waits for disk space for an
// item sent in parts (GET /v1/chases).
func chasesCmd(args []string, out io.Writer) error {
	fs := newFlagSet("chases", out)
	w := addWhere(fs)
	o := addOutput(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := o.check(); err != nil {
		return err
	}
	cl, err := dialNode(out, w.resolve())
	if err != nil {
		return err
	}
	r, err := cl.Chases()
	if err != nil {
		return err
	}
	return o.write(out, r)
}

// policyCmd lists, switches, archives, takes out of the archive and deletes
// node policies, and exports and imports them (policyport.go, D149).
func policyCmd(args []string, out io.Writer) error {
	fs := newFlagSet("policy", out)
	root := fs.String("root", defaultRoot(), "directory holding the node policies ($POON_HOME)")
	fresh := fs.Bool("fresh", false, "unarchive: drop the stored data and start from scratch")
	if len(args) == 0 {
		return fmt.Errorf("usage: poon policy list|use|archive|unarchive|delete [-root DIR] [NAME], or poon policy export|import|limits|build")
	}
	sub := args[0]
	switch sub {
	case "export":
		return policyExportCmd(args[1:], out)
	case "import":
		return policyImportCmd(args[1:], out)
	case "limits":
		return policyLimitsCmd(args[1:], out)
	case "build":
		return policyBuildCmd(args[1:], out)
	}
	pos, err := parseMixed(fs, args[1:]) // poon policy use NAME -root DIR (GREEN-054)
	if err != nil {
		return err
	}
	if err := flagsFor(fs, sub, map[string][]string{"fresh": {"unarchive"}}); err != nil {
		return err
	}
	m := nodepolicy.Manager{Root: *root}
	if sub == "list" {
		list, err := m.List()
		if err != nil {
			return err
		}
		for _, e := range list {
			mark := " "
			if e.Current {
				mark = "*"
			}
			state := "saved"
			if e.Archived {
				state = "archived"
			}
			fmt.Fprintf(out, "%s %-20s %s\n", mark, e.Name, state)
		}
		return nil
	}
	if len(pos) != 1 {
		return fmt.Errorf("poon policy %s needs one NAME", sub)
	}
	name := pos[0]
	switch sub {
	case "use":
		err = m.Use(name)
	case "archive":
		err = m.Archive(name)
	case "unarchive":
		err = m.Unarchive(name, *fresh)
	case "delete":
		err = m.Delete(name)
	default:
		return fmt.Errorf("unknown policy subcommand %q", sub)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s: %s\n", sub, name)
	return nil
}

// grindOptions are the flags that choose how build and work grind
// (package grind, M11).
type grindOptions struct {
	device  *string
	threads *int
	dur     *string
}

func addGrindOptions(fs *flag.FlagSet) *grindOptions {
	return &grindOptions{
		device:  fs.String("device", "", "device: auto, cpu, gpu:0, ... (poon grind devices; default: node.json's grind section, else auto)"),
		threads: fs.Int("threads", 0, "threads (default: every core but one)"),
		dur:     fs.String("for", "", "grind for this long, up to 4m (30s), instead of a number of tries"),
	}
}

func (g *grindOptions) options() rpc.GrindOptions {
	return rpc.GrindOptions{Device: *g.device, Threads: *g.threads, For: *g.dur}
}

// policyLimitsCmd lists the node policy's bounded settings (D159): each
// one's place in node.json, its range, its default, what node.json sets
// and what the node uses, so a person can tailor them without reading
// the decisions (GREEN-047). With -set NAME=VALUE it changes them (D161):
// through the running node, which applies them at once, or in node.json
// when no node runs. Without -set it only reads node.json.
func policyLimitsCmd(args []string, out io.Writer) error {
	fs := newFlagSet("policy limits", out)
	w := addWhere(fs)
	o := addOutput(fs)
	var sets stringList
	fs.Var(&sets, "set", "set a limit, NAME=VALUE (repeatable; 0 puts it back to its default), checked against its range before anything is saved")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := o.check(); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: poon policy limits [-set NAME=VALUE]... [-o FORMAT] [-policy NAME | -dir DIR]")
	}
	dir := w.resolve()
	path := filepath.Join(dir, nodepolicy.FileName)
	if len(sets) == 0 {
		p, err := nodepolicy.Load(path)
		if err != nil {
			return err
		}
		return o.write(out, p.Limits())
	}
	if viewOnlyOf(out) {
		return errViewOnly("policy limits -set")
	}
	set := map[string]int{}
	for _, kv := range sets {
		name, val, ok := strings.Cut(kv, "=")
		if !ok {
			return fmt.Errorf("-set %q: want NAME=VALUE, such as p2p.max_book=8192", kv)
		}
		name = strings.TrimSpace(name)
		if hint := limitHint(name); hint != "" {
			return fmt.Errorf("-set %q: %q is not a settable limit; did you mean %s? (poon policy limits lists them)", kv, name, hint)
		}
		v, err := limitValue(name, strings.TrimSpace(val))
		if err != nil {
			return fmt.Errorf("-set %q: %w", kv, err)
		}
		set[name] = v
	}
	var nodeErr error
	if cl, err := dialThroughReload(out, dir); err == nil {
		req := rpc.LimitsRequest{Set: set}
		r, err := callThroughReload(out, dir, cl, func(c *rpc.Client) (rpc.LimitsReply, error) { return c.SetLimits(req) })
		if err == nil {
			return o.write(out, r)
		}
		var re *rpc.Error
		if errors.As(err, &re) {
			return err
		}
		nodeErr = err
	}
	unlock, err := lockPolicy(dir, "node policy", nodeErr)
	if err != nil {
		return err
	}
	defer unlock()
	p, err := nodepolicy.Load(path)
	if err != nil {
		return err
	}
	changed, err := p.SetLimits(set)
	if err != nil {
		return err
	}
	if changed {
		if err := nodepolicy.Save(path, p); err != nil {
			return err
		}
	}
	return o.write(out, rpc.LimitsReply{Limits: p.Limits(), Saved: changed, Notes: p.BountyNotes()})
}

// limitValue reads a -set value: a whole number, or for an on/off
// setting such as bounty.post also on, off, true, false, yes or no
// (GREEN-062).
func limitValue(name, val string) (int, error) {
	if v, err := strconv.Atoi(val); err == nil {
		return v, nil
	}
	for _, b := range nodepolicy.Bounds() {
		if b.Name != name || !b.OnOff() {
			continue
		}
		switch strings.ToLower(val) {
		case "on", "true", "yes":
			return 1, nil
		case "off", "false", "no":
			return 0, nil
		}
		return 0, fmt.Errorf("%s is 1 (on) or 0 (off), not %q", name, val)
	}
	return 0, fmt.Errorf("the value %q is not a whole number", val)
}

// limitHint names the settable limits a mistyped -set name most likely
// meant: the ones it ends (max_book for p2p.max_book), else the nearest
// by spelling. It is empty for a name that is a limit, or with no near
// one (GREEN-048).
func limitHint(name string) string {
	var names, ends []string
	for _, b := range nodepolicy.Bounds() {
		if b.Name == name {
			return ""
		}
		names = append(names, b.Name)
		if strings.HasSuffix(b.Name, "."+name) {
			ends = append(ends, b.Name)
		}
	}
	if len(ends) == 0 {
		ends = suggest(name, names)
	}
	return strings.Join(ends, " or ")
}

// refuseEmptyFlag refuses a flag given with an empty value, which would
// otherwise read as the flag left out: poon claim -parent "" submitted the
// claim to the pending pool instead of building it on a parent.
func refuseEmptyFlag(fs *flag.FlagSet, name string) error {
	var err error
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name && f.Value.String() == "" {
			err = fmt.Errorf("-%s was given empty: name an entry hash, root or before-claim, or leave -%s out; nothing was done", name, name)
		}
	})
	return err
}

// heldElsewhere says which other credits the key holds units of, so a pay
// that named the wrong credit, or none (credit 0), says which -serial to give
// (GREEN-069). It is a hint: any error reading the address gives none.
// It reads the address by credit (D390), as pay does.
func heldElsewhere(cl *rpc.Client, s *series.Series, self hash.Hash, serial uint64, serialSet bool) string {
	note := ""
	if !serialSet {
		note = " (no -serial was given, so credit 0)"
	}
	id := s.ID()
	type held1 struct{ serial, amount uint64 }
	var hs []held1
	a, err := cl.CreditAddress(rpc.CreditAddressQuery{Series: &id, Address: self})
	if err != nil {
		return note
	}
	for _, h := range a.Holdings {
		hs = append(hs, held1{h.Serial, h.Amount})
	}
	held := map[uint64]uint64{}
	var serials []uint64
	for _, h := range hs {
		if h.serial == serial {
			continue
		}
		if _, ok := held[h.serial]; !ok {
			serials = append(serials, h.serial)
		}
		held[h.serial] += h.amount
	}
	if len(serials) == 0 {
		return note
	}
	slices.Sort(serials)
	var parts []string
	for i, n := range serials {
		if i == 5 {
			parts = append(parts, fmt.Sprintf("and %d more (poon address %s)", len(serials)-5, self))
			break
		}
		parts = append(parts, fmt.Sprintf("credit %d (%d units)", n, held[n]))
	}
	return fmt.Sprintf("%s; it holds %s: pay with -serial %d", note, strings.Join(parts, ", "), serials[0])
}
