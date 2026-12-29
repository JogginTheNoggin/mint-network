// Package cli is the poon command: the Proof of Ownership full node's
// command-line tool, as a library. cmd/poon is a few lines around Main, and
// the GUI's terminal and every GUI action call the same Main, so the
// headless tool and the GUI always run the same code (docs/gui.md).
//
// It runs the node daemon (poon node), which stores what it accepts and
// serves a local RPC, and talks to a running node: status, claims and
// payments from a single key, building entries and adding layers, and
// reading where a payment stands. It also manages node policies and has
// offline commands for keys, series and an in-process demo. The node
// finds peers from its node policy, address registries and its peers, ranks
// them, and tracks how they behave; the owner can inspect and act on them
// (poon peers, poon peer, poon tracking, poon chases). poon wallet keeps a
// holder's keys and pays, requests and watches payments through the node.
package cli

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Version is the tool's version, set at build time with -ldflags.
var Version = "0.1.0-alpha.1-dev"

// Commit is the source commit, set by scripts/release.sh with -X, where
// the build info has none (GREEN-013).
var Commit = ""

// A release build records no VCS information, so the node names the
// build its snapshots are written by from these (RED-087, D181).
func init() { node.SetRelease(Version, releaseCommit()) }

const usage = `poon: Proof of Ownership full node tool

Usage:
  poon init [-example] [-series FILE]... [-p2p ADDR] [-peer ADDR]...
                              write a node policy and make it current
  poon node [-log-level L] [-log-format F]
                              run the node until interrupted
  poon peers [-category LIST] [-scope TEXT] [-label TEXT] [-addr TEXT]
                              the running node's peers, their categories
                              and points, and its peer book, filtered
                              (blocked, timed out: poon tracking)
  poon peers -counts          only the book's size and counts per state
  poon peers export [-category LIST] [-out FILE]
                              write the peer book, or some categories of
                              it, and the blocks to one shareable file
  poon peers import FILE|- [-apply] [-blocks [-ranges]] [-if-digest D]
                              add such a file's addresses, unlisted, and
                              with -blocks its blocks; shows the plan first
  poon peer timeout|block|unblock|clear|template|delete ADDR
           [-seconds N] [-range] [-what flags|measures|all] [-template NAME]
                              act on one peer
  poon peer add|remove|label|connect ADDR [-label TEXT] [-keep]
                              add a peer by hand, take one out, label it,
                              or dial it now (connect -imported: every
                              address an imported file gave)
  poon tracking [ADDR] [-blocked] [-timed-out]
                              what the tracker keeps: every address's
                              status, or one address's record
  poon chases                 whether a large item waits for disk space
  poon status                 every followed pool of the running node
  poon doctor [-json]         check the node's setup and say what to fix
  poon follow [-issuer ID | -series ID [-pool K]... [-credit N]...] [-no-reload]
                              follow more; applied by a running node at once
                              (no flags: show what is followed)
  poon unfollow -issuer ID | -series ID [-pool K]... [-credit N]...
                              follow less, the same way
  poon reload                 make the running node apply its node policy
  poon pools [-from K] [-limit N]
                              each pool's selected pool history: tip,
                              height, weight, pending count (D500)
  poon history -pool K [-after HASH] [-limit N] [-rivals N] [-heads N [-heads-from N]]
                              pool K's selected pool entries, oldest first,
                              each with its head root (D384)
  poon pending -pool K | -serial N
                              pending transactions per credit (D500)
  poon unspent -serial N      one credit's unspent portions (D500)
  poon tx [-serial N] TID     where it stands on the credit path: pending,
                              in a credit or pool entry, its settlement
                              level, and the transaction (D500, D502)
  poon layers -level LEVEL -target HASH [-pool K] [-from N] [-limit N]
                              the layers counted on a batch version, pool
                              entry, credit entry or transaction (D385)
  poon address [-serial N]... [-from N] [-limit N] [-series ID] ADDRESS
                              an address's balance, holdings and pending,
                              read by credit from each credit's chain at
                              its head (D390)
  poon settlement -serial N -tid TID [-at LEVEL -threshold W]
                              what protects a payment at every level: its
                              bar, and its margin against a known rival
  poon credit chain|batch -serial N [-from N] [-limit N]
                              credit N's credit chain to its head, or the
                              batch holding it: open, or closed with its
                              claim address
  poon watch [-notices] [-once] [FILTER]
                              live events, one JSON object per line
                              FILTER: -series -pool -serial -address
                              -address-policy -tid -kind (repeatable, comma lists)
                              -kind: tx dropped grind credit-entry pool-entry
                              history-switch batch-switch batch carried void
  poon claim -seed-file FILE [-alg NAME] -serial N [-parent HASH|root|before-claim [-work N]]
                              claim a whole credit for a key's address; with
                              -parent, build it as a rival claim on that
                              pool entry, on the credit path (D522), to
                              outweigh a claim the selected history holds
  poon pay -seed-file FILE [-alg NAME] -serial N -to ADDR -amount A
                              pay from a key's address, change back to it;
                              holdings come from the credit's chain
  poon build -pool K | -serial N [-max-tries N] [-work N|auto [-device D] [-threads N]]
                              build credit entries from the pending
                              transactions, then the pool entry naming them
  poon build credit|pool -serial N | -pool K [-max-tries N] [-work N|auto]
                              on the credit path: build credit N's next
                              credit entry, or pool K's next pool entry;
                              -work adds a layer at that level
  poon work -pool K | -serial N [-tries N | -for 30s] [-device D] [-threads N]
                              add a layer (default: on the pool's selected
                              pool entry);
                              -level L -target HASH grinds a layer at that
                              level on the credit path; -level batch
                              -target ID on a batch version (no -pool)
  poon grind devices|bench|start|run|schedule|jobs|stop
                              the node's hash work: devices, speed, and jobs
                              by hand, scheduled or automatic (poon grind help)
  poon policy list|use|archive|unarchive|delete [-root DIR] [NAME]
                              manage saved and archived node policies
  poon policy limits [-set NAME=VALUE]... [-o FORMAT]
                              the settable limits: range, default, value;
                              -set changes them, live in a running node
  poon policy build [-off on|off] [-credit-entries on|off] [-pool-entries on|off] [-rivals RULE] [-for SPEC]...
                              what the node builds (D367), every choice
                              spelled out; a flag changes it, live in a
                              running node
  poon policy export [-all | -series ID] [-full] [-out FILE]
                              write node policies to one shareable file
  poon policy import FILE|- [-apply] [-settings | -full] [-if-digest D]
                              merge such a file into the node policies here:
                              shows the plan, changes them only with -apply
  poon settings export [-full] [-out FILE]
                              write this node's settings (not what it
                              follows) to one file, for another machine
  poon settings import FILE|- [-apply] [-full] [-map-path OLD=NEW]
                              merge such a file into this node's settings:
                              shows the plan and what may not fit here
  poon wallet COMMAND         keys from one seed, payments, requests,
                              co-signing and light mode (poon wallet help)

  poon version [-v]           print the version (-v: Go, platform, commit
                              and dependencies, for a bug report)
  poon crypto                 list the hashes, key algorithms and policy
                              types a series can choose from
  poon keygen [-alg NAME] [-hash NAME] [-seed-file FILE [-raw]]
                              make a key (default Ed25519) and its 1-of-1
                              address under a hash (default SHA-256); with
                              -raw, show an existing key's public key and
                              address (D193)
  poon sign FILE|- -key-file F [-alg NAME] [-raw] [-hash NAME] [-out FILE] [-show]
                              sign a payment waiting for signatures with a
                              key kept off the node; needs no node (D193)
  poon bounty post -target HASH -level LEVEL [-pool K | -serial N] -strength S -amount A [-count N] [-open SECONDS]
                              offer to pay for layers at a level (D196, D386)
  poon bounty list [-ask] [-max-strength S] [-done N]
                              this node's offers and those peers sent; -done
                              adds its last N finished ones
  poon bounty work ID -to ADDR [-max-seconds N] [-max-strength S]
                              lease a peer's offer, grind the layer, claim it
  poon bounty pay ID [-claim NONCE] [-wallet FILE]
                              pay an accepted claim from the wallet
  poon bounty cancel ID       close one of this node's offers
  poon series example [-batches] [-releases]
                              print the worked example's series as JSON;
                              -batches the multi-batch example (SB 9),
                              -releases its three batch releases
  poon series new [-hash NAME] [-algs LIST] [-pool-size P] [-max-batches K|none] ...
                              print a new series' params, checked
  poon series info FILE       print the id, supply, pools and first batches
                              of a series file (params or signed)
  poon series sign FILE [-seed-file F] [-alg NAME]
                              sign a series as its issuer: the
                              issuer_witness for node.json
  poon batch new|sign|info|check|list|add ...
                              an issuer's batches: make, sign, show and
                              check a release, list the chain, give the
                              node a release (poon batch help; D358)
  poon proof head|credit|check ...
                              a credit's head proof as of a pool entry, its
                              credit proof (chain, head proof, the pool
                              entries that place it; D377; -since carries
                              only the chain after a credit entry the
                              receiver kept), and their check with no node
                              (poon proof help; D375)
  poon series followed        the series the running node follows, with
                              the batches that exist (D235)
  poon demo [-quiet]          run in-process full nodes on the credit path
                              through claims, payments, a double spend and
                              its resolution
  poon sim load|partition|churn|cluster|sandbox [flags]
                              run the deterministic network simulator
                              (poon sim help)
  poon help [COMMAND]         this text, or one command's usage
  poon completion bash|zsh|fish
                              print a shell completion script

Node commands pick a data directory with -dir, or with -root (default
$POON_HOME or ~/.poon) and -policy (default: the current node policy).
Client commands take -series ID when the node follows more than one series.
Read commands print JSON; -o table prints columns for reading (-wide: full hashes).

poon -view-only COMMAND (or POON_VIEW_ONLY=1) only looks: it dials the node
with rpc.view-token, which the node lets read and nothing else, and refuses
every command that would change something.
`

