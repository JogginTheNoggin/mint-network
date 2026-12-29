package cli

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// poon build credit and poon build pool (S8-15, G22.4): the CLI over the
// credit-path builder (S8-02). Each asks the running node to build the
// item and prints its hash; the node takes it in through the same checks
// as a peer's and passes it on. poon build with no subcommand builds on the
// credit path too (D503).

func buildCreditCmd(args []string, out io.Writer) error {
	fs := newFlagSet("build credit", out)
	c := addClient(fs)
	serial := fs.Uint64("serial", 0, "the credit's serial (required)")
	tries := fs.Uint64("max-tries", 0, "nonces to try for the series' minimum entry strength (0: the node's limit, 16777216)")
	work := addWork(fs, workLeveledUsage)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !flagSet(fs, "serial") {
		return errors.New("build credit: -serial N is required")
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("build credit: unexpected %q", fs.Arg(0))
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
		return fmt.Errorf("-serial %d: %w%s", *serial, err, waitingHint)
	} else if err != nil {
		return fmt.Errorf("-serial %d: the series has %d credits", *serial, s.Credits())
	}
	nWork, err := work.tries(s)
	if err != nil {
		return err
	}
	r, err := cl.BuildCredit(s.ID(), *serial, *tries)
	if err != nil {
		return err
	}
	return writeBuiltWork(out, cl, s, r, "credit-entry", nWork)
}

func buildPoolCmd(args []string, out io.Writer) error {
	fs := newFlagSet("build pool", out)
	c := addClient(fs)
	pf := addPool(fs)
	tries := fs.Uint64("max-tries", 0, "nonces to try for the series' minimum entry strength (0: the node's limit, 16777216)")
	work := addWork(fs, workLeveledUsage)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !flagSet(fs, "pool") && !flagSet(fs, "serial") {
		return errors.New("build pool: -pool K (or -serial N for its pool) is required")
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("build pool: unexpected %q", fs.Arg(0))
	}
	cl, err := c.dial(out)
	if err != nil {
		return err
	}
	s, err := c.seriesOf(cl)
	if err != nil {
		return err
	}
	k, err := pf.resolve(fs, s)
	if err != nil {
		return err
	}
	if k >= s.PoolCount() {
		return fmt.Errorf("-pool %d: the series has %d pools", k, s.PoolCount())
	}
	nWork, err := work.tries(s)
	if err != nil {
		return err
	}
	r, err := cl.BuildPool(s.ID(), k, *tries)
	if err != nil {
		return err
	}
	return writeBuiltWork(out, cl, s, r, "pool-entry", nWork)
}

// workLeveledUsage is build credit's and build pool's -work (S8-08,
// G20.3, D395): the layer is at the built item's level, and auto sizes
// against the series' minimum layer strength, which is the same at every
// level.
const workLeveledUsage = "then add the strongest layer found in this many nonces at the built item's level, or auto: enough for about a 98% chance of a layer at the series' floor"

// writeBuiltWork prints a credit-path build (S8-15) and, with -work, the
// layer ground on it at its level (S8-08, D395). The build is done before
// the work starts, so a failed work names the built hash and the command
// that tries again.
func writeBuiltWork(out io.Writer, cl *rpc.Client, s *series.Series, r rpc.BuiltReply, level string, nWork uint64) error {
	rep := struct {
		rpc.BuiltReply
		Layer *rpc.LeveledReply `json:"layer,omitempty"`
	}{BuiltReply: r}
	if nWork > 0 {
		start, err := randomStart()
		if err != nil {
			return err
		}
		l, err := cl.WorkLeveled(rpc.LeveledWorkRequest{Series: s.ID(), Pool: r.Pool, Level: level, Target: r.Hash, Start: start, Tries: nWork})
		if err != nil {
			return fmt.Errorf("built %s %s, but adding a layer failed: %w (poon work -pool %d -level %s -target %s tries again)", level, r.Hash, err, r.Pool, level, r.Hash)
		}
		rep.Layer = &l
	}
	return writeJSON(out, rep)
}

// randomStart is a random first nonce in the lower half of the range, as
// poon work picks one, so a second run on the same item finds a new layer
// and start+tries cannot wrap (GREEN-067).
func randomStart() (uint64, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b[:]) >> 1, nil
}

// leveledFlags are poon work's -level and -target (S8-15).
type leveledFlags struct {
	level  *string
	target *string
}

func addLeveled(fs *flag.FlagSet) *leveledFlags {
	return &leveledFlags{
		level:  fs.String("level", "", "grind a layer at this level on the credit path: pool-entry, credit-entry, transaction or batch (default pool-entry)"),
		target: fs.String("target", "", "with -level: the pool entry hash, credit entry hash or tid to grind on, or tip (the default): the pool's selected pool entry, or with -serial N that credit's head for credit-entry; a transaction names its tid, and a batch layer the batch version id (poon batch list -versions)"),
	}
}

// check refuses a -target that is neither a hash nor tip. No -target, or tip, is the selected tip at the level (S9-27,
// D505); -target alone is at the pool-entry level.
func (l *leveledFlags) check() error {
	if *l.level == "" && *l.target != "" {
		*l.level = "pool-entry"
	}
	switch {
	case *l.level == "":
		return nil
	case *l.level == engine.LevelBatch:
		// A batch layer is on a batch version, which has no tip (D527).
		if l.tip() {
			return errors.New("-level batch needs -target ID: the batch version id (poon batch list -versions); a batch has no tip")
		}
		if _, err := hash.Parse(*l.target); err != nil {
			return fmt.Errorf("-target: %w", err)
		}
		return nil
	}
	v, err := grind.ParseLevel(*l.level)
	if err != nil {
		return fmt.Errorf("-level: %w", err)
	}
	if l.tip() {
		if v == layer.LevelTx {
			return errors.New("-level transaction needs -target TID: a transaction has no tip")
		}
		return nil
	}
	if _, err := hash.Parse(*l.target); err != nil {
		return fmt.Errorf("-target: %w", err)
	}
	return nil
}

// tip reports whether -target names the selected tip (D505).
func (l *leveledFlags) tip() bool { return *l.target == "" || *l.target == grind.TargetTip }

func workLeveled(out io.Writer, cl *rpc.Client, s *series.Series, pool uint64, l *leveledFlags, serial *uint64, start, tries uint64, o rpc.GrindOptions) error {
	var target hash.Hash
	if !l.tip() {
		target, _ = hash.Parse(*l.target)
		serial = nil // the pool names where the target is
	} else if *l.level != "credit-entry" {
		serial = nil
	} else if serial == nil {
		return errors.New("-level credit-entry with no -target needs -serial N: the tip is that credit's head")
	}
	r, err := cl.WorkLeveled(rpc.LeveledWorkRequest{Series: s.ID(), Pool: pool, Level: *l.level, Target: target, Serial: serial, Start: start, Tries: tries, GrindOptions: o})
	if err != nil {
		return err
	}
	return writeJSON(out, r)
}

// flagSet reports whether name was given on the command line.
func flagSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}
