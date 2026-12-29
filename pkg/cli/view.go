package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
)

// viewFlags are the flags of the view and watch commands: where the node
// is, and the filter (pkg/filter), whose -series also picks the series of
// commands that need one.
type viewFlags struct {
	w      *where
	filter func() (filter.Filter, error)
	f      filter.Filter
	// pos are the words that are not flags, wherever they stand: poon tx
	// TID -o table works as poon tx -o table TID does (GREEN-054).
	pos []string
}

// addWatch adds the where flags and every filter flag, for poon watch,
// which filters a stream of events.
func addWatch(fs *flag.FlagSet) *viewFlags {
	return &viewFlags{w: addWhere(fs), filter: filter.Flags(fs)}
}

// addView adds the where flags and only the filter flags view name reads
// (RED-229, D611): -series, and -pool or -serial where the read takes
// them. A flag of the old pool-wide views (-address, -address-policy,
// -tid, or -pool and -serial where unread) is an unknown flag (D597).
func addView(fs *flag.FlagSet, name string) *viewFlags {
	var pool, serial bool
	switch name {
	case "pending":
		pool, serial = true, true
	case "history", "layers":
		pool = true
	case "unspent", "tx", "address":
		serial = true
	}
	return &viewFlags{w: addWhere(fs), filter: filter.ViewFlags(fs, pool, serial)}
}

// parse parses the flags and reads the filter.
func (v *viewFlags) parse(fs *flag.FlagSet, args []string) error {
	pos, err := parseMixed(fs, args)
	if err != nil {
		return err
	}
	v.pos = pos
	f, err := v.filter()
	v.f = f
	return err
}

func (v *viewFlags) dial(out io.Writer) (*rpc.Client, error) { return dialNode(out, v.w.resolve()) }

// oneSeries returns the filter's series when it names exactly one, or nil
// for the node to take the only followed series.
func (v *viewFlags) oneSeries() (*hash.Hash, error) {
	switch len(v.f.Series) {
	case 0:
		return nil, nil
	case 1:
		return &v.f.Series[0], nil
	}
	return nil, errors.New("name one -series for this command")
}

func viewCmd(name string, args []string, out io.Writer) error {
	fs := newFlagSet(name, out)
	v := addView(fs, name)
	var limit *int
	// Every read is on the credit path (D500, CO-12a): the pool-wide forms
	// went with the pool-wide history's readers, and the true-only
	// -credit-path once the GUI stopped sending it (S2, D613).
	var poolsFrom *uint64
	if name == "pools" {
		limit = fs.Int("limit", 0, fmt.Sprintf("at most this many pools (default %d, at most %d)", rpc.DefaultCreditPoolsPage, rpc.MaxCreditPoolsPage))
		poolsFrom = fs.Uint64("from", 0, "the first pool to list (a reply's next)")
	}
	var holdings *int
	var fromSerial *uint64
	if name == "address" {
		limit = fs.Int("limit", 0, fmt.Sprintf("read at most this many credits (default %d, at most %d)", engine.DefaultAddressCredits, engine.MaxAddressCredits))
		holdings = fs.Int("holdings", 0, "print at most this many holdings (default: all); holdings_count and balance still cover every one")
		fromSerial = fs.Uint64("from", 0, "with no -serial: start at this credit serial (a reply's next)")
	}
	// poon history: a pool's selected history of pool entries (D384).
	var after *string
	var rivals, heads *int
	var headsFrom *uint64
	if name == "history" {
		limit = fs.Int("limit", 0, fmt.Sprintf("at most this many pool entries (default %d, at most %d)", rpc.DefaultHistoryPage, rpc.MaxHistoryPage))
		after = fs.String("after", "", "list the pool entries after this one (a reply's last entry, when more is true)")
		rivals = fs.Int("rivals", 0, fmt.Sprintf("also list up to this many rival pool entries on each one's head (at most %d)", rpc.MaxHistoryRivals))
		heads = fs.Int("heads", 0, fmt.Sprintf("also list up to this many credit heads of the tip's head table (at most %d)", rpc.MaxHistoryHeads))
		headsFrom = fs.Uint64("heads-from", 0, "with -heads: the first head to list, by the credit's place in the pool (0 to the pool size less 1)")
	}
	var level, target *string
	var from *int
	if name == "layers" {
		limit = fs.Int("limit", 0, fmt.Sprintf("at most this many layers (default %d, at most %d)", rpc.DefaultLayersPage, rpc.MaxLayersPage))
		level = fs.String("level", "", "read the layers counted on -target at this level on the credit path (D385), as the node's JSON: "+strings.Join(rpc.LayerLevels, ", "))
		target = fs.String("target", "", "with -level: the batch version, pool entry, credit entry or transaction id the layers are on (below the batch level, with its -pool)")
		from = fs.Int("from", 0, "with -level: the position of the first nonce to list (a reply's from plus its nonces, when more is true)")
	}
	o := addOutput(fs)
	if err := v.parse(fs, args); err != nil {
		return err
	}
	if err := o.check(); err != nil {
		return err
	}
	if name == "tx" || name == "address" {
		if len(v.pos) != 1 {
			return fmt.Errorf("usage: poon %s [flags] %s", name, map[string]string{"tx": "TID", "address": "ADDRESS"}[name])
		}
	} else if name == "layers" {
		if *level == "" || len(v.pos) != 0 {
			return errors.New("usage: poon layers -level LEVEL -target HASH [-pool K] [-from N] [-limit N]")
		}
	} else if len(v.pos) != 0 {
		return fmt.Errorf("poon %s takes flags only", name)
	}
	cl, err := v.dial(out)
	if err != nil {
		return err
	}
	switch name {
	case "pools":
		return creditView(out, o, cl, name, v, *limit, *poolsFrom)
	case "unspent", "tx", "pending":
		return creditView(out, o, cl, name, v, 0, 0)
	}
	sid, err := v.oneSeries()
	if err != nil {
		return err
	}
	switch name {
	case "history":
		q := rpc.PoolHistoryQuery{Limit: *limit, Rivals: *rivals, Heads: *heads, HeadsFrom: *headsFrom}
		if *after != "" {
			h, err := hash.Parse(*after)
			if err != nil {
				return fmt.Errorf("-after: %w", err)
			}
			q.After = h
		}
		return creditHistory(out, cl, sid, v, q)
	case "layers":
		return levelLayers(out, cl, sid, v, *level, *target, *from, *limit)
	default: // address
		a, err := hash.Parse(v.pos[0])
		if err != nil {
			return fmt.Errorf("address: %w", err)
		}
		if *holdings < 0 {
			return errors.New("-holdings must be 0 (all) or more")
		}
		return creditAddress(out, o, cl, sid, a, v, *limit, *holdings, *fromSerial)
	}
}