// Stdio is where a command reads and writes. In is read for passphrases
// and confirmations; nil reads nothing.
type Stdio struct {
	In       io.Reader
	Out, Err io.Writer
	// Secret, if set, reads a passphrase or a seed in place of In, so the
	// caller can hide what is typed: a terminal with echo off, a GUI's
	// masked field. prompt says what is asked for. Nil reads a line of In.
	Secret func(prompt string) (string, error)
	// ViewOnly runs the invocation in view-only mode (see scope.go), as
	// $POON_VIEW_ONLY=1 or a leading -view-only argument also do.
	ViewOnly bool
}

// Main runs the command line args (without the program name) and returns
// the process exit code: errors are printed to Err as "poon: <error>".
// Cancelling ctx stops a long-running command such as poon node, as an
// interrupt does from a shell.
func Main(ctx context.Context, args []string, s Stdio) int {
	if err := Run(ctx, args, s); err != nil {
		fmt.Fprintln(s.Err, "poon:", err)
		return ExitCode(err)
	}
	return 0
}

// The exit codes of poon: 0 done, 1 refused or failed, and ExitWaiting.
const (
	ExitFailed = 1
	// ExitWaiting: refused only because the credit's batch is not released at
	// this node yet (D166), as the RPC's 409 waiting says. It is not an
	// invalid credit, and the same command works once the release arrives,
	// from a peer or from poon batch add (D168).
	ExitWaiting = 3
)

// ExitCode returns the exit code for a command's error.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var re *rpc.Error
	if errors.Is(err, series.ErrWaiting) || (errors.As(err, &re) && re.Code == rpc.CodeWaiting) {
		return ExitWaiting
	}
	return ExitFailed
}

// Run runs the command line args and returns its error.
func Run(ctx context.Context, args []string, s Stdio) error {
	in := s.In
	if in == nil {
		in = strings.NewReader("")
	}
	view := s.ViewOnly || viewOnlyEnv()
	if len(args) > 0 && (args[0] == "-view-only" || args[0] == "--view-only") {
		view, args = true, args[1:]
	}
	if view {
		if err := checkViewOnly(args); err != nil {
			return err
		}
	}
	err := run(args, &stdio{Writer: s.Out, err: s.Err, in: bufio.NewReader(in), ctx: ctx, secret: s.Secret, viewOnly: view})
	if errors.Is(err, flag.ErrHelp) {
		// -h printed the usage the person asked for: that is not a failure,
		// so it neither exits 1 nor adds "flag: help requested" (GREEN-032).
		return nil
	}
	return err
}

// stdio is the out of one invocation: commands write to it, and the few
// that need input or cancellation get them from it (inputOf, contextOf).
// Carrying them here keeps every command's signature (args, out) and
// leaves no state shared between invocations.
type stdio struct {
	io.Writer
	err io.Writer     // where flag errors and -h go; nil: os.Stderr
	in  *bufio.Reader // one reader, so successive lines are not lost
	ctx context.Context
	// probe, when set, is given every flag set a command makes, and the
	// flag sets print nothing: poon __complete runs a command with -h to
	// learn its flags (completion.go).
	probe func(*flag.FlagSet)
	// secret reads a secret (Stdio.Secret); nil reads a line of in.
	secret func(prompt string) (string, error)
	// viewOnly: the invocation may only look (scope.go).
	viewOnly bool
}