// watchCmd prints the events the filter selects, one JSON object per
// line, until cancelled. When the node reloads its policy the stream
// ends; watch connects again (reading the node's address anew) and goes
// on, so a watcher is set and forget too. Events while the node reloads
// are not replayed: a hello line after an end line marks the gap, and the
// views (history, pending, tx, address) show where things stand. Stream notices (hello, ping,
// end) are left out unless -notices is given; missed lines always show.
func watchCmd(args []string, out io.Writer) error {
	fs := newFlagSet("watch", out)
	v := addWatch(fs)
	notices := fs.Bool("notices", false, "also print hello, ping and end lines")
	once := fs.Bool("once", false, "stop when the stream ends instead of connecting again")
	if err := v.parse(fs, args); err != nil {
		return err
	}
	ctx := contextOf(out)
	enc := json.NewEncoder(out)
	print := func(ev watch.Event) error {
		switch ev.Kind {
		case "hello", "ping", "end":
			if !*notices {
				return nil
			}
		}
		return enc.Encode(ev)
	}
	for {
		cl, err := v.dial(out)
		if err == nil {
			err = cl.Watch(ctx, v.f, print)
		}
		if ctx.Err() != nil {
			return nil
		}
		if *once {
			return err
		}
		// The node is restarting its interface, or not up yet: try again.
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// followCmd shows or changes what the node follows. With a running node
// the change goes through it and applies at once; otherwise node.json is
// edited and the node applies it when it starts.
func followCmd(remove bool, args []string, out io.Writer) error {
	name := "follow"
	if remove {
		name = "unfollow"
	}
	fs := newFlagSet(name, out)
	w := addWhere(fs)
	issuer := fs.String("issuer", "", "an issuer's address (hex)")
	seriesID := fs.String("series", "", "a series id (hex)")
	var pools, batches, credits []uint64
	nums := func(dst *[]uint64) func(string) error {
		return func(s string) error {
			for _, p := range strings.Split(s, ",") {
				if p = strings.TrimSpace(p); p == "" {
					continue
				}
				n, err := strconv.ParseUint(p, 10, 64)
				if err != nil {
					return err
				}
				*dst = append(*dst, n)
			}
			return nil
		}
	}
	fs.Func("pool", "pool indices of the series (repeatable, comma-separated; none: the whole series)", nums(&pools))
	fs.Func("batch", "batch numbers of the series, each followed whole: every pool of it (repeatable, comma-separated)", nums(&batches))
	fs.Func("credit", "credit serials of the series, each followed with its pool (repeatable, comma-separated)", nums(&credits))
	noReload := fs.Bool("no-reload", false, "change node.json only; a running node applies it on its next reload or start")
	replace := new(bool)
	if !remove {
		replace = fs.Bool("replace", false, "with -series: follow exactly these pools, batches and credits of the series in place of what is followed now, in one change (GREEN-038)")
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("poon %s takes flags only", name)
	}
	dir := w.resolve()
	if *issuer == "" && *seriesID == "" {
		if remove {
			return errors.New("poon unfollow needs -issuer or -series")
		}
		// No change: show what is followed.
		if cl, err := dialNode(out, dir); err == nil {
			if r, err := cl.Follows(); err == nil {
				return writeJSON(out, r)
			}
		}
		p, err := nodepolicy.Load(filepath.Join(dir, nodepolicy.FileName))
		if err != nil {
			return err
		}
		return writeJSON(out, rpc.FollowReply{Follow: p.Follow, Pools: []watch.Pool{}})
	}
	if viewOnlyOf(out) {
		return errViewOnly(name)
	}
	req := rpc.FollowRequest{Remove: remove, Replace: *replace, Pools: pools, Batches: batches, Credits: credits, NoReload: *noReload}
	for _, x := range []struct {
		flag string
		v    string
		dst  **hash.Hash
	}{{"-issuer", *issuer, &req.Issuer}, {"-series", *seriesID, &req.Series}} {
		if x.v == "" {
			continue
		}
		h, err := hash.Parse(x.v)
		if err != nil {
			return fmt.Errorf("%s: %w", x.flag, err)
		}
		*x.dst = &h
	}
	var nodeErr error
	if cl, err := dialNode(out, dir); err == nil {
		r, err := cl.Follow(req)
		nodeErr = err
		if err == nil {
			if r.Reloading {
				waitBack(out, dir)
				if cl, err := dialNode(out, dir); err == nil {
					if now, err := cl.Follows(); err == nil {
						r = now
					}
				}
			}
			return writeJSON(out, r)
		}
		var re *rpc.Error
		if errors.As(err, &re) {
			return err
		}
		// The node did not answer: change the file instead, under the
		// lock a running node holds (RED-030).
	}
	unlock, err := lockPolicy(dir, "follow list", nodeErr)
	if err != nil {
		return err
	}
	defer unlock()
	path := filepath.Join(dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		return err
	}
	f := nodepolicy.Follow{Issuer: req.Issuer, Series: req.Series, Pools: pools, Batches: batches, Credits: credits}
	switch {
	case *replace:
		err = p.ReplaceFollow(f)
	case remove:
		err = p.RemoveFollow(f)
	default:
		err = p.AddFollow(f)
	}
	if err == nil {
		err = p.Validate()
	}
	if err != nil {
		return err
	}
	if err := nodepolicy.Save(path, p); err != nil {
		return err
	}
	return writeJSON(out, rpc.FollowReply{Follow: p.Follow, Pools: []watch.Pool{}})
}

// waitBack waits, for ten seconds at most, until the node in dir has gone
// down for its reload and answers again.
func waitBack(out io.Writer, dir string) {
	ctx := contextOf(out)
	answers := func() bool {
		cl, err := dialNode(out, dir)
		if err != nil {
			return false
		}
		_, err = cl.Status()
		return err == nil
	}
	deadline := time.Now().Add(10 * time.Second)
	down := time.Now().Add(2 * time.Second)
	for time.Now().Before(down) && ctx.Err() == nil && answers() {
		time.Sleep(20 * time.Millisecond)
	}
	for time.Now().Before(deadline) && ctx.Err() == nil && !answers() {
		time.Sleep(50 * time.Millisecond)
	}
}

// reloadCmd makes a running node apply its node policy again.
func reloadCmd(args []string, out io.Writer) error {
	fs := newFlagSet("reload", out)
	w := addWhere(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cl, err := dialNode(out, w.resolve())
	if err != nil {
		return err
	}
	if err := cl.Reload(); err != nil {
		return err
	}
	waitBack(out, w.resolve())
	fmt.Fprintln(out, "reloaded")
	return nil
}

// creditAddress is poon address (S8-14, D390): the address read by
// credit.
func creditAddress(out io.Writer, o *outputFlags, cl *rpc.Client, sid *hash.Hash, a hash.Hash, v *viewFlags, limit, holdings int, from uint64) error {
	switch {
	case limit < 0 || limit > engine.MaxAddressCredits:
		return fmt.Errorf("-limit must be 0 to %d credits", engine.MaxAddressCredits)
	case from != 0 && len(v.f.Serials) > 0:
		return errors.New("-from pages the credits the node holds; with -serial it is not needed")
	}
	r, err := cl.CreditAddress(rpc.CreditAddressQuery{Series: sid, Address: a, Serials: v.f.Serials, From: from, Credits: limit, Holdings: holdings})
	if err != nil {
		return err
	}
	return o.write(out, r)
}