// newFlagSet is the flag set of a command writing to out. Its usage and
// errors go to the invocation's Err, so the GUI's terminal shows them as a
// shell does, rather than the GUI process's own stderr.
func newFlagSet(name string, out io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	if s, ok := out.(*stdio); ok {
		if s.err != nil {
			fs.SetOutput(s.err)
		}
		if s.probe != nil {
			fs.SetOutput(io.Discard)
			s.probe(fs)
		}
	}
	return fs
}

// setUsage makes -h print text and the flags, unless a probe reads the
// flag set (commandFlags), whose Usage must stay in place.
func setUsage(fs *flag.FlagSet, out io.Writer, text string) {
	if s, ok := out.(*stdio); ok && s.probe != nil {
		return
	}
	fs.Usage = func() {
		fmt.Fprint(out, text)
		fs.PrintDefaults()
	}
}

// inputOf returns the input of the invocation writing to out.
func inputOf(out io.Writer) *bufio.Reader {
	if s, ok := out.(*stdio); ok {
		return s.in
	}
	return bufio.NewReader(strings.NewReader(""))
}

// contextOf returns the context of the invocation writing to out.
func contextOf(out io.Writer) context.Context {
	if s, ok := out.(*stdio); ok && s.ctx != nil {
		return s.ctx
	}
	return context.Background()
}

// errOf returns where the invocation writing to out sends warnings: its
// Err, as a shell's stderr, or os.Stderr.
func errOf(out io.Writer) io.Writer {
	if s, ok := out.(*stdio); ok && s.err != nil {
		return s.err
	}
	return os.Stderr
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}
	if len(args) == 2 && isHelpWord(args[1]) && !ownHelp[args[0]] && len(subcommands(args[0])) > 0 {
		if runsBare[args[0]] && args[1] != "help" {
			// Its usage lines, then the flags it takes with no
			// subcommand, from its own flag set (D157).
			if err := helpCmd(args[:1], out); err != nil {
				return err
			}
			fmt.Fprintln(out)
			switch args[0] {
			case "history":
				return viewCmd(args[0], args[1:], out)
			case "build":
				return buildCmd(args[1:], out)
			}
			return peersCmd(args[1:], out)
		}
		// "poon policy help", "-h" or "--help": a command made of
		// subcommands prints its usage lines, as poon help policy does,
		// and exits 0, where it took the word for a subcommand or a
		// NAME and failed (GREEN-045).
		return helpCmd(args[:1], out)
	}
	args, err := expandSeriesArgs(args)
	if err != nil {
		return err
	}
	switch args[0] {
	case "version":
		return versionCmd(args[1:], out)
	case "keygen":
		return keygen(args[1:], out)
	case "crypto":
		return cryptoCmd(args[1:], out)
	case "series":
		return seriesCmd(args[1:], out)
	case "batch":
		return batchCmd(args[1:], out)
	case "proof":
		return proofCmd(args[1:], out)
	case "demo":
		fs := newFlagSet("demo", out)
		quiet := fs.Bool("quiet", false, "print only the summary")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return demo(out, *quiet)
	case "init":
		return initCmd(args[1:], out)
	case "node":
		return nodeCmd(args[1:], out)
	case "status":
		return statusCmd(args[1:], out)
	case "doctor":
		return doctorCmd(args[1:], out)
	case "history", "pools", "pending", "unspent", "tx", "address", "layers":
		return viewCmd(args[0], args[1:], out)
	case "settlement":
		return settlementCmd(args[1:], out)
	case "credit":
		return creditCmd(args[1:], out)
	case "watch":
		return watchCmd(args[1:], out)
	case "follow":
		return followCmd(false, args[1:], out)
	case "unfollow":
		return followCmd(true, args[1:], out)
	case "reload":
		return reloadCmd(args[1:], out)
	case "claim":
		return claimCmd(args[1:], out)
	case "sign":
		return signCmd(args[1:], out)
	case "bounty":
		return bountyCmd(args[1:], out)
	case "pay":
		return payCmd(args[1:], out)
	case "build":
		return buildCmd(args[1:], out)
	case "work":
		return workCmd(args[1:], out)
	case "peers":
		return peersCmd(args[1:], out)
	case "peer":
		return peerCmd(args[1:], out)
	case "grind":
		return grindCmd(args[1:], out)
	case "tracking":
		return trackingCmd(args[1:], out)
	case "chases":
		return chasesCmd(args[1:], out)
	case "policy":
		return policyCmd(args[1:], out)
	case "settings":
		return settingsCmd(args[1:], out)
	case "wallet":
		return walletCmd(args[1:], out)
	case "sim":
		return simCmd(args[1:], out)
	case "completion":
		return completionCmd(args[1:], out)
	case "__complete":
		return completeCmd(args[1:], out)
	case "help", "-h", "--help":
		return helpCmd(args[1:], out)
	default:
		return unknownCommand(args[0])
	}
}

func keygen(args []string, out io.Writer) error {
	fs := newFlagSet("keygen", out)
	seedHex := fs.String("seed", "", "32-byte seed in hex, for test vectors only: other users can read the command line (random if empty)")
	seedFile := fs.String("seed-file", "", "file holding the seed in hex, - for standard input (random if neither)")
	algName := fs.String("alg", "", algHelp)
	keySeriesID := fs.String("series", "", "the series the key is for, whose key options -alg picks from (default: the node policy's only series, else the built-in default series)")
	hashName := fs.String("hash", "sha256", "hash of the series the address is for")
	raw := fs.Bool("raw", false, "with -seed-file: the file holds an existing private key in its algorithm's usual form, as other tools keep it; prints its public key and address, never the key (D193)")
	keyOut := fs.String("out", "", "write a new random seed to this file (readable by you only, never replacing a file) and print only the public key and addresses: a key file for poon sign, claim and pay -seed-file")
	w := addWhere(fs)
	extra, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	if len(extra) > 0 && !isAlgQuery(*algName) {
		return fmt.Errorf("unexpected argument %q", extra[0])
	}
	if *keyOut != "" && (*seedHex != "" || *seedFile != "" || *raw) {
		return errors.New("-out makes a new key; it does not go with -seed, -seed-file or -raw")
	}
	ks, err := keySeriesFor(w, *keySeriesID, *algName)
	if err != nil {
		return err
	}
	if done, err := algQuery(out, *algName, extra, ks); done {
		return err
	}
	pick := pickAlg
	if *seedHex != "" || *seedFile != "" {
		pick = pickSeedAlg // a key made before (RED-132)
	}
	alg, err := pick(*algName, ks)
	if err != nil {
		return fmt.Errorf("-alg: %w", err)
	}
	hid, err := parseHash(*hashName)
	if err != nil {
		return err
	}
	if *seedHex != "" && *seedFile != "" {
		return errors.New("give -seed or -seed-file, not both")
	}
	if *seedFile != "" {
		f := &seedFlags{file: seedFile, flag: new(string)}
		if *raw {
			f.what = "key"
		}
		s, err := f.read(out, false)
		if err != nil {
			return err
		}
		*seedHex = s
	}
	if *raw {
		if *seedFile == "" {
			return errors.New("-raw reads an existing key from -seed-file")
		}
		key, err := hex.DecodeString(*seedHex)
		if err != nil || len(key) == 0 {
			return errors.New("the key file must hold the key in hex")
		}
		signer, err := policy.NewRawSigner(alg, key)
		clear(key)
		if err != nil {
			return err
		}
		return keygenOut(out, w, alg, hid, signer, nil, "")
	}
	seed := make([]byte, policy.SeedSize)
	if *seedHex != "" {
		b, err := hex.DecodeString(*seedHex)
		if err != nil || len(b) != policy.SeedSize {
			return fmt.Errorf("seed must be 64 hex digits")
		}
		seed = b
	} else if _, err := rand.Read(seed); err != nil {
		return err
	}
	signer, err := policy.NewSigner(alg, seed)
	if err != nil {
		return err
	}
	if *keyOut != "" {
		// The seed goes to the file only, never to the screen, so a key
		// meant to stay off the node is not left in a terminal's
		// scrollback (GREEN-060).
		if err := writeNewKeyFile(*keyOut, seed); err != nil {
			return err
		}
		clear(seed)
		return keygenOut(out, w, alg, hid, signer, nil, *keyOut)
	}
	return keygenOut(out, w, alg, hid, signer, seed, "")
}

// writeNewKeyFile writes seed in hex to a new file only its owner can
// read, refusing to replace one: an existing key file may be the only
// copy of a key.
func writeNewKeyFile(path string, seed []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s exists: a key file is never replaced; name a new file", path)
	}
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(f, hex.EncodeToString(seed)); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// keygenOut prints a key's public key, policy and addresses, and its seed
// when it has one (a raw key's private half is never printed).
func keygenOut(out io.Writer, w *where, alg policy.AlgID, hid hash.ID, signer policy.Signer, seed []byte, keyFile string) error {
	pol := policy.SingleKey(alg, signer.Public())
	// The address depends only on the series' hash: every series using it
	// gives the same address for this policy.
	h, _ := hash.Lookup(hid)
	addr := policy.Address(h, pol).String()
	a, _ := policy.Default().Alg(alg)
	v := map[string]any{
		"alg":        a.Name(),
		"public_key": hex.EncodeToString(signer.Public()),
		"policy":     hex.EncodeToString(pol.Encode()),
		"hash":       hid.Name(),
		"address":    addr,
	}
	if seed != nil {
		v["seed"] = hex.EncodeToString(seed)
	}
	if keyFile != "" {
		v["key_file"] = keyFile
		v["key_note"] = "the seed is in key_file only, readable by you; back it up, it is the only copy"
	}
	if (seed != nil || keyFile != "") && alg != policy.AlgEd25519 {
		// Without -alg a seed is read as Ed25519 or refused (RED-132), and
		// on a series whose option 0 is not Ed25519, such as the testnet,
		// keygen's own default needs -alg to be used again (GREEN-069).
		v["alg_note"] = fmt.Sprintf("give -alg %s whenever you use this seed (poon claim, poon pay, poon sign, poon keygen -seed-file): the same seed makes another key under each algorithm", a.Name())
	}
	if hid == hash.SHA256 {
		v["address_sha256"] = addr // the field's name before there was a choice
	}
	// The address under each series the node policy lists, which is the
	// one to give a payer: poon init follows the reserve series by default
	// (D170), whose hash is SHA-512/256, so the sha256 "address" above is
	// not this key's address there (GREEN-052).
	if fa, note := followedAddresses(w, pol, alg, hid); len(fa) > 0 {
		v["series_addresses"] = fa
		if note != "" {
			v["note"] = note
		}
	}
	return writeJSON(out, v)
}

// seriesAddress is a key's address in one series a node policy lists.
type seriesAddress struct {
	Series  string `json:"series"`
	Builtin string `json:"builtin,omitempty"`
	Hash    string `json:"hash"`
	Allowed bool   `json:"allowed"`
	Address string `json:"address"`
}

// followedAddresses gives pol's address in each series the node policy at
// w lists, and a note when "address" (hash hid) is the address in none of
// them. No node policy, or one that cannot be read, gives none: keygen
// works without a node.
func followedAddresses(w *where, pol policy.Policy, alg policy.AlgID, hid hash.ID) ([]seriesAddress, string) {
	p, err := nodepolicy.Load(filepath.Join(w.resolve(), nodepolicy.FileName))
	if err != nil {
		return nil, ""
	}
	var fa []seriesAddress
	matched := false
	for _, si := range p.Series {
		s, err := series.New(si.Params)
		if err != nil {
			continue
		}
		a := seriesAddress{Series: s.ID().String(), Hash: si.Params.HashID.Name(), Allowed: s.AllowsKeyAlg(alg), Address: s.Address(pol).String()}
		a.Builtin = rpc.Builtin(s.ID())
		matched = matched || si.Params.HashID == hid
		fa = append(fa, a)
	}
	if len(fa) == 0 || matched {
		return fa, ""
	}
	return fa, fmt.Sprintf("address is for a %s series; this node's series use another hash, so give a payer the address in series_addresses (or pass -hash)", hid.Name())
}

func seriesCmd(args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("series needs a subcommand: example, new, info, sign or followed (a series' batches: poon batch)")
	}
	switch args[0] {
	case "example":
		return seriesExample(args[1:], out)
	case "new":
		return seriesNew(args[1:], out)
	case "sign":
		return seriesSign(args[1:], out)
	case "followed":
		return seriesFollowed(args[1:], out)
	case "info":
		const infoUsage = "usage: poon series info FILE (a series params file or a signed series file)"
		if len(args) == 2 && (args[1] == "-h" || args[1] == "-help" || args[1] == "--help") {
			fmt.Fprintln(out, infoUsage)
			return nil
		}
		if len(args) != 2 {
			return errors.New(infoUsage)
		}
		s, err := readSeriesFile(args[1])
		if err != nil {
			return err
		}
		type pool struct {
			Index uint64 `json:"index"`
			// The pool's first and last credit serial, under the names
			// the views print; the old first_serial and last_serial
			// went in CU-09.
			Start uint64 `json:"start_credit_serial_id"`
			End   uint64 `json:"end_credit_serial_id"`
			ID    string `json:"pool_id"`
		}
		info := struct {
			ID      string `json:"series_id"`
			Builtin string `json:"builtin,omitempty"`
			// Test: a test series, whose coins are worth nothing (D221).
			Test  bool   `json:"test,omitempty"`
			Alias string `json:"alias,omitempty"`
			// Supply is "fixed" when every batch is implied, else
			// "grows"; Ceiling is the most credits it can ever hold, or
			// "none".
			Supply  string `json:"supply"`
			Ceiling string `json:"ceiling"`
			// SupplyCeiling is the most units the series can ever hold,
			// Ceiling × supply_per_credit, or "none" (S8-12).
			SupplyCeiling string `json:"supply_ceiling"`
			// ImpliedBatches says which batches exist with the series,
			// needing no release: "all", "batch 0" or "none" (S8-12).
			ImpliedBatches string     `json:"implied_batches"`
			Pools          []pool     `json:"pools"`
			Batches        []batchRow `json:"batches"`
			// KeyOptions are the key algorithms the series allows, by
			// the ids -alg takes (D217).
			KeyOptions []keyOption `json:"key_options"`
			// Warning: no witness ceiling, or one above CeilingLimit
			// (RED-083).
			Warning string `json:"warning,omitempty"`
		}{ID: s.ID().String(), Builtin: rpc.Builtin(s.ID()), Test: s.Params().Test, Alias: s.Params().Alias, Supply: "fixed", Ceiling: "none", SupplyCeiling: "none", ImpliedBatches: impliedBatches(s.Params()), Warning: nodepolicy.CeilingWarning(s.Params()), KeyOptions: keyOptionsOf(s)}
		if s.Grows() {
			info.Supply = "grows"
		}
		if c, ok := s.Params().Ceiling(); ok {
			info.Ceiling = fmt.Sprint(c)
			if hi, u := bits.Mul64(c, s.Params().Supply); hi == 0 {
				info.SupplyCeiling = fmt.Sprint(u)
			}
		}
		for k := uint64(0); k < s.PoolCount() && k < 1000; k++ {
			f, l := s.PoolRange(k)
			info.Pools = append(info.Pools, pool{k, f, l, s.PoolID(k).String()})
		}
		// The first batches, each as ranges (poon batch list lists
		// any others).
		if info.Batches, err = batchRows(contextOf(out), s, 0, 9); err != nil {
			return err
		}
		return writeJSON(out, info)
	default:
		return fmt.Errorf("unknown series subcommand %q", args[0])
	}
}

// impliedBatches says which of a series' batches are implied (SB 4.2),
// existing with the series and needing no release: every one, batch 0
// alone (the fields follow, but later batches need the issuer's
// release), or none.
func impliedBatches(p series.Params) string {
	switch {
	case p.AllImplied():
		return "all"
	case p.FieldsFollow():
		return "batch 0"
	}
	return "none"
}

func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// ownHelp names the commands whose own usage answers "help" and "-h"
// (grindUsage, simUsage, walletUsage).
var ownHelp = map[string]bool{"grind": true, "sim": true, "wallet": true, "bounty": true}

// runsBare names the commands made of subcommands that also run with no
// subcommand, with flags of their own: -h lists those flags, and "help"
// the usage lines (poon peers, D157; poon history, D188; poon build,
// whose credit and pool subcommands came with S8-15, D368).
var runsBare = map[string]bool{"peers": true, "history": true, "build": true}

func isHelpWord(s string) bool { return s == "help" || s == "-h" || s == "--help" }
